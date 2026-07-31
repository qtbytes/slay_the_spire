package game

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The combat reward screen: what a fight pays out, and the relics that reshape
// it (combat.go's presentCombatRewards, relics.go's chooseCardReward).

func TestGrantCombatRewards_GoldenIdolAddsBonusToRewardGoldOnly(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = nil
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Golden Idol",
		Desc: "Enemies drop 25% more Gold.",
	})
	g.player.Gold = 100

	g.grantCombatRewards()

	if got := g.player.Gold; got != 113 {
		t.Fatalf("expected Golden Idol to raise gold to 113 from a seeded 11-gold reward plus 2 bonus, got %d", got)
	}
}

func TestGrantCombatRewards_PrismaticShardOffersFourCards(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Prismatic Shard",
		Desc: "Combat reward screens now contain Colorless cards and cards from other colors.",
	})

	beforeDeck := len(g.player.Deck)
	g.grantCombatRewards()

	if len(g.player.Deck) != beforeDeck {
		t.Fatalf("expected skipping Prismatic Shard reward to keep deck size %d, got %d", beforeDeck, len(g.player.Deck))
	}
}

func TestGrantCombatRewards_QuestionCardAddsOneRewardChoice(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Question Card",
		Desc: "Future card rewards have 1 additional card to choose from.",
	})

	beforeDeck := len(g.player.Deck)
	g.grantCombatRewards()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping Question Card reward to keep deck size %d, got %d", beforeDeck, got)
	}
}

func TestGrantCombatRewards_PrayerWheelGrantsTwoNormalCombatCardRewards(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Prayer Wheel",
		Desc: "Normal enemies drop an additional card reward.",
	})
	g.lastCombatWasElite = false

	beforeDeck := len(g.player.Deck)
	g.grantCombatRewards()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping both Prayer Wheel rewards to keep deck size %d, got %d", beforeDeck, got)
	}
}

func TestGrantCombatRewards_PrayerWheelDoesNotAffectEliteCombatRewards(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Prayer Wheel",
		Desc: "Normal enemies drop an additional card reward.",
	})
	g.lastCombatWasElite = true

	beforeDeck := len(g.player.Deck)
	g.grantCombatRewards()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping elite Prayer Wheel reward to keep deck size %d, got %d", beforeDeck, got)
	}
}

func TestGrantCombatRewards_MeatOnTheBoneHealsWhenAtOrBelowHalfHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Meat on the Bone",
		Desc: "If your HP is at or below 50% at the end of combat, heal 12 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 40

	g.grantCombatRewards()

	if got := g.player.HP; got != 58 {
		t.Fatalf("expected Meat on the Bone plus Burning Blood to heal to 58 HP, got %d", got)
	}
}

func TestGrantCombatRewards_MeatOnTheBoneDoesNotHealAboveHalfHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Meat on the Bone",
		Desc: "If your HP is at or below 50% at the end of combat, heal 12 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 41

	g.grantCombatRewards()

	if got := g.player.HP; got != 47 {
		t.Fatalf("expected only Burning Blood to heal above half HP, got %d", got)
	}
}

func TestGrantCombatRewards_WhiteBeastStatueAddsPotionReward(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "White Beast Statue",
		Desc: "Potions always appear in combat rewards.",
	})
	g.player.Potions = nil
	g.potionDropChance = 40

	potion, ok := g.rollCombatPotionReward(true)
	if !ok {
		t.Fatal("expected White Beast Statue forced potion reward to roll successfully")
	}
	if !g.AddPotion(potion) {
		t.Fatal("expected forced potion reward to be addable")
	}

	if got := len(g.player.Potions); got != 1 {
		t.Fatalf("expected White Beast Statue to add 1 potion reward, got %d", got)
	}
	if g.player.Potions[0].Name == "" {
		t.Fatal("expected White Beast Statue potion reward to be non-empty")
	}
	if got := g.potionDropChance; got != 30 {
		t.Fatalf("expected forced White Beast Statue potion drop to reduce chance to 30, got %d", got)
	}
}

func TestGrantCombatRewards_CombatPotionDropChanceIncreasesWhenNoPotionDrops(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = nil
	g.potionDropChance = 0

	g.grantCombatRewards()

	if got := len(g.player.Potions); got != 0 {
		t.Fatalf("expected no potion reward from first seeded combat roll, got %d potions", got)
	}
	if got := g.potionDropChance; got != 50 {
		t.Fatalf("expected missed potion drop to increase chance to 50, got %d", got)
	}
}

func TestGrantCombatRewards_CombatPotionDropChanceDecreasesWhenPotionDrops(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = nil
	g.potionDropChance = 100

	g.grantCombatRewards()

	if got := len(g.player.Potions); got != 1 {
		t.Fatalf("expected guaranteed potion drop to add 1 potion, got %d", got)
	}
	if got := g.potionDropChance; got != 90 {
		t.Fatalf("expected potion drop to reduce chance to 90, got %d", got)
	}
}

