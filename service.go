package poseidon

import (
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Service struct {
	store       Storage
	cache       map[string]*FileInfo
	mu          sync.RWMutex
	cacheTTL    time.Duration
	maxFileSize int64
}

func New(store Storage) *Service {
	return &Service{
		store:       store,
		cache:       make(map[string]*FileInfo),
		cacheTTL:    5 * time.Minute,
		maxFileSize: 5 * 1024 * 1024 * 1024, // 5GB default
	}
}

func (s *Service) SetMaxFileSize(size int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.maxFileSize = size
}

func (s *Service) SetCacheTTL(ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cacheTTL = ttl
}

func (s *Service) Upload(ctx context.Context, path string, data io.Reader, size int64, metadata FileMetadata) (*UploadResult, error) {
	if err := validatePath(path); err != nil {
		return nil, &StorageError{Op: "upload", Path: path, Err: err}
	}

	if size < 0 || size > s.maxFileSize {
		return nil, &StorageError{Op: "upload", Path: path, Err: ErrInvalidSize}
	}

	if err := s.store.Upload(ctx, path, data, size, metadata); err != nil {
		return nil, &StorageError{Op: "upload", Path: path, Err: err}
	}

	s.invalidateCache(path)

	return &UploadResult{
		Path:    path,
		Size:    size,
		Success: true,
	}, nil
}

func (s *Service) Download(ctx context.Context, path string) (io.ReadCloser, error) {
	if err := validatePath(path); err != nil {
		return nil, &StorageError{Op: "download", Path: path, Err: err}
	}

	reader, err := s.store.Download(ctx, path)
	if err != nil {
		return nil, &StorageError{Op: "download", Path: path, Err: err}
	}

	return reader, nil
}

func (s *Service) Delete(ctx context.Context, path string) error {
	if err := validatePath(path); err != nil {
		return &StorageError{Op: "delete", Path: path, Err: err}
	}

	if err := s.store.Delete(ctx, path); err != nil {
		return &StorageError{Op: "delete", Path: path, Err: err}
	}

	s.invalidateCache(path)
	return nil
}

func (s *Service) List(ctx context.Context, prefix string) ([]FileInfo, error) {
	files, err := s.store.List(ctx, prefix)
	if err != nil {
		return nil, &StorageError{Op: "list", Path: prefix, Err: err}
	}

	s.mu.Lock()
	for i := range files {
		s.cache[files[i].Path] = &files[i]
	}
	s.mu.Unlock()

	return files, nil
}

func (s *Service) Exists(ctx context.Context, path string) (bool, error) {
	if err := validatePath(path); err != nil {
		return false, &StorageError{Op: "exists", Path: path, Err: err}
	}

	exists, err := s.store.Exists(ctx, path)
	if err != nil {
		return false, &StorageError{Op: "exists", Path: path, Err: err}
	}

	return exists, nil
}

func (s *Service) GetMetadata(ctx context.Context, path string) (*FileInfo, error) {
	if err := validatePath(path); err != nil {
		return nil, &StorageError{Op: "getmetadata", Path: path, Err: err}
	}

	s.mu.RLock()
	if cached, ok := s.cache[path]; ok {
		s.mu.RUnlock()
		return cached, nil
	}
	s.mu.RUnlock()

	info, err := s.store.GetMetadata(ctx, path)
	if err != nil {
		return nil, &StorageError{Op: "getmetadata", Path: path, Err: err}
	}

	s.mu.Lock()
	s.cache[path] = info
	s.mu.Unlock()

	return info, nil
}

func (s *Service) Move(ctx context.Context, source, dest string) error {
	if err := validatePath(source); err != nil {
		return &StorageError{Op: "move", Path: source, Err: err}
	}
	if err := validatePath(dest); err != nil {
		return &StorageError{Op: "move", Path: dest, Err: err}
	}

	if err := s.store.Move(ctx, source, dest); err != nil {
		return &StorageError{Op: "move", Path: source, Err: err}
	}

	s.invalidateCache(source)
	s.invalidateCache(dest)
	return nil
}

func (s *Service) Copy(ctx context.Context, source, dest string) error {
	if err := validatePath(source); err != nil {
		return &StorageError{Op: "copy", Path: source, Err: err}
	}
	if err := validatePath(dest); err != nil {
		return &StorageError{Op: "copy", Path: dest, Err: err}
	}

	if err := s.store.Copy(ctx, source, dest); err != nil {
		return &StorageError{Op: "copy", Path: source, Err: err}
	}

	s.invalidateCache(dest)
	return nil
}

func (s *Service) URL(ctx context.Context, path string, expiration time.Duration) (string, error) {
	if err := validatePath(path); err != nil {
		return "", &StorageError{Op: "url", Path: path, Err: err}
	}

	url, err := s.store.URL(ctx, path, expiration)
	if err != nil {
		return "", &StorageError{Op: "url", Path: path, Err: err}
	}

	return url, nil
}

func (s *Service) ComputeETag(data []byte) string {
	return fmt.Sprintf("%x", md5.Sum(data))
}

func (s *Service) invalidateCache(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.cache, path)
}

func validatePath(path string) error {
	if path == "" {
		return ErrInvalidPath
	}

	path = filepath.Clean(path)

	if strings.HasPrefix(path, "..") || strings.Contains(path, "/..") {
		return ErrInvalidPath
	}

	path = strings.TrimPrefix(path, "/")

	if path == "" || path == "." {
		return ErrInvalidPath
	}

	return nil
}
