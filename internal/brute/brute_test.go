package brute

import "testing"

func TestEmbeddedWordlistLoads(t *testing.T) {
	words := Words("")
	if len(words) < 100 {
		t.Fatalf("expected a populated wordlist, got %d", len(words))
	}
	seen := map[string]bool{}
	for _, word := range words {
		if seen[word] {
			t.Fatalf("duplicate word %q", word)
		}
		seen[word] = true
	}
}