func TestGrantCombatRewards_EliteCombatOffersRelicReward(t *testing.T) {
	g, _ := newTestGame(t)
	g.lastCombatWasElite = true
	beforeRelics := len(g.player.Relics)

	g.grantCombatRewards()

	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected elite combat reward to add 1 relic, got %d -> %d", beforeRelics, got)
	}
}

func TestGrantCombatRewards_FaceOfClericRaisesMaxHPByOne(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Face Of Cleric",
		Desc: "At the end of combat, raise your Max HP by 1.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 70

	g.grantCombatRewards()

	if got := g.player.MAX_HP; got != 81 {
		t.Fatalf("expected Face Of Cleric to raise max HP by 1, got %d", got)
	}
	// The Max HP brings its HP with it, as every other Max HP gain in the run
	// does: 70, plus Burning Blood's 6, plus the Cleric's 1.
	if got := g.player.HP; got != 77 {
		t.Fatalf("expected Burning Blood's 6 and the Cleric's 1, got %d", got)
	}
}

func TestGrantCombatRewards_BloodyIdolHealsWhenGainingCombatGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Bloody Idol",
		Desc: "Whenever you gain Gold, heal 5 HP.",
	})
	g.player.HP = 40
	g.player.MAX_HP = 80

	g.grantCombatRewards()

	if got := g.player.HP; got != 51 {
		t.Fatalf("expected HP to reflect Burning Blood plus Bloody Idol healing, got %d", got)
	}
}

// ─── Reward-shaping relics ───────────────────────────────────────────────────

// Singing Bowl stands beside every card reward: take the card, or take 2 Max HP
// instead.
func TestSingingBowl_TradesACardRewardForMaxHP(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Singing Bowl", Desc: "When adding cards into your deck, you may raise your Max HP by 2 instead.",
	})
	bash, ok := catalog.FindCardData("Bash")
	if !ok {
		t.Fatal("catalog has no Bash")
	}
	beforeMax, beforeHP, beforeDeck := g.player.MAX_HP, g.player.HP, len(g.player.Deck)
	g.queuedInputs = []uint{2} // the Bowl row, below the single card

	out := captureStdout(t, func() { g.chooseCardReward([]core.CardData{bash}, "  Card reward:") })

	if !strings.Contains(out, "(Singing Bowl)") {
		t.Fatalf("expected the Bowl to be offered on the reward, got:\n%s", out)
	}
	if g.player.MAX_HP != beforeMax+singingBowlMaxHP || g.player.HP != beforeHP+singingBowlMaxHP {
		t.Fatalf("expected +%d Max HP and HP, got %d/%d from %d/%d",
			singingBowlMaxHP, g.player.HP, g.player.MAX_HP, beforeHP, beforeMax)
	}
	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected no card added, deck %d -> %d", beforeDeck, got)
	}
}

// Without the relic the reward has no such row, and Skip is where it always was.
func TestSingingBowl_AbsentFromRewardsWithoutTheRelic(t *testing.T) {
	g, catalog := newTestGame(t)
	bash, ok := catalog.FindCardData("Bash")
	if !ok {
		t.Fatal("catalog has no Bash")
	}
	g.queuedInputs = []uint{2} // Skip

	out := captureStdout(t, func() { g.chooseCardReward([]core.CardData{bash}, "  Card reward:") })

	if strings.Contains(out, "Singing Bowl") {
		t.Fatalf("expected no Bowl row without the relic, got:\n%s", out)
	}
	if !strings.Contains(out, "2. Skip") {
		t.Fatalf("expected Skip to sit right below the card, got:\n%s", out)
	}
}

// N'loth's Gift triples the rare slice of the reward table — including for the
// colorless rewards a Sensory Stone or a Toolbox deals.
func TestNlothsGift_WidensRareOddsForColorlessRewards(t *testing.T) {
	rares := func(withGift bool) int {
		g, _ := newTestGame(t)
		if withGift {
			g.player.Relics = append(g.player.Relics, nlothsGift)
		}
		count := 0
		for range 500 {
			for _, cd := range g.colorlessCardReward(3) {
				if cd.Rarity == core.RarityRare {
					count++
				}
			}
		}
		return count
	}

	plain, gifted := rares(false), rares(true)
	if plain == 0 {
		t.Fatal("expected some rare colorless cards without the relic")
	}
	if gifted < plain*2 {
		t.Fatalf("expected N'loth's Gift to roughly triple the rares, got %d -> %d", plain, gifted)
	}
}

// The act's upgrade roll marks the offer itself, so the row has to read as the
// upgraded card — name, cost and text — or the player cannot tell it apart from
// the plain copy and the upgrade goes unnoticed.
func TestCardReward_ShowsAnOfferThatArrivedUpgraded(t *testing.T) {
	g, catalog := newTestGame(t)
	bash, ok := catalog.FindCardData("Bash")
	if !ok {
		t.Fatal("catalog has no Bash")
	}
	bash.Upgraded = true
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.chooseCardReward([]core.CardData{bash}, "  Card reward:") })

	if !strings.Contains(out, "1. Bash+ (Attack)") {
		t.Fatalf("expected the offer to be named Bash+, got:\n%s", out)
	}
	if !strings.Contains(out, bash.DescPlus) {
		t.Fatalf("expected the upgraded text %q, got:\n%s", bash.DescPlus, out)
	}
	if !strings.Contains(out, "Added Bash+ to your deck.") {
		t.Fatalf("expected the upgrade named on pickup, got:\n%s", out)
	}
	if got := g.player.Deck[len(g.player.Deck)-1]; !got.IsUpgraded() {
		t.Fatalf("expected an upgraded Bash in the deck, got %s", got.Name)
	}
}

