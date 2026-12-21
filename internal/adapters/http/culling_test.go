package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	server "github.com/ReidMason/toolshed/internal/adapters/http"
	"github.com/ReidMason/toolshed/internal/adapters/http/cullinghttp"
	"github.com/ReidMason/toolshed/internal/tools/culling"
	"github.com/ReidMason/toolshed/internal/tools/snippets"
)

func mountedTools(t *testing.T, body string) []string {
	t.Helper()
	var listed struct {
		Tools []string `json:"tools"`
	}
	if err := json.Unmarshal([]byte(body), &listed); err != nil {
		t.Fatal(err)
	}
	return listed.Tools
}

func TestCullingIsOfferedWhenTheDataDirectoryIsConfigured(t *testing.T) {
	tool, err := culling.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	srv := newTestServer(t, testAssets, server.NewSnippetsTool(snippets.NewService(snippets.NewMemoryRepository())), cullinghttp.New(tool))

	_, body := get(t, srv, "/api/tools")
	if tools := mountedTools(t, body); !slices.Contains(tools, "culling") || !slices.Contains(tools, "snippets") {
		t.Fatalf("tools = %v", tools)
	}
	resp, body := get(t, srv, "/api/culling/bursts")
	if resp.StatusCode != http.StatusOK || body != "{\"bursts\":[]}\n" {
		t.Fatalf("status = %d body = %q", resp.StatusCode, body)
	}
}

func TestCullingIsNotOfferedWithoutADataDirectory(t *testing.T) {
	srv := newTestServer(t, testAssets, server.NewSnippetsTool(snippets.NewService(snippets.NewMemoryRepository())))

	_, body := get(t, srv, "/api/tools")
	if tools := mountedTools(t, body); slices.Contains(tools, "culling") {
		t.Fatalf("tools = %v", tools)
	}
	if resp, _ := get(t, srv, "/api/culling/bursts"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestCullingCreatesItsSubdirectoriesUnderTheDataDirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := culling.New(dir); err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{"incoming", "selected", "cache"} {
		if info, err := os.Stat(filepath.Join(dir, "culling", sub)); err != nil || !info.IsDir() {
			t.Errorf("culling/%s missing: %v", sub, err)
		}
	}
}

type fakeVolume struct {
	mu      sync.Mutex
	files   map[string]fakeFile
	edits   int
	opens   int
	lists   int
	listErr error
}

type fakeFile struct {
	content string
	mtime   time.Time
}

func newFakeVolume() *fakeVolume { return &fakeVolume{files: map[string]fakeFile{}} }

func (v *fakeVolume) add(path, content string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.edits++
	v.files[path] = fakeFile{content: content, mtime: time.Date(2024, 1, 1, 0, 0, v.edits, 0, time.UTC)}
}

func (v *fakeVolume) List(context.Context) ([]culling.VolumeFile, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.lists++
	if v.listErr != nil {
		return nil, v.listErr
	}
	var out []culling.VolumeFile
	for p, f := range v.files {
		out = append(out, culling.VolumeFile{Path: p, Size: int64(len(f.content)), ModTime: f.mtime})
	}
	return out, nil
}

func (v *fakeVolume) Open(_ context.Context, path string) (io.ReadCloser, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.opens++
	f, ok := v.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return io.NopCloser(strings.NewReader(f.content)), nil
}

type fakeRawReader struct{}

func (fakeRawReader) CaptureTime(r io.Reader) (time.Time, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, string(b))
}

type burstSummary struct {
	Number     int       `json:"number"`
	Reviewed   bool      `json:"reviewed"`
	PhotoCount int       `json:"photoCount"`
	PickCount  int       `json:"pickCount"`
	CoverPhoto string    `json:"coverPhoto"`
	StartedAt  time.Time `json:"startedAt"`
}

type burstDetail struct {
	burstSummary
	Photos []struct {
		Path      string `json:"path"`
		Companion string `json:"companion"`
		Picked    bool   `json:"picked"`
	} `json:"photos"`
}

