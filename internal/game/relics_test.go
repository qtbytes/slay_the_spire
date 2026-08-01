package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Relics outside combat: what a pickup does on the spot, what a relic does
// between fights, and which relics an act will offer at all.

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

// A relic the choice named is a relic the player has already said yes to:
// "Obtain a random face relic" is the decision, and asking again underneath it
// is asking twice. It arrives outright, pickup effect and all.
func TestEventRelic_NamedByTheChoiceIsGrantedOutright(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP, g.player.HP = 80, 60
	g.queuedInputs = []uint{2} // would decline, if anything asked

	out := captureStdout(t, func() {
		GainSpecificRelic{relic: core.Relic{
			Name: "Strawberry",
			Desc: "Upon pickup, raise your Max HP by 7.",
		}}.Apply(g)
	})

	if !core.HasRelic(g.player.Relics, "Strawberry") {
		t.Fatalf("expected the Strawberry granted outright, relics: %v", g.player.Relics)
	}
	if g.player.MAX_HP != 87 || g.player.HP != 67 {
		t.Fatalf("expected the pickup effect to land, HP %d/%d", g.player.HP, g.player.MAX_HP)
	}
	if strings.Contains(out, "Take it") {
		t.Fatalf("expected no second prompt for a relic the choice named, got:\n%s", out)
	}
	if len(g.queuedInputs) != 1 {
		t.Fatal("expected the grant to consume no input")
	}
}

// A relic nobody promised is a find, and a find is a decision: what the corpse
// was holding or where the wheel stopped can be left where it lies, and leaving
// it costs nothing — no relic, and none of its pickup effect either.
func TestEventRelic_AFindCanBeLeftBehind(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Relics)
	g.queuedInputs = []uint{2} // leave it

	out := captureStdout(t, func() { FindRandomRelic{}.Apply(g) })

	if got := len(g.player.Relics); got != before {
		t.Fatalf("expected the find left behind, relic count %d -> %d", before, got)
	}
	if !strings.Contains(out, "You leave") {
		t.Fatalf("expected the offer to say what was left, got:\n%s", out)
	}

	// Taking it is the other half.
	g.queuedInputs = []uint{1}
	captureStdout(t, func() { FindRandomRelic{}.Apply(g) })
	if got := len(g.player.Relics); got != before+1 {
		t.Fatalf("expected the find taken on request, relic count %d -> %d", before, got)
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

// Relics that act between fights — on entering a room, on the map, in the shop
// or on the deck itself.

func TestSsserpentHead_GrantsGoldWhenEnteringUnknownRoom(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ssserpent Head",
		Desc: "Whenever you enter a ? room, gain 50 Gold.",
	})
	g.player.Gold = 99
	g.queuedInputs = []uint{2}
	g.enterRoom(&actmap.MapNode{Type: actmap.RoomEvent})

	if got := g.player.Gold; got != 149 {
		t.Fatalf("expected Ssserpent Head to grant 50 gold on entering ? room, got %d", got)
	}
}

func TestEnterRoom_MealTicketHealsWhenEnteringShop(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Meal Ticket",
		Desc: "Whenever you enter a shop, heal 15 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 50
	g.queuedInputs = []uint{11}

	g.enterRoom(&actmap.MapNode{Type: actmap.RoomShop})

	if got := g.player.HP; got != 65 {
		t.Fatalf("expected Meal Ticket to heal to 65 HP on shop entry, got %d", got)
	}
}

func TestEnterRoom_TinyChestTurnsEveryFourthQuestionRoomIntoTreasure(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Tiny Chest",
		Desc: "Every 4th ? room is a Treasure room.",
	})
	g.questionRoomCount = 3

	g.enterRoom(&actmap.MapNode{Type: actmap.RoomEvent})

	if got := g.questionRoomCount; got != 4 {
		t.Fatalf("expected Tiny Chest to count this as the 4th question room, got %d", got)
	}
	if got := g.player.Gold; got != 0 {
		t.Fatalf("expected Tiny Chest treasure conversion not to grant Ssserpent Head-style event gold, got %d", got)
	}
}

func TestEnterRoom_JuzuBraceletPreventsNormalEnemyFromQuestionRoom(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Juzu Bracelet",
		Desc: "Normal enemy combats are no longer encountered in ? rooms.",
	})
	g.eventRamp = actmap.RestoreEventRamp(100, 0, 0)
	g.queuedInputs = []uint{2}

	g.enterRoom(&actmap.MapNode{Type: actmap.RoomEvent})

	if len(g.foes) != 0 {
		t.Fatalf("expected Juzu Bracelet to prevent normal enemy combat from ? room, got %d foes", len(g.foes))
	}
}

func TestRunMonsterRoom_PreservedInsectReducesEliteHPByTwentyFivePercent(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Preserved Insect",
		Desc: "Enemies in Elite combats have 25% less HP.",
	})
	g.skipCombatLoop = true

	g.runMonsterRoom(true)

	if len(g.foes) == 0 {
		t.Fatal("expected elite encounter to spawn foes")
	}
	for _, foe := range g.foes {
		if foe == nil {
			continue
		}
		if foe.HP != foe.MAX_HP {
			t.Fatalf("expected Preserved Insect to set elite HP equal to reduced max HP %d, got %d for %s", foe.MAX_HP, foe.HP, foe.Name)
		}
	}
}

func TestShopBuyCard_RemovesMawBankAfterSpendingGold(t *testing.T) {
	g, catalog := newTestGame(t)
	g.catalog = catalog
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Maw Bank",
		Desc: "Whenever you climb a floor, gain 12 Gold. No longer works when you spend any Gold at a shop.",
	})
	g.player.Gold = 100

	card, ok := core.FindCard(catalog.Ironclad, "Clothesline")
	if !ok {
		t.Fatal("missing ironclad card Clothesline")
	}

	ok = g.shopBuyCard(card, 50)
	if !ok {
		t.Fatal("expected shop card purchase to succeed")
	}
	if core.HasRelic(g.player.Relics, "Maw Bank") {
		t.Fatal("expected Maw Bank to be removed after spending gold at a shop")
	}
}

func TestAddCardToDeck_CeramicFishGrantsNineGoldWhenAddingCardToDeck(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ceramic Fish",
		Desc: "Whenever you add a card to your deck, gain 9 Gold.",
	})
	g.player.Gold = 10

	card := mustIroncladCard(t, catalog, "Strike")
	beforeDeck := len(g.player.Deck)

	g.addCardToDeck(card, "")

	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Ceramic Fish test card to be added to deck, got deck size %d -> %d", beforeDeck, got)
	}
	if got := g.player.Gold; got != 19 {
		t.Fatalf("expected Ceramic Fish to raise gold to 19, got %d", got)
	}
}

func TestRunTreasure_ObtainsChestRelic(t *testing.T) {
	g, _ := newTestGame(t)
	beforeRelics := len(g.player.Relics)
	// Open the chest, keep the relic rather than the Sapphire Key, take it.
	g.queuedInputs = []uint{1, 1, 1}

	g.runTreasure()

	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected treasure room to grant 1 relic, got %d -> %d", beforeRelics, got)
	}
}

// A chest holding more than one relic offers each as its own choice and
// re-offers what is left, so the player can take both, one, or neither.
func TestClaimChestRelics_TakesRelicsOneAtATime(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Relics)
	first := core.Relic{Name: "Centennial Puzzle", Desc: "The first time you lose HP each combat, draw 3 cards."}
	second := core.Relic{Name: "Anchor", Desc: "Start each combat with 10 Block."}
	g.queuedInputs = []uint{2, 1} // take Anchor, then take the remaining Centennial Puzzle

	out := captureStdout(t, func() { g.claimChestRelics([]core.Relic{first, second}) })

	if !strings.Contains(out, "1. Centennial Puzzle — The first time you lose HP each combat, draw 3 cards.") {
		t.Fatalf("expected each relic listed as its own numbered choice, got:\n%s", out)
	}
	if !strings.Contains(out, "3. Leave") {
		t.Fatalf("expected Leave to follow the two relics, got:\n%s", out)
	}
	if got := len(g.player.Relics); got != before+2 {
		t.Fatalf("expected both relics to be claimed, got %d -> %d", before, got)
	}
	if !core.HasRelic(g.player.Relics, "Anchor") || !core.HasRelic(g.player.Relics, "Centennial Puzzle") {
		t.Fatalf("expected both chest relics in inventory, got %v", g.player.Relics)
	}
}

