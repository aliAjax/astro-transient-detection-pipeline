package infrastructure

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	sd "github.com/enterprise-labs/fits-transient-pipeline/internal/storage/domain"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Files struct {
	root     string
	maxBytes int64
}

func New(root string, maxBytes int64) (*Files, error) {
	if maxBytes <= 0 {
		maxBytes = 512 << 20
	}
	if err := os.MkdirAll(root, 0750); err != nil {
		return nil, fmt.Errorf("create object store: %w", err)
	}
	return &Files{root: root, maxBytes: maxBytes}, nil
}
func (s *Files) path(key string) (string, error) {
	clean := filepath.Clean(key)
	if clean == "." || filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") || strings.Contains(clean, "\\") {
		return "", fmt.Errorf("invalid object key")
	}
	return filepath.Join(s.root, clean), nil
}
func (s *Files) Put(ctx context.Context, key string, src io.Reader, size int64) (sd.Object, error) {
	path, err := s.path(key)
	if err != nil {
		return sd.Object{}, err
	}
	if size > s.maxBytes {
		return sd.Object{}, fmt.Errorf("object exceeds storage budget")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return sd.Object{}, err
	}
	tmp := path + ".tmp"
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0640)
	if err != nil {
		return sd.Object{}, err
	}
	hash := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(src, s.maxBytes+1))
	syncErr := file.Sync()
	closeErr := file.Close()
	if copyErr != nil {
		return sd.Object{}, fmt.Errorf("store object: %w", copyErr)
	}
	if syncErr != nil {
		return sd.Object{}, syncErr
	}
	if closeErr != nil {
		return sd.Object{}, closeErr
	}
	if written > s.maxBytes {
		return sd.Object{}, fmt.Errorf("object exceeds storage budget")
	}
	if err := os.Rename(tmp, path); err != nil {
		return sd.Object{}, fmt.Errorf("publish object: %w", err)
	}
	return sd.Object{Key: key, Size: written, SHA256: hex.EncodeToString(hash.Sum(nil)), CreatedAt: time.Now().UTC()}, nil
}
func (s *Files) Open(ctx context.Context, key string) (io.ReadCloser, sd.Object, error) {
	if err := ctx.Err(); err != nil {
		return nil, sd.Object{}, err
	}
	path, err := s.path(key)
	if err != nil {
		return nil, sd.Object{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, sd.Object{}, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, sd.Object{}, err
	}
	return file, sd.Object{Key: key, Size: info.Size(), CreatedAt: info.ModTime()}, nil
}
func (s *Files) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := s.path(key)
	if err != nil {
		return err
	}
	return os.Remove(path)
}
func (s *Files) List(ctx context.Context, prefix string) ([]sd.Object, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := []sd.Object{}
	err := filepath.Walk(s.root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || strings.HasSuffix(path, ".tmp") {
			return nil
		}
		key, _ := filepath.Rel(s.root, path)
		if strings.HasPrefix(key, prefix) {
			out = append(out, sd.Object{Key: key, Size: info.Size(), CreatedAt: info.ModTime()})
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, err
}