type scanResult struct {
	Added      int `json:"added"`
	Changed    int `json:"changed"`
	Unchanged  int `json:"unchanged"`
	Removed    int `json:"removed"`
	Unreadable []struct {
		Path  string `json:"path"`
		Error string `json:"error"`
	} `json:"unreadable"`
}

func cullingServer(t *testing.T, vol *fakeVolume) *httptest.Server {
	t.Helper()
	return cullingServerWithRepo(t, vol, culling.NewMemoryRepository())
}

func cullingServerWithRepo(t *testing.T, vol *fakeVolume, repo culling.Repository) *httptest.Server {
	t.Helper()
	tool, err := culling.New(t.TempDir(), culling.WithVolume(vol), culling.WithRawReader(fakeRawReader{}), culling.WithRepository(repo))
	if err != nil {
		t.Fatal(err)
	}
	return newTestServer(t, testAssets, cullinghttp.New(tool))
}

type scanStatus struct {
	State     string      `json:"state"`
	Processed int         `json:"processed"`
	Total     int         `json:"total"`
	Result    *scanResult `json:"result"`
}

func scanStatusOf(t *testing.T, srv *httptest.Server) scanStatus {
	t.Helper()
	_, body := get(t, srv, "/api/culling/scan")
	var out scanStatus
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func startScan(t *testing.T, srv *httptest.Server) scanStatus {
	t.Helper()
	return postJSON[scanStatus](t, srv, "/api/culling/scan", http.StatusAccepted)
}

func waitForScan(t *testing.T, srv *httptest.Server) scanStatus {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if st := scanStatusOf(t, srv); st.State == "done" || st.State == "failed" {
			return st
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("scan did not finish")
	return scanStatus{}
}

func scan(t *testing.T, srv *httptest.Server) scanResult {
	t.Helper()
	startScan(t, srv)
	st := waitForScan(t, srv)
	if st.State != "done" || st.Result == nil {
		t.Fatalf("scan state = %q", st.State)
	}
	return *st.Result
}

func bursts(t *testing.T, srv *httptest.Server) []burstSummary {
	t.Helper()
	_, body := get(t, srv, "/api/culling/bursts")
	var out struct {
		Bursts []burstSummary `json:"bursts"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out.Bursts
}

func burstDetailOf(t *testing.T, srv *httptest.Server, number int) burstDetail {
	t.Helper()
	resp, body := get(t, srv, fmt.Sprintf("/api/culling/bursts/%d", number))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("detail status = %d", resp.StatusCode)
	}
	var d burstDetail
	if err := json.Unmarshal([]byte(body), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func burstPhotos(t *testing.T, srv *httptest.Server, number int) []string {
	t.Helper()
	var out []string
	for _, p := range burstDetailOf(t, srv, number).Photos {
		if p.Companion != "" {
			out = append(out, p.Path+"+"+p.Companion)
		} else {
			out = append(out, p.Path)
		}
	}
	return out
}

func TestScanGroupsPhotosTakenCloseTogetherIntoOneBurst(t *testing.T) {
	vol := newFakeVolume()
	vol.add("DSC0001.ARW", "2024-05-01T10:00:00Z")
	vol.add("DSC0002.ARW", "2024-05-01T10:00:01Z")
	vol.add("DSC0003.ARW", "2024-05-01T10:00:02Z")
	srv := cullingServer(t, vol)

	if res := scan(t, srv); res.Added != 3 {
		t.Fatalf("scan = %+v", res)
	}
	got := bursts(t, srv)
	if len(got) != 1 || got[0].PhotoCount != 3 {
		t.Fatalf("bursts = %+v", got)
	}
	if photos := burstPhotos(t, srv, got[0].Number); !slices.Equal(photos, []string{"DSC0001.ARW", "DSC0002.ARW", "DSC0003.ARW"}) {
		t.Fatalf("photos = %v", photos)
	}
}

func TestAPhotoWithNoNeighboursIsABurstOfOne(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	vol.add("lonely.ARW", "2024-05-01T11:00:00Z")
	srv := cullingServer(t, vol)
	scan(t, srv)

	got := bursts(t, srv)
	if len(got) != 2 || got[0].PhotoCount != 2 || got[1].PhotoCount != 1 {
		t.Fatalf("bursts = %+v", got)
	}
	if !got[0].StartedAt.Before(got[1].StartedAt) {
		t.Fatalf("bursts not in time order: %+v", got)
	}
}

func TestARawAndItsSameNamedJpegAreOnePhotoAndALoneJpegIsAPhoto(t *testing.T) {
	vol := newFakeVolume()
	vol.add("trip/DSC0001.ARW", "2024-05-01T10:00:00Z")
	vol.add("trip/DSC0001.JPG", "2024-05-01T10:00:00Z")
	vol.add("trip/DSC0002.jpg", "2024-05-01T10:00:01Z")
	vol.add("other/DSC0001.JPG", "2024-05-01T10:00:02Z")
	vol.add("notes.txt", "not a photo")
	srv := cullingServer(t, vol)

	res := scan(t, srv)
	if res.Added != 3 || len(res.Unreadable) != 0 {
		t.Fatalf("scan = %+v", res)
	}
	got := bursts(t, srv)
	if len(got) != 1 {
		t.Fatalf("bursts = %+v", got)
	}
	want := []string{"trip/DSC0001.ARW+trip/DSC0001.JPG", "trip/DSC0002.jpg", "other/DSC0001.JPG"}
	if photos := burstPhotos(t, srv, got[0].Number); !slices.Equal(photos, want) {
		t.Fatalf("photos = %v", photos)
	}
}

func TestScanReportsUnreadableFilesAndStillAddsTheRest(t *testing.T) {
	vol := newFakeVolume()
	vol.add("good.ARW", "2024-05-01T10:00:00Z")
	vol.add("broken.ARW", "garbage")
	srv := cullingServer(t, vol)

	res := scan(t, srv)
	if res.Added != 1 || len(res.Unreadable) != 1 || res.Unreadable[0].Path != "broken.ARW" || res.Unreadable[0].Error == "" {
		t.Fatalf("scan = %+v", res)
	}
	if got := bursts(t, srv); len(got) != 1 {
		t.Fatalf("bursts = %+v", got)
	}
}

func TestRescanSkipsUnchangedFilesRefreshesChangedOnesAndForgetsVanishedOnes(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	vol.add("c.ARW", "2024-05-01T12:00:00Z")
	srv := cullingServer(t, vol)
	scan(t, srv)

	vol.add("b.ARW", "2024-05-01T13:00:00Z")
	delete(vol.files, "c.ARW")
	res := scan(t, srv)
	if res.Added != 0 || res.Changed != 1 || res.Unchanged != 1 || res.Removed != 1 {
		t.Fatalf("scan = %+v", res)
	}
	got := bursts(t, srv)
	if len(got) != 2 || got[0].PhotoCount != 1 || got[1].PhotoCount != 1 {
		t.Fatalf("bursts = %+v", got)
	}
}

func TestBurstsAreNumberedChronologicallyFromOne(t *testing.T) {
	vol := newFakeVolume()
	vol.add("late.ARW", "2024-05-01T12:00:00Z")
	vol.add("early.ARW", "2024-05-01T10:00:00Z")
	srv := cullingServer(t, vol)
	scan(t, srv)

	got := bursts(t, srv)
	if len(got) != 2 || got[0].Number != 1 || got[0].CoverPhoto != "early.ARW" || got[1].Number != 2 || got[1].CoverPhoto != "late.ARW" {
		t.Fatalf("bursts = %+v", got)
	}
	if photos := burstPhotos(t, srv, 2); !slices.Equal(photos, []string{"late.ARW"}) {
		t.Fatalf("photos = %v", photos)
	}
}

func TestAnOutOfRangeBurstNumberIsNotFound(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	srv := cullingServer(t, vol)
	scan(t, srv)

	for _, n := range []string{"0", "2", "-1", "nope"} {
		if resp, _ := get(t, srv, "/api/culling/bursts/"+n); resp.StatusCode != http.StatusNotFound {
			t.Errorf("burst %s: status = %d", n, resp.StatusCode)
		}
	}
}
