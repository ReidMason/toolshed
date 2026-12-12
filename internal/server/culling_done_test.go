package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ReidMason/toolshed/internal/tools/culling"
)

type doneSummary struct {
	ID        string `json:"id"`
	Done      bool   `json:"done"`
	Rejected  bool   `json:"rejected"`
	PickCount int    `json:"pickCount"`
}

func doneClusters(t *testing.T, srv *httptest.Server) []doneSummary {
	t.Helper()
	_, body := get(t, srv, "/api/culling/clusters")
	var out struct {
		Clusters []doneSummary `json:"clusters"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out.Clusters
}

func markDone(t *testing.T, srv *httptest.Server, id string) (*http.Response, doneSummary) {
	t.Helper()
	resp, err := srv.Client().Post(srv.URL+"/api/culling/clusters/"+id+"/done", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out doneSummary
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
	}
	return resp, out
}

func TestAClusterIsNotDoneUntilTheUserMarksItDone(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	srv := cullingServer(t, vol)
	scan(t, srv)

	got := doneClusters(t, srv)
	if len(got) != 1 || got[0].Done || got[0].Rejected {
		t.Fatalf("clusters = %+v", got)
	}
}

func TestMarkingAClusterDoneWithNoPicksRejectsIt(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	vol.add("later.ARW", "2024-05-01T11:00:00Z")
	srv := cullingServer(t, vol)
	scan(t, srv)
	id := doneClusters(t, srv)[0].ID

	resp, done := markDone(t, srv, id)
	if resp.StatusCode != http.StatusOK || !done.Done || !done.Rejected {
		t.Fatalf("status = %d done = %+v", resp.StatusCode, done)
	}
	got := doneClusters(t, srv)
	if !got[0].Done || !got[0].Rejected || got[1].Done || got[1].Rejected {
		t.Fatalf("clusters = %+v", got)
	}
}

func TestMarkingAnUnknownClusterDoneIsNotFound(t *testing.T) {
	srv := cullingServer(t, newFakeVolume())
	if resp, _ := markDone(t, srv, "nope"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestADoneClusterWithPicksIsNotRejected(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	repo := culling.NewMemoryRepository()
	if err := repo.Save(context.Background(), culling.Photo{
		Path: "a.ARW", Size: int64(len("2024-05-01T10:00:00Z")), ModTime: vol.files["a.ARW"].mtime,
		CapturedAt: time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC), Picked: true,
	}); err != nil {
		t.Fatal(err)
	}
	srv := cullingServerWithRepo(t, vol, repo)
	scan(t, srv)

	_, done := markDone(t, srv, doneClusters(t, srv)[0].ID)
	if !done.Done || done.Rejected || done.PickCount != 1 {
		t.Fatalf("done = %+v", done)
	}
}

func TestANewPhotoReopensADoneClusterAndKeepsItsPicks(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	repo := culling.NewMemoryRepository()
	if err := repo.Save(context.Background(), culling.Photo{
		Path: "a.ARW", Size: int64(len("2024-05-01T10:00:00Z")), ModTime: vol.files["a.ARW"].mtime,
		CapturedAt: time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC), Picked: true,
	}); err != nil {
		t.Fatal(err)
	}
	srv := cullingServerWithRepo(t, vol, repo)
	scan(t, srv)
	id := doneClusters(t, srv)[0].ID
	markDone(t, srv, id)

	vol.add("c.ARW", "2024-05-01T10:00:02Z")
	scan(t, srv)

	got := doneClusters(t, srv)
	if len(got) != 1 || got[0].Done || got[0].Rejected || got[0].PickCount != 1 {
		t.Fatalf("clusters = %+v", got)
	}
	if again, _ := markDone(t, srv, got[0].ID); again.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", again.StatusCode)
	}
	if got := doneClusters(t, srv); !got[0].Done {
		t.Fatalf("clusters = %+v", got)
	}
}

func TestAChangedFileInADoneClusterReopensIt(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	srv := cullingServer(t, vol)
	scan(t, srv)
	markDone(t, srv, doneClusters(t, srv)[0].ID)

	vol.add("b.ARW", "2024-05-01T10:00:02Z")
	scan(t, srv)

	if got := doneClusters(t, srv); got[0].Done {
		t.Fatalf("clusters = %+v", got)
	}
}
