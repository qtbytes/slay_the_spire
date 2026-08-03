package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// eventNames indexes a pool by event name.
func eventNames(defs []EventDef) map[string]EventDef {
	out := make(map[string]EventDef, len(defs))
	for _, d := range defs {
		out[d.Name] = d
	}
	return out
}

// Every event data/act2.md lists for the City must actually be in its pool.
// This is the guard against an event being written but never registered.
func TestAct2Events_CoversTheActsEventList(t *testing.T) {
	pool := eventNames(Act2Events())

	for _, name := range []string{
		// Regular events.
		"Ancient Writing", "Augmenter", "The Colosseum", "Council of Ghosts",
		"Cursed Tome", "Forgotten Altar", "The Library", "Masked Bandits",
		"The Mausoleum", "The Nest", "Pleading Vagrant", "Old Beggar",
		"Vampires(?)",
		// Shrines.
		"Bonfire Spirits", "The Divine Fountain", "Designer In-Spire",
		"Duplicator", "Face Trader", "Golden Shrine", "The Joust",
		"Knowing Skull", "Lab", "Match and Keep!", "A Note For Yourself",
		"N'loth", "Ominous Forge", "Purifier", "Transmogrifier",
		"Upgrade Shrine", "We Meet Again", "Wheel of Change",
		"The Woman in Blue",
	} {
		if _, ok := pool[name]; !ok {
			t.Errorf("Act 2 pool is missing %q", name)
		}
	}
}

// Match and Keep is listed by both acts, so it belongs to the shared shrines.
func TestMatchAndKeep_IsInBothActPools(t *testing.T) {
	if _, ok := eventNames(Act1Events())["Match and Keep!"]; !ok {
		t.Error("expected Match and Keep in the Act 1 pool")
	}
	if _, ok := eventNames(Act2Events())["Match and Keep!"]; !ok {
		t.Error("expected Match and Keep in the Act 2 pool")
	}
}

// Every choice of every Act 2 event must describe itself, or the event menu
// prints a blank line where the consequence should be.
func TestAct2Events_EveryChoiceDescribesItself(t *testing.T) {
	for _, def := range Act2Events() {
		if len(def.Choices) == 0 {
			t.Errorf("%s has no choices", def.Name)
		}
		for _, c := range def.Choices {
			if c.Label == "" {
				t.Errorf("%s has an unlabelled choice", def.Name)
			}
			if strings.TrimSpace(c.String()) == "" {
				t.Errorf("%s: choice %q says nothing about what it does", def.Name, c.Label)
			}
		}
	}
}

// ─── Vampires ────────────────────────────────────────────────────────────────

func TestVampires_AcceptTradesStrikesForBites(t *testing.T) {
	g, _ := newTestGame(t)
	strikesBefore := countDeckCards(g, "Strike")
	if strikesBefore == 0 {
		t.Fatal("expected the starting deck to contain Strikes")
	}
	maxBefore := g.player.MAX_HP

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewVampiresEvent(), "Accept").Actions {
			a.Apply(g)
		}
	})

	if got := countDeckCards(g, "Strike"); got != 0 {
		t.Fatalf("expected every Strike to be taken, %d left", got)
	}
	if got := countDeckCards(g, "Bite"); got != 5 {
		t.Fatalf("expected 5 Bites, got %d", got)
	}
	if g.player.MAX_HP >= maxBefore {
		t.Fatalf("expected Accept to cost Max HP, went from %d to %d", maxBefore, g.player.MAX_HP)
	}
}

// The Blood Vial option costs the relic instead of the blood.
func TestVampires_BloodVialOptionCostsTheRelicNotMaxHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Blood Vial", Desc: "At the start of each combat, heal 2 HP."})
	maxBefore := g.player.MAX_HP

	choice := findChoice(t, NewVampiresEvent(), "Offer the Blood Vial")
	if choice.Prereq == nil || !choice.Prereq(g) {
		t.Fatal("expected the Blood Vial option to be offered when the vial is held")
	}
	captureStdout(t, func() {
		for _, a := range choice.Actions {
			a.Apply(g)
		}
	})

	if core.HasRelic(g.player.Relics, "Blood Vial") {
		t.Fatal("expected the Blood Vial to be given up")
	}
	if g.player.MAX_HP != maxBefore {
		t.Fatalf("expected no Max HP cost when paying with the vial, went from %d to %d", maxBefore, g.player.MAX_HP)
	}
	if got := countDeckCards(g, "Bite"); got != 5 {
		t.Fatalf("expected 5 Bites, got %d", got)
	}
}

