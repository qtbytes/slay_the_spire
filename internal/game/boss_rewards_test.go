package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// An act boss pays 95–105 gold and offers Rare cards, and the random relic drop
// belongs to elites alone — the Boss relic chest is the boss's own screen.
// Reference: https://slay-the-spire.fandom.com/wiki/Bosses, data/global_statistics.md.
func TestGrantCombatRewards_BossPaysBossGoldAndDropsNoRandomRelic(t *testing.T) {
	g, _ := newTestGame(t)
	g.inBossCombat = true
	g.lastCombatWasElite = true // stale flag left by the last elite fight

	beforeGold := g.player.Gold
	beforeRelics := len(g.player.Relics)

	captureStdout(t, func() { g.grantCombatRewards() })

	if gained := g.player.Gold - beforeGold; gained < 95 || gained > 105 {
		t.Fatalf("expected 95–105 boss gold, got %d", gained)
	}
	if got := len(g.player.Relics); got != beforeRelics {
		t.Fatalf("expected no random relic from the boss, relic count %d → %d", beforeRelics, got)
	}
}

func TestGrantCombatRewards_BossCardRewardIsAllRare(t *testing.T) {
	g, catalog := newTestGame(t)
	g.inBossCombat = true

	out := captureStdout(t, func() { g.grantCombatRewards() })

	start := strings.Index(out, "Card reward:")
	if start < 0 {
		t.Fatalf("expected the boss to offer a card reward, got:\n%s", out)
	}
	offered := 0
	for _, line := range strings.Split(out[start:], "\n") {
		// Reward rows read "    1. Name (Type) [cost] Desc".
		dot := strings.Index(line, ". ")
		open := strings.Index(line, " (")
		if dot < 0 || open < dot {
			continue
		}
		name := line[dot+2 : open]
		data, ok := catalog.FindCardData(name)
		if !ok {
			continue
		}
		offered++
		if data.Rarity != core.RarityRare {
			t.Fatalf("boss card reward offered %s card %q:\n%s", data.Rarity, name, out)
		}
	}
	if offered != 3 {
		t.Fatalf("expected 3 cards offered, counted %d in:\n%s", offered, out)
	}
}

// Normal and elite rewards keep rolling the weighted pool, so the boss's
// rare-only reward must not leak into them.
func TestGrantCombatRewards_NonBossCardRewardKeepsWeightedRarity(t *testing.T) {
	g, _ := newTestGame(t)
	g.inBossCombat = false

	rare, total := 0, 0
	for range 40 {
		for _, c := range g.player.GenCardReward(g.rng, 3) {
			total++
			if c.Rarity == core.RarityRare {
				rare++
			}
		}
	}
	if total == 0 || rare == total {
		t.Fatalf("expected the weighted pool to offer non-rare cards, got %d/%d rare", rare, total)
	}
}

func TestGenBossCardReward_OffersOnlyDistinctRares(t *testing.T) {
	g, _ := newTestGame(t)

	for range 20 {
		rewards := g.player.GenBossCardReward(g.rng, 3)
		if len(rewards) != 3 {
			t.Fatalf("expected 3 cards, got %d", len(rewards))
		}
		seen := make(map[string]bool, 3)
		for _, c := range rewards {
			if c.Rarity != core.RarityRare {
				t.Fatalf("expected only Rare cards, got %s card %q", c.Rarity, c.Name)
			}
			if seen[c.Name] {
				t.Fatalf("expected distinct cards, %q offered twice", c.Name)
			}
			seen[c.Name] = true
		}
	}
}
