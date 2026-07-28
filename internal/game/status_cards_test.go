package game

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Burn deals damage at end of turn, so Block absorbs it — it is not direct HP
// loss. A player who blocked for it takes nothing.
func TestBurn_DamageIsAbsorbedByBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.GainRawBlock(6)
	g.player.Hand = []*core.Card{core.MakeBurn()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 20 {
		t.Fatalf("expected Block to absorb Burn's damage, got HP %d", got)
	}
	if got := g.player.Block; got != 4 {
		t.Fatalf("expected Burn's 2 damage to eat 2 Block, got %d", got)
	}
}

// Only the part Block does not cover reaches HP.
func TestBurn_PartialBlockLetsTheRemainderThrough(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.GainRawBlock(1)
	g.player.Hand = []*core.Card{core.MakeBurn()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 19 {
		t.Fatalf("expected 1 of Burn's 2 damage to get through 1 Block, got HP %d", got)
	}
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Burn to consume the Block, got %d", got)
	}
}

func TestBurn_UnblockedDamageCostsHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.Hand = []*core.Card{core.MakeBurn()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 18 {
		t.Fatalf("expected Burn to deal 2 damage with no Block, got HP %d", got)
	}
}

// Regret says "lose HP", not "take damage": Block must not protect against it.
func TestCurseRegret_LosesHPThroughBlock(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP = 20
	g.player.GainRawBlock(10)
	g.player.Hand = []*core.Card{mustCurseCard(t, catalog, "Regret"), core.MakeBurn()}

	g.endPlayerTurn()

	// Regret counts the 2 cards in hand; Burn's 2 damage is absorbed by Block.
	if got := g.player.HP; got != 18 {
		t.Fatalf("expected Regret to drain 2 HP through Block, got HP %d", got)
	}
}
