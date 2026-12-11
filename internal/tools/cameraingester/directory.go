package cameraingester

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"syscall"
)

// FilesystemDirectory is a MediaDirectory backed by a mounted directory.
type FilesystemDirectory struct {
	path string
	root *os.Root
}

var _ MediaDirectory = FilesystemDirectory{}

// NewFilesystemDirectory opens dir, creating it if missing.
func NewFilesystemDirectory(dir string) (FilesystemDirectory, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return FilesystemDirectory{}, fmt.Errorf("create media directory: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return FilesystemDirectory{}, fmt.Errorf("open media directory: %w", err)
	}
	return FilesystemDirectory{path: dir, root: root}, nil
}

func (d FilesystemDirectory) RemoveAll(_ context.Context, dir string) error {
	return d.root.RemoveAll(dir)
}

func (d FilesystemDirectory) Put(_ context.Context, p string, r io.Reader) (int64, error) {
	if err := d.root.MkdirAll(path.Dir(p), 0o755); err != nil {
		return 0, err
	}
	tmp := p + ".part"
	f, err := d.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, err
	}
	size, err := io.Copy(f, r)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = d.root.Rename(tmp, p)
	}
	if err != nil {
		_ = d.root.Remove(tmp)
		return 0, err
	}
	return size, nil
}

func (d FilesystemDirectory) FreeSpace(context.Context) (int64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(d.path, &st); err != nil {
		return 0, err
	}
	return int64(st.Bavail) * int64(st.Bsize), nil //nolint:gosec,unconvert // block counts fit int64
}

func (d FilesystemDirectory) Move(_ context.Context, from, to string) error {
	if _, err := d.root.Stat(from); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := d.root.MkdirAll(path.Dir(to), 0o755); err != nil {
		return err
	}
	return d.root.Rename(from, to)
}
