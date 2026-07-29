package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Relics whose whole effect happens the moment they are picked up
// (relics.go's applyRelicPickupEffects).

func TestObtainRelic_LeeWaffleAppliesPickupEffect(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 40
	g.player.Gold = 200

	ok := g.shopBuyRelic(core.Relic{
		Name: "Lee's Waffle",
		Desc: "Upon pickup, raise your Max HP by 7 and heal all of your HP.",
	}, 150)
	if !ok {
		t.Fatal("expected Lee's Waffle purchase to succeed")
	}
	if !core.HasRelic(g.player.Relics, "Lee's Waffle") {
		t.Fatal("expected Lee's Waffle added to relics")
	}
	if got := g.player.MAX_HP; got != 87 {
		t.Fatalf("expected Lee's Waffle to raise max HP to 87, got %d", got)
	}
	if got := g.player.HP; got != 87 {
		t.Fatalf("expected Lee's Waffle to fully heal to 87, got %d", got)
	}
}

func TestObtainRelic_DollysMirrorDuplicatesChosenDeckCard(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Bash")
	g.player.Deck = []*core.Card{card, mustIroncladCard(t, catalog, "Strike")}
	g.queuedInputs = []uint{1}

	g.obtainRelic(core.Relic{
		Name: "Dolly's Mirror",
		Desc: "Upon pickup, obtain an additional copy of a card in your deck.",
	})

	if !core.HasRelic(g.player.Relics, "Dolly's Mirror") {
		t.Fatal("expected Dolly's Mirror added to relics")
	}
	if len(g.player.Deck) != 3 {
		t.Fatalf("expected Dolly's Mirror to add a copied card to deck, got %d cards", len(g.player.Deck))
	}
	bashCount := 0
	for _, c := range g.player.Deck {
		if c.Name == "Bash" {
			bashCount++
		}
	}
	if bashCount != 2 {
		t.Fatalf("expected Dolly's Mirror to duplicate Bash, found %d Bash cards", bashCount)
	}
}

func TestObtainRelic_DollysMirrorPreservesUpgradeAndPermanentMisc(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Bash")
	card.Upgrade()
	card.Misc = 7
	card.CombatMisc = 5
	card.UpgradeForCombat()
	g.player.Deck = []*core.Card{card}
	g.queuedInputs = []uint{1}

	g.obtainRelic(core.Relic{
		Name: "Dolly's Mirror",
		Desc: "Upon pickup, obtain an additional copy of a card in your deck.",
	})

	if len(g.player.Deck) != 2 {
		t.Fatalf("expected Dolly's Mirror to add a copied card to deck, got %d cards", len(g.player.Deck))
	}

	copyCard := g.player.Deck[1]
	if copyCard == card {
		t.Fatal("expected Dolly's Mirror to clone the chosen card, not reuse the same pointer")
	}
	if !copyCard.Upgraded {
		t.Fatal("expected Dolly's Mirror copy to preserve permanent upgrade state")
	}
	if got := copyCard.Misc; got != 7 {
		t.Fatalf("expected Dolly's Mirror copy to preserve permanent misc 7, got %d", got)
	}
	if got := copyCard.CombatMisc; got != 5 {
		t.Fatalf("expected Dolly's Mirror copy to preserve combat misc 5, got %d", got)
	}
	if !copyCard.CombatUpgrade {
		t.Fatal("expected Dolly's Mirror copy to preserve combat upgrade state")
	}
}

func TestObtainRelic_OrreryAddsFiveCardsToDeck(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Deck)
	g.queuedInputs = []uint{1, 1, 1, 1, 1}

	g.obtainRelic(core.Relic{
		Name: "Orrery",
		Desc: "Upon pickup, choose and add 5 cards to your deck.",
	})

	if !core.HasRelic(g.player.Relics, "Orrery") {
		t.Fatal("expected Orrery added to relics")
	}
	if got := len(g.player.Deck); got != before+5 {
		t.Fatalf("expected Orrery to add 5 cards to deck, got deck size %d -> %d", before, got)
	}
}

// Each Orrery pick is independent: skipping one set of three forfeits that card
// only. Skipping used to abandon the rest of the relic's picks.
func TestObtainRelic_OrrerySkipForfeitsOnlyThatPick(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Deck)
	// Skip is the 4th option on a 3-card menu: skip the 1st and 3rd picks.
	g.queuedInputs = []uint{4, 1, 4, 1, 1}

	out := captureStdout(t, func() {
		g.obtainRelic(core.Relic{
			Name: "Orrery",
			Desc: "Upon pickup, choose and add 5 cards to your deck.",
		})
	})

	if got := len(g.player.Deck); got != before+3 {
		t.Fatalf("expected 3 of 5 Orrery picks to be taken, got deck size %d -> %d", before, got)
	}
	if !strings.Contains(out, "(5 of 5)") {
		t.Fatalf("expected all 5 picks to be offered even after a skip, got:\n%s", out)
	}
}

func TestObtainRelic_StrawberryRaisesMaxHPBySeven(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 60

	g.obtainRelic(core.Relic{
		Name: "Strawberry",
		Desc: "Upon pickup, raise your Max HP by 7.",
	})

	if got := g.player.MAX_HP; got != 87 {
		t.Fatalf("expected Strawberry to raise max HP to 87, got %d", got)
	}
	if got := g.player.HP; got != 67 {
		t.Fatalf("expected Strawberry to raise current HP to 67, got %d", got)
	}
}