func TestClaimChestRelics_LeaveSkipsWhatRemains(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Relics)
	first := core.Relic{Name: "Centennial Puzzle", Desc: "Draw 3 cards."}
	second := core.Relic{Name: "Anchor", Desc: "Start each combat with 10 Block."}
	g.queuedInputs = []uint{1, 2} // take Centennial Puzzle, then leave Anchor

	out := captureStdout(t, func() { g.claimChestRelics([]core.Relic{first, second}) })

	if got := len(g.player.Relics); got != before+1 {
		t.Fatalf("expected exactly 1 relic claimed, got %d -> %d", before, got)
	}
	if core.HasRelic(g.player.Relics, "Anchor") {
		t.Fatal("expected the declined relic to stay in the chest")
	}
	if !strings.Contains(out, "You leave Anchor in the chest.") {
		t.Fatalf("expected the left-behind relic to be named, got:\n%s", out)
	}
}

// Opening the chest shows the relic; taking it is a separate choice, so a relic
// the run does not want can be left behind. Once the key has been found there is
// no trade to make first, and this is the whole of what a chest asks.
func TestRunTreasure_DecliningTheRelicKeepsTheGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.keys.Sapphire = true // already taken, so the chest is only a chest
	beforeRelics := len(g.player.Relics)
	beforeGold := g.player.Gold
	// Open the chest, then leave what is in it.
	g.queuedInputs = []uint{1, 2}

	out := captureStdout(t, func() { g.runTreasure() })

	if got := len(g.player.Relics); got != beforeRelics {
		t.Fatalf("declining the relic should grant none: %d -> %d", beforeRelics, got)
	}
	if !strings.Contains(out, "The chest holds") {
		t.Fatalf("expected the relic to be shown before the choice, got:\n%s", out)
	}
	if g.player.Gold < beforeGold {
		t.Fatalf("declining the relic should not take gold back: %d -> %d", beforeGold, g.player.Gold)
	}
}

// TestRelicFloorGatesBiteInTheBeyond proves the depth conditions from
// relics.md are honoured: a relic that needs a run ahead of it stops being
// offered once there is none.
func TestRelicFloorGatesBiteInTheBeyond(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3

	pool := []core.Relic{
		{Name: "Dream Catcher"},
		{Name: "Prayer Wheel"},
		{Name: "Preserved Insect"},
		{Name: "Vajra"},
	}

	g.floor = 40
	if got := len(g.availableRelics(pool)); got != 4 {
		t.Fatalf("expected all 4 relics on floor 40, got %d", got)
	}

	g.floor = 50
	names := map[string]bool{}
	for _, relic := range g.availableRelics(pool) {
		names[relic.Name] = true
	}
	if names["Dream Catcher"] || names["Prayer Wheel"] {
		t.Fatalf("expected the below-floor-49 relics to be gated out on floor 50, got %v", names)
	}
	if !names["Preserved Insect"] || !names["Vajra"] {
		t.Fatalf("expected the ungated relics to survive floor 50, got %v", names)
	}
}

// TestEctoplasmIsAnActOneOffer proves the boss relic that ends your income is
// only traded while a whole run is still ahead.
func TestEctoplasmIsAnActOneOffer(t *testing.T) {
	g, _ := newTestGame(t)
	pool := []core.Relic{{Name: "Ectoplasm"}, {Name: "Sozu"}}

	g.act = 1
	if got := len(g.availableRelics(pool)); got != 2 {
		t.Fatalf("expected Ectoplasm to be on offer in Act 1, got %d relics", got)
	}

	g.act = 3
	offers := g.availableRelics(pool)
	if len(offers) != 1 || offers[0].Name != "Sozu" {
		t.Fatalf("expected only Sozu outside Act 1, got %v", offers)
	}
}

// TestMarkOfTheBloomRefusesEveryHeal proves the relic's text holds across the
// paths that heal — the plain heal, the rest site, and a combat-end relic —
// because they all pass through restoreHP.
func TestMarkOfTheBloomRefusesEveryHeal(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 20
	captureStdout(t, func() { g.obtainRelic(markOfTheBloom) })

	captureStdout(t, func() { g.Heal(30) })
	if g.player.HP != 20 {
		t.Fatalf("expected the heal to be refused, HP %d", g.player.HP)
	}
	if healed := g.restoreHP(30); healed != 0 {
		t.Fatalf("expected restoreHP to report 0 healed, got %d", healed)
	}

	// Burning Blood is the Ironclad's starter, and it heals at the end of every
	// fight; the Mark stops that too.
	captureStdout(t, func() { g.grantCombatRewards() })
	if g.player.HP != 20 {
		t.Fatalf("expected Burning Blood to be refused as well, HP %d", g.player.HP)
	}

	// Raising Max HP is not healing, and is not blocked.
	g.player.MAX_HP += 10
	g.player.HP += 10
	if g.player.HP != 30 {
		t.Fatalf("expected a Max HP gain to still raise HP, got %d", g.player.HP)
	}
}

// N'Loth's Hungry Face eats the next chest whole — relic and gold — and is spent
// doing it, so the chest after that is a normal chest.
func TestNlothsHungryFace_EmptiesTheNextChestOnce(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "N'Loth's Hungry Face",
		Desc: "The next non-Boss chest you open is empty.",
	})
	beforeRelics := len(g.player.Relics)
	g.player.Gold = 0
	g.queuedInputs = []uint{1} // open the chest

	out := captureStdout(t, func() { g.runTreasure() })

	if !strings.Contains(out, "The chest is empty.") {
		t.Fatalf("expected the chest to be empty, got:\n%s", out)
	}
	if got := g.player.Gold; got != 0 {
		t.Fatalf("expected an empty chest to hold no gold either, got %d", got)
	}
	if core.HasRelic(g.player.Relics, "N'Loth's Hungry Face") {
		t.Fatal("expected the face to be spent on the chest it ate")
	}
	if got := len(g.player.Relics); got != beforeRelics-1 {
		t.Fatalf("expected only the face to leave, got %d -> %d relics", beforeRelics, got)
	}

	// The next chest behaves normally.
	g.queuedInputs = []uint{1, 1}
	out = captureStdout(t, func() { g.runTreasure() })
	if strings.Contains(out, "The chest is empty.") {
		t.Fatalf("expected the second chest to be a normal one, got:\n%s", out)
	}
}

// ─── Pool membership ─────────────────────────────────────────────────────────

// combatRelicPools is the three tiers a normal reward, chest or shop shelf rolls
// against, keyed by the tier name relics.md uses.
func combatRelicPools(g *Game) map[string][]core.Relic {
	return map[string][]core.Relic{
		"Common":   g.commonCombatRelicPool(),
		"Uncommon": g.uncommonCombatRelicPool(),
		"Rare":     g.rareCombatRelicPool(),
	}
}

// Every relic whose effect is implemented has to be reachable, in the tier
// relics.md gives it. These 22 each had working logic and a test for it while
// sitting in no pool at all, so the run could never hand one over.
func TestCombatRelicPools_OfferEveryImplementedRelic(t *testing.T) {
	wantTier := map[string]string{
		// Common.
		"Ancient Tea Set": "Common", "Art of War": "Common", "Ceramic Fish": "Common",
		"Maw Bank": "Common", "Meal Ticket": "Common", "Nunchaku": "Common",
		"Potion Belt": "Common", "Smiling Mask": "Common", "Strawberry": "Common",
		"Omamori":    "Common",
		"Tiny Chest": "Common", "Toy Ornithopter": "Common", "War Paint": "Common",
		"Whetstone": "Common",
		// Uncommon.
		"Darkstone Periapt": "Uncommon", "Eternal Feather": "Uncommon",
		"Frozen Egg": "Uncommon", "Gremlin Horn": "Uncommon", "Ink Bottle": "Uncommon",
		"Kunai": "Uncommon", "Matryoshka": "Uncommon", "Meat on the Bone": "Uncommon",
		"Molten Egg": "Uncommon", "Ornamental Fan": "Uncommon",
		"Pear": "Uncommon", "Toxic Egg": "Uncommon",
		// Rare.
		"Girya": "Rare", "Mango": "Rare", "Old Coin": "Rare", "Peace Pipe": "Rare",
		"Shovel": "Rare", "Wing Boots": "Rare",
	}

	g, _ := newTestGame(t)
	pools := combatRelicPools(g)
	for name, tier := range wantTier {
		if !slicesContainRelic(pools[tier], name) {
			t.Errorf("%s is implemented but the %s pool does not offer it", name, tier)
		}
		for otherTier, pool := range pools {
			if otherTier != tier && slicesContainRelic(pool, name) {
				t.Errorf("%s is a %s relic but the %s pool offers it too", name, tier, otherTier)
			}
		}
	}
}

