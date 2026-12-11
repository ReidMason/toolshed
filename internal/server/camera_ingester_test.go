package server_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ReidMason/toolshed/internal/tools/cameraingester"
)

type importJSON struct {
	ID          string         `json:"id"`
	Status      string         `json:"status"`
	Name        string         `json:"name"`
	Directory   string         `json:"directory"`
	CameraID    string         `json:"cameraId"`
	Camera      string         `json:"cameraName"`
	CreatedAt   time.Time      `json:"createdAt"`
	MediaCount  int            `json:"mediaCount"`
	TotalSize   int64          `json:"totalSize"`
	ByType      map[string]int `json:"byType"`
	Ignored     map[string]int `json:"ignored"`
	FailedCount int            `json:"failedCount"`
	Failed      []struct {
		Path   string `json:"path"`
		Reason string `json:"reason"`
	} `json:"failed"`
	SkippedCount int `json:"skippedCount"`
	Skipped      []struct {
		Path string `json:"path"`
	} `json:"skipped"`
}

func sha(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func newIngesterServer(t *testing.T) (*httptest.Server, *cameraingester.MemoryDirectory) {
	t.Helper()
	dir := cameraingester.NewMemoryDirectory()
	c := &clock{now: time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)}
	tool := cameraingester.New(dir, cameraingester.NewMemoryRepository(), cameraingester.WithClock(c.Now))
	return newTestServer(t, testAssets, tool), dir
}

func startImport(t *testing.T, srv *httptest.Server) importJSON {
	t.Helper()
	resp, err := srv.Client().Post(srv.URL+"/api/camera-ingester/imports", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("start import status = %d", resp.StatusCode)
	}
	var imp importJSON
	if err := json.NewDecoder(resp.Body).Decode(&imp); err != nil {
		t.Fatal(err)
	}
	return imp
}

func uploadMedia(t *testing.T, srv *httptest.Server, id, path, content string) (*http.Response, string) {
	t.Helper()
	return uploadMediaHashed(t, srv, id, path, content, sha(content))
}

func uploadMediaHashed(t *testing.T, srv *httptest.Server, id, path, content, browserHash string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, srv.URL+"/api/camera-ingester/imports/"+id+"/media?path="+url.QueryEscape(path), bytes.NewReader([]byte(content)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Content-SHA256", browserHash)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Outcome string `json:"outcome"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp, out.Outcome
}

func completeImport(t *testing.T, srv *httptest.Server, id string) (importJSON, int) {
	t.Helper()
	resp, err := srv.Client().Post(srv.URL+"/api/camera-ingester/imports/"+id+"/complete", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var imp importJSON
	_ = json.NewDecoder(resp.Body).Decode(&imp)
	return imp, resp.StatusCode
}

func getImport(t *testing.T, srv *httptest.Server, id string) importJSON {
	t.Helper()
	resp, body := get(t, srv, "/api/camera-ingester/imports/"+id)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var imp importJSON
	if err := json.Unmarshal([]byte(body), &imp); err != nil {
		t.Fatal(err)
	}
	return imp
}

func TestSupportedMediaIsStoredUnderTheImportWithItsCardPath(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)

	if imp.Directory != "unlabelled/20260304-050707" {
		t.Fatalf("directory = %q", imp.Directory)
	}
	resp, outcome := uploadMedia(t, srv, imp.ID, "DCIM/100MSDCF/DSC00001.ARW", "raw-bytes")
	if resp.StatusCode != http.StatusOK || outcome != "verified" {
		t.Fatalf("status = %d outcome = %q", resp.StatusCode, outcome)
	}
	got, ok := dir.Content("unlabelled/20260304-050707/DCIM/100MSDCF/DSC00001.ARW")
	if !ok || string(got) != "raw-bytes" {
		t.Fatalf("stored = %q, %v", got, ok)
	}
}

func TestUnsupportedThumbnailAndProxyFilesAreNotStored(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)

	for _, p := range []string{
		"MISC/notes.txt",
		"PRIVATE/M4ROOT/THMBNL/C0001T01.JPG",
		"PRIVATE/M4ROOT/SUB/C0001S03.MP4",
	} {
		if _, outcome := uploadMedia(t, srv, imp.ID, p, "x"); outcome != "ignored" {
			t.Fatalf("%s outcome = %q", p, outcome)
		}
	}
	if paths := dir.Paths(); len(paths) != 0 {
		t.Fatalf("stored %v", paths)
	}
	got := getImport(t, srv, imp.ID)
	if got.MediaCount != 0 || got.Ignored["unsupported"] != 1 || got.Ignored["thumbnail"] != 1 || got.Ignored["proxy"] != 1 {
		t.Fatalf("import = %+v", got)
	}
}

