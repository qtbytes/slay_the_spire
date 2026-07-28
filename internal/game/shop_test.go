package game

import (
	"strings"
	"testing"
)

// The merchant purges one card per visit. Once it has been used the row leaves
// the shelf, rather than reappearing at the next price up the ramp.
func TestRunShop_CardRemovalIsOfferedOnlyOnce(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 1000
	beforeDeck := len(g.player.Deck)
	// 14 = "Remove a card", 1 = the first deck card, then 14 = "Leave", which
	// has moved up a slot now that the removal row is gone.
	g.queuedInputs = []uint{14, 1, 14}

	out := captureStdout(t, func() { g.runShop() })

	if got := len(g.player.Deck); got != beforeDeck-1 {
		t.Fatalf("expected one card removed, got deck %d -> %d", beforeDeck, got)
	}
	if got := strings.Count(out, ". Remove a card"); got != 1 {
		t.Fatalf("expected the removal row to be listed once, got %d times:\n%s", got, out)
	}
	if !strings.Contains(out, "14. Leave") {
		t.Fatalf("expected Leave to move up a slot after the removal row went away:\n%s", out)
	}
	if !strings.Contains(out, "You leave the shop.") {
		t.Fatalf("expected the shop to close on the reused index, not to re-run removal:\n%s", out)
	}
}

// A removal that the player cannot afford leaves the offer standing.
func TestRunShop_FailedRemovalKeepsTheOffer(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 10 // below the 75 gold removal cost
	beforeDeck := len(g.player.Deck)
	g.queuedInputs = []uint{14, 15} // try to remove, then leave

	out := captureStdout(t, func() { g.runShop() })

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected no card removed, got deck %d -> %d", beforeDeck, got)
	}
	if got := strings.Count(out, ". Remove a card"); got != 2 {
		t.Fatalf("expected the removal row to survive a failed purchase, got %d listings:\n%s", got, out)
	}
}