// A gate on a relic no pool offers gates nothing. Ten of them sat in
// relicFloorGates for relics the run had no way to hand over — the gate was the
// only mention of the relic anywhere in the game.
func TestRelicGates_OnlyGateRelicsTheRunCanOffer(t *testing.T) {
	g, _ := newTestGame(t)
	pools := combatRelicPools(g)
	pools["Boss"] = g.bossRelicPool()
	pools["Shop"] = g.shopExclusiveRelicPool()

	offered := func(name string) bool {
		for _, pool := range pools {
			if slicesContainRelic(pool, name) {
				return true
			}
		}
		return false
	}

	gated := map[string]string{}
	for name := range relicFloorGates {
		gated[name] = "relicFloorGates"
	}
	for name := range relicActGates {
		gated[name] = "relicActGates"
	}
	for name := range relicDeckGates {
		gated[name] = "relicDeckGates"
	}
	for name := range relicHeldGates {
		gated[name] = "relicHeldGates"
	}
	for name := range campfireRelics {
		gated[name] = "campfireRelics"
	}

	for name, gate := range gated {
		if !offered(name) {
			t.Errorf("%s gates %s, which no pool offers", gate, name)
		}
	}
}

// A relic in two tiers would roll at both their rates.
func TestCombatRelicPools_NoRelicAppearsTwice(t *testing.T) {
	g, _ := newTestGame(t)
	seen := map[string]string{}
	for tier, pool := range combatRelicPools(g) {
		for _, relic := range pool {
			if first, dup := seen[relic.Name]; dup {
				t.Errorf("%s is in both the %s and %s pools", relic.Name, first, tier)
				continue
			}
			seen[relic.Name] = tier
		}
	}
}

// The merchant does not stock the four relics.md marks "not in a shop" — each
// would be bought with the gold it hands back, or would discount the till it was
// bought from. They stay reachable everywhere else.
func TestShop_NeverStocksTheRelicsThatUndercutIt(t *testing.T) {
	never := []string{"Maw Bank", "Old Coin", "Smiling Mask", "The Courier"}

	g, _ := newTestGame(t)
	pools := combatRelicPools(g)
	for _, name := range never {
		inSomePool := false
		for _, pool := range pools {
			inSomePool = inSomePool || slicesContainRelic(pool, name)
		}
		if !inSomePool {
			t.Fatalf("%s should still drop outside shops", name)
		}
	}

	// Stock the shelf until the pools are exhausted; none of the four may show.
	for range 40 {
		g, _ := newTestGame(t)
		g.floor = 1
		for _, offer := range g.shopGenerateRelicOffers() {
			for _, name := range never {
				if offer.relic.Name == name {
					t.Fatalf("the merchant stocked %s, which relics.md says a shop never sells", name)
				}
			}
		}
	}
}

// A shelf is stocked before anything on it is bought, so the cap that allows two
// Rest Site relics has to count the ones on it as well as the ones held — or a
// run carrying one could buy the other two off a single visit.
func TestShop_StocksNoMoreCampfireRelicsThanTheRunMayHold(t *testing.T) {
	// campfireShelf leaves the Rare pool holding nothing but the two Rest Site
	// relics the run does not have, so both tier slots try for one.
	campfireShelf := func(t *testing.T, held ...string) []shopRelicOffer {
		t.Helper()
		g, _ := newTestGame(t)
		g.floor = 1
		for _, name := range held {
			giveCombatRelic(t, g, name)
		}
		g.initRelicPools()
		g.relicPools[relicPoolCommon] = nil
		g.relicPools[relicPoolUncommon] = nil
		g.relicPools[relicPoolRare] = []core.Relic{
			{Name: "Girya", Desc: "You can now gain Strength at Rest Sites (up to 3 times)."},
			{Name: "Peace Pipe", Desc: "You can now remove cards from your deck at Rest Sites."},
		}

		var stocked []shopRelicOffer
		captureStdout(t, func() { stocked = g.shopGenerateRelicOffers() })
		return stocked
	}

	onShelf := func(offers []shopRelicOffer) int {
		n := 0
		for _, offer := range offers {
			if campfireRelics[offer.relic.Name] {
				n++
			}
		}
		return n
	}

	// Holding one, the shelf has room for one more and no further.
	if got := onShelf(campfireShelf(t, "Shovel")); got != 1 {
		t.Fatalf("expected 1 campfire relic on the shelf of a run holding one, got %d", got)
	}
	// Holding none, both may be stocked: buying both lands exactly on the cap.
	if got := onShelf(campfireShelf(t)); got != 2 {
		t.Fatalf("expected both campfire relics on the shelf of a run holding none, got %d", got)
	}
}

// Every pool offers the tier relics.md gives it. Five relics were in the wrong
// one: Bag of Preparation and the Centennial Puzzle are Common, Prayer Wheel is
// Rare, Mummified Hand is Uncommon, and Red Mask is Special — so it belongs in
// no random pool at all.
func TestCombatRelicPools_MatchTheReferenceTiers(t *testing.T) {
	// The tier each relic is expected to be found in, for every relic the three
	// combat pools offer. Boss and Shop relics are tiers of their own.
	byTier := map[string][]string{
		"Common": {
			"Akabeko", "Anchor", "Ancient Tea Set", "Art of War", "Bag of Marbles", "Bag of Preparation",
			"Blood Vial", "Bronze Scales", "Centennial Puzzle", "Ceramic Fish", "Dream Catcher",
			"Happy Flower", "Juzu Bracelet", "Lantern", "Maw Bank", "Meal Ticket", "Nunchaku",
			"Oddly Smooth Stone", "Omamori", "Orichalcum", "Pen Nib", "Potion Belt", "Preserved Insect",
			"Red Skull", "Regal Pillow",
			"Smiling Mask", "Strawberry", "The Boot", "Tiny Chest", "Toy Ornithopter", "Vajra",
			"War Paint", "Whetstone",
		},
		"Uncommon": {
			"Blue Candle", "Bottled Flame", "Bottled Lightning", "Bottled Tornado",
			"Darkstone Periapt", "Eternal Feather", "Frozen Egg", "Gremlin Horn", "Horn Cleat",
			"Ink Bottle", "Kunai", "Letter Opener", "Matryoshka",
			"Meat on the Bone", "Mercury Hourglass", "Molten Egg", "Mummified Hand", "Ornamental Fan",
			"Pantograph", "Paper Phrog", "Pear", "Question Card", "Self-Forming Clay",
			"Shuriken", "Singing Bowl", "Strike Dummy", "Sundial", "The Courier", "Toxic Egg",
			"White Beast Statue",
		},
		"Rare": {
			"Bird-Faced Urn", "Calipers", "Captain's Wheel", "Champion Belt", "Charon's Ashes",
			"Dead Branch", "Du-Vu Doll", "Fossilized Helix", "Gambling Chip", "Ginger", "Girya",
			"Ice Cream", "Incense Burner", "Lizard Tail", "Magic Flower", "Mango", "Old Coin",
			"Peace Pipe", "Pocketwatch", "Prayer Wheel", "Shovel", "Stone Calendar",
			"Thread and Needle", "Torii", "Tungsten Rod", "Turnip", "Unceasing Top", "Wing Boots",
		},
	}

	g, _ := newTestGame(t)
	for tier, pool := range combatRelicPools(g) {
		want := byTier[tier]
		if len(pool) != len(want) {
			t.Errorf("the %s pool holds %d relics, expected %d", tier, len(pool), len(want))
		}
		for _, name := range want {
			if !slicesContainRelic(pool, name) {
				t.Errorf("expected the %s pool to offer %s", tier, name)
			}
		}
	}
}

