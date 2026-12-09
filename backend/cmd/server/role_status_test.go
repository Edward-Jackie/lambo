package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/backend/cmd/server/wire"
	"github.com/Edward-Jackie/lambo/backend/internal/platform/httpserver"
	"github.com/Edward-Jackie/lambo/backend/internal/system/handler"
	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 在已初始化的专用库里使用真实登录和角色路由；临时角色、会话、授权与审计全部回滚。
func TestRoleStatusDoesNotOverwriteGrants(t *testing.T) {
	confPath := os.Getenv("LAMBO_ROLE_STATUS_TEST_CONF")
	if confPath == "" {
		t.Skip("需要专用库配置 LAMBO_ROLE_STATUS_TEST_CONF")
	}
	conf, err := config.Load(confPath)
	if err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgres.Open(conf.GetString("data.postgres.dsn")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	logger := &log.Logger{Logger: zap.NewNop()}
	repo := wire.NewIAMRepository(tx, logger)
	svc, err := service.NewAuthService(repository.NewAuthRepository(repo), viper.New())
	if err != nil {
		t.Fatal(err)
	}
	auth := handler.NewAuthHandler(handler.NewHandler(logger), svc)
	r := gin.New()
	r.Use(httpserver.RequestIDMiddleware())
	auth.RegisterRoutes(r)
	roles := handler.NewSystemRoleHandler(handler.NewHandler(logger), service.NewSystemRoleService(service.NewService(logger), repository.NewSystemRoleRepository(repo)))
	if err := roles.RegisterRoutes(r.Group("", auth.RequireSession()), auth.Authorize); err != nil {
		t.Fatal(err)
	}
	must := func(stmt string, args ...any) {
		t.Helper()
		if err := tx.Exec(stmt, args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	scalar := func(stmt string, args ...any) uint64 {
		t.Helper()
		var v uint64
		if err := tx.Raw(stmt, args...).Scan(&v).Error; err != nil {
			t.Fatal(err)
		}
		return v
	}
	call := func(token, method, path string, body any, want int) json.RawMessage {
		t.Helper()
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		q := httptest.NewRequest(method, path, bytes.NewReader(data))
		q.Header.Set("Content-Type", "application/json")
		q.Header.Set("X-Request-ID", "role-status-test")
		if token != "" {
			q.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, q)
		if rec.Code != want {
			t.Fatalf("%s %s 状态 %d，预期 %d：%s", method, path, rec.Code, want, rec.Body.String())
		}
		var out struct{ Data json.RawMessage }
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Data
	}
	login := func(name, pw string) string {
		t.Helper()
		var result struct{ AccessToken string }
		data := call("", "POST", "/api/auth/login", map[string]string{"username": name, "password": pw}, 200)
		if err := json.Unmarshal(data, &result); err != nil || result.AccessToken == "" {
			t.Fatal("未能登录")
		}
		return result.AccessToken
	}
	readRole := func(raw json.RawMessage) model.SystemRole {
		t.Helper()
		var role model.SystemRole
		if err := json.Unmarshal(raw, &role); err != nil {
			t.Fatal(err)
		}
		return role
	}
	admin := login(conf.GetString("bootstrap.admin_username"), conf.GetString("bootstrap.admin_password"))
	reader := login(conf.GetString("bootstrap.reader_username"), conf.GetString("bootstrap.reader_password"))
	q := scalar("SELECT id FROM system_menu WHERE permission='catalog:category:query'")
	deletion := scalar("SELECT id FROM system_menu WHERE permission='catalog:category:delete'")
	edit := scalar("SELECT id FROM system_menu WHERE permission='catalog:category:update'")
	payload := map[string]any{"code": "switch_fixture", "name": "测试角色", "enabled": true, "menuIds": []uint64{q, deletion}, "delegableMenuIds": []uint64{edit}}
	root := "/api/system/roles"
	target := readRole(call(admin, "POST", root, payload, 200))
	path := fmt.Sprintf("%s/%d", root, target.ID)
	hash, err := bcrypt.GenerateFromPassword([]byte("fixture-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	member := scalar("INSERT INTO lambo_accounts(username,real_name,enabled,password_hash) VALUES ('switch_fixture_user','临时成员',true,?) RETURNING id", string(hash))
	must("INSERT INTO lambo_account_roles(account_id,role_id) VALUES (?,?)", member, target.ID)
	stale := readRole(call(admin, "GET", path, nil, 200))
	if !slices.Contains(stale.MenuIDs, deletion) {
		t.Fatal("测试前缺授权")
	}
	// 先读到旧行，再由编辑提交撤权和改名，随后旧页面仅提交启停命令。
	payload["menuIds"] = []uint64{q}
	payload["name"] = "最新角色名称"
	payload["remark"] = "并发编辑备注"
	current := readRole(call(admin, "PUT", path, payload, 200))
	memberToken := login("switch_fixture_user", "fixture-password")
	status := func(token string, enabled bool, want int) json.RawMessage {
		return call(token, "PATCH", path+"/status", map[string]bool{"enabled": enabled}, want)
	}
	status(reader, false, 403)
	// 操作者具有更新动作，但成员属于他人；校验角色分配对象，拒绝启停。
	limited := scalar("INSERT INTO lambo_accounts(username,real_name,enabled,password_hash) VALUES ('switch_fixture_limited','临时操作员',true,?) RETURNING id", string(hash))
	scopeRole := scalar("INSERT INTO system_role(code,name,enabled,data_scope) VALUES ('switch_fixture_scope','局部',true,'self') RETURNING id")
	must("INSERT INTO lambo_account_roles(account_id,role_id) VALUES (?,?)", limited, scopeRole)
	must(`WITH RECURSIVE nodes AS (SELECT id,parent_id FROM system_menu WHERE permission='system:role:update' UNION SELECT m.id,m.parent_id FROM nodes n JOIN system_menu m ON m.id=n.parent_id) INSERT INTO lambo_role_menus(role_id,menu_id) SELECT ?::bigint,id FROM nodes`, scopeRole)
	restricted := login("switch_fixture_limited", "fixture-password")
	status(restricted, false, 403)
	for _, body := range []any{nil, map[string]any{}, map[string]any{"enabled": nil}, map[string]any{"enabled": 0}, map[string]any{"enabled": false, "name": "替换"}, map[string]any{"enabled": true, "menuIds": []uint64{deletion}}} {
		call(admin, "PATCH", path+"/status", body, 400)
	}
	off := readRole(status(admin, false, 200))
	if off.Enabled || !slices.Equal(off.MenuIDs, current.MenuIDs) || slices.Contains(off.MenuIDs, deletion) || !slices.Equal(off.DelegableMenuIDs, current.DelegableMenuIDs) || off.Name != current.Name || off.Remark == nil || *off.Remark != "并发编辑备注" || off.Code != current.Code || off.DataScope != current.DataScope {
		t.Fatalf("启停覆盖了角色其他状态：%+v", off)
	}
	call(memberToken, "GET", "/api/user/info", nil, 401)
	newToken := login("switch_fixture_user", "fixture-password")
	status(admin, false, 200)
	call(newToken, "GET", "/api/user/info", nil, 200)
	status(restricted, true, 403)
	on := readRole(status(admin, true, 200))
	if !on.Enabled || !slices.Equal(on.DelegableMenuIDs, current.DelegableMenuIDs) || !slices.Equal(on.MenuIDs, current.MenuIDs) {
		t.Fatal("重新启用改变了授权")
	}
	call(newToken, "GET", "/api/user/info", nil, 401)
	adminRole := scalar("SELECT id FROM system_role WHERE code='admin'")
	call(admin, "PATCH", fmt.Sprintf("%s/%d/status", root, adminRole), map[string]bool{"enabled": false}, 409)
	call(admin, "GET", "/api/user/info", nil, 200)
	if scalar("SELECT count(*) FROM system_role WHERE id=? AND enabled", adminRole) != 1 {
		t.Fatal("保底角色被停用")
	}
	var logs []model.AuditLog
	if err := tx.Where("request_id=? AND action=?", "role-status-test", "set-status").Order("id").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 || !strings.Contains(logs[0].Summary, "true 改为 false") || !strings.Contains(logs[1].Summary, "false 改为 true") || logs[0].ActorID == 0 || logs[0].ActorName == "" {
		t.Fatalf("审计记录不符：%+v", logs)
	}
}
