package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/resp"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const accountContextKey = "lambo.auth.account"

type AuthHandler struct {
	*Handler
	auth *service.AuthService
}

func NewAuthHandler(handler *Handler, auth *service.AuthService) *AuthHandler {
	return &AuthHandler{Handler: handler, auth: auth}
}

func (h *AuthHandler) RegisterRoutes(router *gin.Engine) {
	router.POST("/api/auth/login", h.Login)
	// 登出幂等，失效会话也可清理客户端状态，避免认证拦截器重复登出。
	router.POST("/api/auth/logout", h.Logout)
	group := router.Group("/api", h.RequireSession())
	group.GET("/user/info", h.Info)
	group.PUT("/user/profile", h.saveProfile)
	group.PUT("/user/password", h.changePassword)
	group.GET("/auth/codes", h.Codes)
	group.GET("/menu/all", h.Menus)
	group.GET("/system/options", h.Options)
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	var payload struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	// 与新建用户共用请求上限，避免已保存的长密码无法登录。
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, systemUserMaxBodyBytes)
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		resp.HandleError(ctx, http.StatusBadRequest, 1, "请提供正确的登录账号和密码", nil)
		return
	}
	token, err := h.auth.Login(ctx.Request.Context(), strings.TrimSpace(payload.Username), payload.Password)
	if errors.Is(err, service.ErrUnauthenticated) {
		resp.HandleError(ctx, http.StatusUnauthorized, 1, "登录账号或密码错误", nil)
		return
	}
	if err != nil {
		h.handleAuthError(ctx, err)
		return
	}
	h.logger.Info("账号登录成功", zap.String("username", payload.Username))
	resp.HandleSuccess(ctx, gin.H{"accessToken": token})
}

func (h *AuthHandler) Logout(ctx *gin.Context) {
	if err := h.auth.Logout(ctx.Request.Context(), bearerToken(ctx)); err != nil {
		h.handleAuthError(ctx, err)
		return
	}
	resp.HandleSuccess(ctx, nil)
}

func (h *AuthHandler) RequireSession() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		account, err := h.auth.Authenticate(ctx.Request.Context(), bearerToken(ctx))
		if err != nil {
			ctx.Abort()
			h.handleAuthError(ctx, err)
			return
		}
		ctx.Set(accountContextKey, account)
		ctx.Request = ctx.Request.WithContext(model.WithActor(ctx.Request.Context(), account.ID))
		ctx.Next()
	}
}

// Authorize 仅匹配显式授予的权限码，不提供管理员通配绕过。
func (h *AuthHandler) Authorize(ctx *gin.Context, code string) bool {
	account := currentAccount(ctx)
	if account == nil {
		return false
	}
	for _, granted := range account.Codes {
		if granted == code {
			scopeCtx := model.WithDataScope(ctx.Request.Context(), account.PermissionScope(code))
			ctx.Request = ctx.Request.WithContext(model.WithRequiredCode(scopeCtx, code))
			return true
		}
	}
	return false
}

func (h *AuthHandler) Info(ctx *gin.Context) {
	account := currentAccount(ctx)
	profile, err := h.auth.Profile(ctx.Request.Context(), account.ID)
	if err != nil {
		h.actionError(ctx, err)
		return
	}
	roles := make([]string, 0)
	for _, role := range account.Roles {
		roles = append(roles, role.Code)
	}
	home := "/no-access"
	for _, menu := range account.Menus {
		if menu.Kind == model.MenuPage && menu.Path != nil {
			home = *menu.Path
			break
		}
	}
	resp.HandleSuccess(ctx, gin.H{
		"version": account.Version,
		"userId":  strconv.FormatUint(account.ID, 10), "username": account.Username,
		"realName": account.RealName, "roles": roles, "avatar": profile.Avatar, "email": profile.Email, "introduction": profile.Introduction,
		"homePath": home, "desc": "Lambo 管理后台", "token": "",
	})
}

func (h *AuthHandler) Codes(ctx *gin.Context) {
	resp.HandleSuccess(ctx, currentAccount(ctx).Codes)
}

func (h *AuthHandler) Menus(ctx *gin.Context) {
	children := make(map[uint64][]model.SystemMenu)
	for _, menu := range currentAccount(ctx).Menus {
		if menu.Kind != model.MenuButton {
			children[uint64(menu.ParentId)] = append(children[uint64(menu.ParentId)], menu)
		}
	}
	var build func(uint64) ([]gin.H, string)
	build = func(parent uint64) ([]gin.H, string) {
		nodes := make([]gin.H, 0, len(children[parent]))
		firstPage := ""
		for _, m := range children[parent] {
			if m.Path == nil {
				continue
			}
			meta := gin.H{"title": m.Name, "icon": m.Icon, "order": m.Sort}
			node := gin.H{"name": m.RouteName, "path": m.Path, "meta": meta}
			target := *m.Path
			if m.Kind == model.MenuDirectory {
				nested, first := build(m.ID)
				if first == "" {
					continue
				}
				// 目录由外层布局承载，直接访问时跳到当前角色可见的首个叶子。
				node["children"], node["redirect"] = nested, first
				target = first
			} else {
				node["component"] = m.Component
				meta["keepAlive"] = true
			}
			if firstPage == "" {
				firstPage = target
			}
			nodes = append(nodes, node)
		}
		return nodes, firstPage
	}
	nodes, _ := build(0)
	resp.HandleSuccess(ctx, nodes)
}

func (h *AuthHandler) handleAuthError(ctx *gin.Context, err error) {
	if errors.Is(err, service.ErrUnauthenticated) {
		resp.HandleError(ctx, http.StatusUnauthorized, 1, "登录已失效，请重新登录", nil)
		return
	}
	h.logger.WithContext(ctx).Error("认证接口失败", zap.Error(err))
	resp.HandleError(ctx, http.StatusInternalServerError, 1, "认证服务暂时不可用", nil)
}

func currentAccount(ctx *gin.Context) *model.Account {
	value, _ := ctx.Get(accountContextKey)
	account, _ := value.(*model.Account)
	return account
}

func bearerToken(ctx *gin.Context) string {
	parts := strings.Fields(ctx.GetHeader("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}
