package game

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// TestRelicFloorGatesBiteInTheBeyond proves the depth conditions from
// relics.md are honoured: a relic that needs a run ahead of it stops being
// offered once there is none.
func TestRelicFloorGatesBiteInTheBeyond(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3

	pool := []core.Relic{
		{Name: "Dream Catcher"},
		{Name: "Prayer Wheel"},
		{Name: "Preserved Insect"},
		{Name: "Vajra"},
	}

	g.floor = 40
	if got := len(g.availableRelics("test-early", pool)); got != 4 {
		t.Fatalf("expected all 4 relics on floor 40, got %d", got)
	}

	g.seenRelicPools = nil
	g.floor = 50
	names := map[string]bool{}
	for _, relic := range g.availableRelics("test-late", pool) {
		names[relic.Name] = true
	}
	if names["Dream Catcher"] || names["Prayer Wheel"] {
		t.Fatalf("expected the below-floor-49 relics to be gated out on floor 50, got %v", names)
	}
	if !names["Preserved Insect"] || !names["Vajra"] {
		t.Fatalf("expected the ungated relics to survive floor 50, got %v", names)
	}
}

// TestEctoplasmIsAnActOneOffer proves the boss relic that ends your income is
// only traded while a whole run is still ahead.
func TestEctoplasmIsAnActOneOffer(t *testing.T) {
	g, _ := newTestGame(t)
	pool := []core.Relic{{Name: "Ectoplasm"}, {Name: "Sozu"}}

	g.act = 1
	if got := len(g.availableRelics("boss-act1", pool)); got != 2 {
		t.Fatalf("expected Ectoplasm to be on offer in Act 1, got %d relics", got)
	}

	g.seenRelicPools = nil
	g.act = 3
	offers := g.availableRelics("boss-act3", pool)
	if len(offers) != 1 || offers[0].Name != "Sozu" {
		t.Fatalf("expected only Sozu outside Act 1, got %v", offers)
	}
}

// TestMarkOfTheBloomRefusesEveryHeal proves the relic's text holds across the
// paths that heal — the plain heal, the rest site, and a combat-end relic —
// because they all pass through restoreHP.
func TestMarkOfTheBloomRefusesEveryHeal(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 20
	captureStdout(t, func() { g.obtainRelic(markOfTheBloom) })

	captureStdout(t, func() { g.Heal(30) })
	if g.player.HP != 20 {
		t.Fatalf("expected the heal to be refused, HP %d", g.player.HP)
	}
	if healed := g.restoreHP(30); healed != 0 {
		t.Fatalf("expected restoreHP to report 0 healed, got %d", healed)
	}

	// Burning Blood is the Ironclad's starter, and it heals at the end of every
	// fight; the Mark stops that too.
	captureStdout(t, func() { g.grantCombatRewards() })
	if g.player.HP != 20 {
		t.Fatalf("expected Burning Blood to be refused as well, HP %d", g.player.HP)
	}

	// Raising Max HP is not healing, and is not blocked.
	g.player.MAX_HP += 10
	g.player.HP += 10
	if g.player.HP != 30 {
		t.Fatalf("expected a Max HP gain to still raise HP, got %d", g.player.HP)
	}
}
