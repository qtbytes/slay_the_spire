package game

import (
	"regexp"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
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

// The colorless shelf is a separate heading, not a separate format: those cards
// cost energy to play like any other, so the row names their type and cost too.
func TestRunShop_ColorlessRowsShowTypeAndCost(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 1000
	g.queuedInputs = []uint{15} // leave

	out := captureStdout(t, func() { g.runShop() })

	_, after, ok := strings.Cut(out, "  Colorless:\n")
	if !ok {
		t.Fatalf("expected a Colorless section in the shop, got:\n%s", out)
	}
	rows, _, ok := strings.Cut(after, "  Potions:")
	if !ok {
		t.Fatalf("expected a Potions section after the colorless one, got:\n%s", out)
	}
	labelled := regexp.MustCompile(`^\s+\d+\. \S.*\((Attack|Skill|Power)\) \[[^\]]+\] +\d+ gold — `)
	listed := 0
	for _, row := range strings.Split(strings.TrimRight(rows, "\n"), "\n") {
		if !labelled.MatchString(row) {
			t.Fatalf("expected the colorless row to name its type and cost, got %q", row)
		}
		listed++
	}
	if listed != 2 {
		t.Fatalf("expected 2 colorless cards on the shelf, got %d:\n%s", listed, out)
	}
}

// The removal menu lists each card's cost and text, like every other card
// prompt — a bare list of names is not enough to choose from.
func TestShopRemoveCard_ShowsCostAndDescription(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Flex"),
	}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.shopRemoveCard() })

	for _, want := range []string{
		"Remove a card for",
		"Bash", "Deal 8 damage. Apply 2 Vulnerable.",
		"Flex", "Gain 2 Strength.",
		"[2]", // Bash's cost
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected the removal menu to show %q, got:\n%s", want, out)
		}
	}
}

// The shop must not offer to remove a card that can never leave the deck.
func TestShopRemoveCard_HidesUnremovableCards(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		core.NewCard(curse, core.ResolveCardEffect(curse.Name)),
	}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.shopRemoveCard() })

	if strings.Contains(out, "Necronomicurse") {
		t.Fatalf("expected the shop not to offer the unremovable curse, got:\n%s", out)
	}
	// The removable card is the one that went.
	if len(g.player.Deck) != 1 || g.player.Deck[0].Name != "Necronomicurse" {
		t.Fatalf("expected Bash to be removed and the curse to stay, deck: %v", g.player.Deck)
	}
}

// A deck of nothing but unremovable cards charges nothing.
func TestShopRemoveCard_ChargesNothingWhenNothingCanGo(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.player.Deck = []*core.Card{core.NewCard(curse, core.ResolveCardEffect(curse.Name))}

	var removed bool
	captureStdout(t, func() { removed = g.shopRemoveCard() })

	if removed {
		t.Fatal("expected the removal to report failure")
	}
	if g.player.Gold != 500 {
		t.Fatalf("expected no gold to be spent, got %d", g.player.Gold)
	}
	if len(g.player.Deck) != 1 {
		t.Fatalf("expected the deck untouched, got %v", g.player.Deck)
	}
}

// Backing out of the removal costs nothing and leaves the deck alone.
func TestShopRemoveCard_CancelChargesNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Flex"),
	}
	g.queuedInputs = []uint{3} // the Cancel row, after the two cards

	var removed bool
	out := captureStdout(t, func() { removed = g.shopRemoveCard() })

	if !strings.Contains(out, "3. Cancel") {
		t.Fatalf("expected a Cancel row after the cards, got:\n%s", out)
	}
	if removed {
		t.Fatal("expected Cancel to report that nothing was removed")
	}
	if g.player.Gold != 500 {
		t.Fatalf("expected no gold spent on Cancel, got %d", g.player.Gold)
	}
	if len(g.player.Deck) != 2 {
		t.Fatalf("expected the deck untouched, got %v", g.player.Deck)
	}
}

// Cancelling leaves the removal on the shelf, so it can still be bought later.
func TestShopRemoveCard_CancelKeepsTheOptionAvailable(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Bash")}

	// Cancel, then actually remove.
	g.queuedInputs = []uint{2}
	var first bool
	captureStdout(t, func() { first = g.shopRemoveCard() })
	if first {
		t.Fatal("expected the first attempt to be cancelled")
	}

	g.queuedInputs = []uint{1}
	var second bool
	captureStdout(t, func() { second = g.shopRemoveCard() })
	if !second {
		t.Fatal("expected the removal to still be available after cancelling")
	}
	if len(g.player.Deck) != 0 {
		t.Fatalf("expected Bash to be removed, got %v", g.player.Deck)
	}
}

// Picking a card still works, and still charges.
func TestShopRemoveCard_ChoosingACardStillCharges(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.queuedInputs = []uint{1}

	var removed bool
	captureStdout(t, func() { removed = g.shopRemoveCard() })

	if !removed || len(g.player.Deck) != 0 {
		t.Fatalf("expected Bash removed, removed=%v deck=%v", removed, g.player.Deck)
	}
	if g.player.Gold != 425 {
		t.Fatalf("expected 75 gold spent, got %d", g.player.Gold)
	}
}
