package culling

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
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

// pairPhotos turns files into Photos: a RAW takes a same-named JPEG as its companion, a lone JPEG stands alone.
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
				photos = append(photos, Photo{Path: j.Path, Size: j.Size, ModTime: j.ModTime})
			}
			continue
		}
		for i, r := range g.raws {
			p := Photo{Path: r.Path, Size: r.Size, ModTime: r.ModTime}
			if i == 0 && len(g.jpegs) > 0 {
				p.Companion = g.jpegs[0].Path
				p.CompanionModTime = g.jpegs[0].ModTime
			}
			photos = append(photos, p)
		}
	}
	return photos
}

func (t Tool) scan(ctx context.Context) (ScanResult, error) {
	t.scanMu.Lock()
	defer t.scanMu.Unlock()

	files, err := t.volume.List(ctx)
	if err != nil {
		return ScanResult{}, fmt.Errorf("list incoming: %w", err)
	}
	known, err := t.repo.List(ctx)
	if err != nil {
		return ScanResult{}, err
	}
	byPath := make(map[string]Photo, len(known))
	for _, p := range known {
		byPath[p.Path] = p
	}

	res := ScanResult{Unreadable: []Unreadable{}}
	present := map[string]bool{}
	for _, p := range pairPhotos(files) {
		old, exists := byPath[p.Path]
		if exists && old.Size == p.Size && old.ModTime.Equal(p.ModTime) && old.Companion == p.Companion {
			present[p.Path] = true
			if err := t.unpickIfCopyMissing(ctx, old); err != nil {
				return ScanResult{}, err
			}
			res.Unchanged++
			continue
		}
		captured, err := t.captureTime(ctx, p.Path)
		if err != nil {
			res.Unreadable = append(res.Unreadable, Unreadable{Path: p.Path, Error: err.Error()})
			continue
		}
		p.CapturedAt = captured
		if err := t.repo.Save(ctx, p); err != nil {
			return ScanResult{}, err
		}
		present[p.Path] = true
		_, _ = t.ensurePreviews(ctx, p)
		if exists {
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
	return res, nil
}

// unpickIfCopyMissing clears a Pick whose copy left Selected, keeping Reviewed.
func (t Tool) unpickIfCopyMissing(ctx context.Context, p Photo) error {
	if !p.Picked {
		return nil
	}
	for _, c := range p.Picks {
		ok, err := t.selected.Exists(ctx, c)
		if err != nil {
			return fmt.Errorf("check selected copy: %w", err)
		}
		if ok {
			continue
		}
		p.Picked = false
		p.Picks = nil
		return t.repo.Save(ctx, p)
	}
	return nil
}
