package files

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrBundleNotFound is returned when no Bundle has the requested id.
var ErrBundleNotFound = errors.New("bundle not found")

// ObjectStore holds File bytes.
type ObjectStore interface {
	Put(ctx context.Context, key string, r io.Reader) (size int64, err error)
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, keys ...string) error
}

// Repository holds Bundle metadata.
type Repository interface {
	Create(ctx context.Context, b Bundle) error
	// List returns Bundles newest first.
	List(ctx context.Context) ([]Bundle, error)
	// Get returns ErrBundleNotFound when the id is unknown.
	Get(ctx context.Context, id string) (Bundle, error)
	// Rename changes only the name; it returns ErrBundleNotFound when the id is unknown.
	Rename(ctx context.Context, id, name string) error
	// Delete removes the Bundle's metadata; it returns ErrBundleNotFound when the id is unknown.
	Delete(ctx context.Context, id string) error
}

// Bundle is a named set of Files with fixed contents.
type Bundle struct {
	ID        string
	Name      string
	CreatedAt time.Time
	Files     []File
}

// File is an item in a Bundle, stored under Key in the ObjectStore.
type File struct {
	Path string
	Size int64
	Key  string
}

// TotalSize is the combined size of the Bundle's Files.
func (b Bundle) TotalSize() int64 {
	var n int64
	for _, f := range b.Files {
		n += f.Size
	}
	return n
}
