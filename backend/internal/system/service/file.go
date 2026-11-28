package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Edward-Jackie/lambo/backend/internal/system/model"
	"github.com/Edward-Jackie/lambo/backend/internal/system/repository"
	"github.com/spf13/viper"
)

// FileService 基础文件能力：本地上传/下载，元数据入库，内容落盘。
type FileService interface {
	ListFile(ctx context.Context, query model.FileQuery) (*model.FilePage, error)
	GetFile(ctx context.Context, id uint64) (*model.SystemFile, error)
	// Upload 保存上传内容；reader 由调用方提供且已在 handler 侧限制大小。
	Upload(ctx context.Context, originalName string, size int64, reader io.Reader, actorID uint64, actorName string) (*model.SystemFile, error)
	// Download 返回元数据与安全绝对路径，供 handler 以附件形式下发。
	Download(ctx context.Context, id uint64) (*model.SystemFile, string, error)
	DeleteFile(ctx context.Context, id uint64) error
}

type fileService struct {
	*Service
	fileRepository repository.FileRepository
	storageDir     string
}

// NewFileService 读取 file.storage_dir 配置，缺省使用 data/uploads。
func NewFileService(service *Service, repo repository.FileRepository, conf *viper.Viper) FileService {
	storageDir := model.DefaultFileStorageDir
	if conf != nil {
		if value := strings.TrimSpace(conf.GetString(model.FileConfigStorageDirKey)); value != "" {
			storageDir = value
		}
	}
	return &fileService{Service: service, fileRepository: repo, storageDir: storageDir}
}

func (s *fileService) ListFile(ctx context.Context, query model.FileQuery) (*model.FilePage, error) {
	if err := query.Validate(); err != nil {
		return nil, err
	}
	return s.fileRepository.ListFile(ctx, query)
}

func (s *fileService) GetFile(ctx context.Context, id uint64) (*model.SystemFile, error) {
	if err := model.ValidateFileID(id); err != nil {
		return nil, err
	}
	return s.fileRepository.GetFile(ctx, id)
}

func (s *fileService) Upload(ctx context.Context, originalName string, size int64, reader io.Reader, actorID uint64, actorName string) (*model.SystemFile, error) {
	name, err := model.NormalizeFileName(originalName)
	if err != nil {
		return nil, err
	}
	ext, contentType, ok := model.AllowedExtension(name)
	if !ok {
		return nil, fmt.Errorf("%w: 不允许的文件类型", model.ErrFileInvalid)
	}
	if err := model.ValidateFileSize(size); err != nil {
		return nil, err
	}
	if reader == nil {
		return nil, fmt.Errorf("%w: 缺少上传内容", model.ErrFileInvalid)
	}

	// 随机文件名 + 日期分目录，避免覆盖、猜测与目录膨胀；绝不使用客户端文件名作为磁盘路径。
	random, err := randomHex(16)
	if err != nil {
		return nil, err
	}
	relative := filepath.Join(time.Now().UTC().Format("2006/01"), random+ext)
	absolute, err := model.SafeStoredPath(s.storageDir, relative)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0o750); err != nil {
		return nil, err
	}

	file, err := os.OpenFile(absolute, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return nil, err
	}
	written, copyErr := io.Copy(file, io.LimitReader(reader, model.MaxFileSize+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(absolute)
		if copyErr != nil {
			return nil, copyErr
		}
		return nil, closeErr
	}
	if written > model.MaxFileSize {
		_ = os.Remove(absolute)
		return nil, fmt.Errorf("%w: 文件大小超过 10MiB 限制", model.ErrFileInvalid)
	}
	if written == 0 {
		_ = os.Remove(absolute)
		return nil, fmt.Errorf("%w: 文件内容为空", model.ErrFileInvalid)
	}

	item := &model.SystemFile{
		Name: name, StoredPath: relative, Extension: ext, ContentType: contentType,
		Size: written, UploaderID: actorID, UploaderName: actorName,
	}
	if err := s.fileRepository.CreateFile(ctx, item); err != nil {
		// 元数据入库失败时清理已落盘文件，避免产生孤儿文件。
		_ = os.Remove(absolute)
		return nil, err
	}
	return item, nil
}

func (s *fileService) Download(ctx context.Context, id uint64) (*model.SystemFile, string, error) {
	if err := model.ValidateFileID(id); err != nil {
		return nil, "", err
	}
	item, err := s.fileRepository.GetFile(ctx, id)
	if err != nil {
		return nil, "", err
	}
	absolute, err := model.SafeStoredPath(s.storageDir, item.StoredPath)
	if err != nil {
		return nil, "", err
	}
	// 拒绝符号链接，防止通过软链接读取根目录之外的文件。
	info, err := os.Lstat(absolute)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", model.ErrFileNotFound
		}
		return nil, "", err
	}
	if !info.Mode().IsRegular() {
		return nil, "", fmt.Errorf("%w: 目标不是有效文件", model.ErrFileInvalid)
	}
	return item, absolute, nil
}

func (s *fileService) DeleteFile(ctx context.Context, id uint64) error {
	if err := model.ValidateFileID(id); err != nil {
		return err
	}
	item, err := s.fileRepository.GetFile(ctx, id)
	if err != nil {
		return err
	}
	if err := s.fileRepository.DeleteFile(ctx, id); err != nil {
		return err
	}
	// 清理磁盘文件，失败不影响元数据一致性。
	if absolute, pathErr := model.SafeStoredPath(s.storageDir, item.StoredPath); pathErr == nil {
		_ = os.Remove(absolute)
	}
	return nil
}

func randomHex(length int) (string, error) {
	buffer := make([]byte, length)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}
