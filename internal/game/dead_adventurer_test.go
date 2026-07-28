package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// deadAdventurerGame builds a headless game for the Dead Adventurer search,
// with combat suppressed (skipCombatLoop) so an ambush doesn't drive a real
// fight during the test.
func deadAdventurerGame(t *testing.T, catalog *cards.Catalog, seed uint64) *Game {
	t.Helper()
	g := &Game{
		rng:            core.NewRng(seed),
		catalog:        catalog,
		testNoInput:    true,
		skipCombatLoop: true,
	}
	g.player = NewIronclad(catalog)
	return g
}

// TestDeadAdventurer_AmbushOnFirstSearchGrantsNoLoot verifies the wiki behavior:
// being ambushed ends the search with no loot for that attempt. We find a seed
// that ambushes on the very first search (so no reward could have been granted
// beforehand), then assert none of the loot messages appear.
func TestDeadAdventurer_AmbushOnFirstSearchGrantsNoLoot(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}

	lootMarkers := []string{"You obtain", "Gained", "gold", "You find nothing of use"}

	found := false
	for seed := uint64(0); seed < 5000 && !found; seed++ {
		g := deadAdventurerGame(t, catalog, seed)
		out := captureStdout(t, func() { deadAdventurerSearch{}.Apply(g) })

		// A first-search ambush shows the ambush line and never reaches the
		// "Keep searching" prompt (which only appears from the 2nd search on).
		if !strings.Contains(out, "ambushes you!") || strings.Contains(out, "Keep searching") {
			continue
		}
		found = true

		for _, marker := range lootMarkers {
			if strings.Contains(out, marker) {
				t.Fatalf("seed %d: first-search ambush should grant no loot, but output has %q:\n%s",
					seed, marker, out)
			}
		}
	}

	if !found {
		t.Fatal("no seed produced a first-search ambush within the search budget")
	}
}
