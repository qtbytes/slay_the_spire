package game

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The Beyond is laid out by the same rules as the acts before it; only the boss
// pool changes.
func TestGenerateAct3_UsesTheBeyondsBossPool(t *testing.T) {
	bosses := map[string]bool{"The Awakened One": true, "Donu and Deca": true, "Time Eater": true}

	for seed := uint64(0); seed < 50; seed++ {
		m := actmap.GenerateAct(core.NewRng(seed), 3)
		if m.Act != 3 {
			t.Fatalf("seed %d: expected the map to record Act 3, got %d", seed, m.Act)
		}
		if !bosses[m.Boss] {
			t.Fatalf("seed %d: %q is not a Beyond boss", seed, m.Boss)
		}
		if actmap.BossIcon(m.Boss) == "B" {
			t.Fatalf("seed %d: no map marker for %q", seed, m.Boss)
		}
		if m.Floors != actmap.ActFloors {
			t.Fatalf("seed %d: expected %d floors, got %d", seed, actmap.ActFloors, m.Floors)
		}
	}
}

// Every boss marker must be distinct, or the map cannot tell you which one is
// waiting.
func TestBossIcons_AreDistinct(t *testing.T) {
	seen := map[string]string{}
	for _, name := range []string{
		"Slime Boss", "Hexaghost", "The Guardian",
		"The Champ", "Bronze Automaton", "The Collector",
		"The Awakened One", "Donu and Deca", "Time Eater",
	} {
		icon := actmap.BossIcon(name)
		if other, clash := seen[icon]; clash {
			t.Fatalf("%q and %q share the marker %q", other, name, icon)
		}
		seen[icon] = name
	}
}

// The run must actually reach the Beyond and end there.
func TestFinalActIsTheBeyond(t *testing.T) {
	if actmap.FinalAct != 3 {
		t.Fatalf("expected the run to end in Act 3, FinalAct is %d", actmap.FinalAct)
	}
	if got := actmap.ActName(3); got != "The Beyond" {
		t.Fatalf("expected Act 3 to be named The Beyond, got %q", got)
	}
	// Act 1 is floors 1-17, Act 2 18-34, so Act 3 opens on floor 35.
	if got := actmap.FirstFloor(3); got != 35 {
		t.Fatalf("expected the Beyond to open on floor 35, got %d", got)
	}
}

// Half the cards offered in the Beyond arrive upgraded (act3.md).
func TestBeyondUpgradeChance(t *testing.T) {
	g, _ := newTestGame(t)
	for act, want := range map[int]int{1: 0, 2: 25, 3: 50} {
		g.act = act
		if got := g.actUpgradeChance(); got != want {
			t.Fatalf("act %d: expected a %d%% upgrade chance, got %d%%", act, want, got)
		}
	}
}

// The Beyond draws its fights from its own pools, and — like the City — its
// opening pool covers the first two encounters.
func TestBeyondEncounterPools(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3

	if !g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected the Beyond's opening pool on the first fight")
	}
	g.combatCount = 2
	if g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected the third fight to come from the remaining pool")
	}

	beyondOnly := map[string]bool{
		"Darkling": true, "Orb Walker": true, "Repulsor": true, "Exploder": true,
		"Spiker": true, "The Maw": true, "Spire Growth": true, "Transient": true,
		"Writhing Mass": true, "Jaw Worm": true, "Spheric Guardian": true,
	}
	for range 60 {
		for _, foes := range [][]*en.Enemy{g.spawnFirstThreeEncounter(), g.spawnBeyondRemaining()} {
			if len(foes) == 0 {
				t.Fatal("expected an encounter to spawn at least one enemy")
			}
			for _, foe := range foes {
				if !beyondOnly[foe.Name] {
					t.Fatalf("%q does not belong to the Beyond's pools", foe.Name)
				}
				if foe.HP == 0 || foe.HP != foe.MAX_HP {
					t.Fatalf("%s: expected full HP, got %d/%d", foe.Name, foe.HP, foe.MAX_HP)
				}
			}
		}
	}
}

// The Shapes are dealt from a bag holding two of each kind, so a party of them
// can never be more than two deep in one shape.
func TestShapePartiesComeFromABag(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3

	for range 200 {
		counts := map[string]int{}
		shapes := g.drawShapes(4)
		if len(shapes) != 4 {
			t.Fatalf("expected 4 Shapes, got %d", len(shapes))
		}
		for _, s := range shapes {
			counts[s.Name]++
		}
		for name, n := range counts {
			if n > 2 {
				t.Fatalf("expected at most 2 of each Shape, got %d %s", n, name)
			}
		}
	}
}

// The Beyond's elites are its own three, and the Reptomancer brings its nest.
func TestBeyondEliteEncounters(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3

	seen := map[string]bool{}
	for range 60 {
		foes := g.spawnEliteEncounter()
		if len(foes) == 0 {
			t.Fatal("expected an elite encounter to spawn")
		}
		names := map[string]int{}
		for _, foe := range foes {
			names[foe.Name]++
			seen[foe.Name] = true
		}
		if names["Reptomancer"] > 0 && names["Dagger"] != 2 {
			t.Fatalf("expected the Reptomancer to bring 2 Daggers, got %d", names["Dagger"])
		}
	}
	for _, name := range []string{"Giant Head", "Nemesis", "Reptomancer"} {
		if !seen[name] {
			t.Errorf("expected %q to turn up in the Beyond's elite pool", name)
		}
	}
}

// The Beyond's bosses do not come alone, and the ones that bring company must
// be wired to see each other.
func TestSpawnBossEncounter_BuildsTheBeyondsBosses(t *testing.T) {
	cases := map[string]struct {
		size    int
		primary string
	}{
		"The Awakened One": {size: 3, primary: "Awakened One"},
		"Donu and Deca":    {size: 2, primary: "Donu"},
		"Time Eater":       {size: 1, primary: "Time Eater"},
	}

	for name, want := range cases {
		g, _ := newTestGame(t)
		g.act = 3
		g.actMap = &actmap.ActMap{Boss: name, Act: 3}

		foes := g.spawnBossEncounter()
		if len(foes) != want.size {
			t.Fatalf("%s: expected %d foes, got %d", name, want.size, len(foes))
		}
		found := false
		for _, foe := range foes {
			if foe.Name == want.primary {
				found = true
			}
			if foe.HP == 0 || foe.HP != foe.MAX_HP {
				t.Fatalf("%s: %s at %d/%d HP", name, foe.Name, foe.HP, foe.MAX_HP)
			}
		}
		if !found {
			t.Fatalf("%s: expected %q in the encounter", name, want.primary)
		}
	}
}
