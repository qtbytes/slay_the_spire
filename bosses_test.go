package main

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

func newBossTestGame(t *testing.T) *Game {
	t.Helper()

	catalog, err := LoadCardCatalog()
	if err != nil {
		t.Fatalf("LoadCardCatalog: %v", err)
	}

	g := &Game{
		rng:       core.NewRng(1),
		maxEnergy: 3,
	}
	ic := NewIronclad(catalog)
	g.role = &ic.Role
	g.initCombat()
	return g
}

func TestHexaghostDividerUsesCurrentPlayerHP(t *testing.T) {
	g := newBossTestGame(t)
	boss := en.NewHexaghost(core.NewRng(1))

	g.role.HP = 60
	before := g.role.HP

	divider := boss.Intent(g.role)
	if divider != "Activate (Buff)" {
		t.Fatalf("expected opening intent Activate, got %q", divider)
	}

	boss.TakeTurn(g.role, g.rng) // Activate
	intent := boss.Intent(g.role)
	if intent != "Divider (Attack) — 6 * 6" {
		t.Fatalf("expected Divider intent '6 * 6', got %q", intent)
	}

	boss.TakeTurn(g.role, g.rng) // Divider
	gotLoss := int(before - g.role.HP)
	wantLoss := 6 * 6
	if gotLoss != wantLoss {
		t.Fatalf("expected Divider to deal %d total damage, got %d", wantLoss, gotLoss)
	}
}

func TestHexaghostInfernoEmpowersFutureSearBurns(t *testing.T) {
	g := newBossTestGame(t)
	boss := en.NewHexaghost(core.NewRng(1))

	// Advance:
	// Activate -> Divider -> Sear -> Tackle -> Sear -> Inflame -> Tackle -> Sear -> Inferno
	for i := 0; i < 8; i++ {
		boss.TakeTurn(g.role, g.rng)
		g.role.StatusCards = nil
	}

	if got := boss.Intent(g.role); got != "Inferno (Attack) — 4 * 6" {
		t.Fatalf("expected Inferno intent, got %q", got)
	}

	boss.TakeTurn(g.role, g.rng) // Inferno
	if len(g.role.StatusCards) != 3 {
		t.Fatalf("expected Inferno to add 3 Burns, got %d", len(g.role.StatusCards))
	}
	for i, c := range g.role.StatusCards {
		if c.Name != "Burn" {
			t.Fatalf("expected Burn at index %d, got %q", i, c.Name)
		}
		if c.Upgraded {
			t.Fatalf("expected Inferno-added Burn to be unupgraded at index %d", i)
		}
	}
	g.role.StatusCards = nil

	if got := boss.Intent(g.role); got != "Sear (Attack) — 8 dmg" {
		t.Fatalf("expected next intent Sear with Strength scaling, got %q", got)
	}

	boss.TakeTurn(g.role, g.rng) // Sear after Inferno
	if len(g.role.StatusCards) != 1 {
		t.Fatalf("expected Sear to add 1 Burn, got %d", len(g.role.StatusCards))
	}
	if !g.role.StatusCards[0].Upgraded {
		t.Fatalf("expected Sear after Inferno to add Burn+")
	}
}

