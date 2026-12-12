// Package culling is the Culling backend tool: it groups camera bursts and lets the user pick keepers.
package culling

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/ReidMason/toolshed/internal/httpx"
)

// DefaultBurstGap is the largest capture-time gap between neighbouring Photos in one Burst.
const DefaultBurstGap = 2 * time.Second

// Defaults for grouping Bursts into Clusters.
const (
	DefaultMergeWindow      = 10 * time.Second
	DefaultSimilarityCutoff = 12
)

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
	// mergeWindow is the longest pause between Bursts that can still merge into one Cluster.
	mergeWindow time.Duration
	// similarityCutoff is the most signature bits two Bursts may differ by and still merge.
	similarityCutoff int
	signer           Signer
	// mu serialises every list-modify-save of a Photo: scan, pick, unpick and done.
	mu       *sync.Mutex
	selected Selected
}

// Option overrides a default adapter or threshold.
type Option func(*Tool)

// WithVolume replaces the on-disk Incoming directory.
func WithVolume(v Volume) Option { return func(t *Tool) { t.volume = v } }

// WithRawReader replaces the EXIF capture-time reader.
func WithRawReader(r RawReader) Option { return func(t *Tool) { t.reader = r } }

// WithRepository replaces the in-memory Photo repository.
func WithRepository(r Repository) Option { return func(t *Tool) { t.repo = r } }

// WithBurstGap overrides DefaultBurstGap.
func WithBurstGap(d time.Duration) Option { return func(t *Tool) { t.burstGap = d } }

// WithMergeWindow overrides DefaultMergeWindow.
func WithMergeWindow(d time.Duration) Option { return func(t *Tool) { t.mergeWindow = d } }

// WithSimilarityCutoff overrides DefaultSimilarityCutoff, in differing signature bits out of SignatureBits.
func WithSimilarityCutoff(bits int) Option { return func(t *Tool) { t.similarityCutoff = bits } }

// New prepares the Culling subdirectories under dataDir and builds the tool.
func New(dataDir string, opts ...Option) (Tool, error) {
	root := filepath.Join(dataDir, "culling")
	for _, sub := range []string{"incoming", "selected", "cache"} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {
			return Tool{}, fmt.Errorf("create culling directory: %w", err)
		}
	}
	t := Tool{
		root:             root,
		volume:           NewDirectoryVolume(filepath.Join(root, "incoming")),
		reader:           ExifReader{},
		previews:         EmbeddedPreviewReader{},
		repo:             NewMemoryRepository(),
		burstGap:         DefaultBurstGap,
		mergeWindow:      DefaultMergeWindow,
		similarityCutoff: DefaultSimilarityCutoff,
		signer:           PerceptualSigner{},
		mu:               &sync.Mutex{},
		selected:         NewDirectorySelected(filepath.Join(root, "selected")),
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
	mux.HandleFunc("POST /scan", t.handleScan)
	mux.HandleFunc("GET /clusters", t.handleListClusters)
	mux.HandleFunc("GET /clusters/{id}", t.handleGetCluster)
	mux.HandleFunc("POST /clusters/{id}/done", t.handleMarkDone)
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

// cluster is one or more neighbouring Bursts that look alike; photos is them flattened in capture order.
type cluster struct {
	id     string
	photos []Photo
	bursts [][]Photo
}

func clusterID(first Photo) string {
	sum := sha256.Sum256([]byte(first.Path))
	return hex.EncodeToString(sum[:8])
}

func (t Tool) clusters(ctx context.Context) ([]cluster, error) {
	photos, err := t.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	bursts := groupBursts(photos, t.burstGap)
	merged := mergeBursts(bursts, t.mergeWindow, t.similarityCutoff)
	out := make([]cluster, 0, len(merged))
	for _, bs := range merged {
		flat := slices.Concat(bs...)
		out = append(out, cluster{id: clusterID(flat[0]), photos: flat, bursts: bs})
	}
	return out, nil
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

type clusterSummary struct {
	ID         string    `json:"id"`
	PhotoCount int       `json:"photoCount"`
	FirstPhoto string    `json:"firstPhoto"`
	StartedAt  time.Time `json:"startedAt"`
	EndedAt    time.Time `json:"endedAt"`
	Done       bool      `json:"done"`
	Rejected   bool      `json:"rejected"`
	PickCount  int       `json:"pickCount"`
}

type detailPhoto struct {
	photoView
	Burst int `json:"burst"`
}

type clusterDetail struct {
	clusterSummary
	Photos []detailPhoto `json:"photos"`
}

func summaryOf(c cluster) clusterSummary {
	return clusterSummary{
		ID:         c.id,
		PhotoCount: len(c.photos),
		FirstPhoto: c.photos[0].Path,
		StartedAt:  c.photos[0].CapturedAt,
		EndedAt:    c.photos[len(c.photos)-1].CapturedAt,
		Done:       c.done(),
		Rejected:   c.rejected(),
		PickCount:  c.pickCount(),
	}
}

func (t Tool) handleScan(w http.ResponseWriter, r *http.Request) {
	res, err := t.scan(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "culling scan", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "scan failed"})
		return
	}
	httpx.WriteJSON(w, res)
}

func (t Tool) handleListClusters(w http.ResponseWriter, r *http.Request) {
	cs, err := t.clusters(r.Context())
	if err != nil {
		http.Error(w, "list clusters failed", http.StatusInternalServerError)
		return
	}
	out := make([]clusterSummary, 0, len(cs))
	for _, c := range cs {
		out = append(out, summaryOf(c))
	}
	httpx.WriteJSON(w, map[string]any{"clusters": out})
}

func (t Tool) handleGetCluster(w http.ResponseWriter, r *http.Request) {
	cs, err := t.clusters(r.Context())
	if err != nil {
		http.Error(w, "get cluster failed", http.StatusInternalServerError)
		return
	}
	for _, c := range cs {
		if c.id != r.PathValue("id") {
			continue
		}
		httpx.WriteJSON(w, detailOf(c))
		return
	}
	http.NotFound(w, r)
}

func detailOf(c cluster) clusterDetail {
	d := clusterDetail{clusterSummary: summaryOf(c), Photos: make([]detailPhoto, 0, len(c.photos))}
	for i, b := range c.bursts {
		for _, p := range b {
			d.Photos = append(d.Photos, detailPhoto{photoView: viewOf(p), Burst: i})
		}
	}
	return d
}
