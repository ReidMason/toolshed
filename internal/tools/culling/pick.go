package culling

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"time"
)

// ErrPhotoNotFound is returned when no Photo exists at the requested path.
var ErrPhotoNotFound = errors.New("photo not found")

// WithSelected replaces the on-disk Selected directory.
func WithSelected(s Selected) Option { return func(t *Tool) { t.selected = s } }

func (t Tool) findPhoto(ctx context.Context, photoPath string) (Photo, error) {
	p, ok, err := t.repo.Get(ctx, photoPath)
	if err != nil {
		return Photo{}, err
	}
	if !ok {
		return Photo{}, ErrPhotoNotFound
	}
	return p, nil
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

// Pick copies the Photo and its companion into Selected.
func (t Tool) Pick(ctx context.Context, photoPath string) (Photo, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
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

// Unpick removes the Photo's copies from Selected.
func (t Tool) Unpick(ctx context.Context, photoPath string) (Photo, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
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
