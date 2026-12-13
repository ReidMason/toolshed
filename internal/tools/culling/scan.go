package culling

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ScanResult summarises one Scan.
type ScanResult struct {
	Added      int          `json:"added"`
	Changed    int          `json:"changed"`
	Unchanged  int          `json:"unchanged"`
	Removed    int          `json:"removed"`
	Unreadable []Unreadable `json:"unreadable"`
}

// Unreadable is a file Scan could not read a capture time from.
type Unreadable struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

var rawExtensions = []string{".arw", ".srf", ".sr2", ".nef", ".nrw", ".cr2", ".cr3", ".crw", ".dng", ".raf", ".orf", ".rw2", ".pef", ".srw"}

func isRaw(file string) bool { return slices.Contains(rawExtensions, strings.ToLower(path.Ext(file))) }
func isJPEG(file string) bool {
	ext := strings.ToLower(path.Ext(file))
	return ext == ".jpg" || ext == ".jpeg"
}

// Postgres keeps microseconds; a finer mtime would never equal its stored copy.
func storedTime(t time.Time) time.Time { return t.Truncate(time.Microsecond) }

func pairPhotos(files []VolumeFile) []Photo {
	type group struct{ raws, jpegs []VolumeFile }
	groups := map[string]*group{}
	var keys []string
	for _, f := range files {
		raw, jpeg := isRaw(f.Path), isJPEG(f.Path)
		if !raw && !jpeg {
			continue
		}
		key := strings.ToLower(strings.TrimSuffix(f.Path, path.Ext(f.Path)))
		g, ok := groups[key]
		if !ok {
			g = &group{}
			groups[key] = g
			keys = append(keys, key)
		}
		if raw {
			g.raws = append(g.raws, f)
		} else {
			g.jpegs = append(g.jpegs, f)
		}
	}
	slices.Sort(keys)
	var photos []Photo
	for _, key := range keys {
		g := groups[key]
		if len(g.raws) == 0 {
			for _, j := range g.jpegs {
				photos = append(photos, Photo{Path: j.Path, Size: j.Size, ModTime: storedTime(j.ModTime)})
			}
			continue
		}
		for i, r := range g.raws {
			p := Photo{Path: r.Path, Size: r.Size, ModTime: storedTime(r.ModTime)}
			if i == 0 && len(g.jpegs) > 0 {
				p.Companion = g.jpegs[0].Path
				p.CompanionSize = g.jpegs[0].Size
				p.CompanionModTime = storedTime(g.jpegs[0].ModTime)
			}
			photos = append(photos, p)
		}
	}
	return photos
}

type scanItem struct {
	photo       Photo
	exists      bool
	needsRead   bool
	err         error
	built       bool
	captureTime time.Duration
	warmTime    time.Duration
}

func (t Tool) scan(ctx context.Context, progress func(processed, total int)) (ScanResult, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	start := time.Now()
	files, err := t.volume.List(ctx)
	if err != nil {
		return ScanResult{}, fmt.Errorf("list incoming: %w", err)
	}
	listDur := time.Since(start)
	known, err := t.repo.List(ctx)
	if err != nil {
		return ScanResult{}, err
	}
	slog.InfoContext(ctx, "culling scan started", "files", len(files), "known", len(known), "list", listDur)
	byPath := make(map[string]Photo, len(known))
	for _, p := range known {
		byPath[p.Path] = p
	}

	res := ScanResult{Unreadable: []Unreadable{}}
	present := map[string]bool{}
	var items []*scanItem
	for _, p := range pairPhotos(files) {
		present[p.Path] = true
		old, exists := byPath[p.Path]
		if exists && old.Size == p.Size && old.ModTime.Equal(p.ModTime) {
			kept, changed, err := t.reconcileUnchanged(ctx, old, p)
			if err != nil {
				return ScanResult{}, err
			}
			if changed {
				res.Changed++
			} else {
				res.Unchanged++
			}
			items = append(items, &scanItem{photo: kept})
			continue
		}
		items = append(items, &scanItem{photo: p, exists: exists, needsRead: true})
	}
	progress(0, len(items))
	t.prepare(ctx, items, progress)

	var captureDur, warmDur, saveDur time.Duration
	var built int
	for _, it := range items {
		captureDur += it.captureTime
		warmDur += it.warmTime
		if it.built {
			built++
		}
		if !it.needsRead {
			continue
		}
		if it.err != nil {
			res.Unreadable = append(res.Unreadable, Unreadable{Path: it.photo.Path, Error: it.err.Error()})
			continue
		}
		saveStart := time.Now()
		if err := t.repo.Save(ctx, it.photo); err != nil {
			return ScanResult{}, err
		}
		saveDur += time.Since(saveStart)
		if it.exists {
			res.Changed++
		} else {
			res.Added++
		}
	}

	var vanished []string
	for _, p := range known {
		if !present[p.Path] {
			vanished = append(vanished, p.Path)
		}
	}
	if err := t.repo.Delete(ctx, vanished); err != nil {
		return ScanResult{}, err
	}
	t.dropPreviews(vanished)
	res.Removed = len(vanished)
	slog.InfoContext(ctx, "culling scan finished",
		"total", time.Since(start), "list", listDur, "workers", t.scanWorkers,
		"capture_time_sum", captureDur, "previews_sum", warmDur, "save", saveDur,
		"added", res.Added, "changed", res.Changed, "unchanged", res.Unchanged, "removed", res.Removed,
		"unreadable", len(res.Unreadable), "previews_built", built)
	return res, nil
}

