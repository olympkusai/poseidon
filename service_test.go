package poseidon

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"
)

type MockStorage struct {
	files map[string]*FileInfo
	data  map[string][]byte
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		files: make(map[string]*FileInfo),
		data:  make(map[string][]byte),
	}
}

func (m *MockStorage) Upload(ctx context.Context, path string, data io.Reader, size int64, metadata FileMetadata) error {
	buf, _ := io.ReadAll(data)
	m.data[path] = buf
	m.files[path] = &FileInfo{
		Path:        path,
		Size:        size,
		ContentType: metadata.ContentType,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		UserMeta:    metadata.UserMeta,
	}
	return nil
}

func (m *MockStorage) Download(ctx context.Context, path string) (io.ReadCloser, error) {
	if data, ok := m.data[path]; ok {
		return io.NopCloser(bytes.NewReader(data)), nil
	}
	return nil, ErrNotFound
}

func (m *MockStorage) Delete(ctx context.Context, path string) error {
	if _, ok := m.files[path]; !ok {
		return ErrNotFound
	}
	delete(m.files, path)
	delete(m.data, path)
	return nil
}

func (m *MockStorage) List(ctx context.Context, prefix string) ([]FileInfo, error) {
	var result []FileInfo
	for path, info := range m.files {
		if len(prefix) == 0 || len(path) >= len(prefix) && path[:len(prefix)] == prefix {
			result = append(result, *info)
		}
	}
	return result, nil
}

func (m *MockStorage) Exists(ctx context.Context, path string) (bool, error) {
	_, ok := m.files[path]
	return ok, nil
}

func (m *MockStorage) GetMetadata(ctx context.Context, path string) (*FileInfo, error) {
	if info, ok := m.files[path]; ok {
		return info, nil
	}
	return nil, ErrNotFound
}

func (m *MockStorage) Move(ctx context.Context, source, dest string) error {
	if info, ok := m.files[source]; ok {
		delete(m.files, source)
		info.Path = dest
		m.files[dest] = info
		if data, ok := m.data[source]; ok {
			delete(m.data, source)
			m.data[dest] = data
		}
		return nil
	}
	return ErrNotFound
}

func (m *MockStorage) Copy(ctx context.Context, source, dest string) error {
	if info, ok := m.files[source]; ok {
		newInfo := *info
		newInfo.Path = dest
		m.files[dest] = &newInfo
		if data, ok := m.data[source]; ok {
			m.data[dest] = append([]byte{}, data...)
		}
		return nil
	}
	return ErrNotFound
}

func (m *MockStorage) URL(ctx context.Context, path string, expiration time.Duration) (string, error) {
	if _, ok := m.files[path]; ok {
		return "https://storage.example.com/" + path, nil
	}
	return "", ErrNotFound
}

func TestUpload(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	ctx := context.Background()

	data := []byte("test content")
	result, err := svc.Upload(ctx, "test.txt", bytes.NewReader(data), int64(len(data)), FileMetadata{ContentType: "text/plain"})

	if err != nil {
		t.Fatalf("Upload failed: %v", err)
	}
	if result.Path != "test.txt" {
		t.Errorf("Expected path test.txt, got %s", result.Path)
	}
	if result.Size != int64(len(data)) {
		t.Errorf("Expected size %d, got %d", len(data), result.Size)
	}
}

func TestDownload(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	ctx := context.Background()

	data := []byte("test content")
	svc.Upload(ctx, "test.txt", bytes.NewReader(data), int64(len(data)), FileMetadata{ContentType: "text/plain"})

	reader, err := svc.Download(ctx, "test.txt")
	if err != nil {
		t.Fatalf("Download failed: %v", err)
	}

	downloaded, _ := io.ReadAll(reader)
	if !bytes.Equal(downloaded, data) {
		t.Errorf("Downloaded data mismatch")
	}
}

