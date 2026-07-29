package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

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

	g.AddCardToDeck(card)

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
	g.queuedInputs = []uint{1, 1} // open the chest, then take the relic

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
// the run does not want can be left behind.
func TestRunTreasure_DecliningTheRelicKeepsTheGold(t *testing.T) {
	g, _ := newTestGame(t)
	beforeRelics := len(g.player.Relics)
	beforeGold := g.player.Gold
	g.queuedInputs = []uint{1, 2} // open the chest, then leave the relic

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
