package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w

	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	fn()

	_ = w.Close()
	os.Stdout = old
	out := <-done
	_ = r.Close()
	return out
}

func TestRead_QueuedInputsSupportsMultiDigitChoices(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{12}

	if got := g.Read(15); got != 12 {
		t.Fatalf("expected queued multi-digit choice 12, got %d", got)
	}
}

func TestActivePowerSummary_IncludesUsedPowerCards(t *testing.T) {
	g, _ := newTestGame(t)

	g.player.CombustDamage = 5
	g.player.DarkEmbrace = 1
	g.player.Metallicize = 3
	g.player.Juggernaut = 5
	g.player.Barricade = true
	g.player.Corruption = true

	got := g.activePowerSummary()

	for _, want := range []string{
		"Combust 5",
		"Dark Embrace 1",
		"Metallicize 3",
		"Juggernaut 5",
		"Barricade",
		"Corruption",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected active power summary %q to contain %q", got, want)
		}
	}
}

func TestPrintPileView_DrawPileHiddenWithoutFrozenEye(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Inflame"),
		mustIroncladCard(t, catalog, "Barricade"),
	}

	out := captureStdout(t, func() {
		g.printPileView("Draw Pile", g.player.DrawPile, false)
	})

	if !strings.Contains(out, "Order hidden without Frozen Eye. Showing cards sorted by rarity.") {
		t.Fatalf("expected hidden draw pile message, got %q", out)
	}
	for _, want := range []string{
		"1. [3] Barricade",
		"2. [1] Inflame",
		"3. [1] Strike",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected draw pile listing %q to contain %q", out, want)
		}
	}
}

func TestPrintPileView_DrawPileOrderedWithFrozenEye(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	out := captureStdout(t, func() {
		g.printPileView("Draw Pile", g.player.DrawPile, true)
	})

	if !strings.Contains(out, "1. [1] Defend") {
		t.Fatalf("expected Frozen Eye ordered draw pile to show top card first, got %q", out)
	}
	if !strings.Contains(out, "2. [2] Bash") {
		t.Fatalf("expected Frozen Eye ordered draw pile to show second card next, got %q", out)
	}
	if !strings.Contains(out, "3. [1] Strike") {
		t.Fatalf("expected Frozen Eye ordered draw pile to show bottom card last, got %q", out)
	}
}

func TestRemoveDead_LooterRefundsStolenGoldOnDeath(t *testing.T) {
	g, _ := newTestGame(t)
	g.Gold = 100
	looter := newDummyEnemy(0)
	looter.Name = "Looter"
	looter.GoldStolen = 30
	g.foes = []*en.Enemy{looter}

	g.removeDead()

	if got := g.Gold; got != 130 {
		t.Fatalf("expected looter death to refund stolen gold to 130, got %d", got)
	}
	if looter.GoldStolen != 0 {
		t.Fatalf("expected looter stolen gold tracker reset to 0, got %d", looter.GoldStolen)
	}
}
func TestPurifierDefinitionHasRemoveChoice(t *testing.T) {
	event := NewPurifierEvent()
	if event.Name != "Purifier" {
		t.Fatalf("expected Purifier event name, got %q", event.Name)
	}
	if len(event.Choices) != 2 {
		t.Fatalf("expected Purifier to have 2 choices, got %d", len(event.Choices))
	}
	if got := event.Choices[0].Label; got != "Pray" {
		t.Fatalf("expected first Purifier choice to be Pray, got %q", got)
	}
}

func TestTransmogrifierDefinitionHasTransformChoice(t *testing.T) {
	event := NewTransmogrifierEvent()
	if event.Name != "Transmogrifier" {
		t.Fatalf("expected Transmogrifier event name, got %q", event.Name)
	}
	if len(event.Choices) != 2 {
		t.Fatalf("expected Transmogrifier to have 2 choices, got %d", len(event.Choices))
	}
	if got := event.Choices[0].Label; got != "Pray" {
		t.Fatalf("expected first Transmogrifier choice to be Pray, got %q", got)
	}
}

func TestUpgradeShrineDefinitionHasUpgradeChoice(t *testing.T) {
	event := NewUpgradeShrineEvent()
	if event.Name != "Upgrade Shrine" {
		t.Fatalf("expected Upgrade Shrine event name, got %q", event.Name)
	}
	if len(event.Choices) != 2 {
		t.Fatalf("expected Upgrade Shrine to have 2 choices, got %d", len(event.Choices))
	}
	if got := event.Choices[0].Label; got != "Pray" {
		t.Fatalf("expected first Upgrade Shrine choice to be Pray, got %q", got)
	}
}
