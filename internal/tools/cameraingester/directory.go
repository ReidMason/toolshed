package cameraingester

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	if err := d.root.RemoveAll(partPath(dir)); err != nil {
		return err
	}
	return d.root.RemoveAll(dir)
}

// Partial uploads live under a root folder no Camera directory can be named, so no card file path can collide.
const partsRoot = ".parts"

func partPath(p string) string { return partsRoot + "/" + p }

func (d FilesystemDirectory) WritePart(_ context.Context, p string, offset int64, r io.Reader) (int64, error) {
	part := partPath(p)
	flags := os.O_WRONLY | os.O_CREATE
	if offset == 0 {
		if err := d.root.MkdirAll(path.Dir(part), 0o755); err != nil {
			return 0, err
		}
		flags |= os.O_TRUNC
	} else {
		have, err := d.PartSize(context.Background(), p)
		if err != nil {
			return 0, err
		}
		if have != offset {
			return 0, ErrOffsetMismatch
		}
	}
	f, err := d.root.OpenFile(part, flags, 0o644)
	if err != nil {
		return 0, err
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		_ = f.Close()
		return 0, err
	}
	n, err := io.Copy(f, r)
	if err != nil {
		_ = f.Truncate(offset)
		_ = f.Close()
		return offset, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	return offset + n, nil
}

func (d FilesystemDirectory) PartSize(_ context.Context, p string) (int64, error) {
	info, err := d.root.Stat(partPath(p))
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func (d FilesystemDirectory) Commit(_ context.Context, p string) (int64, string, error) {
	if err := d.root.MkdirAll(path.Dir(p), 0o755); err != nil {
		return 0, "", err
	}
	if err := d.root.Rename(partPath(p), p); err != nil {
		return 0, "", err
	}
	f, err := d.root.Open(p)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return 0, "", err
	}
	return size, hex.EncodeToString(h.Sum(nil)), nil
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
