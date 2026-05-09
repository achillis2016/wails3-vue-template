package file

import (
	"log/slog"
	"os"
	"path/filepath"

	apperr "demo01/errors"
)

type FileService struct{}

func (s *FileService) Open(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		slog.Error("open file failed", "path", path, "error", err)
		return "", apperr.Newf(apperr.CodeNotFound, "failed to open file: %v", err)
	}
	slog.Info("file opened", "path", path, "size", len(data))
	return string(data), nil
}

func (s *FileService) Save(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		slog.Error("create dir failed", "dir", dir, "error", err)
		return apperr.Newf(apperr.CodeInternal, "failed to create directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		slog.Error("save file failed", "path", path, "error", err)
		return apperr.Newf(apperr.CodeInternal, "failed to save file: %v", err)
	}
	slog.Info("file saved", "path", path, "size", len(content))
	return nil
}