func TestObtainRelic_PearRaisesMaxHPByTen(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 60

	g.obtainRelic(core.Relic{
		Name: "Pear",
		Desc: "Upon pickup, raise your Max HP by 10.",
	})

	if got := g.player.MAX_HP; got != 90 {
		t.Fatalf("expected Pear to raise max HP to 90, got %d", got)
	}
	if got := g.player.HP; got != 70 {
		t.Fatalf("expected Pear to raise current HP to 70, got %d", got)
	}
}

func TestObtainRelic_MangoRaisesMaxHPByFourteen(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 60

	g.obtainRelic(core.Relic{
		Name: "Mango",
		Desc: "Upon pickup, raise your Max HP by 14.",
	})

	if got := g.player.MAX_HP; got != 94 {
		t.Fatalf("expected Mango to raise max HP to 94, got %d", got)
	}
	if got := g.player.HP; got != 74 {
		t.Fatalf("expected Mango to raise current HP to 74, got %d", got)
	}
}

func TestObtainRelic_OldCoinGrantsThreeHundredGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 25

	g.obtainRelic(core.Relic{
		Name: "Old Coin",
		Desc: "Upon pickup, gain 300 Gold.",
	})

	if got := g.player.Gold; got != 325 {
		t.Fatalf("expected Old Coin to raise gold to 325, got %d", got)
	}
}

func TestObtainRelic_WarPaintUpgradesTwoRandomSkills(t *testing.T) {
	g, catalog := newTestGame(t)
	defend := mustIroncladCard(t, catalog, "Defend")
	shrug := mustIroncladCard(t, catalog, "Shrug It Off")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{defend, shrug, strike}

	g.obtainRelic(core.Relic{
		Name: "War Paint",
		Desc: "Upon pickup, Upgrade 2 random Skills.",
	})

	if !defend.Upgraded || !shrug.Upgraded {
		t.Fatal("expected War Paint to upgrade both skill cards in deck")
	}
	if strike.Upgraded {
		t.Fatal("expected War Paint not to upgrade attack cards")
	}
}

func TestObtainRelic_WhetstoneUpgradesTwoRandomAttacks(t *testing.T) {
	g, catalog := newTestGame(t)
	strike := mustIroncladCard(t, catalog, "Strike")
	bash := mustIroncladCard(t, catalog, "Bash")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.Deck = []*core.Card{strike, bash, defend}

	g.obtainRelic(core.Relic{
		Name: "Whetstone",
		Desc: "Upon pickup, Upgrade 2 random Attacks.",
	})

	if !strike.Upgraded || !bash.Upgraded {
		t.Fatal("expected Whetstone to upgrade both attack cards in deck")
	}
	if defend.Upgraded {
		t.Fatal("expected Whetstone not to upgrade skill cards")
	}
}

func TestObtainRelic_CauldronBrewsFivePotions(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = nil

	g.obtainRelic(core.Relic{
		Name: "Cauldron",
		Desc: "When you obtain this relic, brew 5 random potions.",
	})

	// The belt holds 3 without Potion Belt; the overflow prompts to discard,
	// which the no-input test game declines, so the belt ends up full.
	if got := len(g.player.Potions); got != g.maxPotionSlots() {
		t.Fatalf("expected Cauldron to fill the %d potion slots, got %d", g.maxPotionSlots(), len(g.player.Potions))
	}
	for _, potion := range g.player.Potions {
		if potion.Name == "" {
			t.Fatal("expected Cauldron to brew named potions")
		}
	}
}

func TestGainSpecificRelic_StrawberryAppliesPickupEffect(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 60

	GainSpecificRelic{relic: core.Relic{
		Name: "Strawberry",
		Desc: "Upon pickup, raise your Max HP by 7.",
	}}.Apply(g)

	if !core.HasRelic(g.player.Relics, "Strawberry") {
		t.Fatal("expected Strawberry added to relics")
	}
	if got := g.player.MAX_HP; got != 87 {
		t.Fatalf("expected Strawberry to raise max HP to 87, got %d", got)
	}
	if got := g.player.HP; got != 67 {
		t.Fatalf("expected Strawberry to raise current HP to 67, got %d", got)
	}
}

func TestAppendRelic_OldCoinAppliesPickupEffect(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 25

	AppendRelic{relic: core.Relic{
		Name: "Old Coin",
		Desc: "Upon pickup, gain 300 Gold.",
	}}.Apply(g)

	if !core.HasRelic(g.player.Relics, "Old Coin") {
		t.Fatal("expected Old Coin added to relics")
	}
	if got := g.player.Gold; got != 325 {
		t.Fatalf("expected Old Coin to raise gold to 325, got %d", got)
	}
}

func TestObtainMessages_IncludeDescription(t *testing.T) {
	g, _ := newTestGame(t)

	potionOut := captureStdout(t, func() {
		g.AddPotion(core.Potion{Name: "Fire Potion", Desc: "Deal 20 damage to target enemy."})
	})
	if !strings.Contains(potionOut, "Fire Potion — Deal 20 damage to target enemy.") {
		t.Fatalf("expected potion obtain message to include description, got %q", potionOut)
	}

	relicOut := captureStdout(t, func() {
		GainSpecificRelic{relic: core.Relic{Name: "Bag of Marbles", Desc: "At the start of each combat, apply 1 Vulnerable to ALL enemies."}}.Apply(g)
	})
	if !strings.Contains(relicOut, "Bag of Marbles — At the start of each combat") {
		t.Fatalf("expected relic obtain message to include description, got %q", relicOut)
	}
}
