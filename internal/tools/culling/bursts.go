package culling

import (
	"context"
	"time"
)

// Burst numbers are 1-based chronological positions, so they shift when a Scan adds or removes Photos.
type Burst struct {
	Number int
	Photos []Photo
}

func (b Burst) Cover() Photo { return b.Photos[0] }

func (b Burst) EndedAt() time.Time { return b.Photos[len(b.Photos)-1].CapturedAt }

func (b Burst) PickCount() int {
	n := 0
	for _, p := range b.Photos {
		if p.Picked {
			n++
		}
	}
	return n
}

func (b Burst) Reviewed() bool {
	if b.PickCount() > 0 {
		return true
	}
	for _, p := range b.Photos {
		if !p.Reviewed {
			return false
		}
	}
	return len(b.Photos) > 0
}

// Bursts returns every Burst in chronological order.
func (t Tool) Bursts(ctx context.Context) ([]Burst, error) {
	photos, err := t.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	groups := groupBursts(photos, t.burstGap)
	out := make([]Burst, len(groups))
	for i, g := range groups {
		out[i] = Burst{Number: i + 1, Photos: g}
	}
	return out, nil
}

// Burst returns the Burst with the given number, and false if there is none.
func (t Tool) Burst(ctx context.Context, number int) (Burst, bool, error) {
	bs, err := t.Bursts(ctx)
	if err != nil {
		return Burst{}, false, err
	}
	if number < 1 || number > len(bs) {
		return Burst{}, false, nil
	}
	return bs[number-1], true, nil
}

// MarkReviewed marks every Photo in the numbered Burst as reviewed.
func (t Tool) MarkReviewed(ctx context.Context, number int) (Burst, bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	b, ok, err := t.Burst(ctx, number)
	if err != nil || !ok {
		return Burst{}, false, err
	}
	for i := range b.Photos {
		b.Photos[i].Reviewed = true
		if err := t.repo.Save(ctx, b.Photos[i]); err != nil {
			return Burst{}, false, err
		}
	}
	return b, true, nil
}