// Without the vial the option must stay hidden.
func TestVampires_BloodVialOptionHiddenWithoutIt(t *testing.T) {
	g, _ := newTestGame(t)
	choice := findChoice(t, NewVampiresEvent(), "Offer the Blood Vial")
	if choice.Prereq != nil && choice.Prereq(g) {
		t.Fatal("expected the Blood Vial option to be hidden without the vial")
	}
}

// ─── Council of Ghosts ───────────────────────────────────────────────────────

func TestCouncilOfGhosts_AcceptCostsHalfMaxHPForFiveApparitions(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 80

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewCouncilOfGhostsEvent(), "Accept").Actions {
			a.Apply(g)
		}
	})

	if g.player.MAX_HP != 40 {
		t.Fatalf("expected Max HP halved to 40, got %d", g.player.MAX_HP)
	}
	if got := countDeckCards(g, "Apparition"); got != 5 {
		t.Fatalf("expected 5 Apparitions, got %d", got)
	}
}

// ─── Augmenter ───────────────────────────────────────────────────────────────

func TestAugmenter_TestJAXAddsTheCard(t *testing.T) {
	g, _ := newTestGame(t)

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewAugmenterEvent(), "Test J.A.X.").Actions {
			a.Apply(g)
		}
	})

	if got := countDeckCards(g, "J.A.X."); got != 1 {
		t.Fatalf("expected 1 J.A.X., got %d", got)
	}
}

// Becoming a test subject costs two cards, not one twice: the offer says so on
// one line, and the deck loses two.
func TestAugmenter_BecomeTestSubjectTransformsTwoCards(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Anger"),
		mustIroncladCard(t, catalog, "Clash"),
	}
	g.queuedInputs = []uint{1, 2} // both picks off one list, rows that never move

	choice := findChoice(t, NewAugmenterEvent(), "Become Test Subject")
	if got := len(choice.Actions); got != 1 {
		t.Fatalf("expected one action doing both transforms, got %d", got)
	}
	if got := choice.Actions[0].String(); got != "Transform 2 cards in your deck." {
		t.Fatalf("expected the offer to name both, got %q", got)
	}

	captureStdout(t, func() {
		for _, a := range choice.Actions {
			a.Apply(g)
		}
	})

	if got := len(g.player.Deck); got != 3 {
		t.Fatalf("expected the deck to keep its size, got %d", got)
	}
	for _, name := range []string{"Bash", "Anger"} {
		if countDeckCards(g, name) != 0 {
			t.Fatalf("expected %s to have been transformed away, deck: %v", name, g.player.Deck)
		}
	}
	if countDeckCards(g, "Clash") != 1 {
		t.Fatalf("expected the untouched Clash to remain, deck: %v", g.player.Deck)
	}
}

// Both cards are chosen off one list, like the Astrolabe's three: the rows never
// move under the player, and the card the first transform makes is not offered
// back as the second pick.
func TestAugmenter_BothCardsAreChosenFromOneList(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Anger"),
		mustIroncladCard(t, catalog, "Clash"),
	}
	g.queuedInputs = []uint{1, 2}

	out := captureStdout(t, func() {
		for _, a := range findChoice(t, NewAugmenterEvent(), "Become Test Subject").Actions {
			a.Apply(g)
		}
	})

	if got := strings.Count(out, "Choose 2 cards to transform:"); got != 1 {
		t.Fatalf("expected one selection prompt, got %d:\n%s", got, out)
	}
	if got := strings.Count(out, "Transformed "); got != 2 {
		t.Fatalf("expected 2 transforms, got %d:\n%s", got, out)
	}
	listEnd := strings.Index(out, "Transformed ")
	if strings.Count(out[:listEnd], "\n    ") != 3 {
		t.Fatalf("expected the 3-card deck listed once before anything changed, got:\n%s", out)
	}
}

