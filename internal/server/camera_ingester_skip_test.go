package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
)

const rawPath = "DCIM/100MSDCF/DSC00001.ARW"

func uploadModified(t *testing.T, srv *httptest.Server, id, path, content string, modified int64) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut,
		srv.URL+"/api/camera-ingester/imports/"+id+"/media?path="+url.QueryEscape(path)+"&modifiedAt="+strconv.FormatInt(modified, 10),
		bytes.NewReader([]byte(content)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Content-SHA256", sha(content))
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload status = %d", resp.StatusCode)
	}
}

func checkMedia(t *testing.T, srv *httptest.Server, id, path string, size, modified int64, hash string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"path": path, "size": size, "modifiedAt": modified, "sha256": hash})
	resp, err := srv.Client().Post(srv.URL+"/api/camera-ingester/imports/"+id+"/media/check", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("check status = %d", resp.StatusCode)
	}
	var out struct {
		Outcome string `json:"outcome"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out.Outcome
}

func storedFirstImport(t *testing.T, srv *httptest.Server, content string, modified int64) {
	t.Helper()
	first := startImport(t, srv)
	uploadModified(t, srv, first.ID, rawPath, content, modified)
	if _, status := completeImport(t, srv, first.ID); status != http.StatusOK {
		t.Fatalf("complete status = %d", status)
	}
}

func TestReimportingAStoredFileIsSkippedAndRecordedOnTheImport(t *testing.T) {
	srv, dir := newIngesterServer(t)
	storedFirstImport(t, srv, "raw-bytes", 1000)
	second := startImport(t, srv)

	if got := checkMedia(t, srv, second.ID, rawPath, 9, 1000, ""); got != "hash-needed" {
		t.Fatalf("outcome without hash = %q", got)
	}
	if got := checkMedia(t, srv, second.ID, rawPath, 9, 1000, sha("raw-bytes")); got != "skipped" {
		t.Fatalf("outcome with hash = %q", got)
	}

	got := getImport(t, srv, second.ID)
	if got.SkippedCount != 1 || len(got.Skipped) != 1 || got.Skipped[0].Path != rawPath || got.MediaCount != 0 {
		t.Fatalf("import = %+v", got)
	}
	if paths := dir.Paths(); len(paths) != 1 {
		t.Fatalf("stored %v", paths)
	}
	if _, status := completeImport(t, srv, second.ID); status != http.StatusOK {
		t.Fatalf("complete status = %d", status)
	}
}

func TestSameNameWithDifferentContentOrMetadataIsNotSkipped(t *testing.T) {
	srv, _ := newIngesterServer(t)
	storedFirstImport(t, srv, "raw-bytes", 1000)
	second := startImport(t, srv)

	cases := []struct {
		name     string
		size     int64
		modified int64
		hash     string
	}{
		{"different content", 9, 1000, sha("other-byte")},
		{"different size", 10, 1000, ""},
		{"different modified time", 9, 2000, ""},
	}
	for _, c := range cases {
		if got := checkMedia(t, srv, second.ID, rawPath, c.size, c.modified, c.hash); got != "upload" {
			t.Errorf("%s: outcome = %q", c.name, got)
		}
	}
	if got := getImport(t, srv, second.ID); got.SkippedCount != 0 {
		t.Fatalf("skipped = %d", got.SkippedCount)
	}
}

func TestImportAnywayStoresEveryFileInANewImport(t *testing.T) {
	srv, dir := newIngesterServer(t)
	storedFirstImport(t, srv, "raw-bytes", 1000)
	second := startImport(t, srv)

	uploadModified(t, srv, second.ID, rawPath, "raw-bytes", 1000)

	got := getImport(t, srv, second.ID)
	if got.MediaCount != 1 || got.SkippedCount != 0 {
		t.Fatalf("import = %+v", got)
	}
	if paths := dir.Paths(); len(paths) != 2 {
		t.Fatalf("stored %v", paths)
	}
}

func TestCheckForUnknownImportIsNotFound(t *testing.T) {
	srv, _ := newIngesterServer(t)
	resp, err := srv.Client().Post(srv.URL+"/api/camera-ingester/imports/nope/media/check", "application/json", bytes.NewReader([]byte(`{"path":"a.ARW"}`)))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestChunkedUploadRecordsModifiedTimeAndHashSoALaterImportSkipsIt(t *testing.T) {
	srv, _ := newIngesterServer(t)
	first := startImport(t, srv)
	base := srv.URL + "/api/camera-ingester/imports/" + first.ID + "/media?path=" + url.QueryEscape(rawPath) + "&modifiedAt=1000"
	put := func(query, body, hash string) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPut, base+query, bytes.NewReader([]byte(body)))
		if hash != "" {
			req.Header.Set("X-Content-SHA256", hash)
		}
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("chunk status = %d", resp.StatusCode)
		}
	}
	put("&offset=0&more=1", "raw-", "")
	put("&offset=4", "bytes", sha("raw-bytes"))
	if _, status := completeImport(t, srv, first.ID); status != http.StatusOK {
		t.Fatalf("complete status = %d", status)
	}

	second := startImport(t, srv)
	if got := checkMedia(t, srv, second.ID, rawPath, 9, 1000, ""); got != "hash-needed" {
		t.Fatalf("outcome without hash = %q", got)
	}
	if got := checkMedia(t, srv, second.ID, rawPath, 9, 1000, sha("raw-bytes")); got != "skipped" {
		t.Fatalf("outcome with hash = %q", got)
	}
}
