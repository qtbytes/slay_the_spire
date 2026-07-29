package game

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// TestConstrictedCostsHPEveryTurn proves the Spire Growth's grip does not count
// down: it takes the same HP at the end of every turn for the rest of the fight.
func TestConstrictedCostsHPEveryTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 60

	g.player.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 10)
	for turn := 1; turn <= 2; turn++ {
		g.player.TickPowersEndOfTurn(g)
		g.player.TickDebuffDurationsPlayer()
	}

	if g.player.HP != 40 {
		t.Fatalf("expected two turns of Constricted 10 to cost 20 HP (60 → 40), got %d", g.player.HP)
	}
	if got := g.player.PowerAmount(core.PowerConstricted); got != 10 {
		t.Fatalf("expected Constricted to stay at 10 stacks, got %d", got)
	}
}

// TestConstrictedIsDamageNotHPLoss proves Block soaks the grip: Constricted
// deals damage, so Block still standing at the end of the turn absorbs it and
// only the overflow costs HP.
func TestConstrictedIsDamageNotHPLoss(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 60
	g.player.Block = 6

	g.player.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 10)
	g.player.TickPowersEndOfTurn(g)

	if g.player.HP != 56 {
		t.Fatalf("expected Block 6 to soak 6 of Constricted 10 (60 → 56 HP), got %d", g.player.HP)
	}
	if g.player.Block != 0 {
		t.Fatalf("expected the Block to be spent, got %d", g.player.Block)
	}
}

// TestSlowScalesDamageWithCardsPlayed proves Slow reads the turn's card count,
// not a stack total, and that the count resets when the turn ends.
func TestSlowScalesDamageWithCardsPlayed(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(50)

	g.player.ApplyBuff(&g.player.Combatant, core.BuffSlow, 1)
	if got := attacker.CalcDamage(&g.player.Combatant, 10); got != 10 {
		t.Fatalf("expected Slow with no cards played to leave 10 damage alone, got %d", got)
	}

	for range 3 {
		g.player.TriggerCardPlayed(g, core.TypeAttack)
	}
	if got := attacker.CalcDamage(&g.player.Combatant, 10); got != 13 {
		t.Fatalf("expected 3 cards under Slow to raise 10 damage to 13, got %d", got)
	}

	g.player.TickPowersEndOfTurn(g)
	if got := attacker.CalcDamage(&g.player.Combatant, 10); got != 10 {
		t.Fatalf("expected Slow's tally to reset at end of turn, got %d damage", got)
	}
}

// TestDrawReductionCostsOneCardPerTurn proves Head Slam's debuff takes a card
// off the opening draw and expires on schedule.
func TestDrawReductionCostsOneCardPerTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.initCombat()

	foe := g.foes[0]
	foe.ApplyBuff(&g.player.Combatant, core.BuffDrawReduction, 2)
	if got := g.player.PowerAmount(core.PowerDrawReduction); got != 2 {
		t.Fatalf("expected 2 turns of Draw Reduction, got %d", got)
	}

	// The turn loop never discards here, so the hand is recycled by hand and each
	// turn's hand size is that turn's draw.
	drawnThisTurn := func() int {
		g.player.DiscardPile = append(g.player.DiscardPile, g.player.Hand...)
		g.player.Hand = nil
		captureStdout(t, func() { g.HandleUserTurn() })
		return len(g.player.Hand)
	}

	if got := drawnThisTurn(); got != 4 {
		t.Fatalf("expected Draw Reduction to deal 4 cards instead of 5, got %d", got)
	}
	if got := drawnThisTurn(); got != 4 {
		t.Fatalf("expected Draw Reduction to cost a card on its second turn too, got %d", got)
	}
	if got := drawnThisTurn(); got != 5 {
		t.Fatalf("expected a full 5-card hand once Draw Reduction expired, got %d", got)
	}
	if g.player.HasPower(core.PowerDrawReduction) {
		t.Fatalf("expected Draw Reduction to have expired after 2 turns")
	}
}