func TestAugmenter_IngestMutagensGrantsTheRelic(t *testing.T) {
	g, _ := newTestGame(t)

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewAugmenterEvent(), "Ingest Mutagens").Actions {
			a.Apply(g)
		}
	})

	if !core.HasRelic(g.player.Relics, "Mutagenic Strength") {
		t.Fatalf("expected Mutagenic Strength, relics: %v", g.player.Relics)
	}
}

// ─── Cursed Tome ─────────────────────────────────────────────────────────────

// Reading and stopping costs 9 HP in total (1+2+3 for the pages, 3 to close it)
// and yields no relic.
func TestCursedTome_StoppingCostsNineHPAndGivesNothing(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	relicsBefore := len(g.player.Relics)
	g.queuedInputs = []uint{1} // Stop

	captureStdout(t, func() { cursedTomeReading{}.Apply(g) })

	if got := 80 - int(g.player.HP); got != 9 {
		t.Fatalf("expected stopping to cost 9 HP, cost %d", got)
	}
	if len(g.player.Relics) != relicsBefore {
		t.Fatalf("expected no relic from stopping, relics: %v", g.player.Relics)
	}
}

// Taking the book costs 16 HP in total and yields one of the three books.
func TestCursedTome_TakingCostsSixteenHPAndGivesABook(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	g.queuedInputs = []uint{2} // Take

	captureStdout(t, func() { cursedTomeReading{}.Apply(g) })

	if got := 80 - int(g.player.HP); got != 16 {
		t.Fatalf("expected taking the book to cost 16 HP, cost %d", got)
	}
	found := false
	for _, want := range cursedTomeRelics {
		if core.HasRelic(g.player.Relics, want.Name) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected one of the three books, relics: %v", g.player.Relics)
	}
}

// ─── Masked Bandits ──────────────────────────────────────────────────────────

func TestMaskedBandits_PayEmptiesThePurse(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 275

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewMaskedBanditsEvent(), "Pay").Actions {
			a.Apply(g)
		}
	})

	if g.player.Gold != 0 {
		t.Fatalf("expected the bandits to take everything, %d gold left", g.player.Gold)
	}
}

// ─── N'loth ──────────────────────────────────────────────────────────────────

func TestNloth_TradesAnOfferedRelicForTheGift(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{
		{Name: "Anchor", Desc: "Start each combat with 10 Block."},
		{Name: "Lantern", Desc: "Gain 1 Energy on the first turn of each combat."},
	}
	g.queuedInputs = []uint{1} // offer the first relic shown

	captureStdout(t, func() { nlothOffer{}.Apply(g) })

	if !core.HasRelic(g.player.Relics, "N'loth's Gift") {
		t.Fatalf("expected N'loth's Gift, relics: %v", g.player.Relics)
	}
	if len(g.player.Relics) != 2 {
		t.Fatalf("expected one relic traded for the Gift, relics: %v", g.player.Relics)
	}
}

// Leaving costs nothing.
func TestNloth_LeavingKeepsEverything(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{
		{Name: "Anchor", Desc: "Start each combat with 10 Block."},
		{Name: "Lantern", Desc: "Gain 1 Energy on the first turn of each combat."},
	}
	g.queuedInputs = []uint{3} // Leave

	captureStdout(t, func() { nlothOffer{}.Apply(g) })

	if core.HasRelic(g.player.Relics, "N'loth's Gift") || len(g.player.Relics) != 2 {
		t.Fatalf("expected nothing to change on Leave, relics: %v", g.player.Relics)
	}
}

// N'loth needs two relics to have anything to offer.
func TestNloth_HiddenWithFewerThanTwoRelics(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{{Name: "Anchor", Desc: "Start each combat with 10 Block."}}

	if NewNlothEvent().CanShow(g) {
		t.Fatal("expected N'loth to stay hidden with only one relic")
	}
}

