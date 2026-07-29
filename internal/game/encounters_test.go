package game

import (
	"testing"
)

// Which encounter pool a fight is drawn from (game.go's
// shouldUseFirstThreeEncounterPool). The pools themselves are per act, in
// act2_test.go and act3_test.go.

func TestShouldUseFirstThreeEncounterPool_UsesCombatCountNotFloor(t *testing.T) {
	g, _ := newTestGame(t)
	g.floor = 10
	g.combatCount = 0

	if !g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected non-elite combat with combatCount 0 to use first-three encounter pool even on later floor")
	}

	g.combatCount = 2
	if !g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected non-elite combat with combatCount 2 to still use first-three encounter pool")
	}

	g.combatCount = 3
	if g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected non-elite combat with combatCount 3 not to use first-three encounter pool")
	}
}

func TestShouldUseFirstThreeEncounterPool_EliteNeverUsesFirstThreePool(t *testing.T) {
	g, _ := newTestGame(t)
	g.combatCount = 0

	if g.shouldUseFirstThreeEncounterPool(true) {
		t.Fatal("expected elite combat never to use first-three encounter pool")
	}
}

func TestShouldUseFirstThreeEncounterPool_EventBeforeCombatKeepsFirstThreeEligibility(t *testing.T) {
	g, _ := newTestGame(t)
	g.combatCount = 0

	if !g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected first combat after non-combat rooms to still use first-three encounter pool")
	}

	if got := g.combatCount; got != 0 {
		t.Fatalf("expected non-combat progression not to increment combat count, got %d", got)
	}
}
