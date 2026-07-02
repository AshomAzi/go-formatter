package formatter

import "testing"

func TestLinks(t *testing.T) {
	got := Links("And this [Site](  https://example.com  )")
	expected := "And this [Site](https://example.com)"
	if got != expected {
		t.Errorf("Expected %q, got %q", expected, got)
	}
}