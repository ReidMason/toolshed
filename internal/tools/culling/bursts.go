package culling

import (
	"net/http"
	"strconv"
	"time"

	"github.com/ReidMason/toolshed/internal/adapters/http/httpx"
)

// burst numbers are 1-based chronological positions, so they shift when a Scan adds or removes Photos.
type burst struct {
	number int
	photos []Photo
}

func (b burst) cover() Photo { return b.photos[0] }

func (b burst) endedAt() time.Time { return b.photos[len(b.photos)-1].CapturedAt }

func (b burst) pickCount() int {
	n := 0
	for _, p := range b.photos {
		if p.Picked {
			n++
		}
	}
	return n
}

func (b burst) reviewed() bool {
	if b.pickCount() > 0 {
		return true
	}
	for _, p := range b.photos {
		if !p.Reviewed {
			return false
		}
	}
	return len(b.photos) > 0
}

func (t Tool) bursts(r *http.Request) ([]burst, error) {
	photos, err := t.repo.List(r.Context())
	if err != nil {
		return nil, err
	}
	groups := groupBursts(photos, t.burstGap)
	out := make([]burst, len(groups))
	for i, g := range groups {
		out[i] = burst{number: i + 1, photos: g}
	}
	return out, nil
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

func summaryOf(b burst) burstSummary {
	return burstSummary{
		Number:     b.number,
		Reviewed:   b.reviewed(),
		PhotoCount: len(b.photos),
		PickCount:  b.pickCount(),
		CoverPhoto: b.cover().Path,
		StartedAt:  b.cover().CapturedAt,
		EndedAt:    b.endedAt(),
	}
}

func detailOf(b burst) burstDetail {
	d := burstDetail{burstSummary: summaryOf(b), Photos: make([]photoView, 0, len(b.photos))}
	for _, p := range b.photos {
		d.Photos = append(d.Photos, viewOf(p))
	}
	return d
}

func (t Tool) findBurst(r *http.Request) (burst, bool, error) {
	n, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		return burst{}, false, nil
	}
	bs, err := t.bursts(r)
	if err != nil {
		return burst{}, false, err
	}
	if n < 1 || n > len(bs) {
		return burst{}, false, nil
	}
	return bs[n-1], true, nil
}

func (t Tool) handleListBursts(w http.ResponseWriter, r *http.Request) {
	bs, err := t.bursts(r)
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

func (t Tool) handleGetBurst(w http.ResponseWriter, r *http.Request) {
	b, ok, err := t.findBurst(r)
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
	t.mu.Lock()
	defer t.mu.Unlock()

	b, ok, err := t.findBurst(r)
	if err != nil {
		http.Error(w, "mark reviewed failed", http.StatusInternalServerError)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	for i := range b.photos {
		b.photos[i].Reviewed = true
		if err := t.repo.Save(r.Context(), b.photos[i]); err != nil {
			http.Error(w, "mark reviewed failed", http.StatusInternalServerError)
			return
		}
	}
	httpx.WriteJSON(w, detailOf(b))
}
