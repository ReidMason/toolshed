// Package culling is the Culling backend tool: it groups camera bursts and lets the user pick keepers.
package culling

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/ReidMason/toolshed/internal/adapters/http/httpx"
)

const defaultScanWorkers = 4

// DefaultBurstGap is the largest capture-time gap between neighbouring Photos in one Burst.
const DefaultBurstGap = 2 * time.Second

// RawReader reads a Photo's capture time from its file contents.
type RawReader interface {
	CaptureTime(r io.Reader) (time.Time, error)
}

// Tool is the Culling backend tool.
type Tool struct {
	root     string
	volume   Volume
	reader   RawReader
	previews PreviewReader
	repo     Repository
	burstGap time.Duration
	// mu serialises every list-modify-save of a Photo: scan, pick, unpick and marking reviewed.
	mu          *sync.Mutex
	selected    Selected
	job         *scanJob
	scanWorkers int
}

// Option overrides a default adapter or threshold.
type Option func(*Tool)

// WithVolume replaces the on-disk Incoming directory.
func WithVolume(v Volume) Option { return func(t *Tool) { t.volume = v } }

// WithRawReader replaces the EXIF capture-time reader.
func WithRawReader(r RawReader) Option { return func(t *Tool) { t.reader = r } }

// WithRepository replaces the in-memory Photo repository.
func WithRepository(r Repository) Option { return func(t *Tool) { t.repo = r } }

// WithScanWorkers overrides how many Photos a Scan prepares at once.
func WithScanWorkers(n int) Option { return func(t *Tool) { t.scanWorkers = max(1, n) } }

// WithBurstGap overrides DefaultBurstGap.
func WithBurstGap(d time.Duration) Option { return func(t *Tool) { t.burstGap = d } }

// New prepares the Culling subdirectories under dataDir and builds the tool.
func New(dataDir string, opts ...Option) (Tool, error) {
	root := filepath.Join(dataDir, "culling")
	for _, sub := range []string{"incoming", "selected", "cache"} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {
			return Tool{}, fmt.Errorf("create culling directory: %w", err)
		}
	}
	t := Tool{
		root:     root,
		volume:   NewDirectoryVolume(filepath.Join(root, "incoming")),
		reader:   ExifReader{},
		previews: EmbeddedPreviewReader{},
		repo:     NewMemoryRepository(),
		burstGap: DefaultBurstGap,
		mu:       &sync.Mutex{},
		selected: NewDirectorySelected(filepath.Join(root, "selected")),
		job:      &scanJob{status: ScanStatus{State: ScanIdle}},

		scanWorkers: min(runtime.GOMAXPROCS(0), defaultScanWorkers),
	}
	for _, o := range opts {
		o(&t)
	}
	return t, nil
}

// ID is the URL segment the tool is mounted under.
func (Tool) ID() string { return "culling" }

// Register adds the tool's routes to its own mux.
func (t Tool) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /scan", t.handleStartScan)
	mux.HandleFunc("GET /scan", t.handleScanStatus)
	mux.HandleFunc("GET /bursts", t.handleListBursts)
	mux.HandleFunc("GET /bursts/{number}", t.handleGetBurst)
	mux.HandleFunc("POST /bursts/{number}/reviewed", t.handleMarkReviewed)
	mux.HandleFunc("POST /picks", t.handlePick)
	mux.HandleFunc("DELETE /picks", t.handleUnpick)
	mux.HandleFunc("GET /photos/preview", t.servePhotoImage(previewFile))
	mux.HandleFunc("GET /photos/thumbnail", t.servePhotoImage(thumbFile))
}

func (t Tool) captureTime(ctx context.Context, path string) (time.Time, error) {
	f, err := t.volume.Open(ctx, path)
	if err != nil {
		return time.Time{}, err
	}
	defer func() { _ = f.Close() }()
	return t.reader.CaptureTime(f)
}

type photoView struct {
	Path       string    `json:"path"`
	Companion  string    `json:"companion,omitempty"`
	CapturedAt time.Time `json:"capturedAt"`
	Picked     bool      `json:"picked"`
}

func viewOf(p Photo) photoView {
	return photoView{Path: p.Path, Companion: p.Companion, CapturedAt: p.CapturedAt, Picked: p.Picked}
}

func (t Tool) handleStartScan(w http.ResponseWriter, _ *http.Request) {
	status := t.job.start(func(progress func(processed, total int)) (ScanResult, error) {
		return t.scan(context.Background(), progress)
	})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(status)
}

func (t Tool) handleScanStatus(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, t.job.current())
}
