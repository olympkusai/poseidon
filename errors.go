package poseidon

import "fmt"

var (
	ErrNotFound      = fmt.Errorf("file not found")
	ErrAccessDenied  = fmt.Errorf("access denied")
	ErrInvalidPath   = fmt.Errorf("invalid path")
	ErrInvalidSize   = fmt.Errorf("invalid file size")
	ErrQuotaExceeded = fmt.Errorf("storage quota exceeded")
	ErrConflict      = fmt.Errorf("file already exists")
	ErrInternalError = fmt.Errorf("internal storage error")
)

type StorageError struct {
	Op  string
	Path string
	Err error
}

func (e *StorageError) Error() string {
	return fmt.Sprintf("poseidon: %s %q: %v", e.Op, e.Path, e.Err)
}

func (e *StorageError) Unwrap() error {
	return e.Err
}