// ─── Knowing Skull ───────────────────────────────────────────────────────────

// An answer costs 10% of Max HP, never less than 6, and asking the same
// question again costs 1 more than it did. Leaving costs the base price.
func TestKnowingSkull_EachQuestionKeepsItsOwnPrice(t *testing.T) {
	g, _ := newTestGame(t) // Ironclad: 80 Max HP, so the base is 8
	g.player.HP = 80
	g.player.Gold = 0
	// Riches, Riches, then leave: 8 + 9 + 8 = 25 HP for 180 gold.
	g.queuedInputs = []uint{3, 3, 4}

	captureStdout(t, func() { knowingSkullBargain{}.Apply(g) })

	if got := 80 - int(g.player.HP); got != 25 {
		t.Fatalf("expected 8+9+8=25 HP spent, spent %d", got)
	}
	if g.player.Gold != 180 {
		t.Fatalf("expected 180 gold from two Riches, got %d", g.player.Gold)
	}
}

// A question you have not asked before is still at its base price, however many
// times you have asked the others.
func TestKnowingSkull_PriceRisesPerQuestionNotPerAnswer(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 60, 60 // base 6: the floor, not a tenth
	g.player.Gold = 0
	// Riches, Riches, then Pick Me Up (untouched, so still 6), then leave.
	g.queuedInputs = []uint{3, 3, 2, 4}

	captureStdout(t, func() { knowingSkullBargain{}.Apply(g) })

	if got := 60 - int(g.player.HP); got != 6+7+6+6 {
		t.Fatalf("expected 6+7+6+6=25 HP spent, spent %d", got)
	}
}