// ─── The run's pools ─────────────────────────────────────────────────────────

// The bug this rules out: the merchant shows Matryoshka on floor 3, you leave it
// on the shelf, and a Dead Adventurer's corpse is holding it on floor 8. Every
// source draws off the same pools, so a relic the run has shown you is gone from
// all of them.
func TestRelicPools_OfferARelicOnlyOnce(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 1
	g.floor = 1

	seen := map[string]string{}
	note := func(t *testing.T, name, source string) {
		t.Helper()
		if first, dup := seen[name]; dup {
			t.Fatalf("%s was offered by %s and again by %s", name, first, source)
		}
		seen[name] = source
	}

	// The four sources that hand relics over, drawn until the pools run dry.
	for _, offer := range g.shopGenerateRelicOffers() {
		note(t, offer.relic.Name, "the merchant")
	}
	for _, relic := range g.randomBossRelics(3) {
		note(t, relic.Name, "the boss chest")
	}
	for range 200 {
		relic, ok := g.chestRelic([]int{35, 50, 15})
		if !ok {
			break
		}
		note(t, relic.Name, "a chest")

		if relic, ok := g.randomCombatRelic(); ok {
			note(t, relic.Name, "a combat drop")
		}
	}

	// Draining the pools is the point: an offer that stops early proves nothing.
	if len(seen) < 60 {
		t.Fatalf("expected the pools to be drained, only %d relics were offered", len(seen))
	}
}

// The order the pools give up their relics is rolled per run, from the seed,
// rather than being the fixed order the pool tables are written in.
func TestRelicPools_AreDealtFromTheSeed(t *testing.T) {
	_, catalog := newTestGame(t)

	dealt := func(seed uint64) []string {
		g := &Game{rng: core.NewRng(seed), catalog: catalog, testNoInput: true}
		g.player = NewIronclad(catalog)
		g.initRelicPools()
		names := make([]string, 0, len(g.relicPools[relicPoolCommon]))
		for _, relic := range g.relicPools[relicPoolCommon] {
			names = append(names, relic.Name)
		}
		return names
	}

	one, again, other := dealt(1), dealt(1), dealt(2)
	if !slices.Equal(one, again) {
		t.Fatal("expected the same seed to deal the same pool")
	}
	if slices.Equal(one, other) {
		t.Fatal("expected a different seed to deal a different pool")
	}

	g, _ := newTestGame(t)
	table := make([]string, 0, len(g.commonCombatRelicPool()))
	for _, relic := range g.commonCombatRelicPool() {
		table = append(table, relic.Name)
	}
	if slices.Equal(one, table) {
		t.Fatal("expected the pool to be shuffled, not dealt in the order it is written")
	}
}

// A relic held back by a gate is not spent: it keeps its place in the pool for
// the draw that can take it.
func TestRelicPools_GatedRelicsKeepTheirPlace(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 1
	g.floor = 1
	g.initRelicPools()

	// Ectoplasm is an Act 1 offer only. Put it at the head of the Boss pool,
	// then draw from outside Act 1: the draw must pass over it and leave it.
	pool := g.relicPools[relicPoolBoss]
	for i, relic := range pool {
		if relic.Name == "Ectoplasm" {
			pool[0], pool[i] = pool[i], pool[0]
			break
		}
	}
	if pool[0].Name != "Ectoplasm" {
		t.Fatal("precondition: Ectoplasm is a Boss relic")
	}

	g.act = 2
	if picks := g.randomBossRelics(1); len(picks) != 1 || picks[0].Name == "Ectoplasm" {
		t.Fatalf("expected the Act 1 gate to hold outside Act 1, got %v", picks)
	}
	if g.relicPools[relicPoolBoss][0].Name != "Ectoplasm" {
		t.Fatal("expected the gated relic to keep its place in the pool")
	}

	g.act = 1
	if picks := g.randomBossRelics(1); len(picks) != 1 || picks[0].Name != "Ectoplasm" {
		t.Fatalf("expected Ectoplasm back on offer in Act 1, got %v", picks)
	}
}

// Red Mask is Special: no random pool offers it, and the two events that hand it
// over are the only way to it.
func TestRedMask_ComesFromItsEventsAndNoPool(t *testing.T) {
	g, _ := newTestGame(t)

	for tier, pool := range combatRelicPools(g) {
		if slicesContainRelic(pool, "Red Mask") {
			t.Fatalf("Red Mask is Special but the %s pool offers it", tier)
		}
	}
	if slicesContainRelic(g.bossRelicPool(), "Red Mask") || slicesContainRelic(g.shopExclusiveRelicPool(), "Red Mask") {
		t.Fatal("Red Mask is Special but a Boss or Shop shelf offers it")
	}

	// Masked Bandits: beat the leader and the mask is yours.
	g.skipCombatLoop = true
	captureStdout(t, func() { maskedBanditsFight{}.Apply(g) })
	if !core.HasRelic(g.player.Relics, "Red Mask") {
		t.Fatalf("expected the bandit leader's mask, relics: %v", g.player.Relics)
	}

	// The Tomb of Lord Red Mask hands one to anyone who arrives without it.
	g2, _ := newTestGame(t)
	var offerGold EventChoice
	for _, c := range NewTombOfLordRedMaskEvent().Choices {
		if c.Label == "Offer Gold" {
			offerGold = c
		}
	}
	if offerGold.Label == "" {
		t.Fatal("expected the Tomb to offer the gold branch")
	}
	captureStdout(t, func() {
		for _, action := range offerGold.Actions {
			action.Apply(g2)
		}
	})
	if !core.HasRelic(g2.player.Relics, "Red Mask") {
		t.Fatalf("expected the Tomb to hand over the mask, relics: %v", g2.player.Relics)
	}
}

// ─── The bottles ─────────────────────────────────────────────────────────────

// A bottle is offered only to a deck that holds something it could take, and
// Basic starters do not count: a bottle holding a Strike holds nothing.
func TestBottles_OfferedOnlyWithANonBasicCardOfTheirType(t *testing.T) {
	g, catalog := newTestGame(t)
	g.floor = 1

	// The starting deck is Strikes, Defends and a Bash, every one of them Basic,
	// so no bottle has anything to hold yet.
	for _, name := range []string{"Bottled Flame", "Bottled Lightning", "Bottled Tornado"} {
		if g.relicAvailableHere(name) {
			t.Fatalf("expected %s to be withheld from a deck of only Basic cards", name)
		}
	}

	// One card of a type is enough, and only for that type's bottle.
	g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Inflame")) // a Power
	if !g.relicAvailableHere("Bottled Tornado") {
		t.Fatal("expected Bottled Tornado once the deck holds a Power")
	}
	for _, name := range []string{"Bottled Flame", "Bottled Lightning"} {
		if g.relicAvailableHere(name) {
			t.Fatalf("expected %s to still be withheld, the Power is not its type", name)
		}
	}

	g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Cleave")) // an Attack
	if !g.relicAvailableHere("Bottled Flame") {
		t.Fatal("expected Bottled Flame once the deck holds a non-basic Attack")
	}
}

// Picking the bottle up marks a card, and that card then opens every combat in
// hand — as one of the five dealt, not a sixth.
func TestBottledTornado_OpensEveryCombatInHand(t *testing.T) {
	g, catalog := newTestGame(t)
	// Bury it: with 30 other cards in the deck, a hand of 5 finds it by luck
	// about one time in six, so drawing it every time is the bottle's doing.
	for range 20 {
		g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Strike"))
	}
	inflame := mustIroncladCard(t, catalog, "Inflame")
	g.player.Deck = append(g.player.Deck, inflame)
	g.queuedInputs = []uint{1} // the only Power on offer

	captureStdout(t, func() {
		g.applyRelicPickupEffects(core.Relic{Name: "Bottled Tornado", Desc: "Upon pickup, choose a Power card."})
	})

	if !inflame.Bottled {
		t.Fatal("expected the chosen Power to be marked as bottled")
	}

	for combat := 1; combat <= 6; combat++ {
		g.initCombat()
		captureStdout(t, func() { g.HandleUserTurn() })

		if got := len(g.player.Hand); got != 5 {
			t.Fatalf("combat %d: expected a hand of 5, got %d", combat, got)
		}
		held := false
		for _, c := range g.player.Hand {
			held = held || (c != nil && c.Name == "Inflame")
		}
		if !held {
			t.Fatalf("combat %d: expected the bottled Inflame in the opening hand, got %v", combat, g.player.Hand)
		}
	}
}