func TestUnknownExtensionIsClassifiedByMimeType(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/camera-ingester/imports/"+imp.ID+"/media?path=PRIVATE/M4ROOT/CLIP/C0001.MXF", bytes.NewReader([]byte("v")))
	req.Header.Set("Content-Type", "video/mp4")
	req.Header.Set("X-Content-SHA256", sha("v"))
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if !slices.Contains(dir.Paths(), "unlabelled/20260304-050707/PRIVATE/M4ROOT/CLIP/C0001.MXF") {
		t.Fatalf("stored %v", dir.Paths())
	}
}

func TestImportDetailAndListShowCountsByTypeSizeAndStatus(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/100MSDCF/A.ARW", "12345")
	uploadMedia(t, srv, imp.ID, "DCIM/100MSDCF/B.ARW", "123")
	uploadMedia(t, srv, imp.ID, "DCIM/100MSDCF/B.JPG", "12")
	uploadMedia(t, srv, imp.ID, "PRIVATE/M4ROOT/CLIP/C0001.MP4", "1234567890")
	uploadMedia(t, srv, imp.ID, "PRIVATE/M4ROOT/CLIP/C0001M01.XML", "1")

	detail := getImport(t, srv, imp.ID)
	if detail.Status != "importing" || detail.MediaCount != 5 || detail.TotalSize != 21 {
		t.Fatalf("detail = %+v", detail)
	}
	want := map[string]int{"raw": 2, "jpeg": 1, "mp4": 1, "xml": 1}
	if !equalCounts(detail.ByType, want) {
		t.Fatalf("byType = %v", detail.ByType)
	}

	completeImport(t, srv, imp.ID)
	second := startImport(t, srv)

	resp, body := get(t, srv, "/api/camera-ingester/imports")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var list []importJSON
	if err := json.Unmarshal([]byte(body), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != second.ID || list[1].ID != imp.ID {
		t.Fatalf("list = %+v", list)
	}
	if list[1].Status != "complete" || list[1].MediaCount != 5 || list[1].TotalSize != 21 || !equalCounts(list[1].ByType, want) {
		t.Fatalf("listed = %+v", list[1])
	}
}

func equalCounts(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range b {
		if a[k] != v {
			return false
		}
	}
	return true
}

func TestUploadRejectsPathsThatEscapeTheImport(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)

	for _, p := range []string{"../evil.ARW", "/abs/x.ARW", "a/../../x.ARW", "", `a\b.ARW`} {
		if resp, _ := uploadMedia(t, srv, imp.ID, p, "x"); resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("path %q status = %d", p, resp.StatusCode)
		}
	}
	if len(dir.Paths()) != 0 {
		t.Fatalf("stored %v", dir.Paths())
	}
}

func TestUnknownImportIsNotFound(t *testing.T) {
	srv, _ := newIngesterServer(t)
	if resp, _ := get(t, srv, "/api/camera-ingester/imports/nope"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("detail status = %d", resp.StatusCode)
	}
	if resp, _ := uploadMedia(t, srv, "nope", "A.ARW", "x"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("upload status = %d", resp.StatusCode)
	}
}

