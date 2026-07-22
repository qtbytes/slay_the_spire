package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestPrintDeckView_CollapsesDuplicates(t *testing.T) {
	g, _ := newTestGame(t) // starting Ironclad deck: 5 Strike, 4 Defend, 1 Bash

	out := captureStdout(t, g.printDeckView)

	for _, want := range []string{
		"Deck — 10 cards",
		"Strike",
		"×5",
		"Defend",
		"×4",
		"Bash",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("deck view %q missing %q", out, want)
		}
	}

	// A single-copy card carries no count marker on its line.
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "Bash") && strings.Contains(line, "×") {
			t.Fatalf("Bash (one copy) should have no count marker: %q", line)
		}
	}
}

func TestShowOverlay_HeadlessRendersInline(t *testing.T) {
	g, _ := newTestGame(t) // testNoInput is set

	// In a headless game showOverlay must not emit escape codes or block on a
	// keypress; it renders the body inline.
	out := captureStdout(t, func() {
		g.showOverlay("Deck", func() { fmt.Print("MARKER") })
	})

	if strings.Contains(out, altScreenEnter) || strings.Contains(out, altScreenLeave) {
		t.Fatalf("headless overlay must not emit alt-screen escapes: %q", out)
	}
	if !strings.Contains(out, "MARKER") {
		t.Fatalf("headless overlay should render the body inline, got %q", out)
	}
}
