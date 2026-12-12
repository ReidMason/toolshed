package culling

import (
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC)

func shot(path string, offset time.Duration) Photo {
	return Photo{Path: path, CapturedAt: t0.Add(offset)}
}

func paths(bursts [][]Photo) [][]string {
	out := make([][]string, 0, len(bursts))
	for _, b := range bursts {
		var ps []string
		for _, p := range b {
			ps = append(ps, p.Path)
		}
		out = append(out, ps)
	}
	return out
}

func TestGroupBursts(t *testing.T) {
	const gap = 2 * time.Second
	tests := []struct {
		name   string
		photos []Photo
		want   [][]string
	}{
		{"no photos", nil, [][]string{}},
		{"a lone photo is a burst of one", []Photo{shot("a", 0)}, [][]string{{"a"}}},
		{"photos within the gap share a burst", []Photo{shot("a", 0), shot("b", time.Second), shot("c", 2*time.Second)}, [][]string{{"a", "b", "c"}}},
		{"a gap exactly at the threshold does not split", []Photo{shot("a", 0), shot("b", gap)}, [][]string{{"a", "b"}}},
		{"a gap beyond the threshold splits", []Photo{shot("a", 0), shot("b", gap+time.Millisecond)}, [][]string{{"a"}, {"b"}}},
		{"the gap is measured between neighbours, not from the burst start", []Photo{shot("a", 0), shot("b", 2*time.Second), shot("c", 4*time.Second)}, [][]string{{"a", "b", "c"}}},
		{"input order does not matter", []Photo{shot("c", 10*time.Second), shot("a", 0), shot("b", time.Second)}, [][]string{{"a", "b"}, {"c"}}},
		{"identical capture times are ordered by path", []Photo{shot("b", 0), shot("a", 0)}, [][]string{{"a", "b"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := paths(groupBursts(tt.photos, gap))
			if !slices.EqualFunc(got, tt.want, slices.Equal) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGroupBurstsDoesNotMutateItsInput(t *testing.T) {
	in := []Photo{shot("b", time.Minute), shot("a", 0)}
	groupBursts(in, time.Second)
	if in[0].Path != "b" {
		t.Fatal("input was reordered")
	}
}
