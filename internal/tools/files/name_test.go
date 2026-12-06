package files

import (
	"regexp"
	"testing"
)

func TestRandomNameIsAdjectiveNoun(t *testing.T) {
	re := regexp.MustCompile(`^[a-z]+-[a-z]+$`)
	for i := range len(adjectives) * len(nouns) {
		name := randomName(func(n int) int { return i % n })
		if !re.MatchString(name) {
			t.Fatalf("name = %q", name)
		}
	}
}

func TestRandomNameUsesBothLists(t *testing.T) {
	name := randomName(func(int) int { return 0 })
	if want := adjectives[0] + "-" + nouns[0]; name != want {
		t.Fatalf("name = %q, want %q", name, want)
	}
}

func TestWordListsHaveNoDuplicates(t *testing.T) {
	for _, list := range [][]string{adjectives, nouns} {
		seen := map[string]bool{}
		for _, w := range list {
			if seen[w] {
				t.Fatalf("duplicate %q", w)
			}
			seen[w] = true
		}
	}
}
