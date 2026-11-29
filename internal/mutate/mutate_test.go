package mutate

import "testing"

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func TestCandidates(t *testing.T) {
	out := Candidates([]string{"api01.example.com"}, "example.com")
	if !contains(out, "api01-dev.example.com") {
		t.Fatalf("expected hyphen affix permutation, got %v", out[:min(len(out), 5)])
	}
	if !contains(out, "dev.api01.example.com") {
		t.Fatal("expected a deeper-level permutation")
	}
	if !contains(out, "api02.example.com") {
		t.Fatal("expected numeric neighbour api02")
	}
}

func TestNumericNeighbours(t *testing.T) {
	out := numericNeighbours("web01")
	if !contains(out, "web02") || !contains(out, "web00") {
		t.Fatalf("unexpected neighbours: %v", out)
	}
	if numericNeighbours("web") != nil {
		t.Fatal("expected no neighbours for non-numeric label")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