// A bottled card cannot be removed — the bottle holds it in the deck — but it
// can be transformed, and what it becomes is not bottled. The relic keeps its
// place on the shelf and quietly stops doing anything.
// https://slay-the-spire.fandom.com/wiki/Bottled_Lightning
func TestBottle_HoldsItsCardInTheDeckButNotAgainstTransforming(t *testing.T) {
	g, catalog := newTestGame(t)
	inflame := mustIroncladCard(t, catalog, "Inflame")
	g.player.Deck = append(g.player.Deck, inflame)
	g.queuedInputs = []uint{1}
	captureStdout(t, func() {
		g.applyRelicPickupEffects(core.Relic{Name: "Bottled Tornado", Desc: "Upon pickup, choose a Power card."})
	})
	idx := len(g.player.Deck) - 1

	// No removal menu lists it, and no caller can route around that.
	if g.removeDeckCardAt(idx) {
		t.Fatal("expected the bottled card to be unremovable")
	}
	// Transforming it is allowed, and empties the bottle: the mark stays with the
	// card that is gone.
	captureStdout(t, func() {
		if !g.transformDeckCard(idx) {
			t.Fatal("expected the bottled card to be transformable")
		}
	})
	for _, c := range g.player.Deck {
		if c != nil && c.Bottled {
			t.Fatalf("expected nothing bottled after the transform, found %s", c.Name)
		}
	}

	g.initCombat()
	captureStdout(t, func() { g.HandleUserTurn() })
	if got := len(g.player.Hand); got != 5 {
		t.Fatalf("expected an ordinary hand of 5 from an empty bottle, got %d", got)
	}
}

// The removal menus do not list a bottled card, while the transform menus do.
func TestBottle_RemovalMenusSkipItAndTransformMenusDoNot(t *testing.T) {
	g, catalog := newTestGame(t)
	inflame := mustIroncladCard(t, catalog, "Inflame")
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Strike"), inflame}
	g.queuedInputs = []uint{1}
	captureStdout(t, func() {
		g.applyRelicPickupEffects(core.Relic{Name: "Bottled Tornado", Desc: "Upon pickup, choose a Power card."})
	})

	// Removal: only the Strike is on offer, so choosing row 1 takes that.
	g.queuedInputs = []uint{1}
	var out string
	idx := -1
	out = captureStdout(t, func() { idx = g.chooseDeckCard("  remove:", "", removableDeckCards) })
	if strings.Contains(out, "Inflame") {
		t.Fatalf("expected the removal menu to hide the bottled card:\n%s", out)
	}
	if idx != 0 {
		t.Fatalf("expected the Strike to be the only removable card, got index %d", idx)
	}

	// Transform: the bottled card is on offer.
	g.queuedInputs = []uint{2}
	out = captureStdout(t, func() { idx = g.chooseDeckCard("  transform:", "", transformableDeckCards) })
	if !strings.Contains(out, "Inflame") {
		t.Fatalf("expected the transform menu to list the bottled card:\n%s", out)
	}
	if idx != 1 {
		t.Fatalf("expected to be able to choose the bottled card, got index %d", idx)
	}
}

// Duplicating a bottled card does not put the copy in your opening hand: the
// bottle holds one card, and a copy of it is a different card.
func TestBottle_DuplicatingDoesNotCopyTheMark(t *testing.T) {
	g, catalog := newTestGame(t)
	inflame := mustIroncladCard(t, catalog, "Inflame")
	g.player.Deck = append(g.player.Deck, inflame)
	g.queuedInputs = []uint{1}
	captureStdout(t, func() {
		g.applyRelicPickupEffects(core.Relic{Name: "Bottled Tornado", Desc: "Upon pickup, choose a Power card."})
	})

	copyCard := duplicateDeckCard(inflame)
	if copyCard.Bottled {
		t.Fatal("expected the copy not to be bottled")
	}
	if !inflame.Bottled {
		t.Fatal("expected the original to stay bottled")
	}
}

// The mark survives a save and a load: the bottle is still full next session.
func TestBottle_SurvivesASaveAndLoad(t *testing.T) {
	g, catalog := newTestGame(t)
	inflame := mustIroncladCard(t, catalog, "Inflame")
	g.player.Deck = append(g.player.Deck, inflame)
	g.queuedInputs = []uint{1}
	captureStdout(t, func() {
		g.applyRelicPickupEffects(core.Relic{Name: "Bottled Tornado", Desc: "Upon pickup, choose a Power card."})
	})

	// A save is written between rooms and read back the next session.
	chdirTemp(t)
	g.actMap = actmap.GenerateAct(g.rng, 1)
	g.mapNextFloor, g.mapNextCols = 1, []int{0}
	st, err := g.snapshot(phaseRoom, g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0]))
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := writeSave(st); err != nil {
		t.Fatalf("writeSave: %v", err)
	}
	loaded, err := LoadGame(g.catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}

	bottled := 0
	for _, c := range loaded.player.Deck {
		if c != nil && c.Bottled {
			bottled++
			if c.Name != "Inflame" {
				t.Fatalf("the wrong card came back bottled: %s", c.Name)
			}
		}
	}
	if bottled != 1 {
		t.Fatalf("expected exactly one bottled card after a load, got %d", bottled)
	}
}

// ─── Mark of the Bloom and Max HP ────────────────────────────────────────────

// Under Mark of the Bloom the ceiling still rises and the blood does not: every
// Max HP gain in the run gives the room without the HP. The relic refuses
// healing, and the HP that comes with a Max HP gain is healing.
func TestMarkOfTheBloom_MaxHPStillRisesWithoutTheHealing(t *testing.T) {
	for _, tc := range []struct {
		name    string
		gain    int
		apply   func(g *Game)
		wantMax uint
	}{
		{"Strawberry", 7, func(g *Game) {
			g.applyRelicPickupEffects(core.Relic{Name: "Strawberry", Desc: "Upon pickup, raise your Max HP by 7."})
		}, 87},
		{"Pear", 10, func(g *Game) {
			g.applyRelicPickupEffects(core.Relic{Name: "Pear", Desc: "Upon pickup, raise your Max HP by 10."})
		}, 90},
		{"Mango", 14, func(g *Game) {
			g.applyRelicPickupEffects(core.Relic{Name: "Mango", Desc: "Upon pickup, raise your Max HP by 14."})
		}, 94},
		{"Singing Bowl", 2, func(g *Game) { g.takeSingingBowl() }, 82},
		{"the Donut", 5, func(g *Game) { AddMaxHP{amount: 5}.Apply(g) }, 85},
	} {
		g, _ := newTestGame(t)
		g.player.Relics = append(g.player.Relics, markOfTheBloom)
		g.player.MAX_HP, g.player.HP = 80, 40

		captureStdout(t, func() { tc.apply(g) })

		if got := g.player.MAX_HP; got != tc.wantMax {
			t.Errorf("%s: expected Max HP to rise to %d under the Bloom, got %d", tc.name, tc.wantMax, got)
		}
		if got := g.player.HP; got != 40 {
			t.Errorf("%s: expected the Bloom to refuse the HP that comes with it, got %d", tc.name, got)
		}
	}
}

// Without the Bloom the same gains bring their HP with them, as they always did.
func TestMaxHPGains_BringTheirHPWithThem(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP, g.player.HP = 80, 40

	captureStdout(t, func() {
		g.applyRelicPickupEffects(core.Relic{Name: "Strawberry", Desc: "Upon pickup, raise your Max HP by 7."})
	})

	if g.player.MAX_HP != 87 || g.player.HP != 47 {
		t.Fatalf("expected 47/87 after a Strawberry, got %d/%d", g.player.HP, g.player.MAX_HP)
	}
}

