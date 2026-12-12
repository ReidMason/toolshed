package culling

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Selected holds copies of Picks, addressed by slash-separated path relative to it.
type Selected interface {
	// Put writes src at path with the given mtime and returns os.ErrExist rather than overwrite.
	Put(ctx context.Context, path string, src io.Reader, mtime time.Time) error
	Remove(ctx context.Context, path string) error
	Exists(ctx context.Context, path string) (bool, error)
}

// DirectorySelected is a Selected backed by a directory on disk.
type DirectorySelected struct{ dir string }

func NewDirectorySelected(dir string) DirectorySelected { return DirectorySelected{dir: dir} }

func (s DirectorySelected) Put(_ context.Context, path string, src io.Reader, mtime time.Time) error {
	dest := filepath.Join(s.dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, src); err != nil {
		_ = f.Close()
		_ = os.Remove(dest)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(dest)
		return err
	}
	return os.Chtimes(dest, mtime, mtime)
}

func (s DirectorySelected) Remove(_ context.Context, path string) error {
	return os.Remove(filepath.Join(s.dir, filepath.FromSlash(path)))
}

func (s DirectorySelected) Exists(_ context.Context, path string) (bool, error) {
	_, err := os.Stat(filepath.Join(s.dir, filepath.FromSlash(path)))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
