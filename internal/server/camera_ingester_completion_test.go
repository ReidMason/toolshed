package server_test

import (
	"net/http"
	"testing"
)

func TestAnImportWithNoMediaCannotBeCompleted(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)

	if _, status := completeImport(t, srv, imp.ID); status != http.StatusConflict {
		t.Fatalf("status = %d", status)
	}
	if got := getImport(t, srv, imp.ID); got.Status != "importing" {
		t.Fatalf("status = %q", got.Status)
	}
}

func TestAnImportMissingCardFilesCannotBeCompleted(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/A.ARW", "1")
	path := "/api/camera-ingester/imports/" + imp.ID + "/complete"

	if resp, _ := sendIngester(t, srv, http.MethodPost, path, `{"expectedMedia":2}`); resp.StatusCode != http.StatusConflict {
		t.Fatalf("short status = %d", resp.StatusCode)
	}
	if resp, _ := sendIngester(t, srv, http.MethodPost, path, `{"expectedMedia":1}`); resp.StatusCode != http.StatusOK {
		t.Fatalf("covered status = %d", resp.StatusCode)
	}
}

func TestSkippedFilesCountTowardsTheExpectedMedia(t *testing.T) {
	srv, _ := newIngesterServer(t)
	storedFirstImport(t, srv, "raw-bytes", 1000)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/A.JPG", "jpeg")
	checkMedia(t, srv, imp.ID, rawPath, 9, 1000, sha("raw-bytes"))

	resp, _ := sendIngester(t, srv, http.MethodPost, "/api/camera-ingester/imports/"+imp.ID+"/complete", `{"expectedMedia":2}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestIgnoredFilesReportedAtCompletionAppearInTheSummary(t *testing.T) {
	srv, _ := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/A.ARW", "1")
	body := `{"expectedMedia":1,"ignored":[{"path":"MISC/notes.txt","reason":"unsupported"},{"path":"PRIVATE/M4ROOT/SUB/C1.MP4","reason":"proxy"},{"path":"PRIVATE/M4ROOT/SUB/C2.MP4","reason":"proxy"}]}`

	if resp, _ := sendIngester(t, srv, http.MethodPost, "/api/camera-ingester/imports/"+imp.ID+"/complete", body); resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if got := getImport(t, srv, imp.ID); got.Ignored["unsupported"] != 1 || got.Ignored["proxy"] != 2 {
		t.Fatalf("ignored = %v", got.Ignored)
	}
}

func TestFailedMediaIsDeletedFromStorage(t *testing.T) {
	srv, dir := newIngesterServer(t)
	imp := startImport(t, srv)
	uploadMediaHashed(t, srv, imp.ID, "DCIM/B.ARW", "corrupted", sha("original"))

	if paths := dir.Paths(); len(paths) != 0 {
		t.Fatalf("stored %v", paths)
	}
}
