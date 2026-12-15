package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/Edward-Jackie/lambo/backend/pkg/helper/password"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var ErrUnauthenticated = errors.New("登录账号或密码错误，或会话已过期")

type AuthService struct {
	repository *repository.AuthRepository
	dummyHash  string
}

// bootstrapTimeout 覆盖首次启动的账号初始化与 IAM 种子。云数据库代理或弱网
// 环境下，单次往返偶发 18 秒以上的挂起；10 秒会让整段初始化在第一次抖动时
// 直接放弃，导致账号建好但角色/菜单/授权全部缺失。这里留出链路自恢复窗口。
const bootstrapTimeout = 45 * time.Second

// transientDBError 只对连接/超时类抖动重试，避免把 SQL 语义错误也盲目重试。
func transientDBError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	for _, fragment := range []string{"unexpected eof", " eof", "timeout", "deadline exceeded", "connection reset", "connection refused", "broken pipe"} {
		if strings.Contains(message, fragment) {
			return true
		}
	}
	return false
}

// retryDBInit 对幂等的初始化步骤做有限重试；InitializeIAM / UpgradeIAM 都带
// 事务与已初始化标记，失败回滚后重跑不会重复写入。
func retryDBInit(name string, attemptLimit int, fn func(context.Context) error) error {
	var lastErr error
	for attempt := 1; attempt <= attemptLimit; attempt++ {
		initCtx, cancel := context.WithTimeout(context.Background(), bootstrapTimeout)
		lastErr = fn(initCtx)
		cancel()
		if lastErr == nil || !transientDBError(lastErr) {
			return lastErr
		}
	}
	return fmt.Errorf("%s 在 %d 次尝试后仍失败：%w", name, attemptLimit, lastErr)
}

func hashAccountPassword(value string) (string, error) {
	if err := password.Validate(value); err != nil {
		return "", fmt.Errorf("%w：%w", model.ErrIAMInvalid, err)
	}
	return password.Hash(value)
}

func NewAuthService(repo *repository.AuthRepository, conf *viper.Viper) (*AuthService, error) {
	dummy, err := password.Hash("仅用于等时比较的无效账号")
	if err != nil {
		return nil, err
	}
	svc := &AuthService{repository: repo, dummyHash: dummy}
	if conf.GetBool("bootstrap.enabled") {
		ctx, cancel := context.WithTimeout(context.Background(), bootstrapTimeout)
		defer cancel()
		for _, seed := range []struct{ key, role, name string }{{"admin", model.RoleAdmin, "管理员"}, {"reader", model.RoleReader, "只读用户"}} {
			username := strings.TrimSpace(conf.GetString("bootstrap." + seed.key + "_username"))
			if username == "" {
				continue
			}
			_, err := repo.FindAccount(ctx, username)
			if err == nil {
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
			if len(username) > 64 {
				return nil, fmt.Errorf("初始化 %s 的登录账号不能超过 64 字节", seed.key)
			}
			hash, err := hashAccountPassword(conf.GetString("bootstrap." + seed.key + "_password"))
			if err != nil {
				return nil, fmt.Errorf("初始化账号 %s 失败：%w", seed.key, err)
			}
			account := &model.Account{Username: username, PasswordHash: hash, RealName: seed.name, Role: seed.role, Enabled: true}
			if err := repo.CreateAccount(ctx, account); err != nil {
				return nil, fmt.Errorf("初始化账号失败：%w", err)
			}
		}
	}
	if conf.GetBool("data.auto_migrate") || conf.GetBool("bootstrap.enabled") {
		if err := retryDBInit("初始化 IAM", 3, repo.InitializeIAM); err != nil {
			return nil, err
		}
	}
	if err := retryDBInit("升级 IAM 序列", 3, repo.UpgradeIAM); err != nil {
		return nil, err
	}
	return svc, nil
}

func (s *AuthService) Login(ctx context.Context, username, secret string) (string, error) {
	if len(username) > 64 || username == "" || secret == "" {
		return "", ErrUnauthenticated
	}
	account, err := s.repository.FindAccount(ctx, username)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return "", err
		}
		_ = password.Matches(s.dummyHash, secret)
		return "", ErrUnauthenticated
	}
	if !password.Matches(account.PasswordHash, secret) || !account.Enabled {
		return "", ErrUnauthenticated
	}
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(value)
	session := &model.Session{TokenHash: hashToken(token), AccountID: account.ID, ExpiresAt: time.Now().UTC().Add(model.SessionLifetime)}
	if err := s.repository.SaveSession(ctx, session, account.PasswordHash); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrUnauthenticated
		}
		return "", err
	}
	return token, nil
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (*model.Account, error) {
	if len(token) != 43 {
		return nil, ErrUnauthenticated
	}
	account, err := s.repository.SessionAccount(ctx, hashToken(token))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUnauthenticated
	}
	return account, err
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	if len(token) != 43 {
		return nil
	}
	return s.repository.DeleteSession(ctx, hashToken(token))
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *AuthService) ManagementOptions(ctx context.Context) (map[string]interface{}, error) {
	return s.repository.ManagementOptions(ctx)
}