// TestFadingKillsItsOwner proves the Transient's timer, not its 999 HP, is what
// ends it.
func TestFadingKillsItsOwner(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(999)
	foe.AddPower(core.PowerFading, 2)

	foe.TickPowersEndOfTurn(g)
	if foe.HP == 0 {
		t.Fatalf("expected Fading 2 to survive its first tick")
	}
	foe.TickPowersEndOfTurn(g)
	if foe.HP != 0 {
		t.Fatalf("expected Fading to kill its owner on the second tick, HP %d", foe.HP)
	}
}

// TestRegenerateAndStrengthUpTickAtEndOfTurn covers the two traits that simply
// grow their owner every turn.
func TestRegenerateAndStrengthUpTickAtEndOfTurn(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(100)
	foe.HP = 80
	foe.AddPower(core.PowerRegenerate, 10)
	foe.AddPower(core.PowerStrengthUp, 3)

	foe.TickPowersEndOfTurn(g)
	if foe.HP != 90 {
		t.Fatalf("expected Regenerate 10 to heal 80 → 90, got %d", foe.HP)
	}
	if foe.Strength != 3 {
		t.Fatalf("expected Strength Up 3 to grant 3 Strength on its first turn, got %d", foe.Strength)
	}

	foe.TickPowersEndOfTurn(g)
	if foe.HP != 100 {
		t.Fatalf("expected Regenerate to cap at Max HP, got %d", foe.HP)
	}
	if foe.Strength != 6 {
		t.Fatalf("expected Strength Up to keep granting Strength, got %d", foe.Strength)
	}
}

// TestTimeWarpEndsTheTurnOnTheTwelfthCard proves the counter trips exactly once
// per twelve cards and asks the driver to end the turn.
func TestTimeWarpEndsTheTurnOnTheTwelfthCard(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(456)
	foe.AddPower(core.PowerTimeWarp, 1)

	for i := 1; i < 12; i++ {
		if foe.TickTimeWarp() {
			t.Fatalf("expected Time Warp to hold until the 12th card, tripped on %d", i)
		}
	}
	if !foe.TickTimeWarp() {
		t.Fatalf("expected the 12th card to trip Time Warp")
	}
	if foe.TickTimeWarp() {
		t.Fatalf("expected the counter to reset after tripping")
	}

	g.EndPlayerTurn()
	if !g.forcedTurnEnd {
		t.Fatalf("expected EndPlayerTurn to flag the turn for an early close")
	}
}

// TestVoidDrainsEnergyWhenDrawn proves the Void's cost lands as it enters the
// hand, and that an empty pool is not driven negative.
func TestVoidDrainsEnergyWhenDrawn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Energy = 3
	g.player.Hand = nil
	g.player.DrawPile = []*core.Card{core.MakeVoid(), core.MakeVoid()}

	g.drawCards(1)
	if g.player.Energy != 2 {
		t.Fatalf("expected drawing a Void to cost 1 Energy (3 → 2), got %d", g.player.Energy)
	}

	g.player.Energy = 0
	g.drawCards(1)
	if g.player.Energy != 0 {
		t.Fatalf("expected an empty Energy pool to stay at 0, got %d", g.player.Energy)
	}
}

// TestCleanseStripsTheBeyondsDebuffs proves Orange Pellets and the like treat
// the new statuses as debuffs.
func TestCleanseStripsTheBeyondsDebuffs(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(10)

	attacker.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 8)
	attacker.ApplyBuff(&g.player.Combatant, core.BuffSlow, 1)
	attacker.ApplyBuff(&g.player.Combatant, core.BuffDrawReduction, 2)

	g.player.ClearDebuffs()
	for _, id := range []core.PowerID{core.PowerConstricted, core.PowerSlow, core.PowerDrawReduction} {
		if g.player.HasPower(id) {
			t.Fatalf("expected a cleanse to strip %s", id)
		}
	}
}

// TestArtifactAbsorbsTheBeyondsDebuffs proves they route through ApplyBuff
// rather than being poked straight onto the player.
func TestArtifactAbsorbsTheBeyondsDebuffs(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(10)
	g.player.AddPower(core.PowerArtifact, 1)

	attacker.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 8)
	if g.player.HasPower(core.PowerConstricted) {
		t.Fatalf("expected Artifact to absorb Constricted")
	}
	if got := g.player.PowerAmount(core.PowerArtifact); got != 0 {
		t.Fatalf("expected the Artifact charge to be spent, %d left", got)
	}
}
