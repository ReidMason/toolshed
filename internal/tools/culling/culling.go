// Package culling is the Culling backend tool: it groups camera bursts and lets the user pick keepers.
package culling

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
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

func (t Tool) captureTime(ctx context.Context, path string) (time.Time, error) {
	f, err := t.volume.Open(ctx, path)
	if err != nil {
		return time.Time{}, err
	}
	defer func() { _ = f.Close() }()
	return t.reader.CaptureTime(f)
}

// StartScan begins a Scan in the background unless one is running, and returns its status.
func (t Tool) StartScan() ScanStatus {
	return t.job.start(func(progress func(processed, total int)) (ScanResult, error) {
		return t.scan(context.Background(), progress)
	})
}

// ScanStatus reports the progress of the background Scan.
func (t Tool) ScanStatus() ScanStatus { return t.job.current() }
