package server_test

import (
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ReidMason/toolshed/internal/adapters/http/cullinghttp"
	"github.com/ReidMason/toolshed/internal/tools/culling"
)

type gatedRawReader struct {
	release chan struct{}
	started chan struct{}
	once    sync.Once
}

func (g *gatedRawReader) CaptureTime(r io.Reader) (time.Time, error) {
	g.once.Do(func() { close(g.started) })
	<-g.release
	return fakeRawReader{}.CaptureTime(r)
}

func TestScanRunsInTheBackgroundAndReportsItsResultWhenDone(t *testing.T) {
	vol := newFakeVolume()
	vol.add("a.ARW", "2024-05-01T10:00:00Z")
	vol.add("b.ARW", "2024-05-01T10:00:10Z")
	gate := &gatedRawReader{release: make(chan struct{}), started: make(chan struct{})}
	tool, err := culling.New(t.TempDir(), culling.WithVolume(vol), culling.WithRawReader(gate))
	if err != nil {
		t.Fatal(err)
	}
	srv := newTestServer(t, testAssets, cullinghttp.New(tool))

	if st := scanStatusOf(t, srv); st.State != "idle" {
		t.Fatalf("before any scan: %+v", st)
	}
	if st := startScan(t, srv); st.State != "running" {
		t.Fatalf("after start: %+v", st)
	}
	<-gate.started
	st := scanStatusOf(t, srv)
	if st.State != "running" || st.Total != 2 || st.Result != nil {
		t.Fatalf("while running: %+v", st)
	}
	if again := startScan(t, srv); again.State != "running" {
		t.Fatalf("second start: %+v", again)
	}

	close(gate.release)
	done := waitForScan(t, srv)

	if done.State != "done" || done.Processed != 2 || done.Result == nil || done.Result.Added != 2 {
		t.Fatalf("done: %+v", done)
	}
	if vol.lists != 1 {
		t.Fatalf("volume listed %d times, want one scan", vol.lists)
	}
}

type rendezvousPreviewReader struct {
	jpeg     []byte
	want     int32
	inflight atomic.Int32
	peak     atomic.Int32
}

func (p *rendezvousPreviewReader) Preview(io.Reader) ([]byte, error) {
	now := p.inflight.Add(1)
	defer p.inflight.Add(-1)
	for {
		peak := p.peak.Load()
		if now <= peak || p.peak.CompareAndSwap(peak, now) {
			break
		}
	}
	deadline := time.Now().Add(2 * time.Second)
	for p.inflight.Load() < p.want && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	return p.jpeg, nil
}

func TestScanPreparesSeveralPhotosAtOnce(t *testing.T) {
	vol := newFakeVolume()
	for _, name := range []string{"a.ARW", "b.ARW", "c.ARW"} {
		vol.add(name, "2024-05-01T10:00:00Z")
	}
	previews := &rendezvousPreviewReader{jpeg: solidJPEG(t, 640, 400), want: 3}
	tool, err := culling.New(t.TempDir(), culling.WithVolume(vol), culling.WithRawReader(fakeRawReader{}),
		culling.WithPreviewReader(previews), culling.WithScanWorkers(3))
	if err != nil {
		t.Fatal(err)
	}
	srv := newTestServer(t, testAssets, cullinghttp.New(tool))

	if res := scan(t, srv); res.Added != 3 {
		t.Fatalf("scan = %+v", res)
	}

	if previews.peak.Load() < 3 {
		t.Fatalf("at most %d previews built at once, want 3", previews.peak.Load())
	}
}
