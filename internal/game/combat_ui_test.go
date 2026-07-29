package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The combat screen itself (combat_ui.go): the header, the power line, and the
// pile views. The overlays that open over it are in ui_overlay_test.go.

func TestActivePowerSummary_IncludesUsedPowerCards(t *testing.T) {
	g, _ := newTestGame(t)

	g.player.AddPower(core.PowerCombust, 5)
	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.AddPower(core.PowerMetallicize, 3)
	g.player.AddPower(core.PowerJuggernaut, 5)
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

func TestPrintCombatState_ShowsTurnCounter(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.CombatTurnCount = 3
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	out := captureStdout(t, func() {
		g.printCombatState()
	})

	if !strings.Contains(out, "═══ Turn 3 │") {
		t.Fatalf("expected combat UI to show turn counter, got %q", out)
	}
}
