package core

import (
	"strings"
	"testing"
)

// Colour is off unless something turns it on, so nothing that captures output
// has to know it exists.
func TestPaint_IsANoOpUntilColourIsEnabled(t *testing.T) {
	if ColorEnabled() {
		t.Fatal("expected colour to be off by default")
	}
	if got := Paint(ColorRed, "Ruby"); got != "Ruby" {
		t.Fatalf("expected plain text while colour is off, got %q", got)
	}

	EnableColor(true)
	defer EnableColor(false)

	got := Paint(ColorRed, "Ruby")
	if got == "Ruby" {
		t.Fatal("expected the text to be painted once colour is on")
	}
	// Whatever the escapes are, the text has to survive them intact: every
	// screen that looks for a word by name is looking through them.
	if !strings.Contains(got, "Ruby") {
		t.Fatalf("expected the text to survive painting, got %q", got)
	}
	if !strings.HasSuffix(got, "\x1b[0m") {
		t.Fatalf("expected the colour to be closed again, got %q", got)
	}
}

// Nothing to paint, or no colour to paint it: both hand the string straight
// back, so a caller never has to check before asking.
func TestPaint_LeavesNothingToPaintAlone(t *testing.T) {
	EnableColor(true)
	defer EnableColor(false)

	if got := Paint(ColorNone, "plain"); got != "plain" {
		t.Fatalf("expected no colour to leave the text alone, got %q", got)
	}
	if got := Paint(ColorRed, ""); got != "" {
		t.Fatalf("expected an empty string to stay empty, got %q", got)
	}
}
