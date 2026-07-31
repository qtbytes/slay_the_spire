package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
)

// The door past the Beyond's boss is floor 51, and it is the run's last floor
// unless all three keys turn in it.
func TestSpireGate_StandsOnFloor51(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3
	g.keys = spireKeys{Ruby: true, Emerald: true, Sapphire: true}

	captureStdout(t, func() { g.runSpireGate() })

	if got := g.floor; got != 51 {
		t.Fatalf("expected the door on floor 51, got %d", got)
	}
}

// Three keys open it, and the run climbs on into the Ending.
func TestSpireGate_ThreeKeysOpenTheEnding(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3
	g.keys = spireKeys{Ruby: true, Emerald: true, Sapphire: true}

	var opened bool
	out := captureStdout(t, func() { opened = g.runSpireGate() })

	if !opened {
		t.Fatalf("expected three keys to open the way, got:\n%s", out)
	}
	if strings.Contains(out, "Victory?") {
		t.Fatalf("expected no Victory? screen with every key in hand, got:\n%s", out)
	}
}

// Anything less and the run stops there — won as far as it goes, which is what
// the question mark is for.
func TestSpireGate_WithoutEveryKeyTheRunEndsAtVictoryQuestionMark(t *testing.T) {
	for _, tc := range []struct {
		name string
		keys spireKeys
		says string
	}{
		{"none", spireKeys{}, "carrying none of them"},
		{"one", spireKeys{Ruby: true}, "carrying the Ruby"},
		{"two", spireKeys{Ruby: true, Sapphire: true}, "carrying the Ruby and the Sapphire"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newTestGame(t)
			g.act = 3
			g.keys = tc.keys

			var opened bool
			out := captureStdout(t, func() { opened = g.runSpireGate() })

			if opened {
				t.Fatalf("expected the door to stay shut, got:\n%s", out)
			}
			if !strings.Contains(out, "Victory?") {
				t.Fatalf("expected the Victory? screen, got:\n%s", out)
			}
			if !strings.Contains(out, tc.says) {
				t.Fatalf("expected the door to name what is missing (%q), got:\n%s", tc.says, out)
			}
		})
	}
}

// The Ending opens on the floor after the door, so the two agree on where the
// run is: 51 is the door, 52 is the first room past it.
func TestSpireGate_TheEndingOpensOnTheFloorAfter(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3
	g.keys = spireKeys{Ruby: true, Emerald: true, Sapphire: true}

	captureStdout(t, func() { g.runSpireGate() })

	if got := actmap.FirstFloor(g.act + 1); got != int(g.floor)+1 {
		t.Fatalf("expected the Ending to open on floor %d, got %d", g.floor+1, got)
	}
}
