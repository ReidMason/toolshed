package culling

import (
	"net/http"

	"github.com/ReidMason/toolshed/internal/httpx"
)

// done reports whether every Photo in the Cluster is reviewed; a new Photo is unreviewed, so it reopens the Cluster.
func (c cluster) done() bool {
	for _, p := range c.photos {
		if !p.Reviewed {
			return false
		}
	}
	return len(c.photos) > 0
}

func (c cluster) pickCount() int {
	n := 0
	for _, p := range c.photos {
		if p.Picked {
			n++
		}
	}
	return n
}

// rejected is a Done Cluster with no Picks.
func (c cluster) rejected() bool { return c.done() && c.pickCount() == 0 }

func (t Tool) handleMarkDone(w http.ResponseWriter, r *http.Request) {
	t.scanMu.Lock()
	defer t.scanMu.Unlock()

	cs, err := t.clusters(r.Context())
	if err != nil {
		http.Error(w, "mark done failed", http.StatusInternalServerError)
		return
	}
	for _, c := range cs {
		if c.id != r.PathValue("id") {
			continue
		}
		for i := range c.photos {
			c.photos[i].Reviewed = true
			if err := t.repo.Save(r.Context(), c.photos[i]); err != nil {
				http.Error(w, "mark done failed", http.StatusInternalServerError)
				return
			}
		}
		httpx.WriteJSON(w, detailOf(c))
		return
	}
	http.NotFound(w, r)
}
