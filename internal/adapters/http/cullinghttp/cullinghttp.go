// Package cullinghttp mounts the Culling tool's HTTP handlers.
package cullinghttp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/ReidMason/toolshed/internal/adapters/http/httpx"
	"github.com/ReidMason/toolshed/internal/tools/culling"
)

// Tool serves a culling.Tool over HTTP.
type Tool struct {
	culling culling.Tool
}

// New wraps the Culling tool in its HTTP handlers.
func New(c culling.Tool) Tool { return Tool{culling: c} }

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
	mux.HandleFunc("GET /photos/preview", t.servePhotoImage(culling.ImagePreview))
	mux.HandleFunc("GET /photos/thumbnail", t.servePhotoImage(culling.ImageThumbnail))
}

type photoView struct {
	Path       string    `json:"path"`
	Companion  string    `json:"companion,omitempty"`
	CapturedAt time.Time `json:"capturedAt"`
	Picked     bool      `json:"picked"`
}

func viewOf(p culling.Photo) photoView {
	return photoView{Path: p.Path, Companion: p.Companion, CapturedAt: p.CapturedAt, Picked: p.Picked}
}

type burstSummary struct {
	Number     int       `json:"number"`
	Reviewed   bool      `json:"reviewed"`
	PhotoCount int       `json:"photoCount"`
	PickCount  int       `json:"pickCount"`
	CoverPhoto string    `json:"coverPhoto"`
	StartedAt  time.Time `json:"startedAt"`
	EndedAt    time.Time `json:"endedAt"`
}

type burstDetail struct {
	burstSummary
	Photos []photoView `json:"photos"`
}

func summaryOf(b culling.Burst) burstSummary {
	return burstSummary{
		Number:     b.Number,
		Reviewed:   b.Reviewed(),
		PhotoCount: len(b.Photos),
		PickCount:  b.PickCount(),
		CoverPhoto: b.Cover().Path,
		StartedAt:  b.Cover().CapturedAt,
		EndedAt:    b.EndedAt(),
	}
}

func detailOf(b culling.Burst) burstDetail {
	d := burstDetail{burstSummary: summaryOf(b), Photos: make([]photoView, 0, len(b.Photos))}
	for _, p := range b.Photos {
		d.Photos = append(d.Photos, viewOf(p))
	}
	return d
}

func (t Tool) handleStartScan(w http.ResponseWriter, _ *http.Request) {
	status := t.culling.StartScan()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(status)
}

func (t Tool) handleScanStatus(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, t.culling.ScanStatus())
}

func (t Tool) handleListBursts(w http.ResponseWriter, r *http.Request) {
	bs, err := t.culling.Bursts(r.Context())
	if err != nil {
		http.Error(w, "list bursts failed", http.StatusInternalServerError)
		return
	}
	out := make([]burstSummary, 0, len(bs))
	for _, b := range bs {
		out = append(out, summaryOf(b))
	}
	httpx.WriteJSON(w, map[string]any{"bursts": out})
}

func findBurst(r *http.Request, find func(context.Context, int) (culling.Burst, bool, error)) (culling.Burst, bool, error) {
	n, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		return culling.Burst{}, false, nil
	}
	return find(r.Context(), n)
}

func (t Tool) handleGetBurst(w http.ResponseWriter, r *http.Request) {
	b, ok, err := findBurst(r, t.culling.Burst)
	switch {
	case err != nil:
		http.Error(w, "get burst failed", http.StatusInternalServerError)
	case !ok:
		http.NotFound(w, r)
	default:
		httpx.WriteJSON(w, detailOf(b))
	}
}

func (t Tool) handleMarkReviewed(w http.ResponseWriter, r *http.Request) {
	b, ok, err := findBurst(r, t.culling.MarkReviewed)
	switch {
	case err != nil:
		http.Error(w, "mark reviewed failed", http.StatusInternalServerError)
	case !ok:
		http.NotFound(w, r)
	default:
		httpx.WriteJSON(w, detailOf(b))
	}
}

func respondPhoto(w http.ResponseWriter, p culling.Photo, err error) {
	switch {
	case errors.Is(err, culling.ErrPhotoNotFound):
		http.Error(w, "photo not found", http.StatusNotFound)
	case err != nil:
		http.Error(w, "pick failed", http.StatusInternalServerError)
	default:
		httpx.WriteJSON(w, viewOf(p))
	}
}

func (t Tool) handlePick(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	p, err := t.culling.Pick(r.Context(), body.Path)
	respondPhoto(w, p, err)
}

func (t Tool) handleUnpick(w http.ResponseWriter, r *http.Request) {
	p, err := t.culling.Unpick(r.Context(), r.URL.Query().Get("path"))
	respondPhoto(w, p, err)
}

func (t Tool) servePhotoImage(kind culling.ImageKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, modTime, err := t.culling.PhotoImage(r.Context(), r.URL.Query().Get("path"), kind)
		var noPreview culling.NoPreviewError
		switch {
		case errors.Is(err, culling.ErrPhotoNotFound), errors.Is(err, culling.ErrImageMissing):
			http.NotFound(w, r)
			return
		case errors.As(err, &noPreview):
			http.Error(w, fmt.Sprintf("no preview: %v", err), http.StatusNotFound)
			return
		case err != nil:
			http.Error(w, "find photo failed", http.StatusInternalServerError)
			return
		}
		defer func() { _ = f.Close() }()
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, string(kind), modTime, f)
	}
}
