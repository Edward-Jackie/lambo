package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/spf13/viper"
)

// stubFileRepository 用内存记录替代数据库，专测上传落盘逻辑。
type stubFileRepository struct {
	created *model.SystemFile
}

func (s *stubFileRepository) ListFile(context.Context, model.FileQuery) (*model.FilePage, error) {
	return &model.FilePage{Items: []model.SystemFile{}}, nil
}
func (s *stubFileRepository) GetFile(_ context.Context, id uint64) (*model.SystemFile, error) {
	if s.created != nil && s.created.ID == id {
		return s.created, nil
	}
	return nil, model.ErrFileNotFound
}
func (s *stubFileRepository) CreateFile(_ context.Context, item *model.SystemFile) error {
	item.ID = 1
	s.created = item
	return nil
}
func (s *stubFileRepository) DeleteFile(context.Context, uint64) error { return nil }

var _ repository.FileRepository = (*stubFileRepository)(nil)

func TestFileServiceUploadEnforcesWhitelistAndPath(t *testing.T) {
	root := t.TempDir()
	conf := viper.New()
	conf.Set(model.FileConfigStorageDirKey, root)
	stub := &stubFileRepository{}
	svc := NewFileService(&Service{}, stub, conf).(*fileService)
	ctx := context.Background()

	// 非白名单扩展名拒绝，且不落盘
	if _, err := svc.Upload(ctx, "virus.exe", 10, strings.NewReader("data"), 1, "admin"); err == nil {
		t.Fatal("非白名单扩展名应被拒绝")
	}
	// 路径穿越文件名拒绝
	if _, err := svc.Upload(ctx, "../../etc/passwd.txt", 10, strings.NewReader("data"), 1, "admin"); err == nil {
		t.Fatal("含路径片段的文件名应被拒绝")
	}
	// 超过 10MiB 拒绝
	if _, err := svc.Upload(ctx, "big.png", model.MaxFileSize+1, strings.NewReader("x"), 1, "admin"); err == nil {
		t.Fatal("超过 10MiB 应被拒绝")
	}

	// 合法上传：文件落在根目录内，磁盘路径为随机名，展示名保留规范化结果
	item, err := svc.Upload(ctx, "报表 2024.pdf", 5, strings.NewReader("hello"), 1, "admin")
	if err != nil {
		t.Fatalf("合法上传应成功：%v", err)
	}
	if item.Name != "报表_2024.pdf" {
		t.Fatalf("展示名应规范化，实际 %q", item.Name)
	}
	if strings.Contains(item.StoredPath, "..") || strings.Contains(item.StoredPath, "报表") {
		t.Fatalf("落盘路径不应复用客户端文件名或含 ..，实际 %q", item.StoredPath)
	}
	absolute, err := model.SafeStoredPath(root, item.StoredPath)
	if err != nil {
		t.Fatalf("落盘路径应可安全还原：%v", err)
	}
	content, err := os.ReadFile(absolute)
	if err != nil {
		t.Fatalf("落盘文件应可读：%v", err)
	}
	if string(content) != "hello" {
		t.Fatalf("落盘内容不一致：%q", content)
	}
	if filepath.Base(absolute) == item.Name {
		t.Fatal("磁盘文件名不应等于展示文件名")
	}
}

func TestFileServiceDownloadById(t *testing.T) {
	root := t.TempDir()
	conf := viper.New()
	conf.Set(model.FileConfigStorageDirKey, root)
	stub := &stubFileRepository{}
	svc := NewFileService(&Service{}, stub, conf).(*fileService)
	ctx := context.Background()

	item, err := svc.Upload(ctx, "note.txt", 4, strings.NewReader("abcd"), 1, "admin")
	if err != nil {
		t.Fatalf("上传失败：%v", err)
	}
	got, absolute, err := svc.Download(ctx, item.ID)
	if err != nil {
		t.Fatalf("下载应成功：%v", err)
	}
	if got.ID != item.ID {
		t.Fatal("下载应返回对应元数据")
	}
	if !strings.HasPrefix(absolute, root) {
		t.Fatalf("下载路径不应逃逸根目录：%q", absolute)
	}
	// 删除后元数据与磁盘文件一并清理
	if err := svc.DeleteFile(ctx, item.ID); err != nil {
		t.Fatalf("删除失败：%v", err)
	}
	if _, err := os.Stat(absolute); !os.IsNotExist(err) {
		t.Fatal("删除后磁盘文件应被清理")
	}
	if _, _, err := svc.Download(ctx, item.ID); err == nil {
		t.Fatal("已删除记录不应可下载")
	}
}