func TestDelete(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	ctx := context.Background()

	data := []byte("test content")
	svc.Upload(ctx, "test.txt", bytes.NewReader(data), int64(len(data)), FileMetadata{ContentType: "text/plain"})

	if err := svc.Delete(ctx, "test.txt"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	exists, _ := svc.Exists(ctx, "test.txt")
	if exists {
		t.Error("File should not exist after delete")
	}
}

func TestList(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	ctx := context.Background()

	files := []string{"doc/file1.txt", "doc/file2.txt", "image/photo.jpg"}
	for _, f := range files {
		svc.Upload(ctx, f, bytes.NewReader([]byte("data")), 4, FileMetadata{ContentType: "text/plain"})
	}

	results, err := svc.List(ctx, "doc/")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 files, got %d", len(results))
	}
}

func TestMove(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	ctx := context.Background()

	data := []byte("test content")
	svc.Upload(ctx, "old.txt", bytes.NewReader(data), int64(len(data)), FileMetadata{ContentType: "text/plain"})

	if err := svc.Move(ctx, "old.txt", "new.txt"); err != nil {
		t.Fatalf("Move failed: %v", err)
	}

	oldExists, _ := svc.Exists(ctx, "old.txt")
	newExists, _ := svc.Exists(ctx, "new.txt")

	if oldExists {
		t.Error("Old file should not exist")
	}
	if !newExists {
		t.Error("New file should exist")
	}
}

func TestCopy(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	ctx := context.Background()

	data := []byte("test content")
	svc.Upload(ctx, "original.txt", bytes.NewReader(data), int64(len(data)), FileMetadata{ContentType: "text/plain"})

	if err := svc.Copy(ctx, "original.txt", "copy.txt"); err != nil {
		t.Fatalf("Copy failed: %v", err)
	}

	origExists, _ := svc.Exists(ctx, "original.txt")
	copyExists, _ := svc.Exists(ctx, "copy.txt")

	if !origExists || !copyExists {
		t.Error("Both files should exist after copy")
	}
}

func TestGetMetadata(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	ctx := context.Background()

	data := []byte("test content")
	svc.Upload(ctx, "test.txt", bytes.NewReader(data), int64(len(data)), FileMetadata{
		ContentType: "text/plain",
		UserMeta: map[string]string{"key": "value"},
	})

	info, err := svc.GetMetadata(ctx, "test.txt")
	if err != nil {
		t.Fatalf("GetMetadata failed: %v", err)
	}

	if info.ContentType != "text/plain" {
		t.Errorf("Expected content-type text/plain, got %s", info.ContentType)
	}
	if info.UserMeta["key"] != "value" {
		t.Error("User metadata not preserved")
	}
}

func TestURL(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	ctx := context.Background()

	data := []byte("test content")
	svc.Upload(ctx, "test.txt", bytes.NewReader(data), int64(len(data)), FileMetadata{ContentType: "text/plain"})

	url, err := svc.URL(ctx, "test.txt", time.Hour)
	if err != nil {
		t.Fatalf("URL generation failed: %v", err)
	}

	if url == "" {
		t.Error("URL should not be empty")
	}
}

func TestInvalidPath(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	ctx := context.Background()

	tests := []string{"", "..", "../../../etc/passwd", "/"}
	for _, path := range tests {
		_, err := svc.Upload(ctx, path, bytes.NewReader([]byte("")), 0, FileMetadata{})
		if err == nil {
			t.Errorf("Should reject invalid path: %q", path)
		}
	}
}

func TestMaxFileSize(t *testing.T) {
	mock := NewMockStorage()
	svc := New(mock)
	svc.SetMaxFileSize(100)
	ctx := context.Background()

	_, err := svc.Upload(ctx, "huge.bin", bytes.NewReader(make([]byte, 1000)), 1000, FileMetadata{})
	if err == nil {
		t.Error("Should reject file exceeding max size")
	}
}