// Lee's Waffle heals to full, so under the Bloom it is Max HP and nothing else.
func TestMarkOfTheBloom_RefusesLeesWaffleHealing(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, markOfTheBloom)
	g.player.MAX_HP, g.player.HP = 80, 30

	captureStdout(t, func() {
		g.applyRelicPickupEffects(core.Relic{Name: "Lee's Waffle", Desc: "Upon pickup, raise your Max HP by 7 and heal all of your HP."})
	})

	if got := g.player.MAX_HP; got != 87 {
		t.Fatalf("expected the Waffle's Max HP regardless of the Bloom, got %d", got)
	}
	if got := g.player.HP; got != 30 {
		t.Fatalf("expected the Bloom to refuse the full heal, got %d", got)
	}
}

// Face Of Cleric and Feed are the two Max HP gains that happen mid-fight; the
// Bloom takes the HP off both and leaves the Max HP alone.
func TestMarkOfTheBloom_RefusesFaceOfClericsHealing(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		markOfTheBloom,
		core.Relic{Name: "Face Of Cleric", Desc: "Raise your Max HP by 1 after each combat."},
	)
	g.player.MAX_HP, g.player.HP = 80, 50

	captureStdout(t, func() { g.fireRelicHook(func(b core.RelicBehavior) { b.OnCombatEnd(g) }) })

	if g.player.MAX_HP != 81 || g.player.HP != 50 {
		t.Fatalf("expected 50/81 under the Bloom, got %d/%d", g.player.HP, g.player.MAX_HP)
	}
}

// The bottled card is drawn rather than slipped into the hand behind the deal's
// back, so everything the draw does happens to it — Snecko Eye's Confusion
// randomises its cost, exactly as the wiki says.
func TestBottle_ItsCardIsDrawnLikeAnyOther(t *testing.T) {
	g, catalog := newTestGame(t)
	for range 20 {
		g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Strike"))
	}
	inflame := mustIroncladCard(t, catalog, "Inflame")
	printedCost := inflame.Cost
	g.player.Deck = append(g.player.Deck, inflame)
	g.queuedInputs = []uint{1}
	captureStdout(t, func() {
		g.applyRelicPickupEffects(core.Relic{Name: "Bottled Tornado", Desc: "Upon pickup, choose a Power card."})
	})
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Snecko Eye",
		Desc: "At the start of your turn, draw 2 additional cards. Start each combat Confused.",
	})

	// Snecko Eye prices cards as they are drawn, so a bottled card that reaches
	// the hand any other way keeps its printed cost for the whole run of seeds.
	randomised := false
	for seed := uint64(0); seed < 12 && !randomised; seed++ {
		g.rng = core.NewRng(seed)
		captureStdout(t, func() { g.initCombat(); g.HandleUserTurn() })

		var drawn *core.Card
		for _, c := range g.player.Hand {
			if c != nil && c.Name == "Inflame" {
				drawn = c
			}
		}
		if drawn == nil {
			t.Fatalf("seed %d: expected the bottled card in the opening hand", seed)
		}
		randomised = drawn.EffectiveCost() != printedCost
	}
	if !randomised {
		t.Fatal("expected Snecko Eye to randomise the bottled card's cost across 12 seeds — it was not drawn")
	}
}

// ─── Relics that answer a card entering the deck ──────────────────────────────

// giveCombatRelic hands over a relic from one of the three combat pools, pickup
// effects and all — the way a chest or a shop would.
func giveCombatRelic(t *testing.T, g *Game, name string) core.Relic {
	t.Helper()
	for _, pool := range combatRelicPools(g) {
		for _, relic := range pool {
			if relic.Name == name {
				captureStdout(t, func() { g.obtainRelic(relic) })
				return relic
			}
		}
	}
	t.Fatalf("no combat pool offers %s", name)
	return core.Relic{}
}

func TestOmamori_NegatesTwoCursesThenLetsTheThirdThrough(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = nil
	giveCombatRelic(t, g, "Omamori")

	for i := range 3 {
		out := captureStdout(t, func() {
			g.addCardToDeck(mustCurseCard(t, catalog, "Regret"), "")
		})
		negated := strings.Contains(out, "Omamori negates Regret.")
		if want := i < 2; negated != want {
			t.Fatalf("curse %d: negated=%v, want %v; output:\n%s", i+1, negated, want, out)
		}
	}

	if len(g.player.Deck) != 1 {
		t.Fatalf("expected only the third curse to stick, deck holds %d cards", len(g.player.Deck))
	}
	if cur, threshold, ok := g.player.RelicCounter("Omamori"); !ok || cur != 0 || threshold != 2 {
		t.Fatalf("expected a spent Omamori to read 0/2, got %d/%d (ok=%v)", cur, threshold, ok)
	}
}

// A Curse that could never leave the deck is exactly the one worth negating, so
// the charm turns the Necronomicurse away too — the Necronomicon keeps its
// upside and loses its price.
func TestOmamori_NegatesAnUnremovableCurseToo(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = nil
	giveCombatRelic(t, g, "Omamori")

	curse := mustCurseCard(t, catalog, "Necronomicurse")
	if !curse.Unremovable {
		t.Fatal("expected the Necronomicurse to be unremovable")
	}
	out := captureStdout(t, func() { g.addCardToDeck(curse, "") })

	if len(g.player.Deck) != 0 {
		t.Fatalf("expected the Necronomicurse negated, deck holds %d cards", len(g.player.Deck))
	}
	if !strings.Contains(out, "Omamori negates Necronomicurse.") {
		t.Fatalf("expected the negation to be reported, got:\n%s", out)
	}
	if cur, _, _ := g.player.RelicCounter("Omamori"); cur != 1 {
		t.Fatalf("expected one charge spent, %d left", cur)
	}
}

func TestDarkstonePeriapt_TurnsEachCurseIntoMaxHP(t *testing.T) {
	g, catalog := newTestGame(t)
	giveCombatRelic(t, g, "Darkstone Periapt")
	maxHP, hp := g.player.MAX_HP, g.player.HP

	captureStdout(t, func() { g.addCardToDeck(mustCurseCard(t, catalog, "Regret"), "") })

	if got := g.player.MAX_HP; got != maxHP+6 {
		t.Fatalf("expected Max HP %d, got %d", maxHP+6, got)
	}
	// Max HP brings the HP with it, like every other Max HP gain in the run.
	if got := g.player.HP; got != hp+6 {
		t.Fatalf("expected the 6 Max HP to be healed too, HP %d", got)
	}

	// Only Curses pay out.
	captureStdout(t, func() { g.addCardToDeck(mustIroncladCard(t, catalog, "Bash"), "") })
	if got := g.player.MAX_HP; got != maxHP+6 {
		t.Fatalf("expected a non-Curse to change nothing, Max HP %d", got)
	}
}

func TestEggRelics_UpgradeOnlyTheirOwnCardType(t *testing.T) {
	cases := []struct {
		relic    string
		upgrades string // a card of the type the egg hatches over
		ignores  string // a card of another type
	}{
		{relic: "Molten Egg", upgrades: "Cleave", ignores: "Shrug It Off"},
		{relic: "Toxic Egg", upgrades: "Shrug It Off", ignores: "Cleave"},
		{relic: "Frozen Egg", upgrades: "Inflame", ignores: "Cleave"},
	}
	for _, tc := range cases {
		t.Run(tc.relic, func(t *testing.T) {
			g, catalog := newTestGame(t)
			g.player.Deck = nil
			giveCombatRelic(t, g, tc.relic)

			captureStdout(t, func() {
				g.addCardToDeck(mustIroncladCard(t, catalog, tc.upgrades), "")
				g.addCardToDeck(mustIroncladCard(t, catalog, tc.ignores), "")
			})

			if !g.player.Deck[0].Upgraded {
				t.Fatalf("expected %s to upgrade %s on the way in", tc.relic, tc.upgrades)
			}
			if g.player.Deck[1].Upgraded {
				t.Fatalf("expected %s to leave %s alone", tc.relic, tc.ignores)
			}
		})
	}
}