func startImportWithCardSize(t *testing.T, srv *httptest.Server, cardSize int64) (*http.Response, string) {
	t.Helper()
	body, _ := json.Marshal(map[string]int64{"cardSize": cardSize})
	resp, err := srv.Client().Post(srv.URL+"/api/camera-ingester/imports", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return resp, buf.String()
}

func TestImportIsRefusedWhenThereIsNotEnoughFreeSpaceForTheCard(t *testing.T) {
	srv, dir := newIngesterServer(t)
	dir.SetFreeSpace(1000)

	resp, body := startImportWithCardSize(t, srv, 1001)
	if resp.StatusCode != http.StatusInsufficientStorage {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if !strings.Contains(body, "Not enough free space") {
		t.Fatalf("message = %q", body)
	}
	_, list := get(t, srv, "/api/camera-ingester/imports")
	if strings.TrimSpace(list) != "[]" {
		t.Fatalf("imports = %s", list)
	}
}

func TestImportStartsWhenTheCardFitsInFreeSpace(t *testing.T) {
	srv, dir := newIngesterServer(t)
	dir.SetFreeSpace(1000)

	if resp, _ := startImportWithCardSize(t, srv, 1000); resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestSecondImportIsRefusedWhileOneIsActive(t *testing.T) {
	srv, _ := newIngesterServer(t)
	first := startImport(t, srv)

	resp, body := startImportWithCardSize(t, srv, 0)
	if resp.StatusCode != http.StatusConflict || !strings.Contains(body, "already in progress") {
		t.Fatalf("status = %d body = %q", resp.StatusCode, body)
	}

	uploadMedia(t, srv, first.ID, "DCIM/A.ARW", "1")
	completeImport(t, srv, first.ID)
	if resp, _ := startImportWithCardSize(t, srv, 0); resp.StatusCode != http.StatusCreated {
		t.Fatalf("after complete status = %d", resp.StatusCode)
	}
}

func TestMatchingHashesMakeMediaVerifiedAndTheImportComplete(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	if _, outcome := uploadMedia(t, srv, imp.ID, "DCIM/A.ARW", "raw-bytes"); outcome != "verified" {
		t.Fatalf("outcome = %q", outcome)
	}

	done, status := completeImport(t, srv, imp.ID)
	if status != http.StatusOK || done.Status != "complete" || done.MediaCount != 1 || done.FailedCount != 0 {
		t.Fatalf("status = %d import = %+v", status, done)
	}
}

func TestHashMismatchFailsTheMediaAndKeepsTheImportIncomplete(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/A.ARW", "good")
	if _, outcome := uploadMediaHashed(t, srv, imp.ID, "DCIM/B.ARW", "corrupted", sha("original")); outcome != "failed" {
		t.Fatalf("outcome = %q", outcome)
	}

	got, status := completeImport(t, srv, imp.ID)
	if status != http.StatusConflict {
		t.Fatalf("complete status = %d", status)
	}
	got = getImport(t, srv, imp.ID)
	if got.Status != "importing" || got.MediaCount != 1 || got.FailedCount != 1 ||
		len(got.Failed) != 1 || got.Failed[0].Path != "DCIM/B.ARW" || got.Failed[0].Reason == "" {
		t.Fatalf("import = %+v", got)
	}
}

func TestRetryingAFailedMediaWithMatchingHashVerifiesIt(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMediaHashed(t, srv, imp.ID, "DCIM/A.ARW", "bad", sha("good"))
	uploadMedia(t, srv, imp.ID, "DCIM/A.ARW", "good")

	done, status := completeImport(t, srv, imp.ID)
	if status != http.StatusOK || done.Status != "complete" || done.FailedCount != 0 {
		t.Fatalf("status = %d import = %+v", status, done)
	}
}

func TestUploadWithoutAValidHashIsRejected(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)
	for _, h := range []string{"", "nothex"} {
		if resp, _ := uploadMediaHashed(t, srv, imp.ID, "A.ARW", "x", h); resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("hash %q status = %d", h, resp.StatusCode)
		}
	}
	if len(dir.Paths()) != 0 {
		t.Fatalf("stored %v", dir.Paths())
	}
}

func sendIngester(t *testing.T, srv *httptest.Server, method, path, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestRenamingAnImportIsShownInDetailAndList(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/A.ARW", "1")
	if imp.Name != "20260304-050707" {
		t.Fatalf("default name = %q", imp.Name)
	}

	resp, body := sendIngester(t, srv, http.MethodPatch, "/api/camera-ingester/imports/"+imp.ID, `{"name":"  Wedding day "}`)
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, `"name":"Wedding day"`) {
		t.Fatalf("status = %d body = %s", resp.StatusCode, body)
	}
	if got := getImport(t, srv, imp.ID); got.Name != "Wedding day" || got.MediaCount != 1 {
		t.Fatalf("detail = %+v", got)
	}
	_, listBody := get(t, srv, "/api/camera-ingester/imports")
	if !strings.Contains(listBody, `"name":"Wedding day"`) {
		t.Fatalf("list = %s", listBody)
	}
	if _, ok := dir.Content("unlabelled/20260304-050707/DCIM/A.ARW"); !ok {
		t.Fatal("rename moved stored Media")
	}
}

func TestRenameRejectsBlankNamesAndUnknownImports(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	if resp, _ := sendIngester(t, srv, http.MethodPatch, "/api/camera-ingester/imports/"+imp.ID, `{"name":"  "}`); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("blank status = %d", resp.StatusCode)
	}
	if resp, _ := sendIngester(t, srv, http.MethodPatch, "/api/camera-ingester/imports/nope", `{"name":"x"}`); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown status = %d", resp.StatusCode)
	}
}

