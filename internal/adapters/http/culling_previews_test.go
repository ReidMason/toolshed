package server_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ReidMason/toolshed/internal/adapters/http/cullinghttp"
	"github.com/ReidMason/toolshed/internal/tools/culling"
)

func solidJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 90, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type fixedTimeReader struct{}

func (fixedTimeReader) CaptureTime(io.Reader) (time.Time, error) {
	return time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC), nil
}

type fakePreviewReader struct {
	previews map[string][]byte
	mu       sync.Mutex
	calls    int
}

func (f *fakePreviewReader) Preview(r io.Reader) ([]byte, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	p, ok := f.previews[string(b)]
	if !ok {
		return nil, errors.New("no embedded preview")
	}
	return p, nil
}

func previewServer(t *testing.T, vol *fakeVolume, previews *fakePreviewReader) (srv *httptest.Server, dataDir string) {
	t.Helper()
	dataDir = t.TempDir()
	tool, err := culling.New(dataDir, culling.WithVolume(vol), culling.WithRawReader(fixedTimeReader{}), culling.WithPreviewReader(previews))
	if err != nil {
		t.Fatal(err)
	}
	return newTestServer(t, testAssets, cullinghttp.New(tool)), dataDir
}

func photoURL(kind, path string) string {
	return "/api/culling/photos/" + kind + "?path=" + url.QueryEscape(path)
}

func getBytes(t *testing.T, srv *httptest.Server, path string) (*http.Response, []byte) {
	t.Helper()
	resp, body := get(t, srv, path)
	return resp, []byte(body)
}

func TestARawPhotoHasAPreviewFromItsEmbeddedJpegAndASmallThumbnail(t *testing.T) {
	big := solidJPEG(t, 1600, 1000)
	vol := newFakeVolume()
	vol.add("trip/DSC0001.ARW", "dsc1")
	srv, _ := previewServer(t, vol, &fakePreviewReader{previews: map[string][]byte{"dsc1": big}})
	scan(t, srv)

	resp, body := getBytes(t, srv, photoURL("preview", "trip/DSC0001.ARW"))
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/jpeg" || !bytes.Equal(body, big) {
		t.Fatalf("preview status = %d type = %q equal = %v", resp.StatusCode, resp.Header.Get("Content-Type"), bytes.Equal(body, big))
	}

	resp, body = getBytes(t, srv, photoURL("thumbnail", "trip/DSC0001.ARW"))
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("thumbnail status = %d type = %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(body))
	if err != nil || cfg.Width != 640 || cfg.Height != 400 {
		t.Fatalf("thumbnail = %+v, %v", cfg, err)
	}
}

func TestALoneJpegIsPreviewedDirectly(t *testing.T) {
	jpegBytes := solidJPEG(t, 800, 600)
	vol := newFakeVolume()
	vol.add("lonely.JPG", string(jpegBytes))
	previews := &fakePreviewReader{}
	srv, _ := previewServer(t, vol, previews)
	scan(t, srv)

	if resp, body := getBytes(t, srv, photoURL("preview", "lonely.JPG")); resp.StatusCode != http.StatusOK || !bytes.Equal(body, jpegBytes) {
		t.Fatalf("preview status = %d", resp.StatusCode)
	}
	if resp, _ := getBytes(t, srv, photoURL("thumbnail", "lonely.JPG")); resp.StatusCode != http.StatusOK {
		t.Fatalf("thumbnail status = %d", resp.StatusCode)
	}
	if previews.calls != 0 {
		t.Fatalf("raw preview reader called %d times for a JPEG", previews.calls)
	}
}

func TestARawWithoutAnEmbeddedPreviewFallsBackToItsCompanionJpeg(t *testing.T) {
	companion := solidJPEG(t, 640, 480)
	vol := newFakeVolume()
	vol.add("DSC0001.ARW", "no-preview-here")
	vol.add("DSC0001.JPG", string(companion))
	srv, _ := previewServer(t, vol, &fakePreviewReader{})
	scan(t, srv)

	if resp, body := getBytes(t, srv, photoURL("preview", "DSC0001.ARW")); resp.StatusCode != http.StatusOK || !bytes.Equal(body, companion) {
		t.Fatalf("preview status = %d", resp.StatusCode)
	}
}

