package game

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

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