func TestDeletingACompleteImportRemovesItsRecordAndStoredMedia(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/A.ARW", "1")
	uploadMedia(t, srv, imp.ID, "DCIM/B.JPG", "2")
	completeImport(t, srv, imp.ID)

	if resp, _ := sendIngester(t, srv, http.MethodDelete, "/api/camera-ingester/imports/"+imp.ID, ""); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if paths := dir.Paths(); len(paths) != 0 {
		t.Fatalf("stored %v", paths)
	}
	if resp, _ := get(t, srv, "/api/camera-ingester/imports/"+imp.ID); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("detail status = %d", resp.StatusCode)
	}
	if resp, _ := sendIngester(t, srv, http.MethodDelete, "/api/camera-ingester/imports/"+imp.ID, ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("second delete status = %d", resp.StatusCode)
	}
}

func TestAbandoningAnIncompleteImportDeletesItAndUnblocksNewImports(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/A.ARW", "1")
	uploadChunk(t, srv, imp.ID, "DCIM/B.ARW", 0, "half", "", true)

	if resp, _ := sendIngester(t, srv, http.MethodDelete, "/api/camera-ingester/imports/"+imp.ID, ""); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if paths := dir.Paths(); len(paths) != 0 {
		t.Fatalf("stored %v", paths)
	}
	if resp, _ := get(t, srv, "/api/camera-ingester/imports/"+imp.ID); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("detail status = %d", resp.StatusCode)
	}
	startImport(t, srv)
}

func TestUnknownExtensionWithAnUnlistedMimeTypeIsIgnored(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/camera-ingester/imports/"+imp.ID+"/media?path=PRIVATE/CLIP/C0001.MKV", bytes.NewReader([]byte("v")))
	req.Header.Set("Content-Type", "video/x-matroska")
	req.Header.Set("X-Content-SHA256", sha("v"))
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if paths := dir.Paths(); len(paths) != 0 {
		t.Fatalf("stored %v", paths)
	}
	if got := getImport(t, srv, imp.ID); got.Ignored["unsupported"] != 1 {
		t.Fatalf("ignored = %v", got.Ignored)
	}
}