// The skull only shows itself to someone with the HP to bargain.
func TestKnowingSkull_HiddenAtLowHP(t *testing.T) {
	g, _ := newTestGame(t)
	def := NewKnowingSkullEvent()

	g.player.HP = 12
	if def.CanShow(g) {
		t.Fatal("expected the skull to stay hidden at 12 HP")
	}
	g.player.HP = 13
	if !def.CanShow(g) {
		t.Fatal("expected the skull to appear above 12 HP")
	}
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func countDeckCards(g *Game, name string) int {
	n := 0
	for _, c := range g.player.Deck {
		if c != nil && c.Name == name {
			n++
		}
	}
	return n
}

func findChoice(t *testing.T, def EventDef, label string) EventChoice {
	t.Helper()
	for _, c := range def.Choices {
		if c.Label == label {
			return c
		}
	}
	t.Fatalf("%s has no choice %q", def.Name, label)
	return EventChoice{}
}

// ─── The Masked Bandits themselves ───────────────────────────────────────────

// HP ranges come straight from the wiki's base-difficulty stats.
func TestMaskedBandits_HaveTheirStatedHPRanges(t *testing.T) {
	for _, tc := range []struct {
		name     string
		build    func(*core.Rng) *en.Enemy
		lo, hi   uint
		wantName string
	}{
		{name: "Pointy", build: en.NewPointy, lo: 30, hi: 30, wantName: "Pointy"},
		{name: "Romeo", build: en.NewRomeo, lo: 35, hi: 39, wantName: "Romeo"},
		{name: "Bear", build: en.NewBear, lo: 38, hi: 42, wantName: "Bear"},
	} {
		for seed := uint64(0); seed < 40; seed++ {
			e := tc.build(core.NewRng(seed))
			if e.Name != tc.wantName {
				t.Fatalf("expected name %q, got %q", tc.wantName, e.Name)
			}
			if e.HP < tc.lo || e.HP > tc.hi {
				t.Fatalf("%s seed %d: HP %d outside %d-%d", tc.name, seed, e.HP, tc.lo, tc.hi)
			}
			if e.HP != e.MAX_HP {
				t.Fatalf("%s: HP %d != MAX_HP %d", tc.name, e.HP, e.MAX_HP)
			}
		}
	}
}

// Romeo always opens with Mock, then alternates Agonizing Slash and Cross Slash.
func TestRomeo_OpensWithMockThenAlternates(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	romeo := en.NewRomeo(g.rng)
	g.foes = []*en.Enemy{romeo}

	want := []string{"Mock", "Agonizing Slash", "Cross Slash", "Agonizing Slash", "Cross Slash"}
	captureStdout(t, func() {
		for i, name := range want {
			if got := romeo.Intent(g.player); !strings.Contains(got, name) {
				t.Errorf("turn %d: expected intent to mention %q, got %q", i+1, name, got)
			}
			romeo.TakeTurn(g.player, g.rng)
		}
	})
}

// Bear always opens with Bear Hug, then alternates Lunge and Maul.
func TestBear_OpensWithBearHugThenAlternates(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	bear := en.NewBear(g.rng)
	g.foes = []*en.Enemy{bear}

	want := []string{"Bear Hug", "Lunge", "Maul", "Lunge", "Maul"}
	captureStdout(t, func() {
		for i, name := range want {
			if got := bear.Intent(g.player); !strings.Contains(got, name) {
				t.Errorf("turn %d: expected intent to mention %q, got %q", i+1, name, got)
			}
			bear.TakeTurn(g.player, g.rng)
		}
	})
}

// Bear Hug saps Dexterity rather than dealing damage.
func TestBear_BearHugDrainsDexterity(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	bear := en.NewBear(g.rng)
	g.foes = []*en.Enemy{bear}

	hpBefore := g.player.HP
	captureStdout(t, func() { bear.TakeTurn(g.player, g.rng) })

	if g.player.Dexterity != -2 {
		t.Fatalf("expected Bear Hug to drain 2 Dexterity, got %d", g.player.Dexterity)
	}
	if g.player.HP != hpBefore {
		t.Fatalf("expected Bear Hug to deal no damage, HP went %d -> %d", hpBefore, g.player.HP)
	}
}

// Pointy jabs twice for 5 every single turn.
func TestPointy_HitsTwiceForFiveEveryTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	pointy := en.NewPointy(g.rng)
	g.foes = []*en.Enemy{pointy}

	captureStdout(t, func() {
		for range 3 {
			before := g.player.HP
			pointy.TakeTurn(g.player, g.rng)
			if got := before - g.player.HP; got != 10 {
				t.Fatalf("expected 2 hits of 5, took %d", got)
			}
		}
	})
}

// ─── The Colosseum ───────────────────────────────────────────────────────────

// The Colosseum only appears above the act's guaranteed chest floor (row 9).
func TestColosseum_OnlyAppearsAboveTheChestFloor(t *testing.T) {
	g, _ := newTestGame(t)
	def := NewColosseumEvent()

	g.act = 2
	g.floor = uint8(actmap.FirstFloor(2) + 7) // row 8
	if def.CanShow(g) {
		t.Fatal("expected the Colosseum to stay hidden on row 8")
	}
	g.floor = uint8(actmap.FirstFloor(2) + 9) // row 10
	if !def.CanShow(g) {
		t.Fatal("expected the Colosseum to appear on row 10")
	}
}

// Mutagenic Strength is a first-turn burst, not a permanent buff: 3 Strength at
// combat start, gone at the end of turn 1.
func TestMutagenicStrength_GivesThreeStrengthForTheFirstTurnOnly(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, mutagenicStrength)

	captureStdout(t, func() {
		g.initCombat()
		g.HandleUserTurn()
	})
	if got := g.player.Strength; got != 3 {
		t.Fatalf("expected 3 Strength on the first turn, got %d", got)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected the Strength to wear off at the end of turn 1, got %d", got)
	}

	// It does not come back on later turns of the same combat.
	captureStdout(t, func() {
		g.HandleUserTurn()
		g.endPlayerTurn()
	})
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected no further Strength swings, got %d", got)
	}
}

// ─── Designer In-Spire ───────────────────────────────────────────────────────

