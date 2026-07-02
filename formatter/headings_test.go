package formatter

import (
	"testing"
)

func TestHeading(t *testing.T) {
	got := Headings("##Title")
	expected := "## Title"
	if got != expected {
		t.Errorf("Expected %q, got %q", got, expected)
	}
}
