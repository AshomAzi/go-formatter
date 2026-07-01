package formatter

import (
	"testing"
)

func TestHeading(t *testing.T) {
	got := Headings("##title")
	expected := "## title"
	if got != expected {
		t.Errorf("Expected %q, got %q", got, expected)
	}
}
