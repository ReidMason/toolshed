package server_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/ReidMason/toolshed/internal/tools/culling"
)

func TestRescanDoesNotReadUnchangedFiles(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	tool, err := culling.New(t.TempDir(), culling.WithVolume(vol), culling.WithRawReader(fakeRawReader{}),
		culling.WithPreviewReader(constPreviewReader{solidJPEG(t, 64, 48)}))
	if err != nil {
		t.Fatal(err)
	}
	srv := newTestServer(t, testAssets, tool)
	scan(t, srv)

	vol.opens = 0
	if res := scan(t, srv); res.Unchanged != 2 || vol.opens != 0 {
		t.Fatalf("scan = %+v opens = %d", res, vol.opens)
	}
}

func TestRescanForgetsVanishedPhotosAndLeavesSelectedUntouched(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T12:00:00Z")
	sel := newFakeSelected()
	srv := pickServer(t, vol, sel)
	scan(t, srv)
	pickReq(t, srv, http.MethodPost, "a.ARW")

	delete(vol.files, "a.ARW")
	if res := scan(t, srv); res.Removed != 1 {
		t.Fatalf("scan = %+v", res)
	}
	if got := sel.paths(); len(got) != 1 || got[0] != "2024-05-01/a.ARW" {
		t.Fatalf("selected = %v", got)
	}
	if status, _ := pickReq(t, srv, http.MethodDelete, "a.ARW"); status != http.StatusNotFound {
		t.Fatalf("vanished photo still known: %d", status)
	}
}

func TestChangedFileBecomesANewUnpickedUnreviewedPhoto(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	sel := newFakeSelected()
	srv := pickServer(t, vol, sel)
	scan(t, srv)
	pickReq(t, srv, http.MethodPost, "a.ARW")
	markReviewed(t, srv, 1)

	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	if res := scan(t, srv); res.Changed != 1 {
		t.Fatalf("scan = %+v", res)
	}
	if c := bursts(t, srv)[0]; c.Reviewed || pickedInBursts(t, srv)["a.ARW"] {
		t.Fatalf("state kept: %+v", c)
	}
	if len(sel.files) != 1 {
		t.Fatalf("selected = %v", sel.paths())
	}
}

func TestRescanUnpicksPhotosWhoseCopyWasRemovedFromSelected(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("a.JPG", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T12:00:00Z")
	sel := newFakeSelected()
	srv := pickServer(t, vol, sel)
	scan(t, srv)
	pickReq(t, srv, http.MethodPost, "a.ARW")
	pickReq(t, srv, http.MethodPost, "b.ARW")
	markReviewed(t, srv, 1)

	delete(sel.files, "2024-05-01/a.JPG")
	scan(t, srv)
	picked := pickedInBursts(t, srv)
	if picked["a.ARW"] || !picked["b.ARW"] {
		t.Fatalf("picked = %v", picked)
	}
	if !bursts(t, srv)[0].Reviewed {
		t.Fatal("un-pick must leave the burst reviewed")
	}
}

func pickedReviewedSetup(t *testing.T, vol *fakeVolume) (*httptest.Server, *fakeSelected) {
	t.Helper()
	sel := newFakeSelected()
	srv := pickServer(t, vol, sel)
	scan(t, srv)
	pickReq(t, srv, http.MethodPost, "a.ARW")
	markReviewed(t, srv, 1)
	return srv, sel
}

func TestAddingACompanionBesideAnUnchangedRawKeepsItsPickAndReviewedState(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	srv, sel := pickedReviewedSetup(t, vol)

	vol.add("a.JPG", "2024-05-01T10:00:00Z")
	if res := scan(t, srv); res.Changed != 1 || res.Added != 0 {
		t.Fatalf("scan = %+v", res)
	}
	if got := burstPhotos(t, srv, 1); !slices.Equal(got, []string{"a.ARW+a.JPG"}) {
		t.Fatalf("photos = %v", got)
	}
	if c := bursts(t, srv)[0]; !c.Reviewed || c.PickCount != 1 {
		t.Fatalf("burst = %+v", c)
	}
	if len(sel.files) != 1 {
		t.Fatalf("selected = %v", sel.paths())
	}
}

func TestChangingOrRemovingACompanionKeepsPickAndReviewedStateAndRefreshesCompanionData(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("a.JPG", "2024-05-01T10:00:00Z")
	srv, _ := pickedReviewedSetup(t, vol)

	vol.add("a.JPG", "2024-05-01T10:00:00Z-edited")
	if res := scan(t, srv); res.Changed != 1 || res.Unchanged != 0 {
		t.Fatalf("scan after edit = %+v", res)
	}
	if res := scan(t, srv); res.Unchanged != 1 {
		t.Fatalf("second scan = %+v", res)
	}

	delete(vol.files, "a.JPG")
	scan(t, srv)
	if got := burstPhotos(t, srv, 1); !slices.Equal(got, []string{"a.ARW"}) {
		t.Fatalf("photos = %v", got)
	}
	if c := bursts(t, srv)[0]; !c.Reviewed || c.PickCount != 1 {
		t.Fatalf("burst = %+v", c)
	}
}

func TestAChangedFileThatIsNowUnreadableIsReportedAndKeptAsIs(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	srv, sel := pickedReviewedSetup(t, vol)

	vol.add("a.ARW", "garbage")
	res := scan(t, srv)
	if res.Removed != 0 || len(res.Unreadable) != 1 || res.Unreadable[0].Path != "a.ARW" {
		t.Fatalf("scan = %+v", res)
	}
	if c := bursts(t, srv)[0]; !c.Reviewed || c.PickCount != 1 {
		t.Fatalf("burst = %+v", c)
	}
	if len(sel.files) != 1 {
		t.Fatalf("selected = %v", sel.paths())
	}
}

func TestAMissingCopyOfAPairUnpicksItAndRemovesTheOtherCopySoRepickingMakesNoDuplicates(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("a.JPG", "2024-05-01T10:00:00Z")
	srv, sel := pickedReviewedSetup(t, vol)

	delete(sel.files, "2024-05-01/a.JPG")
	scan(t, srv)
	if len(sel.files) != 0 {
		t.Fatalf("selected = %v", sel.paths())
	}
	pickReq(t, srv, http.MethodPost, "a.ARW")
	if want := []string{"2024-05-01/a.ARW", "2024-05-01/a.JPG"}; !slices.Equal(sel.paths(), want) {
		t.Fatalf("selected = %v", sel.paths())
	}
}

func TestScanFailureIsAJSONError(t *testing.T) {
	vol := newFakeVolume()
	vol.listErr = errors.New("disk gone")
	srv := cullingServer(t, vol)

	resp, err := srv.Client().Post(srv.URL+"/api/culling/scan", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || resp.StatusCode != http.StatusInternalServerError || body.Error == "" {
		t.Fatalf("status = %d body = %+v err = %v", resp.StatusCode, body, err)
	}
}

func TestConcurrentScansReviewMarksAndPicksNeverLoseAPick(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	srv, sel := pickedReviewedSetup(t, vol)

	var wg sync.WaitGroup
	for range 20 {
		wg.Add(2)
		go func() { defer wg.Done(); markReviewed(t, srv, 1) }()
		go func() { defer wg.Done(); scan(t, srv) }()
	}
	wg.Wait()
	if c := bursts(t, srv)[0]; c.PickCount != 1 || len(sel.files) != 1 {
		t.Fatalf("burst = %+v selected = %v", c, sel.paths())
	}
}

type constPreviewReader struct{ jpeg []byte }

func (c constPreviewReader) Preview(io.Reader) ([]byte, error) { return c.jpeg, nil }
