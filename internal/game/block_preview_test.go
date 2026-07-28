package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

func mustBlockCard(t *testing.T, catalog *cards.Catalog, name string) *core.Card {
	t.Helper()
	if data, ok := core.FindCard(catalog.Ironclad, name); ok {
		return core.NewCard(data, core.ResolveCardEffect(name))
	}
	if data, ok := core.FindCard(catalog.Colorless, name); ok {
		return core.NewCard(data, core.ResolveCardEffect(name))
	}
	t.Fatalf("block card %q not found in catalog", name)
	return nil
}

// Every registered block preview must equal the Block the card's own effect
// actually grants (at Dexterity 0, no Frail) — otherwise the hand tag would lie.
func TestBlockPreview_MatchesActualBlockGained(t *testing.T) {
	cards := []struct {
		name string
		base int
	}{
		{"Defend", 5}, {"Armaments", 5}, {"Iron Wave", 5}, {"Shrug It Off", 8},
		{"True Grit", 7}, {"Flame Barrier", 12}, {"Power Through", 15},
		{"Finesse", 2}, {"Good Instincts", 6}, {"Panic Button", 30},
	}
	for _, tc := range cards {
		t.Run(tc.name, func(t *testing.T) {
			g, catalog := newTestGame(t) // fresh game: some cards set per-turn state
			card := mustBlockCard(t, catalog, tc.name)
			g.player.Hand = nil
			g.player.Block = 0
			g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

			info, ok := core.BlockPreview(g.player, card)
			if !ok || info.Amount != tc.base {
				t.Fatalf("BlockPreview = %d (ok=%v), want base %d", info.Amount, ok, tc.base)
			}

			captureStdout(t, func() {
				card.Effect(g, g.player, &g.foes[0].Combatant, card)
			})
			if got := int(g.player.Block); got != tc.base {
				t.Fatalf("effect granted %d Block, but preview base is %d", got, tc.base)
			}
		})
	}
}

// The previewed tag runs through CalcBlock, so it reflects Dexterity and Frail
// exactly like the real gain.
func TestBlockPreview_TagReflectsDexterityAndFrail(t *testing.T) {
	g, catalog := newTestGame(t)
	defend := mustBlockCard(t, catalog, "Defend")

	info, _ := core.BlockPreview(g.player, defend)
	if got := g.player.CalcBlock(info.Amount); got != 5 {
		t.Fatalf("Defend at Dex 0: CalcBlock = %d, want 5", got)
	}

	g.player.Dexterity = 2
	if got := g.player.CalcBlock(info.Amount); got != 7 {
		t.Fatalf("Defend at Dex 2: CalcBlock = %d, want 7", got)
	}

	g.player.AddPower(core.PowerFrail, 1)
	if got := g.player.CalcBlock(info.Amount); got != 5 { // floor((5+2)*0.75)=5
		t.Fatalf("Defend at Dex 2 + Frail: CalcBlock = %d, want 5", got)
	}
}

// Playing a block card logs the Block gained (after Dexterity), and the log
// value matches the Block actually added.
func TestPlayCard_LogsBlockGainedWithDexterity(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Dexterity = 2
	defend := mustBlockCard(t, catalog, "Defend")
	g.player.Hand = []*core.Card{defend}
	g.player.Energy = 3
	g.player.Block = 0
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "gains 7 Block. (7)") {
		t.Fatalf("expected block-gain log 'gains 7 Block. (7)', got:\n%s", out)
	}
	if g.player.Block != 7 {
		t.Fatalf("expected 7 Block gained, got %d", g.player.Block)
	}
}
