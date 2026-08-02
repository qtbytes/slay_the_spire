package game

import (
	"slices"
	"testing"
)

// The encounter pools and the rule that keeps a fight from coming round again
// too soon (encounters.go). The per-act membership of each pool is checked by
// the act's own file — exordium_test.go, city_test.go, beyond_test.go.

// allPools names every pool in the game, for the checks that hold for all of
// them.
func allPools() map[string][]encounterDef {
	return map[string][]encounterDef{
		"exordium first three": exordiumFirstThree(),
		"exordium remaining":   exordiumRemaining(),
		"exordium elites":      exordiumElites(),
		"city first two":       cityFirstTwo(),
		"city remaining":       cityRemaining(),
		"city elites":          cityElites(),
		"beyond first two":     beyondFirstTwo(),
		"beyond remaining":     beyondRemaining(),
		"beyond elites":        beyondElites(),
		"ending elites":        endingElites(),
	}
}

func TestEncounterPools_EveryEntryIsNamedWeightedAndSpawns(t *testing.T) {
	g, _ := newTestGame(t)

	for pool, defs := range allPools() {
		if len(defs) == 0 {
			t.Fatalf("%s: empty pool", pool)
		}
		seen := map[string]bool{}
		for _, def := range defs {
			if def.Name == "" {
				t.Fatalf("%s: an entry has no name — the anti-repeat rule works on names", pool)
			}
			if seen[def.Name] {
				t.Fatalf("%s: %q appears twice; one name must mean one encounter", pool, def.Name)
			}
			seen[def.Name] = true
			if def.Weight <= 0 {
				t.Fatalf("%s: %q has weight %d, so it can never be rolled", pool, def.Name, def.Weight)
			}
			if len(def.Spawn(g)) == 0 {
				t.Fatalf("%s: %q spawned no enemies", pool, def.Name)
			}
		}
	}
}

// The whole point of rolling on names: an encounter that lines up a different
// roster each time (3 Louse is red-or-green three times over) is still the same
// encounter, and the memory has to see it as one.
func TestRollEncounter_AvoidsTheNamesItIsGiven(t *testing.T) {
	g, _ := newTestGame(t)

	avoid := []string{"3 Louse", "Large Slime"}
	for range 300 {
		name, foes := g.rollEncounter(exordiumRemaining(), avoid)
		if slices.Contains(avoid, name) {
			t.Fatalf("rolled %q, which was to be avoided", name)
		}
		if len(foes) == 0 {
			t.Fatalf("%q spawned no enemies", name)
		}
	}
}

// A pool with nothing left to allow still has to produce a fight: the Ending has
// exactly one elite, and it is the only thing between the run and the Heart.
func TestRollEncounter_FallsBackWhenEverythingIsAvoided(t *testing.T) {
	g, _ := newTestGame(t)

	name, foes := g.rollEncounter(endingElites(), []string{"Spire Shield and Spire Spear"})
	if name != "Spire Shield and Spire Spear" || len(foes) != 2 {
		t.Fatalf("expected the Spire's guards anyway, got %q with %d enemies", name, len(foes))
	}
}

// walkFights drives n monster rooms' worth of encounter rolls and returns the
// encounters in the order they came up.
func walkFights(g *Game, n int, elite bool) []string {
	var seq []string
	for range n {
		if elite {
			g.nextEliteEncounter()
			seq = append(seq, g.recentElites[len(g.recentElites)-1])
			continue
		}
		g.nextNormalEncounter()
		seq = append(seq, g.recentNormals[len(g.recentNormals)-1])
		g.combatCount++
	}
	return seq
}

// A normal fight is never one of the last two, in any act — including across the
// seam where the act's opening pool runs out and the remaining pool takes over.
func TestNextNormalEncounter_NeverRepeatsWithinTwoFights(t *testing.T) {
	for act := 1; act <= 3; act++ {
		g, _ := newTestGame(t)
		g.act = act

		seq := walkFights(g, 300, false)
		for i, name := range seq {
			for back := 1; back <= normalEncounterMemory && i-back >= 0; back++ {
				if seq[i-back] == name {
					t.Fatalf("act %d: %q came up again %d fight(s) later: %v", act, name, back, seq[max(0, i-3):i+1])
				}
			}
		}
	}
}

// The Beyond keeps 3 Darklings in both its pools under the one name, so the
// opening fight it was counts against rolling it again straight after.
func TestNextNormalEncounter_OpeningPoolFeedsTheSameMemory(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3

	for range 200 {
		g.recentNormals = []string{"3 Darklings"}
		g.combatCount = 5 // past the opening pool
		g.nextNormalEncounter()
		if got := g.recentNormals[len(g.recentNormals)-1]; got == "3 Darklings" {
			t.Fatal("the remaining pool repeated the Darklings the opening pool just gave")
		}
	}
}

// An elite is never the elite before it.
func TestNextEliteEncounter_NeverRepeatsBackToBack(t *testing.T) {
	for act := 1; act <= 3; act++ {
		g, _ := newTestGame(t)
		g.act = act

		seq := walkFights(g, 200, true)
		for i := 1; i < len(seq); i++ {
			if seq[i] == seq[i-1] {
				t.Fatalf("act %d: %q was fought twice running", act, seq[i])
			}
		}
	}
}

// The two memories are the act's, not the run's: a new act may open with the
// fight the last one closed on.
func TestStartActState_ForgetsTheActsEncounters(t *testing.T) {
	g, _ := newTestGame(t)
	g.recentNormals = []string{"Looter", "Snecko"}
	g.recentElites = []string{"Lagavulin"}

	g.startActState(nil)

	if len(g.recentNormals) != 0 || len(g.recentElites) != 0 {
		t.Fatalf("expected a fresh act to remember no fights, got %v / %v", g.recentNormals, g.recentElites)
	}
}
