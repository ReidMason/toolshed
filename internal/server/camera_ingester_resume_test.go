package server_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
)

type chunkResult struct {
	status  int
	outcome string
	offset  int64
}

func uploadChunk(t *testing.T, srv *httptest.Server, id, path string, offset int64, content, fileHash string, more bool) chunkResult {
	t.Helper()
	q := url.Values{"path": {path}, "offset": {strconv.FormatInt(offset, 10)}}
	if more {
		q.Set("more", "1")
	}
	req, err := http.NewRequest(http.MethodPut, srv.URL+"/api/camera-ingester/imports/"+id+"/media?"+q.Encode(), bytes.NewReader([]byte(content)))
	if err != nil {
		t.Fatal(err)
	}
	if fileHash != "" {
		req.Header.Set("X-Content-SHA256", fileHash)
	}
	return doChunk(t, srv, req)
}

func doChunk(t *testing.T, srv *httptest.Server, req *http.Request) chunkResult {
	t.Helper()
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		Outcome string `json:"outcome"`
		Offset  int64  `json:"offset"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return chunkResult{resp.StatusCode, out.Outcome, out.Offset}
}

func receivedOffset(t *testing.T, srv *httptest.Server, id, path string) int64 {
	t.Helper()
	resp, body := get(t, srv, "/api/camera-ingester/imports/"+id+"/media/offset?path="+url.QueryEscape(path))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("offset status = %d", resp.StatusCode)
	}
	var out struct {
		Offset int64 `json:"offset"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out.Offset
}

type verifiedMedia struct {
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	ModifiedAt int64  `json:"modifiedAt"`
}

func verifiedList(t *testing.T, srv *httptest.Server, id string) []verifiedMedia {
	t.Helper()
	resp, body := get(t, srv, "/api/camera-ingester/imports/"+id+"/media")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("verified status = %d", resp.StatusCode)
	}
	var out []verifiedMedia
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestMediaUploadedInChunksIsStoredWholeAndVerified(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)
	const p = "PRIVATE/M4ROOT/CLIP/C0001.MP4"

	first := uploadChunk(t, srv, imp.ID, p, 0, "abc", "", true)
	if first.status != http.StatusOK || first.outcome != "partial" || first.offset != 3 {
		t.Fatalf("first = %+v", first)
	}
	last := uploadChunk(t, srv, imp.ID, p, 3, "def", sha("abcdef"), false)
	if last.status != http.StatusOK || last.outcome != "verified" {
		t.Fatalf("last = %+v", last)
	}
	got, ok := dir.Content("unlabelled/20260304-050707/" + p)
	if !ok || string(got) != "abcdef" {
		t.Fatalf("stored = %q, %v", got, ok)
	}
	if got := getImport(t, srv, imp.ID); got.MediaCount != 1 || got.TotalSize != 6 {
		t.Fatalf("import = %+v", got)
	}
}

func TestResumeReportsTheBytesReceivedSoFar(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	const p = "PRIVATE/M4ROOT/CLIP/C0001.MP4"

	if got := receivedOffset(t, srv, imp.ID, p); got != 0 {
		t.Fatalf("fresh offset = %d", got)
	}
	uploadChunk(t, srv, imp.ID, p, 0, "abc", "", true)
	if got := receivedOffset(t, srv, imp.ID, p); got != 3 {
		t.Fatalf("offset = %d", got)
	}
	uploadChunk(t, srv, imp.ID, p, 3, "def", sha("abcdef"), false)
	if got := receivedOffset(t, srv, imp.ID, p); got != 0 {
		t.Fatalf("offset after finish = %d", got)
	}
}

func TestChunkAtTheWrongOffsetIsRejectedAndLeavesTheFileUntouched(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	const p = "A.MP4"
	uploadChunk(t, srv, imp.ID, p, 0, "abc", "", true)

	if r := uploadChunk(t, srv, imp.ID, p, 5, "xyz", sha("abcxyz"), false); r.status != http.StatusConflict {
		t.Fatalf("status = %d", r.status)
	}
	if got := receivedOffset(t, srv, imp.ID, p); got != 3 {
		t.Fatalf("offset = %d", got)
	}
}

