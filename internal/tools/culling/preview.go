package culling

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	previewFile   = "preview.jpg"
	thumbFile     = "thumb.jpg"
	stampFile     = "stamp"
	thumbMaxEdge  = 640
	thumbQuality  = 80
	previewSubdir = "previews"
	previewFormat = "v3"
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
	return previewFormat + "-" + strconv.FormatInt(p.Size, 10) + "-" + strconv.FormatInt(p.ModTime.UnixNano(), 10)
}

func (t Tool) readAll(ctx context.Context, path string) ([]byte, error) {
	f, err := t.volume.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(f)
}

func (t Tool) previewSource(ctx context.Context, p Photo) ([]byte, error) {
	if isJPEG(p.Path) {
		return t.readAll(ctx, p.Path)
	}
	f, err := t.volume.Open(ctx, p.Path)
	if err != nil {
		return nil, err
	}
	data, err := t.previews.Preview(f)
	_ = f.Close()
	if err == nil {
		return data, nil
	}
	if p.Companion == "" {
		return nil, err
	}
	return t.readAll(ctx, p.Companion)
}

func (t Tool) cachedPreviews(p Photo) (string, bool) {
	dir := t.previewDir(p.Path)
	current, err := os.ReadFile(filepath.Join(dir, stampFile))
	return dir, err == nil && string(current) == previewStamp(p)
}

func (t Tool) ensurePreviews(ctx context.Context, p Photo) (string, error) {
	if dir, ok := t.cachedPreviews(p); ok {
		return dir, nil
	}
	dir, stamp := t.previewDir(p.Path), previewStamp(p)
	start := time.Now()
	src, err := t.previewSource(ctx, p)
	if err != nil {
		return "", err
	}
	sourceDur := time.Since(start)
	thumbStart := time.Now()
	thumb, err := makeThumbnail(src, thumbMaxEdge, thumbQuality)
	if err != nil {
		return "", err
	}
	thumbDur := time.Since(thumbStart)
	writeStart := time.Now()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	for name, data := range map[string][]byte{previewFile: src, thumbFile: thumb, stampFile: []byte(stamp)} {
		if err := writeAtomic(filepath.Join(dir, name), data); err != nil {
			return "", err
		}
	}
	slog.DebugContext(ctx, "culling previews built", "path", p.Path, "bytes", len(src),
		"source", sourceDur, "thumbnail", thumbDur, "write", time.Since(writeStart))
	return dir, nil
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	err = errors.Join(werr, cerr)
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

func (t Tool) dropPreviews(paths []string) {
	for _, p := range paths {
		_ = os.RemoveAll(t.previewDir(p))
	}
}

// ImageKind selects which cached rendition of a Photo to serve.
type ImageKind string

// Renditions available through PhotoImage.
const (
	ImagePreview   ImageKind = previewFile
	ImageThumbnail ImageKind = thumbFile
)

// ErrImageMissing is returned when the cached rendition cannot be opened.
var ErrImageMissing = errors.New("image missing")

// NoPreviewError means a Photo's preview could not be produced.
type NoPreviewError struct{ Err error }

func (e NoPreviewError) Error() string { return e.Err.Error() }

func (e NoPreviewError) Unwrap() error { return e.Err }

// PhotoImage opens the requested rendition of the Photo at photoPath, building the cache if needed.
func (t Tool) PhotoImage(ctx context.Context, photoPath string, kind ImageKind) (*os.File, time.Time, error) {
	p, err := t.findPhoto(ctx, photoPath)
	if err != nil {
		return nil, time.Time{}, err
	}
	dir, err := t.ensurePreviews(ctx, p)
	if err != nil {
		return nil, time.Time{}, NoPreviewError{Err: err}
	}
	f, err := os.Open(filepath.Join(dir, string(kind)))
	if err != nil {
		return nil, time.Time{}, ErrImageMissing
	}
	return f, p.ModTime, nil
}
