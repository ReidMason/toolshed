package culling

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// VolumeFile is a file in Incoming, addressed by slash-separated path relative to it.
type VolumeFile struct {
	Path    string
	Size    int64
	ModTime time.Time
}

// Volume reads the Incoming directory.
type Volume interface {
	List(ctx context.Context) ([]VolumeFile, error)
	Open(ctx context.Context, path string) (io.ReadCloser, error)
}

// DirectoryVolume is a Volume backed by a directory on disk.
type DirectoryVolume struct{ dir string }

func NewDirectoryVolume(dir string) DirectoryVolume { return DirectoryVolume{dir: dir} }

func (v DirectoryVolume) List(ctx context.Context) ([]VolumeFile, error) {
	var out []VolumeFile
	err := filepath.WalkDir(v.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(v.dir, p)
		if err != nil {
			return err
		}
		out = append(out, VolumeFile{Path: filepath.ToSlash(rel), Size: info.Size(), ModTime: info.ModTime()})
		return nil
	})
	return out, err
}

func (v DirectoryVolume) Open(_ context.Context, path string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(v.dir, filepath.FromSlash(path)))
}
