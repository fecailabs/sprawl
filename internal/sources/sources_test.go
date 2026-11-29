package sources

import "testing"

func TestNormalizeAndScope(t *testing.T) {
	if normalize("  *.API.Example.COM. ") != "api.example.com" {
		t.Fatalf("normalize failed: %q", normalize("  *.API.Example.COM. "))
	}
	if !inScope("a.example.com", "example.com") || !inScope("example.com", "example.com") {
		t.Fatal("in-scope names rejected")
	}
	if inScope("example.com.evil.com", "example.com") || inScope("notexample.com", "example.com") {
		t.Fatal("out-of-scope names accepted")
	}
}
