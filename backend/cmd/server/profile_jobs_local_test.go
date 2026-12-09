package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"github.com/Edward-Jackie/lambo/backend/cmd/server/wire"
	"github.com/Edward-Jackie/lambo/backend/internal/platform/database"
	"github.com/Edward-Jackie/lambo/backend/pkg/config"
	"github.com/Edward-Jackie/lambo/backend/pkg/log"
	"go.uber.org/zap"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLocalProfileJobsBrowser(t *testing.T) {
	script := os.Getenv("LAMBO_ACCEPTANCE_JS")
	if script == "" {
		t.Skip("本地浏览器验收")
	}
	dir := t.TempDir()
	dbfile := filepath.Join(dir, "fixture.sqlite")
	confpath := filepath.Join(dir, "test.yml")
	var key [24]byte
	rand.Read(key[:])
	password := hex.EncodeToString(key[:])
	confText := fmt.Sprintf("data:\n  driver: sqlite\n  sqlite:\n    dsn: %s\nbootstrap:\n  admin_username: admin\n  reader_username: reader\n  admin_password: %s\n  reader_password: %s\n", dbfile, password, password)
	if err := os.WriteFile(confpath, []byte(confText), 0600); err != nil {
		t.Fatal(err)
	}
	repo, _ := filepath.Abs("../../..")
	root := filepath.Join(repo, "backend")
	// 从命令行连续执行初始化，随后让两个独立连接池调度同一测试库。
	for i := 0; i < 2; i++ {
		cmd := exec.Command(os.Getenv("LAMBO_ACCEPTANCE_CLI"), "db", "init")
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "APP_CONF="+confpath)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, output)
		}
	}
	conf, err := config.Load(confpath)
	if err != nil {
		t.Fatal(err)
	}
	logger := &log.Logger{Logger: zap.NewNop()}
	db, closeDB, err := database.NewScriptDb(conf, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	if err = db.WithContext(context.Background()).Exec("INSERT INTO lambo_role_menus(role_id,menu_id) SELECT r.id,m.id FROM system_role r,system_menu m WHERE r.code='reader' AND (m.permission='system:job:query' OR m.route_name='SystemTools')").Error; err != nil {
		t.Fatal(err)
	}
	engine, close1, err := wire.NewWire(conf, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer close1()
	_, close2, err := wire.NewWire(conf, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer close2()
	mux := http.NewServeMux()
	mux.Handle("/api/", engine)
	mux.Handle("/", http.FileServer(http.Dir(filepath.Join(root, "../frontend/apps/web-ele/dist"))))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	cmd := exec.Command("node", script)
	cmd.Dir = repo
	cmd.Env = append(os.Environ(), "FIXTURE_URL="+srv.URL, "FIXTURE_PASS="+password, "FIXTURE_DB="+dbfile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	t.Log(string(output))
}
