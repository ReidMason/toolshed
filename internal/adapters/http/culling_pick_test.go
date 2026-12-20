package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ReidMason/toolshed/internal/adapters/http/cullinghttp"
	"github.com/ReidMason/toolshed/internal/tools/culling"
)

type fakeSelected struct {
	files map[string]fakeFile
}

func newFakeSelected() *fakeSelected { return &fakeSelected{files: map[string]fakeFile{}} }

func (s *fakeSelected) Put(_ context.Context, path string, src io.Reader, mtime time.Time) error {
	if _, ok := s.files[path]; ok {
		return os.ErrExist
	}
	b, err := io.ReadAll(src)
	if err != nil {
		return err
	}
	s.files[path] = fakeFile{content: string(b), mtime: mtime}
	return nil
}

func (s *fakeSelected) Remove(_ context.Context, path string) error {
	if _, ok := s.files[path]; !ok {
		return os.ErrNotExist
	}
	delete(s.files, path)
	return nil
}

func (s *fakeSelected) Exists(_ context.Context, path string) (bool, error) {
	_, ok := s.files[path]
	return ok, nil
}

func (s *fakeSelected) paths() []string {
	var out []string
	for p := range s.files {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

type pickedPhoto struct {
	Path   string `json:"path"`
	Picked bool   `json:"picked"`
}

func pickServer(t *testing.T, vol *fakeVolume, sel *fakeSelected) *httptest.Server {
	t.Helper()
	tool, err := culling.New(t.TempDir(), culling.WithVolume(vol), culling.WithRawReader(fakeRawReader{}), culling.WithSelected(sel))
	if err != nil {
		t.Fatal(err)
	}
	return newTestServer(t, testAssets, cullinghttp.New(tool))
}

func pickReq(t *testing.T, srv *httptest.Server, method, path string) (int, pickedPhoto) {
	t.Helper()
	var body io.Reader
	target := srv.URL + "/api/culling/picks"
	if method == http.MethodDelete {
		target += "?path=" + url.QueryEscape(path)
	} else {
		body = bytes.NewReader([]byte(`{"path":` + mustJSON(path) + `}`))
	}
	req, err := http.NewRequest(method, target, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out pickedPhoto
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func mustJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func pickedInBursts(t *testing.T, srv *httptest.Server) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, b := range bursts(t, srv) {
		for _, p := range burstDetailOf(t, srv, b.Number).Photos {
			out[p.Path] = p.Picked
		}
	}
	return out
}

func TestPickCopiesTheOriginalUnderItsCaptureDateWithItsMtimeAndUnpickRemovesOnlyTheCopy(t *testing.T) {
	vol := newFakeVolume()
	vol.add("trip/DSC0001.ARW", "2024-05-01T10:00:00Z")
	vol.add("trip/DSC0002.ARW", "2024-05-01T10:00:01Z")
	sel := newFakeSelected()
	srv := pickServer(t, vol, sel)
	scan(t, srv)

	if status, p := pickReq(t, srv, http.MethodPost, "trip/DSC0001.ARW"); status != http.StatusOK || !p.Picked {
		t.Fatalf("pick = %d %+v", status, p)
	}
	got, ok := sel.files["2024-05-01/DSC0001.ARW"]
	if !ok || len(sel.files) != 1 {
		t.Fatalf("selected = %v", sel.paths())
	}
	if got.content != "2024-05-01T10:00:00Z" || !got.mtime.Equal(vol.files["trip/DSC0001.ARW"].mtime) {
		t.Fatalf("copy = %+v", got)
	}
	if picked := pickedInBursts(t, srv); !picked["trip/DSC0001.ARW"] || picked["trip/DSC0002.ARW"] {
		t.Fatalf("picked = %v", picked)
	}

	if status, p := pickReq(t, srv, http.MethodDelete, "trip/DSC0001.ARW"); status != http.StatusOK || p.Picked {
		t.Fatalf("unpick = %d %+v", status, p)
	}
	if len(sel.files) != 0 || len(vol.files) != 2 {
		t.Fatalf("selected = %v incoming = %d", sel.paths(), len(vol.files))
	}
	if picked := pickedInBursts(t, srv); picked["trip/DSC0001.ARW"] {
		t.Fatalf("picked = %v", picked)
	}
}

func TestPickingTwiceCopiesOnce(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	sel := newFakeSelected()
	srv := pickServer(t, vol, sel)
	scan(t, srv)

	pickReq(t, srv, http.MethodPost, "a.ARW")
	if status, _ := pickReq(t, srv, http.MethodPost, "a.ARW"); status != http.StatusOK || len(sel.files) != 1 {
		t.Fatalf("status = %d selected = %v", status, sel.paths())
	}
}

func TestPickingAnUnknownPhotoIsNotFound(t *testing.T) {
	srv := pickServer(t, newFakeVolume(), newFakeSelected())
	if status, _ := pickReq(t, srv, http.MethodPost, "nope.ARW"); status != http.StatusNotFound {
		t.Fatalf("pick status = %d", status)
	}
	if status, _ := pickReq(t, srv, http.MethodDelete, "nope.ARW"); status != http.StatusNotFound {
		t.Fatalf("unpick status = %d", status)
	}
}

func TestPickAndUnpickMoveARawAndItsJpegTogether(t *testing.T) {
	vol := newFakeVolume()
	vol.add("DSC0001.ARW", "2024-05-01T10:00:00Z")
	vol.add("DSC0001.JPG", "2024-05-01T10:00:00Z")
	sel := newFakeSelected()
	srv := pickServer(t, vol, sel)
	scan(t, srv)

	pickReq(t, srv, http.MethodPost, "DSC0001.ARW")
	want := []string{"2024-05-01/DSC0001.ARW", "2024-05-01/DSC0001.JPG"}
	if !slices.Equal(sel.paths(), want) {
		t.Fatalf("selected = %v", sel.paths())
	}
	if !sel.files[want[1]].mtime.Equal(vol.files["DSC0001.JPG"].mtime) {
		t.Fatalf("jpeg mtime = %v", sel.files[want[1]].mtime)
	}
	pickReq(t, srv, http.MethodDelete, "DSC0001.ARW")
	if len(sel.files) != 0 {
		t.Fatalf("selected = %v", sel.paths())
	}
}

func TestANameClashGetsANumericSuffixAndNothingIsOverwritten(t *testing.T) {
	vol := newFakeVolume()
	vol.add("card1/DSC0001.ARW", "2024-05-01T10:00:00Z")
	vol.add("card2/DSC0001.ARW", "2024-05-01T10:00:30Z")
	vol.add("card3/DSC0001.ARW", "2024-05-01T10:01:00Z")
	sel := newFakeSelected()
	sel.files["2024-05-01/DSC0001.ARW"] = fakeFile{content: "pre-existing"}
	srv := pickServer(t, vol, sel)
	scan(t, srv)

	for _, p := range []string{"card1/DSC0001.ARW", "card2/DSC0001.ARW", "card3/DSC0001.ARW"} {
		pickReq(t, srv, http.MethodPost, p)
	}
	want := []string{"2024-05-01/DSC0001-1.ARW", "2024-05-01/DSC0001-2.ARW", "2024-05-01/DSC0001-3.ARW", "2024-05-01/DSC0001.ARW"}
	if !slices.Equal(sel.paths(), want) {
		t.Fatalf("selected = %v", sel.paths())
	}
	if sel.files["2024-05-01/DSC0001.ARW"].content != "pre-existing" {
		t.Fatal("existing file overwritten")
	}

	pickReq(t, srv, http.MethodDelete, "card2/DSC0001.ARW")
	if _, ok := sel.files["2024-05-01/DSC0001-2.ARW"]; ok || len(sel.files) != 3 {
		t.Fatalf("selected = %v", sel.paths())
	}
	if !strings.HasPrefix(sel.files["2024-05-01/DSC0001-1.ARW"].content, "2024-05-01T10:00:00") {
		t.Fatal("wrong copy removed")
	}
}

func TestUnpickingLeavesAMarkedBurstReviewedButClearsAnUnmarkedOne(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T12:00:00Z")
	srv := pickServer(t, vol, newFakeSelected())
	scan(t, srv)
	pickReq(t, srv, http.MethodPost, "a.ARW")
	pickReq(t, srv, http.MethodPost, "b.ARW")
	markReviewed(t, srv, 1)
	if got := bursts(t, srv); !got[0].Reviewed || !got[1].Reviewed {
		t.Fatalf("bursts = %+v", got)
	}

	pickReq(t, srv, http.MethodDelete, "a.ARW")
	pickReq(t, srv, http.MethodDelete, "b.ARW")
	if got := bursts(t, srv); !got[0].Reviewed || got[1].Reviewed {
		t.Fatalf("bursts = %+v", got)
	}
}
