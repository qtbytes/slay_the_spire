package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The relic view is the only place a relic's description can be read after the
// moment it was picked up, so it must show every relic with its text.
func TestPrintRelicView_ShowsEveryRelicWithItsDescription(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{
		{Name: "Burning Blood", Desc: "At the end of combat, heal 6 HP."},
		{Name: "Torii", Desc: "Whenever you would receive 5 or less unblocked Attack damage, reduce it to 1."},
	}

	out := captureStdout(t, func() { g.printRelicView() })

	for _, want := range []string{
		"Burning Blood", "At the end of combat, heal 6 HP.",
		"Torii", "reduce it to 1.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected the relic view to contain %q, got:\n%s", want, out)
		}
	}
}

// A counter relic shows its progress, the same way the status line does.
func TestPrintRelicView_ShowsCounterProgress(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{
		{Name: "Happy Flower", Desc: "Every 3 turns, gain [E]."},
	}
	g.player.RestorePersistentRelicCounters(map[string]int{"Happy Flower": 2})

	out := captureStdout(t, func() { g.printRelicView() })

	if !strings.Contains(out, "Happy Flower 2/3") {
		t.Fatalf("expected the counter in the relic view, got:\n%s", out)
	}
}

// With no relics it says so rather than printing an empty list.
func TestPrintRelicView_HandlesAnEmptyCollection(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = nil

	out := captureStdout(t, func() { g.printRelicView() })

	if !strings.Contains(out, "(none)") {
		t.Fatalf("expected the empty relic view to say so, got:\n%s", out)
	}
}

// The status line and the relic view name relics identically — they share one
// helper, and this pins that they cannot drift apart.
func TestRelicDisplayName_MatchesTheStatusLine(t *testing.T) {
	g, _ := newTestGame(t)
	plain := core.Relic{Name: "Anchor", Desc: "Start each combat with 10 Block."}
	counter := core.Relic{Name: "Happy Flower", Desc: "Every 3 turns, gain [E]."}
	g.player.Relics = []core.Relic{plain, counter}
	g.player.RestorePersistentRelicCounters(map[string]int{"Happy Flower": 1})

	if got := g.relicDisplayName(plain); got != "Anchor" {
		t.Errorf("expected a plain relic to render as its name, got %q", got)
	}
	if got := g.relicDisplayName(counter); got != "Happy Flower 1/3" {
		t.Errorf("expected the counter appended, got %q", got)
	}
}

// Pressing 'l' at any prompt opens the view, the way 'd' opens the deck.
func TestRelicKey_OpensTheRelicView(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{
		{Name: "Burning Blood", Desc: "At the end of combat, heal 6 HP."},
	}

	var handled bool
	out := captureStdout(t, func() { handled = g.handleGlobalKey(keyRelics) })

	if !handled {
		t.Fatal("expected 'l' to be handled as a global shortcut")
	}
	if !strings.Contains(out, "At the end of combat, heal 6 HP.") {
		t.Fatalf("expected the relic view to be rendered, got:\n%s", out)
	}
}

// The key must not collide with the ones already bound.
func TestRelicKey_DoesNotCollide(t *testing.T) {
	bound := map[byte]string{
		keyEndTurn: "end turn", keyQuit: "quit", keyMap: "map", keyDeck: "deck",
		keyDrawPile: "draw", keyDiscardPile: "discard", keyExhaustPile: "exhaust",
		keyPotion: "potion", keyRestart: "restart",
	}
	if what, taken := bound[keyRelics]; taken {
		t.Fatalf("the relic key %q is already bound to %s", keyRelics, what)
	}
}

// The prompt advertises the new key.
func TestCombatPrompt_AdvertisesTheRelicKey(t *testing.T) {
	g, _ := newTestGame(t)
	out := captureStdout(t, func() { g.printCombatState() })

	if !strings.Contains(out, "[L] relics") {
		t.Fatalf("expected the prompt to list the relic key, got:\n%s", out)
	}
}
