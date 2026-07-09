package poseidon

import (
	"context"
	"io"
	"time"
)

type Storage interface {
	Upload(ctx context.Context, path string, data io.Reader, size int64, metadata FileMetadata) error
	Download(ctx context.Context, path string) (io.ReadCloser, error)
	Delete(ctx context.Context, path string) error
	List(ctx context.Context, prefix string) ([]FileInfo, error)
	Exists(ctx context.Context, path string) (bool, error)
	GetMetadata(ctx context.Context, path string) (*FileInfo, error)
	Move(ctx context.Context, source, dest string) error
	Copy(ctx context.Context, source, dest string) error
	URL(ctx context.Context, path string, expiration time.Duration) (string, error)
}

type FileInfo struct {
	Path        string
	Size        int64
	ContentType string
	ETag        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	UserMeta    map[string]string
}

type FileMetadata struct {
	ContentType string
	UserMeta    map[string]string
}

type UploadResult struct {
	Path    string
	Size    int64
	ETag    string
	URL     string
	Success bool
}

type DownloadParams struct {
	Path           string
	StartByte      int64
	EndByte        int64
	IfMatch        string
	IfNoneMatch    string
	IfModifiedSince time.Time
}

type ListOptions struct {
	Prefix    string
	Delimiter string
	MaxKeys   int
	Marker    string
}