type brokenBody struct{ sent bool }

func (b *brokenBody) Read(p []byte) (int, error) {
	if b.sent {
		return 0, errors.New("connection dropped")
	}
	b.sent = true
	return copy(p, "xx"), nil
}

func TestDroppedConnectionResumesFromTheLastReceivedChunk(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)
	const p = "PRIVATE/M4ROOT/CLIP/C0001.MP4"
	uploadChunk(t, srv, imp.ID, p, 0, "abc", "", true)

	req, _ := http.NewRequest(http.MethodPut, srv.URL+"/api/camera-ingester/imports/"+imp.ID+"/media?more=1&offset=3&path="+url.QueryEscape(p), io.NopCloser(&brokenBody{}))
	req.Header.Set("Content-Type", "application/octet-stream")
	if resp, err := srv.Client().Do(req); err == nil {
		resp.Body.Close()
	}

	offset := receivedOffset(t, srv, imp.ID, p)
	if offset != 3 {
		t.Fatalf("offset after drop = %d", offset)
	}
	last := uploadChunk(t, srv, imp.ID, p, offset, "def", sha("abcdef"), false)
	if last.outcome != "verified" {
		t.Fatalf("last = %+v", last)
	}
	if got, _ := dir.Content("unlabelled/20260304-050707/" + p); string(got) != "abcdef" {
		t.Fatalf("stored = %q", got)
	}
}

func TestInterruptedImportStaysIncompleteAndResumesIntoTheSameImport(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/A.ARW", "alpha")
	uploadChunk(t, srv, imp.ID, "DCIM/B.MP4", 0, "be", "", true)

	if got := getImport(t, srv, imp.ID); got.Status != "importing" {
		t.Fatalf("status = %q", got.Status)
	}
	if resp, _ := startImportWithCardSize(t, srv, 0); resp.StatusCode != http.StatusConflict {
		t.Fatalf("new import status = %d", resp.StatusCode)
	}

	if v := verifiedList(t, srv, imp.ID); len(v) != 1 || v[0].Path != "DCIM/A.ARW" || v[0].Size != 5 {
		t.Fatalf("verified = %+v", v)
	}
	offset := receivedOffset(t, srv, imp.ID, "DCIM/B.MP4")
	uploadChunk(t, srv, imp.ID, "DCIM/B.MP4", offset, "ta", sha("beta"), false)

	done, status := completeImport(t, srv, imp.ID)
	if status != http.StatusOK || done.Status != "complete" || done.MediaCount != 2 {
		t.Fatalf("status = %d import = %+v", status, done)
	}
	if len(dir.Paths()) != 2 {
		t.Fatalf("stored %v", dir.Paths())
	}
}

func TestFailedMediaCanBeRetriedFromScratchWithoutTouchingVerifiedMedia(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "A.ARW", "alpha")
	uploadChunk(t, srv, imp.ID, "B.MP4", 0, "bad", "", true)
	if r := uploadChunk(t, srv, imp.ID, "B.MP4", 3, "", sha("good"), false); r.outcome != "failed" {
		t.Fatalf("outcome = %q", r.outcome)
	}
	if v := verifiedList(t, srv, imp.ID); len(v) != 1 || v[0].Path != "A.ARW" {
		t.Fatalf("verified = %+v", v)
	}

	if got := receivedOffset(t, srv, imp.ID, "B.MP4"); got != 0 {
		t.Fatalf("offset = %d", got)
	}
	if r := uploadChunk(t, srv, imp.ID, "B.MP4", 0, "good", sha("good"), false); r.outcome != "verified" {
		t.Fatalf("retry = %+v", r)
	}
	if done, status := completeImport(t, srv, imp.ID); status != http.StatusOK || done.FailedCount != 0 {
		t.Fatalf("status = %d import = %+v", status, done)
	}
}

func TestVerifiedListReportsEachFilesModifiedTimeSoResumeCanTellCardsApart(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadModified(t, srv, imp.ID, "DCIM/A.ARW", "raw", 1234)

	if v := verifiedList(t, srv, imp.ID); len(v) != 1 || v[0].ModifiedAt != 1234 {
		t.Fatalf("verified = %+v", v)
	}
}