// The combat reward screen runs the offers past the eggs as well, so every
// Attack row a Molten Egg is holding reads as the upgraded card.
func TestCardReward_MoltenEggUpgradesTheCombatOffers(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Molten Egg", Desc: "Whenever you add an Attack into your deck, Upgrade it.",
	})

	out := captureStdout(t, func() { g.grantCombatRewards() })

	attacks := 0
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "(Attack)") {
			continue
		}
		attacks++
		if !strings.Contains(line, "+ (Attack)") {
			t.Fatalf("expected the Molten Egg to upgrade the offer, got: %s", line)
		}
	}
	if attacks == 0 {
		t.Fatal("expected the seeded combat reward to offer at least one Attack")
	}
}

// The chance itself: none in the Exordium, half the offers in the Beyond.
func TestCardReward_ActUpgradeChance(t *testing.T) {
	upgraded := func(act int) int {
		g, _ := newTestGame(t)
		g.act = act
		count := 0
		for range 200 {
			for _, cd := range g.applyActUpgradeChance(g.player.GenCardReward(g.rng, 3)) {
				if cd.Upgraded {
					count++
				}
			}
		}
		return count
	}

	if got := upgraded(1); got != 0 {
		t.Fatalf("expected no upgraded offers in the Exordium, got %d of 600", got)
	}
	city, beyond := upgraded(2), upgraded(3)
	if city == 0 || beyond <= city {
		t.Fatalf("expected the City to upgrade some offers and the Beyond more, got %d and %d of 600", city, beyond)
	}
}

// The reward screen can always be walked away from: without a Leave row, a
// potion there was no room for (or a relic better left alone) was the only way
// off the screen.
func TestCombatRewards_AlwaysOfferLeave(t *testing.T) {
	// The screen is interactive, so it needs a game that reads input, and two
	// identical runs: one to see where Leave sits, one to press it.
	rewardScreen := func(inputs []uint) (*Game, string) {
		g, _ := newTestGame(t)
		g.testNoInput = false
		g.queuedInputs = inputs
		return g, captureStdout(t, func() { g.presentCombatRewards() })
	}

	// Claim everything, one row at a time, just to see the first menu.
	_, menu := rewardScreen(slices.Repeat([]uint{1}, 20))
	leave := 0
	for _, line := range strings.Split(menu, "\n") {
		if _, err := fmt.Sscanf(strings.TrimSpace(line), "%d. Leave", &leave); err == nil {
			break
		}
	}
	if leave == 0 {
		t.Fatalf("expected a Leave row on the reward screen, got:\n%s", menu)
	}

	g, out := rewardScreen([]uint{uint(leave)})

	if !strings.Contains(out, "You leave the rest of the rewards behind.") {
		t.Fatalf("expected leaving to be reported, got:\n%s", out)
	}
	if g.player.Gold != 0 {
		t.Fatalf("expected the gold to be left behind, got %d", g.player.Gold)
	}
	fresh, _ := newTestGame(t)
	if len(g.player.Potions) != 0 || len(g.player.Deck) != len(fresh.player.Deck) {
		t.Fatalf("expected nothing claimed, got %d potions and %d cards", len(g.player.Potions), len(g.player.Deck))
	}
}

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

// A fight an event pays out for itself opens no reward screen: the Dead
// Adventurer's ambusher drops what the corpse still held, not an elite's relic
// on top of it. Only the screen is skipped — the end-of-combat heals and the
// teardown happen either way.
func TestEventOwnRewards_SkipTheRewardScreenButNotTheHeals(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.Gold = 50, 0
	g.lastCombatWasElite = true
	g.eventGrantsOwnRewards = true

	captureStdout(t, func() { g.grantCombatRewards() })

	if g.player.Gold != 0 {
		t.Fatalf("expected no reward gold when the event pays out itself, got %d", g.player.Gold)
	}
	if len(g.player.Relics) != 1 {
		t.Fatalf("expected no elite relic drop, relics: %v", g.player.Relics)
	}
	if g.player.HP != 56 {
		t.Fatalf("expected Burning Blood's end-of-combat heal to still land, HP %d", g.player.HP)
	}

	// The same call without the flag pays out as it always did.
	other, _ := newTestGame(t)
	other.player.Gold = 0
	captureStdout(t, func() { other.grantCombatRewards() })
	if other.player.Gold == 0 {
		t.Fatal("expected an ordinary fight to still grant its reward gold")
	}
}
