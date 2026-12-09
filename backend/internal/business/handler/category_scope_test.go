package handler_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	bh "github.com/Edward-Jackie/lambo/backend/internal/business/handler"
	br "github.com/Edward-Jackie/lambo/backend/internal/business/repository"
	bs "github.com/Edward-Jackie/lambo/backend/internal/business/service"
	sh "github.com/Edward-Jackie/lambo/backend/internal/system/handler"
	sm "github.com/Edward-Jackie/lambo/backend/internal/system/model"
	sr "github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	ss "github.com/Edward-Jackie/lambo/backend/internal/system/service"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 使用已初始化的专用测试库，所有账号、授权和分类属于同一个回滚事务。
func TestCategorySessionScopes(t *testing.T) {
	dsn := os.Getenv("LAMBO_CATEGORY_TEST_DSN")
	if dsn == "" {
		t.Skip("需要设置已初始化的专用测试库 LAMBO_CATEGORY_TEST_DSN")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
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
	exec := func(query string, args ...any) {
		t.Helper()
		if e := tx.Exec(query, args...).Error; e != nil {
			t.Fatal(e)
		}
	}
	id := func(query string, args ...any) uint64 {
		t.Helper()
		var value uint64
		if err := tx.Raw(query, args...).Scan(&value).Error; err != nil || value == 0 {
			t.Fatalf("未能建立或定位测试记录：%v", err)
		}
		return value
	}
	dept := func(name string) uint64 {
		return id("INSERT INTO system_dept (name,enabled) VALUES (?,true) RETURNING id", name)
	}
	home, away := dept("分类测试甲"), dept("分类测试乙")
	exec("UPDATE system_dept SET parent_id=?,ancestors=? WHERE id=?", home, fmt.Sprintf("0,%d", home), away)
	const password = "local-test-category-fixture"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	account := func(name string) uint64 {
		return id("INSERT INTO lambo_accounts(username,real_name,password_hash,enabled,dept_id) VALUES (?,?,?,true,?) RETURNING id", name, name, string(hash), home)
	}
	role := func(account uint64, tag, scope string, permissions ...string) uint64 {
		t.Helper()
		rid := id("INSERT INTO system_role(code,name,enabled,data_scope) VALUES (?,?,true,?) RETURNING id", tag, tag, scope)
		exec("INSERT INTO lambo_account_roles(account_id,role_id) VALUES (?,?)", account, rid)
		for _, perm := range permissions {
			exec(`WITH RECURSIVE nodes AS (
				SELECT id,parent_id FROM system_menu WHERE permission=?
				UNION SELECT m.id,m.parent_id FROM nodes n JOIN system_menu m ON m.id=n.parent_id
			) INSERT INTO lambo_role_menus(role_id,menu_id) SELECT ?,id FROM nodes ON CONFLICT DO NOTHING`, perm, rid)
		}
		return rid
	}
	q, c, u, d := bh.CategoryPermissionQuery, bh.CategoryPermissionCreate, bh.CategoryPermissionUpdate, bh.CategoryPermissionDelete
	alice := account("category_scope_self")
	role(alice, "category_scope_own", "self", q, c, u, d)
	role(alice, "category_scope_other", "all", "system:user:query")
	campus := account("category_scope_all")
	role(campus, "category_scope_all", "all", q, c, u, d)
	department := account("category_scope_dept")
	role(department, "category_scope_dept", "dept", q, u, d)
	custom := account("category_scope_custom")
	customRole := role(custom, "category_scope_custom", "custom", q, c)
	exec("INSERT INTO system_role_depts(role_id,dept_id) VALUES (?,?)", customRole, away)
	mixed := account("category_scope_mixed")
	role(mixed, "category_scope_read", "all", q)
	role(mixed, "category_scope_edit", "self", u, d)
	tree := account("category_scope_tree")
	role(tree, "category_scope_tree", "dept_and_child", q)
	logger := &log.Logger{Logger: zap.NewNop()}
	authService, err := ss.NewAuthService(sr.NewAuthRepository(sr.NewRepository(logger, tx, sm.MenuCatalog{})), viper.New())
	if err != nil {
		t.Fatal(err)
	}
	auth := sh.NewAuthHandler(sh.NewHandler(logger), authService)
	h := bh.NewCategoryHandler(bh.NewHandler(logger), bs.NewCategoryService(bs.NewService(logger), br.NewCategoryRepository(br.NewRepository(logger, tx))))
	router := gin.New()
	auth.RegisterRoutes(router)
	if err := h.RegisterRoutes(router.Group("", auth.RequireSession()), auth.Authorize); err != nil {
		t.Fatal(err)
	}
	request := func(token, method, path, body string, want int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s = %d，预期 %d：%s", method, path, w.Code, want, w.Body.String())
		}
		var res struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		return res.Data
	}
	login := func(name string) string {
		return request("", "POST", "/api/auth/login", fmt.Sprintf(`{"username":%q,"password":%q}`, name, password), 200)["accessToken"].(string)
	}
	own, all, local, group, dual, subtree := login("category_scope_self"), login("category_scope_all"), login("category_scope_dept"), login("category_scope_custom"), login("category_scope_mixed"), login("category_scope_tree")
	path := bh.CategoryAPIPath
	row := func(i uint64) string { return path + "/" + strconv.FormatUint(i, 10) }
	list := path + "?name=category_scope_rows_"
	const editable = `{"name":"category_scope_rows_created","status":1,"sort":0}`
	created := uint64(request(own, "POST", path, editable, 200)["id"].(float64))
	if got := id("SELECT id FROM category WHERE id=? AND created_by=? AND dept_id=?", created, alice, home); got != created {
		t.Fatal("归属错误")
	}
	legacy := id("INSERT INTO category(name,status,sort) VALUES ('category_scope_rows_legacy',1,0) RETURNING id")
	foreign := id("INSERT INTO category(name,status,sort,created_by,dept_id) VALUES ('category_scope_rows_away',1,0,?,?) RETURNING id", campus, away)
	for _, check := range []struct {
		who   string
		total int
	}{{own, 1}, {all, 3}, {local, 1}, {group, 1}, {dual, 3}, {subtree, 2}} {
		data := request(check.who, "GET", list, "", 200)
		if int(data["total"].(float64)) != check.total || len(data["items"].([]any)) != check.total {
			t.Fatalf("分页预期 %d 行：%v", check.total, data)
		}
	}
	// 验证数据库分页仅作用于明细，总数与同一可见范围一致。
	for index, want := range []uint64{foreign, legacy, created} {
		page := request(all, "GET", fmt.Sprintf("%s&page=%d&pageSize=1", list, index+1), "", 200)
		items := page["items"].([]any)
		if page["total"].(float64) != 3 || len(items) != 1 || uint64(items[0].(map[string]any)["id"].(float64)) != want {
			t.Fatalf("第 %d 页结果错误：%v", index+1, page)
		}
	}
	for _, query := range []string{"&page=0", "&page=1000001", "&pageSize=0", "&pageSize=101"} {
		request(all, "GET", list+query, "", 400)
	}
	for _, bad := range []string{"bad", "0", "9007199254740992", "18446744073709551616"} {
		request(all, "GET", path+"/"+bad, "", 400)
	}
	for _, body := range []string{"null", "[]", editable + " {}"} {
		request(all, "POST", path, body, 400)
	}
	request(all, "POST", path, `{"name":"`+strings.Repeat("x", 1<<20)+`"}`, 413)
	request(own, "GET", row(foreign), "", 404)
	request(own, "GET", row(legacy), "", 404)
	request(group, "GET", row(foreign), "", 200)
	request(local, "GET", row(legacy), "", 404)
	request(all, "GET", row(legacy), "", 200)
	request(dual, "GET", row(foreign), "", 200)
	request(dual, "PUT", row(foreign), editable, 404)
	request(dual, "DELETE", row(foreign), "", 404)
	request(local, "PUT", row(created), editable, 200)
	request(own, "PUT", row(created), `{"name":"x","sort":0,"status":1,"deptId":2}`, 400)
	request(own, "POST", path, `{"name":"x","createdBy":1}`, 400)
	request(group, "POST", path, editable, 403)
	request(local, "POST", path, editable, 403)
	if total := request(all, "GET", list, "", 200)["total"].(float64); total != 3 {
		t.Fatalf("拒绝后有数据写入：%v", total)
	}
	exec("INSERT INTO system_role_depts(role_id,dept_id) VALUES (?,?)", customRole, home)
	request(group, "POST", path, editable, 200)
	request(own, "DELETE", row(created), "", 200)
	request(all, "GET", row(created), "", 404)
	request("", "GET", list, "", 401)
}