// A card that is already upgraded is nothing to an egg.
func TestEggRelics_LeaveAnUpgradedCardAsItIs(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = nil
	giveCombatRelic(t, g, "Molten Egg")

	cleave := mustIroncladCard(t, catalog, "Cleave")
	cleave.Upgrade()
	out := captureStdout(t, func() { g.addCardToDeck(cleave, "") })

	if strings.Contains(out, "Molten Egg") {
		t.Fatalf("expected no egg line for an upgraded card, got:\n%s", out)
	}
}

// An egg hatches over the offer, not over the card after the choice: a reward
// screen has to name, cost and describe the upgraded card, or the choice is made
// blind to what the egg is about to do to it.
func TestEggRelics_OfferTheUpgradedCardInARewardScreen(t *testing.T) {
	g, catalog := newTestGame(t)
	giveCombatRelic(t, g, "Molten Egg")
	cleave, ok := catalog.FindCardData("Cleave")
	if !ok {
		t.Fatal("catalog has no Cleave")
	}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() {
		g.chooseCardReward([]core.CardData{cleave}, "  Card reward:")
	})

	if !strings.Contains(out, "1. Cleave+ (Attack)") {
		t.Fatalf("expected the offer itself to read as Cleave+, got:\n%s", out)
	}
	if !strings.Contains(out, cleave.DescPlus) {
		t.Fatalf("expected the upgraded text %q, got:\n%s", cleave.DescPlus, out)
	}
	if strings.Contains(out, "Molten Egg hatches") {
		t.Fatalf("the offer was already upgraded, so nothing should hatch after it:\n%s", out)
	}
	if got := g.player.Deck[len(g.player.Deck)-1]; got.Name != "Cleave" || !got.IsUpgraded() {
		t.Fatalf("expected an upgraded Cleave in the deck, got %s", got.Name)
	}
}

// The merchant's shelf is an offer screen too, and prices the card as printed.
func TestEggRelics_ShopShelfShowsTheUpgradedCard(t *testing.T) {
	g, _ := newTestGame(t)
	g.floor = 1
	giveCombatRelic(t, g, "Toxic Egg")

	offers := g.shopGenerateCardOffers(g.shopCardPool(), 5, false)
	skills := 0
	for _, offer := range offers {
		if offer.card.Type != core.TypeSkill {
			continue
		}
		skills++
		if !offer.card.Upgraded {
			t.Fatalf("expected the shelf to stock %s upgraded", offer.card.Name)
		}
		if label := shopCardLabel(offer.card); !strings.Contains(label, offer.card.Name+"+") {
			t.Fatalf("expected the shelf row to name the upgrade, got %q", label)
		}
		// Priced by rarity, so the upgrade is free.
		if want := g.shopCardBasePrice(offer.card, false); offer.price < want*8/10 || offer.price > want*12/10 {
			t.Fatalf("expected %s priced around %d, got %d", offer.card.Name, want, offer.price)
		}
	}
	if skills == 0 {
		t.Fatal("expected the seeded shelf to stock at least one Skill")
	}

	// And what is bought is the upgraded card.
	skill := core.CardData{}
	for _, offer := range offers {
		if offer.card.Type == core.TypeSkill {
			skill = offer.card
			break
		}
	}
	g.player.Gold = 999
	g.player.Deck = nil
	captureStdout(t, func() { g.shopBuyCard(skill, 50) })
	if got := g.player.Deck[0]; !got.IsUpgraded() {
		t.Fatalf("expected the bought %s to be upgraded", got.Name)
	}
}

// Searing Blow cannot be offered upgraded — its upgrade is a level counted on the
// card, which an offer's CardData cannot carry — so the egg levels it as it lands,
// exactly once.
func TestEggRelics_SearingBlowIsOfferedAsPrintedAndLevelledOnce(t *testing.T) {
	g, catalog := newTestGame(t)
	giveCombatRelic(t, g, "Molten Egg")
	searing, ok := catalog.FindCardData("Searing Blow")
	if !ok {
		t.Fatal("catalog has no Searing Blow")
	}
	g.player.Deck = nil
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() {
		g.chooseCardReward([]core.CardData{searing}, "  Card reward:")
	})

	if strings.Contains(out, "Searing Blow+ (Attack)") {
		t.Fatalf("expected Searing Blow offered as printed, got:\n%s", out)
	}
	if got := core.SearingBlowLevel(g.player.Deck[0]); got != 1 {
		t.Fatalf("expected the egg to level Searing Blow once, got +%d", got)
	}
}

// Girya's lifts are permanent Strength: each one is worth 1 at the start of
// every combat that follows, and the third is the last.
func TestRestSite_GiryaLiftsUpToThreeTimes(t *testing.T) {
	g, _ := newTestGame(t)
	giveCombatRelic(t, g, "Girya")
	// The Ruby Key is already taken, so the campfire offers only what the Girya
	// changes and the rows stay where this test expects them.
	g.keys.Ruby = true

	for lift := 1; lift <= 3; lift++ {
		g.queuedInputs = []uint{3} // Rest, Smith, Lift
		captureStdout(t, func() { g.runRestSite() })
		if cur, _, _ := g.player.RelicCounter("Girya"); cur != lift {
			t.Fatalf("expected %d lift(s), counter reads %d", lift, cur)
		}
	}

	// A fourth visit no longer offers the weight, so row 3 is Leave.
	g.queuedInputs = []uint{3}
	out := captureStdout(t, func() { g.runRestSite() })
	if !strings.Contains(out, "nothing left to teach you") {
		t.Fatalf("expected the exhausted Girya to be shown as unavailable, got:\n%s", out)
	}
	if !strings.Contains(out, "You leave the rest site.") {
		t.Fatalf("expected row 3 to be Leave once the Girya is spent, got:\n%s", out)
	}
	if cur, _, _ := g.player.RelicCounter("Girya"); cur != 3 {
		t.Fatalf("expected the counter to stop at 3, got %d", cur)
	}
}

func TestRestSite_PeacePipeRemovesACard(t *testing.T) {
	g, catalog := newTestGame(t)
	giveCombatRelic(t, g, "Peace Pipe")
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Strike"),
	}
	g.queuedInputs = []uint{3, 1} // Toke, then the first card

	captureStdout(t, func() { g.runRestSite() })

	if len(g.player.Deck) != 1 || g.player.Deck[0].Name != "Strike" {
		t.Fatalf("expected Bash smoked out of the deck, got %v", g.player.Deck)
	}
}

// Backing out of the pipe's card list is a cancel, not a spent rest site.
func TestRestSite_PeacePipeBackReturnsToTheMenu(t *testing.T) {
	g, catalog := newTestGame(t)
	giveCombatRelic(t, g, "Peace Pipe")
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.player.HP = 10
	g.queuedInputs = []uint{3, 2, 1} // Toke, Back, then Rest

	out := captureStdout(t, func() { g.runRestSite() })

	if len(g.player.Deck) != 1 {
		t.Fatal("Back must not remove a card")
	}
	if n := strings.Count(out, "── Rest Site ──"); n != 2 {
		t.Fatalf("expected the menu to come back after Back, saw it %d time(s) in:\n%s", n, out)
	}
	if g.player.HP <= 10 {
		t.Fatalf("expected the following Rest to still heal, got HP %d", g.player.HP)
	}
}

func TestRestSite_ShovelDigsUpARelic(t *testing.T) {
	g, _ := newTestGame(t)
	giveCombatRelic(t, g, "Shovel")
	held := len(g.player.Relics)
	g.queuedInputs = []uint{3} // Dig

	out := captureStdout(t, func() { g.runRestSite() })

	if !strings.Contains(out, "You dig up") {
		t.Fatalf("expected the dig to turn up a relic, got:\n%s", out)
	}
	if got := len(g.player.Relics); got != held+1 {
		t.Fatalf("expected one more relic, held %d then %d", held, got)
	}
}

