package culling

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

const (
	previewFile   = "preview.jpg"
	thumbFile     = "thumb.jpg"
	stampFile     = "stamp"
	thumbMaxEdge  = 320
	thumbQuality  = 80
	previewSubdir = "previews"
)

// PreviewReader extracts the embedded JPEG preview from a RAW file's contents.
type PreviewReader interface {
	Preview(r io.Reader) ([]byte, error)
}

// WithPreviewReader replaces the embedded-JPEG preview extractor.
func WithPreviewReader(r PreviewReader) Option { return func(t *Tool) { t.previews = r } }

func (t Tool) previewDir(path string) string {
	sum := sha256.Sum256([]byte(path))
	return filepath.Join(t.root, "cache", previewSubdir, hex.EncodeToString(sum[:10]))
}

func previewStamp(p Photo) string {
	return strconv.FormatInt(p.Size, 10) + "-" + strconv.FormatInt(p.ModTime.UnixNano(), 10)
}

func (t Tool) readAll(ctx context.Context, path string) ([]byte, error) {
	f, err := t.volume.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// previewSource returns the full-size JPEG for a Photo: a JPEG as is, a RAW's embedded preview, else its companion JPEG.
func (t Tool) previewSource(ctx context.Context, p Photo) ([]byte, error) {
	if isJPEG(p.Path) {
		return t.readAll(ctx, p.Path)
	}
	f, err := t.volume.Open(ctx, p.Path)
	if err != nil {
		return nil, err
	}
	data, err := t.previews.Preview(f)
	f.Close()
	if err == nil {
		return data, nil
	}
	if p.Companion == "" {
		return nil, err
	}
	return t.readAll(ctx, p.Companion)
}

// ensurePreviews returns the cache directory holding a current preview and thumbnail for p, generating them when absent or stale.
func (t Tool) ensurePreviews(ctx context.Context, p Photo) (string, error) {
	dir := t.previewDir(p.Path)
	stamp := previewStamp(p)
	if current, err := os.ReadFile(filepath.Join(dir, stampFile)); err == nil && string(current) == stamp {
		return dir, nil
	}
	src, err := t.previewSource(ctx, p)
	if err != nil {
		return "", err
	}
	thumb, err := makeThumbnail(src, thumbMaxEdge, thumbQuality)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	for name, data := range map[string][]byte{previewFile: src, thumbFile: thumb, stampFile: []byte(stamp)} {
		if err := writeAtomic(filepath.Join(dir, name), data); err != nil {
			return "", err
		}
	}
	return dir, nil
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

func (t Tool) dropPreviews(paths []string) {
	for _, p := range paths {
		_ = os.RemoveAll(t.previewDir(p))
	}
}

func (t Tool) findPhoto(ctx context.Context, path string) (Photo, bool, error) {
	photos, err := t.repo.List(ctx)
	if err != nil {
		return Photo{}, false, err
	}
	for _, p := range photos {
		if p.Path == path {
			return p, true, nil
		}
	}
	return Photo{}, false, nil
}

func (t Tool) servePhotoImage(file string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok, err := t.findPhoto(r.Context(), r.URL.Query().Get("path"))
		if err != nil {
			http.Error(w, "find photo failed", http.StatusInternalServerError)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		dir, err := t.ensurePreviews(r.Context(), p)
		if err != nil {
			http.Error(w, fmt.Sprintf("no preview: %v", err), http.StatusNotFound)
			return
		}
		f, err := os.Open(filepath.Join(dir, file))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, file, p.ModTime, f)
	}
}
