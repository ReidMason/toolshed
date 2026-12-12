package server_test

import (
	"net/http"
	"testing"
)

func TestRescanDoesNotReadUnchangedFiles(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:01Z")
	srv := cullingServer(t, vol)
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
	markDone(t, srv, clusters(t, srv)[0].ID)

	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	if res := scan(t, srv); res.Changed != 1 {
		t.Fatalf("scan = %+v", res)
	}
	if c := doneClusters(t, srv)[0]; c.Done || pickedInCluster(t, srv)["a.ARW"] {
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
	markDone(t, srv, clusters(t, srv)[0].ID)

	delete(sel.files, "2024-05-01/a.JPG")
	scan(t, srv)
	picked := pickedInCluster(t, srv)
	if picked["a.ARW"] || !picked["b.ARW"] {
		t.Fatalf("picked = %v", picked)
	}
	if !doneClusters(t, srv)[0].Done {
		t.Fatal("un-pick must leave the cluster done")
	}
}