// Adjustments is a flat 40 gold for one upgrade of your choosing.
func TestDesignerInSpire_AdjustmentsUpgradesOneChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 200
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	g.queuedInputs = []uint{2} // upgrade the Defend

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewDesignerInSpireEvent(), "Adjustments").Actions {
			a.Apply(g)
		}
	})

	if g.player.Gold != 160 {
		t.Fatalf("expected Adjustments to cost 40 gold (200 -> 160), got %d", g.player.Gold)
	}
	if g.player.Deck[0].Upgraded {
		t.Fatal("expected only the chosen card to be upgraded")
	}
	if !g.player.Deck[1].Upgraded {
		t.Fatal("expected the chosen card to be upgraded")
	}
}

// Clean Up is a flat 60 gold for one removal of your choosing.
func TestDesignerInSpire_CleanUpRemovesOneChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 200
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Bash"),
	}
	g.queuedInputs = []uint{2} // remove the Bash

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewDesignerInSpireEvent(), "Clean Up").Actions {
			a.Apply(g)
		}
	})

	if g.player.Gold != 140 {
		t.Fatalf("expected Clean Up to cost 60 gold (200 -> 140), got %d", g.player.Gold)
	}
	if len(g.player.Deck) != 1 || g.player.Deck[0].Name != "Strike" {
		t.Fatalf("expected only the chosen card removed, deck: %v", g.player.Deck)
	}
}

// Both services are deterministic: the same choice always does the same thing,
// whatever the RNG is doing.
func TestDesignerInSpire_ServicesAreNotRandom(t *testing.T) {
	for seed := uint64(0); seed < 12; seed++ {
		g, catalog := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.player.Gold = 200
		g.player.Deck = []*core.Card{
			mustIroncladCard(t, catalog, "Strike"),
			mustIroncladCard(t, catalog, "Defend"),
		}
		g.queuedInputs = []uint{1}

		captureStdout(t, func() {
			for _, a := range findChoice(t, NewDesignerInSpireEvent(), "Adjustments").Actions {
				a.Apply(g)
			}
		})

		upgraded := 0
		for _, c := range g.player.Deck {
			if c.Upgraded {
				upgraded++
			}
		}
		if upgraded != 1 {
			t.Fatalf("seed %d: expected exactly 1 upgrade every time, got %d", seed, upgraded)
		}
	}
}

// The price gates still hold.
func TestDesignerInSpire_ServicesNeedTheirPrice(t *testing.T) {
	g, _ := newTestGame(t)
	def := NewDesignerInSpireEvent()

	g.player.Gold = 50
	if findChoice(t, def, "Clean Up").Prereq(g) {
		t.Fatal("expected Clean Up to be hidden at 50 gold")
	}
	if !findChoice(t, def, "Adjustments").Prereq(g) {
		t.Fatal("expected Adjustments to be offered at 50 gold")
	}

	g.player.Gold = 60
	if !findChoice(t, def, "Clean Up").Prereq(g) {
		t.Fatal("expected Clean Up to be offered at 60 gold")
	}
}

func TestPleadingVagrantOfferGoldGainsRelic(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 120
	beforeRelics := len(g.player.Relics)

	choice := NewPleadingVagrantEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 35 {
		t.Fatalf("expected Pleading Vagrant Offer Gold to reduce gold to 35, got %d", got)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Pleading Vagrant Offer Gold to add one relic, got %d -> %d", beforeRelics, got)
	}
}

func TestPleadingVagrantRobAddsRelicAndShame(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)
	beforeRelics := len(g.player.Relics)

	choice := NewPleadingVagrantEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Pleading Vagrant Rob to add one relic, got %d -> %d", beforeRelics, got)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Pleading Vagrant Rob to add Shame, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Shame").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected Pleading Vagrant Rob to add %q, got %q", want, got)
	}
}

func TestNestSmashAndGrabGainsGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99

	choice := NewNestEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 198 {
		t.Fatalf("expected The Nest Smash and Grab to raise gold to 198, got %d", got)
	}
}

