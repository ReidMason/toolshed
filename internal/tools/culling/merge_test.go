package culling

import (
	"slices"
	"testing"
	"time"
)

// sig builds a signature with n low bits set, so the distance between sig(a) and sig(b) is |a-b|.
func sig(n int) []byte {
	var v uint64
	for i := range n {
		v |= 1 << i
	}
	return signatureFromBits(v)
}

func sigShot(path string, offset time.Duration, signature []byte) Photo {
	p := shot(path, offset)
	p.Signature = signature
	return p
}

func clusterPaths(clusters [][][]Photo) [][][]string {
	out := make([][][]string, 0, len(clusters))
	for _, c := range clusters {
		out = append(out, paths(c))
	}
	return out
}

func TestMergeBursts(t *testing.T) {
	const window, cutoff = 10 * time.Second, 5
	a := []Photo{sigShot("a1", 0, sig(10)), sigShot("a2", time.Second, sig(10))}
	next := func(pause time.Duration, signature []byte) []Photo {
		return []Photo{sigShot("b1", time.Second+pause, signature), sigShot("b2", 2*time.Second+pause, signature)}
	}
	tests := []struct {
		name   string
		bursts [][]Photo
		want   [][][]string
	}{
		{"no bursts", nil, [][][]string{}},
		{"a lone burst is a cluster", [][]Photo{a}, [][][]string{{{"a1", "a2"}}}},
		{"short pause and similar looks merge", [][]Photo{a, next(5*time.Second, sig(12))}, [][][]string{{{"a1", "a2"}, {"b1", "b2"}}}},
		{"a pause exactly at the window merges", [][]Photo{a, next(window, sig(10))}, [][][]string{{{"a1", "a2"}, {"b1", "b2"}}}},
		{"a pause beyond the window stays apart", [][]Photo{a, next(window+time.Millisecond, sig(10))}, [][][]string{{{"a1", "a2"}}, {{"b1", "b2"}}}},
		{"a distance exactly at the cutoff merges", [][]Photo{a, next(3*time.Second, sig(15))}, [][][]string{{{"a1", "a2"}, {"b1", "b2"}}}},
		{"a distance beyond the cutoff stays apart", [][]Photo{a, next(3*time.Second, sig(16))}, [][][]string{{{"a1", "a2"}}, {{"b1", "b2"}}}},
		{"a burst without a signature never merges", [][]Photo{a, next(3*time.Second, nil)}, [][][]string{{{"a1", "a2"}}, {{"b1", "b2"}}}},
		{"similar looks across a long pause never merge however alike", [][]Photo{a, next(time.Hour, sig(10))}, [][][]string{{{"a1", "a2"}}, {{"b1", "b2"}}}},
		{
			"merging chains through neighbours",
			[][]Photo{
				{sigShot("a", 0, sig(10))},
				{sigShot("b", 5*time.Second, sig(14))},
				{sigShot("c", 10*time.Second, sig(18))},
			},
			[][][]string{{{"a"}, {"b"}, {"c"}}},
		},
		{
			"bursts are compared by the photos facing each other",
			[][]Photo{
				{sigShot("a1", 0, sig(40)), sigShot("a2", time.Second, sig(10))},
				{sigShot("b1", 5*time.Second, sig(12)), sigShot("b2", 6*time.Second, sig(50))},
			},
			[][][]string{{{"a1", "a2"}, {"b1", "b2"}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := clusterPaths(mergeBursts(tt.bursts, window, cutoff))
			if !slices.EqualFunc(got, tt.want, func(x, y [][]string) bool { return slices.EqualFunc(x, y, slices.Equal) }) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPerceptualSignerSeesSimilarImagesAsCloseAndDifferentOnesAsFar(t *testing.T) {
	signer := PerceptualSigner{}
	gradient := func(w, h int, flip bool) []byte { return gradientJPEG(t, w, h, flip) }
	base, err := signer.Signature(gradient(400, 300, false))
	if err != nil {
		t.Fatal(err)
	}
	resized, _ := signer.Signature(gradient(800, 600, false))
	flipped, _ := signer.Signature(gradient(400, 300, true))

	if d, ok := signatureDistance(base, resized); !ok || d > 4 {
		t.Errorf("same scene at another size: distance = %d, %v", d, ok)
	}
	if d, ok := signatureDistance(base, flipped); !ok || d < 32 {
		t.Errorf("mirrored scene: distance = %d, %v", d, ok)
	}
}

func TestSignatureDistanceNeedsTwoSignatures(t *testing.T) {
	if _, ok := signatureDistance(nil, sig(3)); ok {
		t.Fatal("a missing signature has no distance")
	}
}
