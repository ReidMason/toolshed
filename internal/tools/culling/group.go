package culling

import (
	"cmp"
	"slices"
	"time"
)

// Photo is one shot: a RAW or lone JPEG, plus a same-named JPEG companion when present.
type Photo struct {
	Path      string // relative to Incoming; identifies the Photo
	Companion string // same-named JPEG alongside a RAW, else empty
	Size      int64
	ModTime   time.Time
	// CompanionModTime is the Companion's mtime, kept so a Pick can preserve it.
	CompanionModTime time.Time
	// Picks are the paths of this Photo's copies in Selected; empty when not picked.
	Picks      []string
	CapturedAt time.Time
	// Signature is the similarity signature of the preview (SignatureBits wide); empty when it could not be computed.
	Signature []byte
	Picked    bool // a copy of this Photo is in Selected
	Reviewed  bool // the user marked its Cluster Done
}

// groupBursts splits photos into runs where consecutive capture times are at most gap apart.
func groupBursts(photos []Photo, gap time.Duration) [][]Photo {
	sorted := slices.Clone(photos)
	slices.SortFunc(sorted, func(a, b Photo) int {
		return cmp.Or(a.CapturedAt.Compare(b.CapturedAt), cmp.Compare(a.Path, b.Path))
	})
	bursts := [][]Photo{}
	for i, p := range sorted {
		if i == 0 || p.CapturedAt.Sub(sorted[i-1].CapturedAt) > gap {
			bursts = append(bursts, nil)
		}
		last := len(bursts) - 1
		bursts[last] = append(bursts[last], p)
	}
	return bursts
}
