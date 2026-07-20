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

// TestExhaustBroadcastsToMultiplePowers proves the hook bus lets more than one
// power react to the same event — the single-slot OnCardExhausted closure could
// not scale to a second class's exhaust-reactive power without being edited.
func TestExhaustBroadcastsToMultiplePowers(t *testing.T) {
	g, catalog := newTestGame(t)

	g.player.AddPower(core.PowerDarkEmbrace, 1) // draw 1 on exhaust
	g.player.AddPower(core.PowerFeelNoPain, 3)  // gain 3 Block on exhaust
	g.player.Block = 0
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Strike")}

	handBefore := len(g.player.Hand)
	g.player.TriggerCardExhausted(g)

	if g.player.Block != 3 {
		t.Fatalf("expected Feel No Pain to grant 3 Block on exhaust, got %d", g.player.Block)
	}
	if got := len(g.player.Hand) - handBefore; got != 1 {
		t.Fatalf("expected Dark Embrace to draw 1 card on the same exhaust event, got %d", got)
	}
}

// TestJuggernautFiresFromCoreGainBlock proves a core-fired hook (OnGainBlock,
// dispatched from Role.GainRawBlock) reaches combat ops via the stored
// PowerContext — installCombatHooks called SetPowerContext.
func TestJuggernautFiresFromCoreGainBlock(t *testing.T) {
	g, _ := newTestGame(t)
	target := newDummyEnemy(20)
	g.foes = []*en.Enemy{target}

	g.player.AddPower(core.PowerJuggernaut, 5)
	g.player.GainRawBlock(1) // any Block gain should trigger Juggernaut

	if target.HP != 15 {
		t.Fatalf("expected Juggernaut to deal 5 damage on Block gain (20 -> 15), got HP %d", target.HP)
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