func TestPreviewsAreNotFoundForUnknownPathsAndPhotosWithNoPreview(t *testing.T) {
	vol := newFakeVolume()
	vol.add("DSC0001.ARW", "no-preview-here")
	srv, dataDir := previewServer(t, vol, &fakePreviewReader{})
	if err := os.WriteFile(filepath.Join(dataDir, "secret.jpg"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	scan(t, srv)

	for _, path := range []string{"DSC0001.ARW", "nope.ARW", "../secret.jpg", ""} {
		for _, kind := range []string{"preview", "thumbnail"} {
			if resp, _ := get(t, srv, photoURL(kind, path)); resp.StatusCode != http.StatusNotFound {
				t.Errorf("%s %q status = %d", kind, path, resp.StatusCode)
			}
		}
	}
}

func TestScanCachesPreviewsAndTheCacheCanBeDeletedAndRegenerated(t *testing.T) {
	big := solidJPEG(t, 1200, 800)
	vol := newFakeVolume()
	vol.add("DSC0001.ARW", "dsc1")
	previews := &fakePreviewReader{previews: map[string][]byte{"dsc1": big}}
	srv, dataDir := previewServer(t, vol, previews)
	scan(t, srv)
	if previews.calls != 1 {
		t.Fatalf("scan extracted %d previews", previews.calls)
	}

	getBytes(t, srv, photoURL("preview", "DSC0001.ARW"))
	getBytes(t, srv, photoURL("thumbnail", "DSC0001.ARW"))
	if previews.calls != 1 {
		t.Fatalf("serving cached previews re-extracted: %d calls", previews.calls)
	}

	cache := filepath.Join(dataDir, "culling", "cache")
	if err := os.RemoveAll(cache); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	if resp, body := getBytes(t, srv, photoURL("preview", "DSC0001.ARW")); resp.StatusCode != http.StatusOK || !bytes.Equal(body, big) {
		t.Fatalf("regenerated preview status = %d", resp.StatusCode)
	}
	if resp, _ := getBytes(t, srv, photoURL("thumbnail", "DSC0001.ARW")); resp.StatusCode != http.StatusOK {
		t.Fatalf("regenerated thumbnail status = %d", resp.StatusCode)
	}
}

func TestAChangedFileGetsAFreshPreview(t *testing.T) {
	first, second := solidJPEG(t, 900, 600), solidJPEG(t, 700, 500)
	vol := newFakeVolume()
	vol.add("DSC0001.ARW", "v1")
	srv, _ := previewServer(t, vol, &fakePreviewReader{previews: map[string][]byte{"v1": first, "v2": second}})
	scan(t, srv)

	vol.add("DSC0001.ARW", "v2")
	scan(t, srv)
	if _, body := getBytes(t, srv, photoURL("preview", "DSC0001.ARW")); !bytes.Equal(body, second) {
		t.Fatal("preview is stale after the file changed")
	}
}

func TestAVanishedPhotoLeavesNoCacheBehind(t *testing.T) {
	vol := newFakeVolume()
	vol.add("DSC0001.ARW", "dsc1")
	srv, dataDir := previewServer(t, vol, &fakePreviewReader{previews: map[string][]byte{"dsc1": solidJPEG(t, 900, 600)}})
	scan(t, srv)

	delete(vol.files, "DSC0001.ARW")
	scan(t, srv)
	var left []string
	_ = filepath.WalkDir(filepath.Join(dataDir, "culling", "cache"), func(p string, d os.DirEntry, _ error) error {
		if !d.IsDir() {
			left = append(left, p)
		}
		return nil
	})
	if len(left) != 0 {
		t.Fatalf("cache files left: %s", strings.Join(left, ", "))
	}
}

func TestRescanRegeneratesPreviewsThatFailedWhenFirstScanned(t *testing.T) {
	vol := newFakeVolume()
	vol.add("DSC0001.ARW", "dsc1")
	previews := &fakePreviewReader{previews: map[string][]byte{}}
	srv, _ := previewServer(t, vol, previews)
	scan(t, srv)
	if resp, _ := getBytes(t, srv, photoURL("thumbnail", "DSC0001.ARW")); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("thumbnail status = %d", resp.StatusCode)
	}

	previews.previews["dsc1"] = solidJPEG(t, 900, 600)
	scan(t, srv)
	calls := previews.calls
	if resp, _ := getBytes(t, srv, photoURL("thumbnail", "DSC0001.ARW")); resp.StatusCode != http.StatusOK || previews.calls != calls {
		t.Fatalf("thumbnail status = %d, extractions after rescan = %d", resp.StatusCode, previews.calls-calls)
	}
}

// microsecondRepo stores times at Postgres TIMESTAMPTZ precision.
type microsecondRepo struct{ *culling.MemoryRepository }

func (r microsecondRepo) Save(ctx context.Context, p culling.Photo) error {
	p.ModTime = p.ModTime.Truncate(time.Microsecond)
	p.CompanionModTime = p.CompanionModTime.Truncate(time.Microsecond)
	return r.MemoryRepository.Save(ctx, p)
}

func TestFilesWithNanosecondModTimesAreUnchangedAndKeepTheirPreviewsOnceStored(t *testing.T) {
	vol := newFakeVolume()
	vol.add("DSC0001.ARW", "dsc1")
	f := vol.files["DSC0001.ARW"]
	f.mtime = f.mtime.Add(123456789 * time.Nanosecond)
	vol.files["DSC0001.ARW"] = f
	previews := &fakePreviewReader{previews: map[string][]byte{"dsc1": solidJPEG(t, 1200, 800)}}
	tool, err := culling.New(t.TempDir(), culling.WithVolume(vol), culling.WithRawReader(fixedTimeReader{}),
		culling.WithPreviewReader(previews), culling.WithRepository(microsecondRepo{culling.NewMemoryRepository()}))
	if err != nil {
		t.Fatal(err)
	}
	srv := newTestServer(t, testAssets, cullinghttp.New(tool))

	scan(t, srv)
	if res := scan(t, srv); res.Unchanged != 1 || res.Changed != 0 {
		t.Fatalf("rescan = %+v, want the photo unchanged", res)
	}
	getBytes(t, srv, photoURL("thumbnail", "DSC0001.ARW"))
	if previews.calls != 1 {
		t.Fatalf("previews extracted %d times, want 1", previews.calls)
	}
}
