package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The combat loop itself: whose Block survives whose turn, what a full hand
// does to a draw, and which pool a fight is drawn from.

// centurionAndMystic sets up the pair with their Allies wired, as the encounter
// spawner does.
func centurionAndMystic(t *testing.T, g *Game) (*en.Enemy, *en.Enemy) {
	t.Helper()
	centurion := en.NewCenturion(g.rng)
	mystic := en.NewMystic(g.rng)
	g.foes = []*en.Enemy{centurion, mystic}
	for _, f := range g.foes {
		f.Allies = &g.foes
	}
	return centurion, mystic
}

// Protect shields the Mystic for 15, and the Mystic's own turn — later in the
// same phase — must not throw that shield away. The Mystic gains no Block of
// its own, so any Block it holds afterwards came from the Centurion.
func TestCenturionProtect_ShieldSurvivesTheMysticsTurn(t *testing.T) {
	const shieldAmount = 15

	shielded := 0
	for seed := uint64(0); seed < 40 && shielded < 5; seed++ {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.player.HP, g.player.MAX_HP = 5000, 5000
		centurion, mystic := centurionAndMystic(t, g)

		for range 6 {
			out := captureStdout(t, func() { g.runEnemyTurns() })
			centurion.HP, mystic.HP = centurion.MAX_HP, mystic.MAX_HP

			if !strings.Contains(out, "raises its shield over Mystic") {
				continue
			}
			shielded++
			if mystic.Block < shieldAmount {
				t.Fatalf("seed %d: the Centurion shielded the Mystic for %d, but it ended the phase on %d Block",
					seed, shieldAmount, mystic.Block)
			}
		}
	}

	if shielded == 0 {
		t.Fatal("the Centurion never used Protect across 40 seeds — the test proved nothing")
	}
}

// Last round's Block is still shed, or enemies would hoard it forever.
func TestEnemyTurns_ShedsLastRoundsBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	foe := en.NewCultist(g.rng)
	g.foes = []*en.Enemy{foe}
	foe.Block = 12

	captureStdout(t, func() { g.runEnemyTurns() })

	if foe.Block != 0 {
		t.Fatalf("expected last round's Block to be shed, got %d", foe.Block)
	}
}

// Barricade keeps its Block through the shed.
func TestEnemyTurns_BarricadeKeepsItsBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	foe := en.NewCultist(g.rng)
	foe.AddPower(core.PowerBarricade, 1)
	g.foes = []*en.Enemy{foe}
	foe.Block = 12

	captureStdout(t, func() { g.runEnemyTurns() })

	if foe.Block != 12 {
		t.Fatalf("expected Barricade to keep its 12 Block, got %d", foe.Block)
	}
}

// Drawing and holding cards: what happens when the hand is full.

func TestDrawCards_StopsAtFullHandLeavingCardsInDrawPile(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < 9; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	captureStdout(t, func() { g.drawCards(3) })

	if got := len(g.player.Hand); got != maxHandSize {
		t.Fatalf("expected hand capped at %d, got %d", maxHandSize, got)
	}
	if got := len(g.player.DrawPile); got != 2 {
		t.Fatalf("expected 2 undrawn cards to remain in the draw pile, got %d", got)
	}
}

func TestAddCardToHand_FullHandRoutesToDiscardPile(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < maxHandSize; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}
	g.player.DiscardPile = nil

	captureStdout(t, func() { g.AddCardToHand(core.MakeWound()) })

	if got := len(g.player.Hand); got != maxHandSize {
		t.Fatalf("expected hand to stay at %d, got %d", maxHandSize, got)
	}
	if got := len(g.player.DiscardPile); got != 1 || g.player.DiscardPile[0].Name != "Wound" {
		t.Fatalf("expected the overflow Wound in the discard pile, got %v", g.player.DiscardPile)
	}
}

// Which encounter pool a fight is drawn from (game.go's
// shouldUseFirstThreeEncounterPool). The pools themselves are per act, in
// city_test.go and beyond_test.go.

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