// The spire hands out at most two of the three Rest Site relics per run.
func TestCampfireRelics_TheThirdIsNeverOffered(t *testing.T) {
	g, _ := newTestGame(t)
	g.floor = 1
	for name := range campfireRelics {
		if !g.relicAvailableHere(name) {
			t.Fatalf("expected %s to be available before any is held", name)
		}
	}

	giveCombatRelic(t, g, "Girya")
	giveCombatRelic(t, g, "Peace Pipe")
	if g.relicAvailableHere("Shovel") {
		t.Fatal("expected the third campfire relic to be withheld once two are held")
	}
	if !g.relicAvailableHere("Ginger") {
		t.Fatal("the cap must only apply to the campfire relics")
	}
}

// ─── Matryoshka and Wing Boots ────────────────────────────────────────────────

func TestMatryoshka_DoublesTheFirstTwoChestsOnly(t *testing.T) {
	g, _ := newTestGame(t)
	giveCombatRelic(t, g, "Matryoshka")

	for chest := 1; chest <= 3; chest++ {
		// Open the chest, then leave whatever it holds — the doll's charge is spent
		// by the opening, not by the taking.
		g.queuedInputs = []uint{1, 3, 2, 2}
		out := captureStdout(t, func() { g.runTreasure() })
		doubled := strings.Contains(out, "Matryoshka splits open")
		if want := chest <= 2; doubled != want {
			t.Fatalf("chest %d: doubled=%v, want %v; output:\n%s", chest, doubled, want, out)
		}
	}
	if cur, _, _ := g.player.RelicCounter("Matryoshka"); cur != 0 {
		t.Fatalf("expected both charges spent, %d left", cur)
	}
}

// The relic the doll adds is rolled on the doll's own table — 75 % Common, 25 %
// Uncommon — and not on the table of the chest it split open, so a Large chest's
// second relic is never a Rare.
func TestMatryoshka_ExtraRelicIsNeverRare(t *testing.T) {
	_, catalog := newTestGame(t)

	tiers := map[string]int{}
	for seed := range uint64(60) {
		g := &Game{rng: core.NewRng(seed), catalog: catalog, testNoInput: true}
		g.player = NewIronclad(catalog)
		giveCombatRelic(t, g, "Matryoshka")

		// The largest chest there is: 75 % Uncommon, 25 % Rare on its own table.
		var relics []core.Relic
		captureStdout(t, func() { relics = g.matryoshkaChest(core.Relic{Name: "Akabeko"}) })
		if len(relics) != 2 {
			t.Fatalf("seed %d: expected the doll to add a relic, got %v", seed, relics)
		}

		second := relics[1].Name
		switch {
		case slicesContainRelic(g.commonCombatRelicPool(), second):
			tiers["Common"]++
		case slicesContainRelic(g.uncommonCombatRelicPool(), second):
			tiers["Uncommon"]++
		default:
			t.Fatalf("seed %d: the doll produced %s, which is neither Common nor Uncommon", seed, second)
		}
	}

	// Both halves of the doll's table have to be reachable, or "never Rare" would
	// also be true of a table that only ever rolls Common.
	if tiers["Common"] == 0 || tiers["Uncommon"] == 0 {
		t.Fatalf("expected both Common and Uncommon extras over 60 seeds, got %v", tiers)
	}
}

func TestWingBoots_FlyReachesAnUnconnectedRoomAndSpendsACharge(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct(core.NewRng(1), 1)
	giveCombatRelic(t, g, "Wing Boots")

	// A floor the paths only half reach: offer one column, and fly to another.
	floor, cols := wingBootsTestFloor(t, g)
	target := 0
	for _, n := range g.nodesOnFloor(floor) {
		if n.Col != cols[0] {
			target = n.Col
		}
	}

	// Fly (the row after the single path), then the flight row for the target.
	flightRow := 0
	for i, n := range g.nodesOnFloor(floor) {
		if n.Col == target {
			flightRow = i + 1
		}
	}
	g.queuedInputs = []uint{2, uint(flightRow)}

	var chosen *actmap.MapNode
	out := captureStdout(t, func() { chosen = g.chooseNextRoom(floor, cols) })

	if chosen == nil || chosen.Col != target {
		t.Fatalf("expected the flight to land on column %d, got %v; output:\n%s", target, chosen, out)
	}
	if cur, _, _ := g.player.RelicCounter("Wing Boots"); cur != 2 {
		t.Fatalf("expected one of three flights spent, %d left", cur)
	}
}

// Opening the flight list and backing out costs nothing: looking is free.
func TestWingBoots_BackingOutOfTheFlightKeepsTheCharge(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct(core.NewRng(1), 1)
	giveCombatRelic(t, g, "Wing Boots")

	floor, cols := wingBootsTestFloor(t, g)
	back := uint(len(g.nodesOnFloor(floor)) + 1)
	g.queuedInputs = []uint{2, back, 1} // Fly, Back, then the path itself

	var chosen *actmap.MapNode
	captureStdout(t, func() { chosen = g.chooseNextRoom(floor, cols) })

	if chosen == nil || chosen.Col != cols[0] {
		t.Fatalf("expected the path room after backing out, got %v", chosen)
	}
	if cur, _, _ := g.player.RelicCounter("Wing Boots"); cur != 3 {
		t.Fatalf("expected all three flights intact, %d left", cur)
	}
}

// wingBootsTestFloor finds a floor holding more than one room and returns it with
// a single-column path into it — the situation the boots exist for.
func wingBootsTestFloor(t *testing.T, g *Game) (floor int, cols []int) {
	t.Helper()
	for f := range g.actMap.Floors {
		if nodes := g.nodesOnFloor(f); len(nodes) > 1 {
			return f, []int{nodes[0].Col}
		}
	}
	t.Fatal("no map floor holds more than one room")
	return 0, nil
}

// A card is announced as it lands: after Omamori's chance to refuse it, and
// before the relics that answer a card arriving. The Ceramic Fish's gold used to
// print above the card that earned it.
func TestAddCardToDeck_AnnouncesTheCardBeforeTheRelicsAnswer(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Ceramic Fish", Desc: "Whenever you add a card to your deck, gain 9 Gold."},
		core.Relic{Name: "Molten Egg", Desc: "Whenever you add an Attack card to your deck, it is Upgraded."},
	)

	out := captureStdout(t, func() {
		AddCurse{name: "Pain"}.Apply(g)
	})

	curse := strings.Index(out, "Added curse card: Pain")
	fish := strings.Index(out, "Ceramic Fish")
	if curse < 0 || fish < 0 {
		t.Fatalf("expected both the curse and the Fish, got:\n%s", out)
	}
	if curse > fish {
		t.Fatalf("expected the card to be announced first, got:\n%s", out)
	}
}

// Nothing is announced that never arrived: an Omamori charge eats the curse, and
// the line that would have said the deck holds it is not printed.
func TestAddCardToDeck_SaysNothingForACardOmamoriRefused(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Omamori", Desc: "Negate the next 2 Curses you obtain.",
	})
	before := len(g.player.Deck)

	out := captureStdout(t, func() {
		g.addCardToDeck(mustCurseCard(t, catalog, "Regret"), "  Added curse card: Regret")
	})

	if strings.Contains(out, "Added curse card") {
		t.Fatalf("expected no announcement for a curse Omamori ate, got:\n%s", out)
	}
	if !strings.Contains(out, "Omamori negates") {
		t.Fatalf("expected the Omamori to say so, got:\n%s", out)
	}
	if len(g.player.Deck) != before {
		t.Fatal("expected the curse kept out of the deck")
	}
}

// An egg hatching over the card reads under the line that named it, which is the
// order the two happen in.
func TestAddCardToDeck_TheEggHatchesUnderTheCardItUpgrades(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Molten Egg", Desc: "Whenever you add an Attack card to your deck, it is Upgraded.",
	})

	out := captureStdout(t, func() {
		g.addCardToDeck(mustIroncladCard(t, catalog, "Cleave"), "  Added Cleave to your deck.")
	})

	added := strings.Index(out, "Added Cleave to your deck.")
	egg := strings.Index(out, "Molten Egg hatches")
	if added < 0 || egg < 0 {
		t.Fatalf("expected both the card and the egg, got:\n%s", out)
	}
	if added > egg {
		t.Fatalf("expected the card first and the egg under it, got:\n%s", out)
	}
}
