package server_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ReidMason/toolshed/internal/tools/culling"
)

// tonedReader reads files written as "<RFC3339 capture time>|<tone>" and previews them as a JPEG whose width is the tone.
type tonedReader struct{}

func (tonedReader) CaptureTime(r io.Reader) (time.Time, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return time.Time{}, err
	}
	stamp, _, _ := strings.Cut(string(b), "|")
	return time.Parse(time.RFC3339, stamp)
}

func (tonedReader) Preview(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	_, tone, _ := strings.Cut(string(b), "|")
	w, err := strconv.Atoi(tone)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, w, 4)), nil); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// toneSigner signs a preview by its width: the signature distance between two previews is the difference of their widths.
type toneSigner struct{}

func (toneSigner) Signature(data []byte) ([]byte, error) {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var v uint64
	for i := range cfg.Width {
		v |= 1 << i
	}
	out := make([]byte, 8)
	for i := range out {
		out[i] = byte(v >> (8 * (7 - i)))
	}
	return out, nil
}

type failingSigner struct{}

func (failingSigner) Signature([]byte) ([]byte, error) { return nil, errors.New("no signature") }

func (v *fakeVolume) addToned(path string, offset time.Duration, tone int) {
	at := time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC).Add(offset)
	v.add(path, at.Format(time.RFC3339)+"|"+strconv.Itoa(tone))
}

func mergeServer(t *testing.T, vol *fakeVolume, repo culling.Repository, opts ...culling.Option) *httptest.Server {
	t.Helper()
	return mergeServerIn(t, t.TempDir(), vol, repo, opts...)
}

func mergeServerIn(t *testing.T, dataDir string, vol *fakeVolume, repo culling.Repository, opts ...culling.Option) *httptest.Server {
	t.Helper()
	opts = append([]culling.Option{
		culling.WithVolume(vol), culling.WithRawReader(tonedReader{}), culling.WithPreviewReader(tonedReader{}),
		culling.WithSigner(toneSigner{}), culling.WithRepository(repo),
	}, opts...)
	tool, err := culling.New(dataDir, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return newTestServer(t, testAssets, tool)
}

func twoRuns(pause time.Duration, toneA, toneB int) *fakeVolume {
	vol := newFakeVolume()
	vol.addToned("a1.ARW", 0, toneA)
	vol.addToned("a2.ARW", time.Second, toneA)
	vol.addToned("b1.ARW", time.Second+pause, toneB)
	vol.addToned("b2.ARW", 2*time.Second+pause, toneB)
	return vol
}

func clusterSizes(cs []clusterSummary) []int {
	out := []int{}
	for _, c := range cs {
		out = append(out, c.PhotoCount)
	}
	return out
}

func TestTwoQuickRunsWithAShortPauseAndSimilarContentFormOneCluster(t *testing.T) {
	srv := mergeServer(t, twoRuns(6*time.Second, 20, 23), culling.NewMemoryRepository())
	scan(t, srv)

	got := clusters(t, srv)
	if len(got) != 1 || got[0].PhotoCount != 4 {
		t.Fatalf("clusters = %+v", got)
	}
}

func TestRunsThatLookDifferentStayInSeparateClusters(t *testing.T) {
	srv := mergeServer(t, twoRuns(6*time.Second, 20, 50), culling.NewMemoryRepository())
	scan(t, srv)

	if got := clusterSizes(clusters(t, srv)); len(got) != 2 {
		t.Fatalf("cluster sizes = %v", got)
	}
}

func TestSimilarRunsSeparatedByALongPauseStayInSeparateClusters(t *testing.T) {
	srv := mergeServer(t, twoRuns(5*time.Minute, 20, 20), culling.NewMemoryRepository())
	scan(t, srv)

	if got := clusterSizes(clusters(t, srv)); len(got) != 2 {
		t.Fatalf("cluster sizes = %v", got)
	}
}

func TestMergeWindowAndSimilarityCutoffAreConfigurable(t *testing.T) {
	loose := mergeServer(t, twoRuns(30*time.Second, 20, 50), culling.NewMemoryRepository(),
		culling.WithMergeWindow(time.Minute), culling.WithSimilarityCutoff(40))
	scan(t, loose)
	if got := clusterSizes(clusters(t, loose)); len(got) != 1 {
		t.Fatalf("loose cluster sizes = %v", got)
	}

	strict := mergeServer(t, twoRuns(6*time.Second, 20, 23), culling.NewMemoryRepository(), culling.WithSimilarityCutoff(2))
	scan(t, strict)
	if got := clusterSizes(clusters(t, strict)); len(got) != 2 {
		t.Fatalf("strict cluster sizes = %v", got)
	}
}

func TestBurstGapIsConfigurable(t *testing.T) {
	vol := newFakeVolume()
	vol.addToned("a.ARW", 0, 20)
	vol.addToned("b.ARW", 5*time.Second, 20)
	srv := mergeServer(t, vol, culling.NewMemoryRepository(), culling.WithBurstGap(6*time.Second))
	scan(t, srv)

	if got := clusterSizes(clusters(t, srv)); len(got) != 1 {
		t.Fatalf("cluster sizes = %v", got)
	}
}

func TestAMergedClusterNumbersItsBurstsSoDividersCanBeDrawn(t *testing.T) {
	srv := mergeServer(t, twoRuns(6*time.Second, 20, 21), culling.NewMemoryRepository())
	scan(t, srv)

	_, body := get(t, srv, "/api/culling/clusters/"+clusters(t, srv)[0].ID)
	var detail struct {
		Photos []struct {
			Path  string `json:"path"`
			Burst int    `json:"burst"`
		} `json:"photos"`
	}
	if err := json.Unmarshal([]byte(body), &detail); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range detail.Photos {
		got = append(got, p.Path+":"+strconv.Itoa(p.Burst))
	}
	if want := "a1.ARW:0 a2.ARW:0 b1.ARW:1 b2.ARW:1"; strings.Join(got, " ") != want {
		t.Fatalf("photos = %v, want %s", got, want)
	}
}

func TestRescanSignsPhotosScannedBeforeSignaturesExisted(t *testing.T) {
	vol := twoRuns(6*time.Second, 20, 21)
	repo := culling.NewMemoryRepository()
	dir := t.TempDir()
	unsigned := mergeServerIn(t, dir, vol, repo, culling.WithSigner(failingSigner{}))
	scan(t, unsigned)
	if got := clusterSizes(clusters(t, unsigned)); len(got) != 2 {
		t.Fatalf("unsigned cluster sizes = %v", got)
	}

	signed := mergeServerIn(t, dir, vol, repo)
	if res := scan(t, signed); res.Unchanged != 4 {
		t.Fatalf("rescan = %+v", res)
	}
	if got := clusterSizes(clusters(t, signed)); len(got) != 1 {
		t.Fatalf("signed cluster sizes = %v", got)
	}
}
