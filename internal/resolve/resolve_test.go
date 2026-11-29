package resolve

import "testing"

func TestIsWildcard(t *testing.T) {
	wildcard := map[string]bool{"1.2.3.4": true, "1.2.3.5": true}
	if !IsWildcard([]string{"1.2.3.4"}, wildcard) {
		t.Fatal("expected wildcard match")
	}
	if IsWildcard([]string{"1.2.3.4", "9.9.9.9"}, wildcard) {
		t.Fatal("non-wildcard IP should not match")
	}
	if IsWildcard([]string{"1.2.3.4"}, map[string]bool{}) {
		t.Fatal("empty wildcard set should never match")
	}
}
