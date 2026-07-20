package main

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

// TestPowerStacksAndTurnHooks verifies the power system's core contract:
// applying the same power stacks its amount, and the start-of-turn hook fires.
func TestPowerStacksAndTurnHooks(t *testing.T) {
	g, _ := newTestGame(t)

	g.player.AddPower(core.PowerDemonForm, 2)
	g.player.AddPower(core.PowerDemonForm, 3) // stacks to 5
	if got := g.player.PowerAmount(core.PowerDemonForm); got != 5 {
		t.Fatalf("expected Demon Form to stack to 5, got %d", got)
	}

	strBefore := g.player.Strength
	g.player.TickPowersStartOfTurn(g)
	if got := g.player.Strength - strBefore; got != 5 {
		t.Fatalf("expected Demon Form to grant 5 Strength on turn start, got %d", got)
	}
}

// TestCombustDamageStacks proves the migration fixed the old overwrite bug:
// two Combusts now deal summed damage to all enemies at end of turn.
func TestCombustDamageStacks(t *testing.T) {
	g, _ := newTestGame(t)
	target := newDummyEnemy(20)
	g.foes = []*en.Enemy{target}

	g.player.AddPower(core.PowerCombust, 5)
	g.player.AddPower(core.PowerCombust, 5) // stacks to 10, not overwrites

	g.player.TickPowersEndOfTurn(g)

	if target.HP != 10 {
		t.Fatalf("expected Combust to deal 10 stacked damage (20 -> 10), got HP %d", target.HP)
	}
}