func TestNestStayInLineLosesHPAndAddsRitualDagger(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80
	beforeDeck := len(g.player.Deck)

	choice := NewNestEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.HP; got != 74 {
		t.Fatalf("expected The Nest Stay in Line to reduce HP to 74, got %d", got)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected The Nest Stay in Line to add Ritual Dagger, got deck size %d -> %d", beforeDeck, got)
	}
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != "Ritual Dagger" {
		t.Fatalf("expected The Nest Stay in Line to add Ritual Dagger, got %q", got)
	}
	if got := g.player.Deck[len(g.player.Deck)-1].EffectiveCost(); got != 1 {
		t.Fatalf("expected Ritual Dagger to cost 1, got %d", got)
	}
	if !g.player.Deck[len(g.player.Deck)-1].Exhaust {
		t.Fatal("expected Ritual Dagger from The Nest to exhaust")
	}
}

func TestMausoleumOpenCoffinAddsRelic(t *testing.T) {
	g, _ := newTestGame(t)
	beforeRelics := len(g.player.Relics)

	choice := NewMausoleumEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Mausoleum to add one relic, got %d -> %d", beforeRelics, got)
	}
}

func TestMausoleumOpenCoffinCurseIsOptional(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)

	choice := NewMausoleumEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != beforeDeck && got != beforeDeck+1 {
		t.Fatalf("expected Mausoleum to add either 0 or 1 curse card, got deck size %d -> %d", beforeDeck, got)
	}
	if len(g.player.Deck) == beforeDeck+1 {
		want := mustCurseCard(t, catalog, "Writhe").Name
		if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
			t.Fatalf("expected Mausoleum curse to be %q, got %q", want, got)
		}
	}
}

func TestJoustBetOnMurdererCostsGoldAndMayReward(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 120

	choice := NewJoustEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if g.player.Gold != 70 && g.player.Gold != 170 {
		t.Fatalf("expected Joust Murderer result gold to be 70 or 170, got %d", g.player.Gold)
	}
}

func TestJoustBetOnOwnerCostsGoldAndMayReward(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 120

	choice := NewJoustEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if g.player.Gold != 70 && g.player.Gold != 320 {
		t.Fatalf("expected Joust Owner result gold to be 70 or 320, got %d", g.player.Gold)
	}
}

func TestDuplicatorPrayDuplicatesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewDuplicatorEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != 3 {
		t.Fatalf("expected Duplicator to add one copied card, got deck size %d", got)
	}
	bashCount := 0
	for _, c := range g.player.Deck {
		if c.Name == "Bash" {
			bashCount++
		}
	}
	if bashCount != 2 {
		t.Fatalf("expected Duplicator to duplicate Bash, found %d Bash cards", bashCount)
	}
}

func TestOldBeggarOfferGoldCostsGoldAndRemovesCard(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewOldBeggarEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 24 {
		t.Fatalf("expected Old Beggar Offer Gold to reduce gold to 24, got %d", got)
	}
	if got := len(g.player.Deck); got != 1 {
		t.Fatalf("expected Old Beggar Offer Gold to remove one card, got deck size %d", got)
	}
	if got := g.player.Deck[0].Name; got != "Bash" {
		t.Fatalf("expected Old Beggar Offer Gold to remove Strike and leave Bash, got %q", got)
	}
}

func TestOldBeggarEventRequiresAtLeast75Gold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 74

	event := NewOldBeggarEvent()
	if event.CanShow == nil {
		t.Fatal("expected Old Beggar to define a prerequisite")
	}
	if event.CanShow(g) {
		t.Fatal("expected Old Beggar to be unavailable below 75 gold")
	}

	g.player.Gold = 75
	if !event.CanShow(g) {
		t.Fatal("expected Old Beggar to be available at 75 gold")
	}
}

// Simplicity upgrades the starting Strikes and Defends and nothing else.
func TestAncientWriting_SimplicitySharpensTheBasicsOnly(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Bash"),
	}

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewAncientWritingEvent(), "Simplicity").Actions {
			a.Apply(g)
		}
	})

	if !g.player.Deck[0].Upgraded || !g.player.Deck[1].Upgraded {
		t.Fatal("expected Simplicity to upgrade the Strike and the Defend")
	}
	if g.player.Deck[2].Upgraded {
		t.Fatal("Simplicity must leave everything else alone")
	}
}

