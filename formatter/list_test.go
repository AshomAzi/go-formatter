package formatter

import "testing"

func TestList(t *testing.T) {
	got := List("*      Fourth item                   with no space     ")
	expected := "- Fourth item with no space"
	if got != expected {
		t.Errorf("Expected %q, got %q", expected, got)
	}
}