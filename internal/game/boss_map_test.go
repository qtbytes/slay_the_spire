package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

func TestGenerateAct1_AssignsKnownBoss(t *testing.T) {
	for seed := uint64(0); seed < 200; seed++ {
		m := actmap.GenerateAct1(core.NewRng(seed))
		if actmap.BossIcon(m.Boss) == "B" {
			t.Fatalf("seed %d: unknown/unassigned boss %q", seed, m.Boss)
		}
	}
}

func TestActMapPrint_RevealsBossMarkerAndName(t *testing.T) {
	m := actmap.GenerateAct1(core.NewRng(1))
	icon := actmap.BossIcon(m.Boss)

	out := captureStdout(t, func() {
		m.Print(map[[2]int]bool{}, -1, nil)
	})

	// The boss row shows the boss's initial, and the legend names it.
	if !strings.Contains(out, "Boss │") {
		t.Fatalf("map missing boss row:\n%s", out)
	}
	if want := "  Boss: " + icon + " = " + m.Boss; !strings.Contains(out, want) {
		t.Fatalf("map legend missing %q:\n%s", want, out)
	}
	// The old hardcoded generic marker should be gone (bosses use S/H/G).
	if strings.Contains(out, " B \n") {
		t.Fatalf("boss row still shows generic 'B' marker:\n%s", out)
	}
}

// The boss is never walked into automatically: the act loop stops at a prompt
// first, which is the last point a quick restart still rewinds to the rest site.
func TestChooseBossRoom_PromptsWithTheBossName(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct1(core.NewRng(1))
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.chooseBossRoom() })

	if !strings.Contains(out, "1. Boss — "+g.actMap.Boss) {
		t.Fatalf("expected a Boss entry option naming %q, got:\n%s", g.actMap.Boss, out)
	}
	if len(g.queuedInputs) != 0 {
		t.Fatal("expected the prompt to consume an input rather than auto-entering")
	}
}

func TestBossIcon(t *testing.T) {
	cases := map[string]string{
		"Slime Boss":   "S",
		"Hexaghost":    "H",
		"The Guardian": "G",
		"":             "B",
		"Unknown":      "B",
	}
	for name, want := range cases {
		if got := actmap.BossIcon(name); got != want {
			t.Errorf("actmap.BossIcon(%q) = %q, want %q", name, got, want)
		}
	}
}
