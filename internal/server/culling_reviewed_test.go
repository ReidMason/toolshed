package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ReidMason/toolshed/internal/tools/culling"
)

func markReviewed(t *testing.T, srv *httptest.Server, number int) (*http.Response, burstSummary) {
	t.Helper()
	resp, err := srv.Client().Post(fmt.Sprintf("%s/api/culling/bursts/%d/reviewed", srv.URL, number), "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out burstSummary
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
	}
	return resp, out
}

func savedPick(t *testing.T, vol *fakeVolume, repo culling.Repository, path string) {
	t.Helper()
	if err := repo.Save(context.Background(), culling.Photo{
		Path: path, Size: int64(len(vol.files[path].content)), ModTime: vol.files[path].mtime,
		CapturedAt: time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC), Picked: true,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestABurstIsUnreviewedUntilItHasAPickOrIsMarkedReviewed(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	vol.add("later.ARW", "2024-05-01T11:00:00Z")
	repo := culling.NewMemoryRepository()
	srv := cullingServerWithRepo(t, vol, repo)
	scan(t, srv)
	if got := bursts(t, srv); got[0].Reviewed || got[1].Reviewed {
		t.Fatalf("bursts = %+v", got)
	}

	resp, marked := markReviewed(t, srv, 1)
	if resp.StatusCode != http.StatusOK || !marked.Reviewed || marked.PickCount != 0 {
		t.Fatalf("status = %d marked = %+v", resp.StatusCode, marked)
	}
	if got := bursts(t, srv); !got[0].Reviewed || got[1].Reviewed {
		t.Fatalf("bursts = %+v", got)
	}
}

func TestABurstWithAPickIsReviewedWithoutBeingMarked(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	repo := culling.NewMemoryRepository()
	savedPick(t, vol, repo, "a.ARW")
	srv := cullingServerWithRepo(t, vol, repo)
	scan(t, srv)

	if got := bursts(t, srv); !got[0].Reviewed || got[0].PickCount != 1 {
		t.Fatalf("bursts = %+v", got)
	}
}

func TestMarkingAnOutOfRangeBurstReviewedIsNotFound(t *testing.T) {
	srv := cullingServer(t, newFakeVolume())
	if resp, _ := markReviewed(t, srv, 1); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestANewPhotoMakesAMarkedBurstUnreviewedAgain(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	srv := cullingServer(t, vol)
	scan(t, srv)
	markReviewed(t, srv, 1)

	vol.add("c.ARW", "2024-05-01T10:00:02Z")
	scan(t, srv)

	if got := bursts(t, srv); len(got) != 1 || got[0].Reviewed {
		t.Fatalf("bursts = %+v", got)
	}
	if again, _ := markReviewed(t, srv, 1); again.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", again.StatusCode)
	}
	if got := bursts(t, srv); !got[0].Reviewed {
		t.Fatalf("bursts = %+v", got)
	}
}

func TestAChangedFileInAReviewedBurstReopensIt(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	srv := cullingServer(t, vol)
	scan(t, srv)
	markReviewed(t, srv, 1)

	vol.add("b.ARW", "2024-05-01T10:00:02Z")
	scan(t, srv)

	if got := bursts(t, srv); got[0].Reviewed {
		t.Fatalf("bursts = %+v", got)
	}
}

func TestReviewedMarksFollowTheirPhotosWhenAScanRenumbersBursts(t *testing.T) {
	vol := newFakeVolume()
	vol.add("b.ARW", "2024-05-01T12:00:00Z")
	srv := cullingServer(t, vol)
	scan(t, srv)
	markReviewed(t, srv, 1)

	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	scan(t, srv)

	got := bursts(t, srv)
	if len(got) != 2 || got[0].CoverPhoto != "a.ARW" || got[0].Reviewed || got[1].CoverPhoto != "b.ARW" || !got[1].Reviewed {
		t.Fatalf("bursts = %+v", got)
	}
}