// Elegance removes one card of your choosing — any card, not just a basic.
func TestAncientWriting_EleganceRemovesOneChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Bash"),
	}
	g.queuedInputs = []uint{3} // remove Bash

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewAncientWritingEvent(), "Elegance").Actions {
			a.Apply(g)
		}
	})

	if len(g.player.Deck) != 2 {
		t.Fatalf("expected exactly one card removed, deck: %v", g.player.Deck)
	}
	for _, c := range g.player.Deck {
		if c.Name == "Bash" {
			t.Fatalf("expected the chosen card to be the one removed, deck: %v", g.player.Deck)
		}
	}
}

// A choice with a prerequisite is only offered when it holds.
func TestForgottenAltar_OffersTheIdolOnlyWhenHeld(t *testing.T) {
	g, _ := newTestGame(t)
	altar := NewForgottenAltarEvent()

	offered := func() bool {
		for _, c := range altar.Choices {
			if c.Label == "Offer the Golden Idol" {
				return c.Prereq == nil || c.Prereq(g)
			}
		}
		return false
	}

	if offered() {
		t.Fatal("expected the idol offer to be hidden without a Golden Idol")
	}
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Golden Idol", Desc: "Gain 25% more gold."})
	if !offered() {
		t.Fatal("expected the idol offer once the Golden Idol is held")
	}

	captureStdout(t, func() { TradeRelic{give: "Golden Idol", take: bloodyIdol}.Apply(g) })
	if core.HasRelic(g.player.Relics, "Golden Idol") || !core.HasRelic(g.player.Relics, "Bloody Idol") {
		t.Fatalf("expected the idol to be traded, relics: %v", g.player.Relics)
	}
}

// Blood buys Max HP, not the Bloody Idol: the altar only trades that for the
// Golden Idol, so Sacrifice is a straight 25%-for-5 exchange.
func TestForgottenAltar_SacrificeTradesHPForMaxHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 80, 80

	var sacrifice EventChoice
	for _, c := range NewForgottenAltarEvent().Choices {
		if c.Label == "Sacrifice" {
			sacrifice = c
		}
	}
	if sacrifice.Label == "" {
		t.Fatal("expected the altar to offer Sacrifice")
	}

	captureStdout(t, func() {
		for _, action := range sacrifice.Actions {
			action.Apply(g)
		}
	})

	if got := g.player.MAX_HP; got != 85 {
		t.Fatalf("expected Sacrifice to raise Max HP to 85, got %d", got)
	}
	// 20 damage off 80, then the 5 Max HP comes with 5 current HP.
	if got := g.player.HP; got != 65 {
		t.Fatalf("expected Sacrifice to leave 65 HP, got %d", got)
	}
	if core.HasRelic(g.player.Relics, "Bloody Idol") {
		t.Fatal("expected Sacrifice not to hand over the Bloody Idol")
	}
}

// What a choice gives you is announced before the relics that answer it: a
// Ceramic Fish pays out for every card added, and five Apparitions used to
// arrive underneath ten lines of its gold.
func TestGainNamedCards_AnnouncesTheCardsBeforeTheRelicsAnswer(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ceramic Fish", Desc: "Whenever you add a card to your deck, gain 9 Gold.",
	})

	out := captureStdout(t, func() { GainNamedCards{name: "Apparition", count: 5}.Apply(g) })

	added := strings.Index(out, "Added 5 × Apparition")
	fish := strings.Index(out, "Ceramic Fish")
	if added < 0 || fish < 0 {
		t.Fatalf("expected both the cards and the Fish, got:\n%s", out)
	}
	if added > fish {
		t.Fatalf("expected the cards to be announced first, got:\n%s", out)
	}
	if got := strings.Count(out, "Added 5 × Apparition"); got != 1 {
		t.Fatalf("expected one line for the five cards, got %d:\n%s", got, out)
	}
}