// prepare reads capture times and builds missing previews for every item, scanWorkers at a time.
func (t Tool) prepare(ctx context.Context, items []*scanItem, progress func(processed, total int)) {
	var done atomic.Int64
	work := make(chan *scanItem)
	var wg sync.WaitGroup
	for range min(t.scanWorkers, len(items)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range work {
				t.prepareItem(ctx, it)
				progress(int(done.Add(1)), len(items))
			}
		}()
	}
	for _, it := range items {
		work <- it
	}
	close(work)
	wg.Wait()
}

func (t Tool) prepareItem(ctx context.Context, it *scanItem) {
	if it.needsRead {
		start := time.Now()
		captured, err := t.captureTime(ctx, it.photo.Path)
		it.captureTime = time.Since(start)
		if err != nil {
			it.err = err
			return
		}
		it.photo.CapturedAt = captured
	}
	start := time.Now()
	if it.built = t.warmPreviews(ctx, it.photo); it.built {
		it.warmTime = time.Since(start)
	}
}

// A failed warm is retried on the next Scan or request.
func (t Tool) warmPreviews(ctx context.Context, p Photo) bool {
	if _, ok := t.cachedPreviews(p); ok {
		return false
	}
	if _, err := t.ensurePreviews(ctx, p); err != nil {
		slog.WarnContext(ctx, "culling warm previews", "path", p.Path, "error", err)
	}
	return true
}

func (t Tool) reconcileUnchanged(ctx context.Context, old, scanned Photo) (Photo, bool, error) {
	p, err := t.unpickIfCopyMissing(ctx, old)
	if err != nil {
		return Photo{}, false, err
	}
	if p.Companion != scanned.Companion || p.CompanionSize != scanned.CompanionSize ||
		!p.CompanionModTime.Equal(scanned.CompanionModTime) {
		p.Companion, p.CompanionSize, p.CompanionModTime = scanned.Companion, scanned.CompanionSize, scanned.CompanionModTime
		t.dropPreviews([]string{p.Path})
		return p, true, t.repo.Save(ctx, p)
	}
	return p, false, nil
}

// Remaining copies are removed so a re-Pick cannot duplicate them.
func (t Tool) unpickIfCopyMissing(ctx context.Context, p Photo) (Photo, error) {
	if !p.Picked {
		return p, nil
	}
	missing := false
	for _, c := range p.Picks {
		ok, err := t.selected.Exists(ctx, c)
		if err != nil {
			return Photo{}, fmt.Errorf("check selected copy: %w", err)
		}
		missing = missing || !ok
	}
	if !missing {
		return p, nil
	}
	for _, c := range p.Picks {
		if err := t.selected.Remove(ctx, c); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Photo{}, fmt.Errorf("remove selected copy: %w", err)
		}
	}
	p.Picked = false
	p.Picks = nil
	return p, t.repo.Save(ctx, p)
}
