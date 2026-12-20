package server_test

import (
	"net/http"
	"testing"
)

func TestImportSummaryCoversImportedStoredIgnoredAndFailedFiles(t *testing.T) {
	srv, _ := newIngesterServer(t)
	storedFirstImport(t, srv, "raw-bytes", 1000)
	imp := startImport(t, srv)

	uploadMedia(t, srv, imp.ID, "DCIM/A.JPG", "jpeg")
	uploadMedia(t, srv, imp.ID, "DCIM/B.MP4", "video!")
	uploadMedia(t, srv, imp.ID, "MISC/notes.txt", "x")
	uploadMedia(t, srv, imp.ID, "PRIVATE/M4ROOT/SUB/C0001S03.MP4", "x")
	uploadMediaHashed(t, srv, imp.ID, "DCIM/C.ARW", "corrupted", sha("original"))
	checkMedia(t, srv, imp.ID, rawPath, 9, 1000, sha("raw-bytes"))

	got := getImport(t, srv, imp.ID)
	if got.Status != "importing" {
		t.Fatalf("status = %q, want importing while a file has failed", got.Status)
	}
	if got.MediaCount != 2 || got.TotalSize != 10 {
		t.Fatalf("imported = %d Media, %d bytes", got.MediaCount, got.TotalSize)
	}
	if got.SkippedCount != 1 || got.Skipped[0].Path != rawPath {
		t.Fatalf("already stored = %+v", got.Skipped)
	}
	if got.Ignored["unsupported"] != 1 || got.Ignored["proxy"] != 1 {
		t.Fatalf("ignored = %v", got.Ignored)
	}
	if got.FailedCount != 1 || got.Failed[0].Path != "DCIM/C.ARW" || got.Failed[0].Reason != "hash mismatch" {
		t.Fatalf("failed = %+v", got.Failed)
	}
	if _, status := completeImport(t, srv, imp.ID); status != http.StatusConflict {
		t.Fatalf("complete status = %d, want conflict", status)
	}
}

func TestImportSummaryPersistsOnTheDetailViewAfterCompletion(t *testing.T) {
	srv, _ := newIngesterServer(t)
	storedFirstImport(t, srv, "raw-bytes", 1000)
	imp := startImport(t, srv)
	uploadMedia(t, srv, imp.ID, "DCIM/A.JPG", "jpeg")
	uploadMedia(t, srv, imp.ID, "MISC/notes.txt", "x")
	checkMedia(t, srv, imp.ID, rawPath, 9, 1000, sha("raw-bytes"))
	if _, status := completeImport(t, srv, imp.ID); status != http.StatusOK {
		t.Fatalf("complete status = %d", status)
	}

	got := getImport(t, srv, imp.ID)
	if got.Status != "complete" || got.MediaCount != 1 || got.TotalSize != 4 || got.SkippedCount != 1 || got.Ignored["unsupported"] != 1 {
		t.Fatalf("import = %+v", got)
	}
}
