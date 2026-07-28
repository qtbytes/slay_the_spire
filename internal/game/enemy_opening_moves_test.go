package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// openingIntents builds an enemy across many seeds and tallies the move it
// opens with, so a first-turn distribution can be asserted.
func openingIntents(t *testing.T, build func(*core.Rng) *en.Enemy, samples int) map[string]int {
	t.Helper()
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 5000, 5000

	counts := map[string]int{}
	captureStdout(t, func() {
		for seed := range samples {
			foe := build(core.NewRng(uint64(seed)))
			g.foes = []*en.Enemy{foe}
			foe.Allies = &g.foes
			counts[strings.TrimSpace(foe.Intent(g.player))]++
		}
	})
	return counts
}

// countMatching sums the tallies whose key contains name.
func countMatching(counts map[string]int, name string) int {
	total := 0
	for intent, n := range counts {
		if strings.Contains(intent, name) {
			total += n
		}
	}
	return total
}

// Byrd opens with Peck or Caw only, never Swoop, at roughly 62.5% / 37.5%.
func TestByrd_OpeningMoveIsPeckOrCaw(t *testing.T) {
	const samples = 800
	counts := openingIntents(t, en.NewByrd, samples)

	peck := countMatching(counts, "Peck")
	caw := countMatching(counts, "Caw")
	if peck+caw != samples {
		t.Fatalf("expected only Peck or Caw on turn 1, got %v", counts)
	}
	if countMatching(counts, "Swoop") != 0 {
		t.Fatalf("Byrd must never open with Swoop, got %v", counts)
	}
	// 62.5% of 800 is 500; allow generous sampling slack.
	if peck < 430 || peck > 570 {
		t.Errorf("expected Peck around 62.5%% (~500 of %d), got %d", samples, peck)
	}
}

// Shelled Parasite opens with Double Strike or Life Suck, evenly split.
func TestShelledParasite_OpeningMoveIsAnEvenSplit(t *testing.T) {
	const samples = 800
	counts := openingIntents(t, en.NewShelledParasite, samples)

	double := countMatching(counts, "Double Strike")
	suck := countMatching(counts, "Life Suck")
	if double+suck != samples {
		t.Fatalf("expected only Double Strike or Life Suck on turn 1, got %v", counts)
	}
	if double < 330 || double > 470 {
		t.Errorf("expected Double Strike around 50%% (~400 of %d), got %d", samples, double)
	}
}

// Bronze Orb no longer always opens on Stasis: 75% Stasis, 17.5% Support Beam,
// 7.5% Beam.
func TestBronzeOrb_OpeningMoveFollowsItsWeights(t *testing.T) {
	const samples = 2000
	counts := openingIntents(t, en.NewBronzeOrb, samples)

	stasis := countMatching(counts, "Stasis")
	support := countMatching(counts, "Support Beam")
	// "Beam" also matches "Support Beam", so subtract to isolate it.
	beam := countMatching(counts, "Beam") - support

	if stasis+support+beam != samples {
		t.Fatalf("expected only Stasis, Support Beam or Beam on turn 1, got %v", counts)
	}
	if stasis == samples {
		t.Fatal("Bronze Orb must not always open with Stasis")
	}
	// 75% / 17.5% / 7.5% of 2000 is 1500 / 350 / 150.
	if stasis < 1380 || stasis > 1620 {
		t.Errorf("expected Stasis around 75%% (~1500 of %d), got %d", samples, stasis)
	}
	if support < 260 || support > 450 {
		t.Errorf("expected Support Beam around 17.5%% (~350 of %d), got %d", samples, support)
	}
	if beam < 90 || beam > 220 {
		t.Errorf("expected Beam around 7.5%% (~150 of %d), got %d", samples, beam)
	}
}
