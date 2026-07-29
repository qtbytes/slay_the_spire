package game

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Reading the player's keys (input.go).

func TestRead_QueuedInputsSupportsMultiDigitChoices(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{12}

	if got := g.Read(15); got != 12 {
		t.Fatalf("expected queued multi-digit choice 12, got %d", got)
	}
}

// With a full 10-card hand, pressing '1' must wait: Enter confirms card 1,
// '0' extends to card 10. It must not instantly play card 1.
func TestReadHandSelection_TenCardHandWaitsForSecondDigit(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < 10; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}

	g.queuedKeys = []byte{'\r'} // '1' then Enter → card 1
	if idx, ok := g.readHandSelection('1'); !ok || idx != 0 {
		t.Fatalf("'1' + Enter: got idx=%d ok=%v, want idx=0 ok=true", idx, ok)
	}

	g.queuedKeys = []byte{'0'} // '1' then '0' → card 10
	if idx, ok := g.readHandSelection('1'); !ok || idx != 9 {
		t.Fatalf("'1' + '0': got idx=%d ok=%v, want idx=9 ok=true", idx, ok)
	}
}

// A leading digit that cannot begin a two-digit option resolves immediately
// (no wait), even with a 10-card hand.
func TestReadHandSelection_NonPrefixDigitResolvesImmediately(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < 10; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}

	// No queued keys: '5' must resolve without reading a second key.
	if idx, ok := g.readHandSelection('5'); !ok || idx != 4 {
		t.Fatalf("'5' on a 10-card hand: got idx=%d ok=%v, want idx=4 ok=true", idx, ok)
	}
}

// A small hand never waits and rejects out-of-range digits.
func TestReadHandSelection_SmallHandRejectsOutOfRange(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	if idx, ok := g.readHandSelection('2'); !ok || idx != 1 {
		t.Fatalf("'2' on a 2-card hand: got idx=%d ok=%v, want idx=1 ok=true", idx, ok)
	}
	captureStdout(t, func() {
		if idx, ok := g.readHandSelection('7'); ok {
			t.Fatalf("'7' on a 2-card hand: expected rejection, got idx=%d", idx)
		}
	})
}
