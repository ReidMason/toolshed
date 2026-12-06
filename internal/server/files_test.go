package server_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/ReidMason/toolshed/internal/tools/files"
)

type upload struct{ path, content string }

type bundleJSON struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	FileCount int       `json:"fileCount"`
	TotalSize int64     `json:"totalSize"`
	CreatedAt time.Time `json:"createdAt"`
	Paths     []string  `json:"paths"`
}

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { c.now = c.now.Add(time.Minute); return c.now }

func newFilesServer(t *testing.T) (*httptest.Server, *files.MemoryStore) {
	t.Helper()
	store := files.NewMemoryStore()
	c := &clock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	tool := files.New(store, files.NewMemoryRepository(), files.WithClock(c.Now))
	return newTestServer(t, testAssets, tool), store
}

func saveBundle(t *testing.T, srv *httptest.Server, name string, uploads ...upload) (*http.Response, bundleJSON) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if name != "" {
		if err := mw.WriteField("name", name); err != nil {
			t.Fatal(err)
		}
	}
	for _, u := range uploads {
		part, err := mw.CreateFormFile("file", u.path)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write([]byte(u.content))
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Post(srv.URL+"/api/files/bundles", mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var b bundleJSON
	_ = json.NewDecoder(resp.Body).Decode(&b)
	return resp, b
}

func listBundles(t *testing.T, srv *httptest.Server) []bundleJSON {
	t.Helper()
	resp, body := get(t, srv, "/api/files/bundles")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var out []bundleJSON
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSavedBundleAppearsInListWithMetadata(t *testing.T) {
	srv, _ := newFilesServer(t)
	resp, created := saveBundle(t, srv, "holiday", upload{"a.txt", "hello"}, upload{"b.txt", "world!!"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	list := listBundles(t, srv)
	if len(list) != 1 {
		t.Fatalf("len = %d", len(list))
	}
	got := list[0]
	if got.ID == "" || got.ID != created.ID || got.Name != "holiday" || got.FileCount != 2 || got.TotalSize != 12 {
		t.Fatalf("bundle = %+v", got)
	}
	if want := time.Date(2026, 1, 1, 0, 1, 0, 0, time.UTC); !got.CreatedAt.Equal(want) {
		t.Fatalf("createdAt = %v, want %v", got.CreatedAt, want)
	}
}

func TestBlankNameGetsRandomAdjectiveNoun(t *testing.T) {
	srv, _ := newFilesServer(t)
	_, created := saveBundle(t, srv, "", upload{"a.txt", "x"})
	if !regexp.MustCompile(`^[a-z]+-[a-z]+$`).MatchString(created.Name) {
		t.Fatalf("name = %q", created.Name)
	}
	if list := listBundles(t, srv); list[0].Name != created.Name {
		t.Fatalf("listed name = %q, created = %q", list[0].Name, created.Name)
	}
}

func TestBundlesListNewestFirst(t *testing.T) {
	srv, _ := newFilesServer(t)
	saveBundle(t, srv, "first", upload{"a", "1"})
	saveBundle(t, srv, "second", upload{"a", "1"})
	saveBundle(t, srv, "third", upload{"a", "1"})
	list := listBundles(t, srv)
	if len(list) != 3 || list[0].Name != "third" || list[1].Name != "second" || list[2].Name != "first" {
		t.Fatalf("list = %+v", list)
	}
}

func TestEmptyListIsEmptyArray(t *testing.T) {
	srv, _ := newFilesServer(t)
	if _, body := get(t, srv, "/api/files/bundles"); body != "[]\n" {
		t.Fatalf("body = %q", body)
	}
}

func TestSaveWithoutFilesIsRejected(t *testing.T) {
	srv, _ := newFilesServer(t)
	resp, _ := saveBundle(t, srv, "empty")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if len(listBundles(t, srv)) != 0 {
		t.Fatal("bundle was saved")
	}
}

func TestSaveStoresFileBytesInObjectStore(t *testing.T) {
	srv, store := newFilesServer(t)
	saveBundle(t, srv, "x", upload{"dir/a.txt", "hello"})
	if store.TotalBytes() != 5 || store.Count() != 1 {
		t.Fatalf("count = %d, bytes = %d", store.Count(), store.TotalBytes())
	}
}

type failingStore struct {
	*files.MemoryStore
	puts int
}

func (s *failingStore) Put(ctx context.Context, key string, r io.Reader) (int64, error) {
	s.puts++
	if s.puts == 2 {
		return 0, errors.New("disk full")
	}
	return s.MemoryStore.Put(ctx, key, r)
}

type failingRepo struct{ *files.MemoryRepository }

func (failingRepo) Create(context.Context, files.Bundle) error { return errors.New("db down") }

func TestDuplicatePathsRejectSaveAndNameTheCollisions(t *testing.T) {
	srv, store := newFilesServer(t)
	resp, collisions := saveBundle(t, srv, "dupes",
		upload{"a.txt", "1"}, upload{"dir/b.txt", "2"}, upload{"a.txt", "3"}, upload{"dir/b.txt", "4"}, upload{"ok.txt", "5"})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if !slices.Equal(collisions.Paths, []string{"a.txt", "dir/b.txt"}) {
		t.Fatalf("paths = %v", collisions.Paths)
	}
	if len(listBundles(t, srv)) != 0 || store.Count() != 0 {
		t.Fatalf("bundles or objects left behind: %d", store.Count())
	}
}

func TestFailedStorageLeavesNoBundleAndNoObjects(t *testing.T) {
	mem := files.NewMemoryStore()
	srv := newTestServer(t, testAssets, files.New(&failingStore{MemoryStore: mem}, files.NewMemoryRepository()))
	resp, _ := saveBundle(t, srv, "x", upload{"a", "1"}, upload{"b", "2"}, upload{"c", "3"})
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if mem.Count() != 0 || len(listBundles(t, srv)) != 0 {
		t.Fatalf("objects = %d", mem.Count())
	}
}

func TestFailedMetadataSaveDeletesStoredObjects(t *testing.T) {
	mem := files.NewMemoryStore()
	srv := newTestServer(t, testAssets, files.New(mem, failingRepo{files.NewMemoryRepository()}))
	resp, _ := saveBundle(t, srv, "x", upload{"a", "1"}, upload{"b", "2"})
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if mem.Count() != 0 {
		t.Fatalf("objects = %d", mem.Count())
	}
}

func TestInterruptedUploadLeavesNoBundleAndNoObjects(t *testing.T) {
	srv, store := newFilesServer(t)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	p, _ := mw.CreateFormFile("file", "a.txt")
	_, _ = p.Write([]byte("complete"))
	p, _ = mw.CreateFormFile("file", "b.txt")
	_, _ = p.Write([]byte("cut off"))
	truncated := buf.Bytes()[:buf.Len()-3]
	resp, err := srv.Client().Post(srv.URL+"/api/files/bundles", mw.FormDataContentType(), bytes.NewReader(truncated))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusCreated {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if store.Count() != 0 || len(listBundles(t, srv)) != 0 {
		t.Fatalf("objects = %d", store.Count())
	}
}

type bundleDetailJSON struct {
	bundleJSON
	Files []struct {
		Path string `json:"path"`
		Size int64  `json:"size"`
	} `json:"files"`
}

func TestBundlePageDataListsFilesByPathWithSizes(t *testing.T) {
	srv, _ := newFilesServer(t)
	_, created := saveBundle(t, srv, "photos", upload{"a.txt", "hello"}, upload{"dir/b.txt", "world!!"})
	resp, body := get(t, srv, "/api/files/bundles/"+created.ID)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var got bundleDetailJSON
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "photos" || len(got.Files) != 2 ||
		got.Files[0].Path != "a.txt" || got.Files[0].Size != 5 ||
		got.Files[1].Path != "dir/b.txt" || got.Files[1].Size != 7 {
		t.Fatalf("bundle = %+v", got)
	}
}

func TestSingleFileDownloadHasContentAndFilename(t *testing.T) {
	srv, _ := newFilesServer(t)
	_, created := saveBundle(t, srv, "x", upload{"a.txt", "hello"}, upload{"dir/b.txt", "world!!"})
	resp, body := get(t, srv, "/api/files/bundles/"+created.ID+"/files/dir/b.txt")
	if resp.StatusCode != http.StatusOK || body != "world!!" {
		t.Fatalf("status = %d, body = %q", resp.StatusCode, body)
	}
	if cd := resp.Header.Get("Content-Disposition"); cd != `attachment; filename=b.txt` {
		t.Fatalf("content-disposition = %q", cd)
	}
}

func TestUnknownBundleOrFileIs404(t *testing.T) {
	srv, _ := newFilesServer(t)
	_, created := saveBundle(t, srv, "x", upload{"a.txt", "hello"})
	for _, p := range []string{"/api/files/bundles/nope", "/api/files/bundles/nope/files/a.txt", "/api/files/bundles/" + created.ID + "/files/missing.txt"} {
		if resp, _ := get(t, srv, p); resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s status = %d", p, resp.StatusCode)
		}
	}
}

func TestBundleZipContainsEveryFileAtItsRelativePath(t *testing.T) {
	srv, _ := newFilesServer(t)
	_, created := saveBundle(t, srv, "my bundle", upload{"a.txt", "hello"}, upload{"dir/sub/b.txt", "world!!"})
	resp, body := get(t, srv, "/api/files/bundles/"+created.ID+"/zip")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("content-type = %q", ct)
	}
	if cd := resp.Header.Get("Content-Disposition"); cd != `attachment; filename="my bundle.zip"` {
		t.Fatalf("content-disposition = %q", cd)
	}
	zr, err := zip.NewReader(bytes.NewReader([]byte(body)), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(rc)
		rc.Close()
		got[f.Name] = buf.String()
	}
	want := map[string]string{"a.txt": "hello", "dir/sub/b.txt": "world!!"}
	if len(got) != len(want) || got["a.txt"] != "hello" || got["dir/sub/b.txt"] != "world!!" {
		t.Fatalf("zip entries = %v", got)
	}
}

func TestZipOfUnknownBundleIs404(t *testing.T) {
	srv, _ := newFilesServer(t)
	if resp, _ := get(t, srv, "/api/files/bundles/nope/zip"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}
