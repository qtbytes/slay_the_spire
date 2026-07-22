package main

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
)

func TestGenerateAct1_AssignsKnownBoss(t *testing.T) {
	for seed := uint64(0); seed < 200; seed++ {
		m := GenerateAct1(core.NewRng(seed))
		if bossIcon(m.Boss) == "B" {
			t.Fatalf("seed %d: unknown/unassigned boss %q", seed, m.Boss)
		}
	}
}

func TestActMapPrint_RevealsBossMarkerAndName(t *testing.T) {
	m := GenerateAct1(core.NewRng(1))
	icon := bossIcon(m.Boss)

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

func TestBossIcon(t *testing.T) {
	cases := map[string]string{
		"Slime Boss":   "S",
		"Hexaghost":    "H",
		"The Guardian": "G",
		"":             "B",
		"Unknown":      "B",
	}
	for name, want := range cases {
		if got := bossIcon(name); got != want {
			t.Errorf("bossIcon(%q) = %q, want %q", name, got, want)
		}
	}
}
