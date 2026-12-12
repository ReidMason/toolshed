package culling

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/ReidMason/toolshed/internal/httpx"
)

var errPhotoNotFound = errors.New("photo not found")

// WithSelected replaces the on-disk Selected directory.
func WithSelected(s Selected) Option { return func(t *Tool) { t.selected = s } }

func (t Tool) findPhoto(ctx context.Context, photoPath string) (Photo, error) {
	photos, err := t.repo.List(ctx)
	if err != nil {
		return Photo{}, err
	}
	for _, p := range photos {
		if p.Path == photoPath {
			return p, nil
		}
	}
	return Photo{}, errPhotoNotFound
}

// putUnique copies an Incoming file into Selected, suffixing the name on a clash, and returns the path used.
func (t Tool) putUnique(ctx context.Context, src string, mtime time.Time, dir string) (string, error) {
	name := path.Base(src)
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for n := 0; ; n++ {
		candidate := dir + "/" + name
		if n > 0 {
			candidate = fmt.Sprintf("%s/%s-%d%s", dir, stem, n, ext)
		}
		f, err := t.volume.Open(ctx, src)
		if err != nil {
			return "", err
		}
		err = t.selected.Put(ctx, candidate, f, mtime)
		_ = f.Close()
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return candidate, err
	}
}

func (t Tool) pick(ctx context.Context, photoPath string) (Photo, error) {
	t.pickMu.Lock()
	defer t.pickMu.Unlock()
	p, err := t.findPhoto(ctx, photoPath)
	if err != nil || p.Picked {
		return p, err
	}
	dir := p.CapturedAt.Format("2006-01-02")
	sources := []struct {
		path  string
		mtime time.Time
	}{{p.Path, p.ModTime}}
	if p.Companion != "" {
		sources = append(sources, struct {
			path  string
			mtime time.Time
		}{p.Companion, p.CompanionModTime})
	}
	for _, s := range sources {
		copied, err := t.putUnique(ctx, s.path, s.mtime, dir)
		if err != nil {
			t.removeCopies(ctx, p.Picks)
			return Photo{}, err
		}
		p.Picks = append(p.Picks, copied)
	}
	p.Picked = true
	return p, t.repo.Save(ctx, p)
}

func (t Tool) removeCopies(ctx context.Context, copies []string) {
	for _, c := range copies {
		_ = t.selected.Remove(ctx, c)
	}
}

func (t Tool) unpick(ctx context.Context, photoPath string) (Photo, error) {
	t.pickMu.Lock()
	defer t.pickMu.Unlock()
	p, err := t.findPhoto(ctx, photoPath)
	if err != nil {
		return p, err
	}
	for _, c := range p.Picks {
		if err := t.selected.Remove(ctx, c); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Photo{}, err
		}
	}
	p.Picks = nil
	p.Picked = false
	return p, t.repo.Save(ctx, p)
}

func (t Tool) respondPhoto(w http.ResponseWriter, p Photo, err error) {
	switch {
	case errors.Is(err, errPhotoNotFound):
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
	p, err := t.pick(r.Context(), body.Path)
	t.respondPhoto(w, p, err)
}

func (t Tool) handleUnpick(w http.ResponseWriter, r *http.Request) {
	p, err := t.unpick(r.Context(), r.URL.Query().Get("path"))
	t.respondPhoto(w, p, err)
}
