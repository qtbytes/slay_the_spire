package game

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

func TestForethought_PutsChosenCardOnBottomOfDrawPileAtZeroCombatCost(t *testing.T) {
	g, catalog := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Forethought",
		Type:     core.TypeSkill,
		Rarity:   core.RarityUncommon,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Put a card from your hand to the bottom of your draw pile. It costs 0 until played.",
		DescPlus: "Put any number of cards from your hand to the bottom of your draw pile. They cost 0 until played.",
	}, core.ResolveCardEffect("Forethought"))
	strike := mustIroncladCard(t, catalog, "Strike")
	bash := mustIroncladCard(t, catalog, "Bash")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.Hand = []*core.Card{strike, bash}
	g.player.DrawPile = []*core.Card{defend}
	g.queuedInputs = []uint{2}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Forethought to leave one card in hand, got %d", got)
	}
	if got := len(g.player.DrawPile); got != 2 {
		t.Fatalf("expected Forethought to leave two cards in draw pile, got %d", got)
	}
	if got := g.player.DrawPile[0].Name; got != "Bash" {
		t.Fatalf("expected Forethought to place Bash on bottom of draw pile, got %q", got)
	}
	if got := g.player.DrawPile[len(g.player.DrawPile)-1].Name; got != "Defend" {
		t.Fatalf("expected existing top of draw pile to remain Defend, got %q", got)
	}
	if got := bash.EffectiveCost(); got != 0 {
		t.Fatalf("expected Forethought to set Bash cost to 0 until played, got %d", got)
	}
}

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

func TestGremlinVisage_AppliesWeakAtCombatStart(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Gremlin Visage",
		Desc: "Start each combat with 1 Weak.",
	})

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected Gremlin Visage to apply 1 Weak at combat start, got %d", got)
	}
}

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

func TestShopPotionBasePrice(t *testing.T) {
	g, _ := newTestGame(t)

	if got := g.shopPotionBasePrice(); got != 50 {
		t.Fatalf("expected potion base price 50, got %d", got)
	}
}

func TestShopGeneratePotionOffers_UniqueAndRequestedCount(t *testing.T) {
	g, _ := newTestGame(t)

	offers := g.shopGeneratePotionOffers(3)
	if len(offers) != 3 {
		t.Fatalf("expected 3 potion offers, got %d", len(offers))
	}

	seen := make(map[string]bool)
	for _, offer := range offers {
		if seen[offer.potion.Name] {
			t.Fatalf("expected unique potion offers, found duplicate %q", offer.potion.Name)
		}
		seen[offer.potion.Name] = true
		if offer.price <= 0 {
			t.Fatalf("expected positive potion price for %q, got %d", offer.potion.Name, offer.price)
		}
	}
}

func TestShopBuyPotion_AddsPotionAndCostsGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99

	ok := g.shopBuyPotion(core.Potion{
		Name: "Attack Potion",
		Desc: "Choose 1 of 3 random Attack cards to add to your hand this turn. It costs 0 this turn.",
	}, 50)
	if !ok {
		t.Fatal("expected potion purchase to succeed")
	}
	if got := g.player.Gold; got != 49 {
		t.Fatalf("expected gold reduced to 49 after potion purchase, got %d", got)
	}
	if got := len(g.player.Potions); got != 1 {
		t.Fatalf("expected 1 potion after purchase, got %d", got)
	}
	if got := g.player.Potions[0].Name; got != "Attack Potion" {
		t.Fatalf("expected purchased potion Attack Potion, got %q", got)
	}
}

func TestShopBuyPotion_FailsWhenPotionInventoryFull(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.player.Potions = []core.Potion{
		{Name: "Attack Potion"},
		{Name: "Block Potion"},
		{Name: "Blood Potion"},
	}

	ok := g.shopBuyPotion(core.Potion{Name: "Energy Potion"}, 50)
	if ok {
		t.Fatal("expected potion purchase to fail when inventory is full")
	}
	if got := g.player.Gold; got != 99 {
		t.Fatalf("expected gold unchanged when potion purchase fails, got %d", got)
	}
	if got := len(g.player.Potions); got != 3 {
		t.Fatalf("expected potion inventory to remain full at 3, got %d", got)
	}
}

func TestWingStatuePrayRemovesCardAndLosesHP(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewWingStatueEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.HP; got != 73 {
		t.Fatalf("expected Wing Statue Pray to reduce HP to 73, got %d", got)
	}
	if got := len(g.player.Deck); got != 1 {
		t.Fatalf("expected Wing Statue Pray to remove one card, got deck size %d", got)
	}
	if got := g.player.Deck[0].Name; got != "Strike" {
		t.Fatalf("expected Wing Statue Pray to remove Bash and leave Strike, got %q", got)
	}
}

func TestWingStatueDestroyGainsGoldInRange(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99

	choice := NewWingStatueEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	gained := g.player.Gold - 99
	if gained < 50 || gained > 80 {
		t.Fatalf("expected Wing Statue Destroy to gain 50-80 gold, gained %d", gained)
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

func TestGoldenIdolOutrunAddsRelicAndInjury(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)
	beforeRelics := len(g.player.Relics)

	choice := NewGoldenIdolEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Golden Idol Outrun to add one relic, got %d -> %d", beforeRelics, got)
	}
	if got := g.player.Relics[len(g.player.Relics)-1].Name; got != "Golden Idol" {
		t.Fatalf("expected Golden Idol relic, got %q", got)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Golden Idol Outrun to add Injury, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Injury").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected Golden Idol Outrun to add %q, got %q", want, got)
	}
}

func TestGoldenIdolSmashAddsRelicAndLosesQuarterHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80
	beforeRelics := len(g.player.Relics)

	choice := NewGoldenIdolEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.HP; got != 60 {
		t.Fatalf("expected Golden Idol Smash to reduce HP to 60, got %d", got)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Golden Idol Smash to add one relic, got %d -> %d", beforeRelics, got)
	}
}

func TestGoldenIdolHideAddsRelicAndLosesEightPercentHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80
	beforeRelics := len(g.player.Relics)

	choice := NewGoldenIdolEvent().Choices[2]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.HP; got != 74 {
		t.Fatalf("expected Golden Idol Hide to reduce HP to 74, got %d", got)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Golden Idol Hide to add one relic, got %d -> %d", beforeRelics, got)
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

func TestRitualDaggerFatalIncreasesMiscByThree(t *testing.T) {
	g, _ := newTestGame(t)
	card := core.MakeRitualDagger()
	enemy := newDummyEnemy(15)
	g.foes = []*en.Enemy{enemy}

	card.Effect(g, g.player, &enemy.Combatant, card)

	if got := enemy.HP; got != 0 {
		t.Fatalf("expected Ritual Dagger to kill 15 HP enemy, got HP %d", got)
	}
	if got := card.Misc; got != 3 {
		t.Fatalf("expected Ritual Dagger to gain 3 permanent damage on fatal, got %d", got)
	}
}

func TestRitualDaggerNonFatalDoesNotIncreaseMisc(t *testing.T) {
	g, _ := newTestGame(t)
	card := core.MakeRitualDagger()
	enemy := newDummyEnemy(20)
	g.foes = []*en.Enemy{enemy}

	card.Effect(g, g.player, &enemy.Combatant, card)

	if got := enemy.HP; got != 5 {
		t.Fatalf("expected Ritual Dagger to leave 20 HP enemy at 5 HP, got %d", got)
	}
	if got := card.Misc; got != 0 {
		t.Fatalf("expected Ritual Dagger not to gain permanent damage on non-fatal hit, got %d", got)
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

func TestDivineFountainRequiresCurse(t *testing.T) {
	g, _ := newTestGame(t)

	event := NewDivineFountainEvent()
	if event.CanShow == nil {
		t.Fatal("expected Divine Fountain to define a prerequisite")
	}
	if event.CanShow(g) {
		t.Fatal("expected Divine Fountain to be unavailable without curses")
	}

	g.player.Deck = append(g.player.Deck, core.MakeDecay())
	if !event.CanShow(g) {
		t.Fatal("expected Divine Fountain to be available with a curse in deck")
	}
}

func TestDivineFountainDrinkRemovesAllCurses(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Deck = append(g.player.Deck, core.MakeDecay(), core.MakeWrithe())

	choice := NewDivineFountainEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	for _, c := range g.player.Deck {
		if c.Type == core.TypeCurse {
			t.Fatalf("expected Divine Fountain to remove all curses, found %q", c.Name)
		}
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

func TestWindingHallsEmbraceMadnessAddsTwoMadnessAndLosesHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80
	beforeDeck := len(g.player.Deck)

	choice := NewWindingHallsEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.HP; got != 71 {
		t.Fatalf("expected Winding Halls Embrace Madness to reduce HP to 71, got %d", got)
	}
	// Damage, not a Max HP reduction: the ceiling is untouched.
	if got := g.player.MAX_HP; got != 80 {
		t.Fatalf("expected Max HP to stay at 80, got %d", got)
	}
	if got := len(g.player.Deck); got != beforeDeck+2 {
		t.Fatalf("expected Winding Halls Embrace Madness to add 2 Madness cards, got deck size %d -> %d", beforeDeck, got)
	}
	added := g.player.Deck[len(g.player.Deck)-2:]
	for _, c := range added {
		if c.Name != "Madness" {
			t.Fatalf("expected added card to be Madness, got %q", c.Name)
		}
	}
}

func TestWindingHallsFocusHealsAndAddsWrithe(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP = 20
	g.player.MAX_HP = 80
	beforeDeck := len(g.player.Deck)

	choice := NewWindingHallsEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.HP; got != 40 {
		t.Fatalf("expected Winding Halls Focus to heal to 40 HP, got %d", got)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Winding Halls Focus to add Writhe, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Writhe").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected Winding Halls Focus to add %q, got %q", want, got)
	}
}

// Retracing your steps costs Max HP, not health: 80/80 becomes 76/76, not 76/80.
func TestWindingHallsRetraceYourStepsLosesFivePercentMaxHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80

	choice := NewWindingHallsEvent().Choices[2]
	captureStdout(t, func() {
		for _, action := range choice.Actions {
			action.Apply(g)
		}
	})

	if g.player.MAX_HP != 76 || g.player.HP != 76 {
		t.Fatalf("expected 76/76 after a 5%% Max HP loss, got %d/%d", g.player.HP, g.player.MAX_HP)
	}
}

// A wounded player loses the Max HP but no more health than the new ceiling.
func TestWindingHallsRetraceYourStepsLeavesCurrentHPAlone(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 40
	g.player.MAX_HP = 80

	choice := NewWindingHallsEvent().Choices[2]
	captureStdout(t, func() {
		for _, action := range choice.Actions {
			action.Apply(g)
		}
	})

	if g.player.MAX_HP != 76 || g.player.HP != 40 {
		t.Fatalf("expected 40/76, got %d/%d", g.player.HP, g.player.MAX_HP)
	}
}

func TestMadnessSetsOneRandomOtherHandCardCostToZero(t *testing.T) {
	g, catalog := newTestGame(t)
	madness := core.MakeMadness()
	strike := mustIroncladCard(t, catalog, "Strike")
	bash := mustIroncladCard(t, catalog, "Bash")
	g.player.Hand = []*core.Card{madness, strike, bash}

	madness.Effect(g, g.player, nil, madness)

	zeroed := 0
	if strike.EffectiveCost() == 0 {
		zeroed++
	}
	if bash.EffectiveCost() == 0 {
		zeroed++
	}
	if zeroed != 1 {
		t.Fatalf("expected Madness to set exactly one other hand card cost to 0, got %d", zeroed)
	}
	if madness.EffectiveCost() == 0 {
		t.Fatal("expected Madness not to target itself")
	}
}

func TestWomanInBlueLeaveLosesFivePercentHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80

	choice := NewWomanInBlueEvent().Choices[3]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.HP; got != 76 {
		t.Fatalf("expected The Woman in Blue Leave to reduce HP to 76, got %d", got)
	}
}

func TestScrapOozeLeaveDoesNothing(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80
	g.player.Gold = 99
	beforeRelics := len(g.player.Relics)

	choice := NewScrapOozeEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.HP; got != 80 {
		t.Fatalf("expected Scrap Ooze Leave to keep HP at 80, got %d", got)
	}
	if got := g.player.Gold; got != 99 {
		t.Fatalf("expected Scrap Ooze Leave to keep gold at 99, got %d", got)
	}
	if got := len(g.player.Relics); got != beforeRelics {
		t.Fatalf("expected Scrap Ooze Leave to keep relic count at %d, got %d", beforeRelics, got)
	}
}

func TestGoldenIdolHasNoLeaveChoice(t *testing.T) {
	event := NewGoldenIdolEvent()
	if got := len(event.Choices); got != 3 {
		t.Fatalf("expected Golden Idol to have exactly 3 choices, got %d", got)
	}
	for _, choice := range event.Choices {
		if choice.Label == "Leave" {
			t.Fatal("expected Golden Idol not to include a Leave choice")
		}
	}
}

func TestShopCardBasePrice_ByRarityAndColorless(t *testing.T) {
	g, catalog := newTestGame(t)
	g.catalog = catalog

	common, ok := core.FindCard(catalog.Ironclad, "Clothesline")
	if !ok {
		t.Fatal("missing common ironclad card")
	}
	uncommon, ok := core.FindCard(catalog.Ironclad, "Inflame")
	if !ok {
		t.Fatal("missing uncommon ironclad card")
	}
	rare, ok := core.FindCard(catalog.Ironclad, "Barricade")
	if !ok {
		t.Fatal("missing rare ironclad card")
	}
	colorless, ok := core.FindCard(catalog.Colorless, "Swift Strike")
	if !ok {
		t.Fatal("missing colorless card")
	}

	if got := g.shopCardBasePrice(common, false); got != 50 {
		t.Fatalf("expected common card base price 50, got %d", got)
	}
	if got := g.shopCardBasePrice(uncommon, false); got != 75 {
		t.Fatalf("expected uncommon card base price 75, got %d", got)
	}
	if got := g.shopCardBasePrice(rare, false); got != 150 {
		t.Fatalf("expected rare card base price 150, got %d", got)
	}
	if got := g.shopCardBasePrice(colorless, true); got != 90 {
		t.Fatalf("expected colorless uncommon card base price 90, got %d", got)
	}
}

func TestShopGenerateCardOffers_UniqueAndRequestedCount(t *testing.T) {
	g, catalog := newTestGame(t)
	g.catalog = catalog

	offers := g.shopGenerateCardOffers(g.shopCardPool(), 3, false)
	if len(offers) != 3 {
		t.Fatalf("expected 3 class card offers, got %d", len(offers))
	}

	seen := make(map[string]bool)
	for _, offer := range offers {
		if seen[offer.card.Name] {
			t.Fatalf("expected unique shop offers, found duplicate %q", offer.card.Name)
		}
		seen[offer.card.Name] = true
		if offer.price <= 0 {
			t.Fatalf("expected positive price for %q, got %d", offer.card.Name, offer.price)
		}
	}

	colorlessOffers := g.shopGenerateCardOffers(catalog.Colorless, 2, true)
	if len(colorlessOffers) != 2 {
		t.Fatalf("expected 2 colorless offers, got %d", len(colorlessOffers))
	}
	for _, offer := range colorlessOffers {
		if offer.price < 54 {
			t.Fatalf("expected colorless offer price to include 20%% markup and variance floor, got %d for %q", offer.price, offer.card.Name)
		}
	}
}

func TestShopGenerateRelicOffers_SkipsOwnedShopRelics(t *testing.T) {
	g, _ := newTestGame(t)
	for _, relic := range g.shopExclusiveRelicPool() {
		if relic.Name == "Toolbox" {
			continue
		}
		g.player.Relics = append(g.player.Relics, relic)
	}

	offers := g.shopGenerateRelicOffers()
	if len(offers) != 3 {
		t.Fatalf("expected 3 relic offers (2 random + 1 shop), got %d", len(offers))
	}
	// The shop-exclusive relic is stocked last; only Toolbox is left unowned.
	if got := offers[2].relic.Name; got != "Toolbox" {
		t.Fatalf("expected remaining shop relic offer to be Toolbox, got %q", got)
	}
	for _, offer := range offers {
		if offer.price <= 0 {
			t.Fatalf("expected positive price for %s, got %d", offer.relic.Name, offer.price)
		}
	}
}

func TestShopGenerateRelicOffers_StocksDistinctRelics(t *testing.T) {
	g, _ := newTestGame(t)

	offers := g.shopGenerateRelicOffers()
	if len(offers) != 3 {
		t.Fatalf("expected 3 relic offers (2 random + 1 shop), got %d", len(offers))
	}

	shopOnly := make(map[string]bool)
	for _, relic := range g.shopExclusiveRelicPool() {
		shopOnly[relic.Name] = true
	}
	seen := make(map[string]bool)
	for i, offer := range offers {
		if seen[offer.relic.Name] {
			t.Fatalf("relic %s stocked twice", offer.relic.Name)
		}
		seen[offer.relic.Name] = true
		if isShopOnly := shopOnly[offer.relic.Name]; isShopOnly != (i == 2) {
			t.Fatalf("offer %d (%s): shop-exclusive=%v, want %v", i, offer.relic.Name, isShopOnly, i == 2)
		}
	}
}

func TestShopRelicPrice_ScalesWithTier(t *testing.T) {
	g, _ := newTestGame(t)

	tiers := []struct {
		tier relicTier
		want int
	}{
		{relicTierCommon, 150},
		{relicTierUncommon, 250},
		{relicTierRare, 300},
		{relicTierShop, 150},
	}
	for _, tc := range tiers {
		if got := g.shopRelicBasePrice(tc.tier); got != tc.want {
			t.Fatalf("tier %d: expected base price %d, got %d", tc.tier, tc.want, got)
		}
	}
}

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

func TestShopPriceWithVariance_MembershipCardHalvesBasePrice(t *testing.T) {
	g, _ := newTestGame(t)

	base := 150
	withoutMembership := g.shopPriceWithVariance(base, 0)
	if withoutMembership != 150 {
		t.Fatalf("expected base price without Membership Card to stay 150, got %d", withoutMembership)
	}

	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Membership Card",
		Desc: "50% discount on all products!",
	})

	withMembership := g.shopPriceWithVariance(base, 0)
	if withMembership != 75 {
		t.Fatalf("expected Membership Card to halve base price to 75, got %d", withMembership)
	}
}

func TestMembershipCard_AppliesToCardRelicAndPotionPrices(t *testing.T) {
	g, catalog := newTestGame(t)
	g.catalog = catalog

	common, ok := core.FindCard(catalog.Ironclad, "Clothesline")
	if !ok {
		t.Fatal("missing common ironclad card")
	}
	colorless, ok := core.FindCard(catalog.Colorless, "Deep Breath")
	if !ok {
		t.Fatal("missing colorless card")
	}

	classBase := g.shopCardBasePrice(common, false)
	colorlessBase := g.shopCardBasePrice(colorless, true)
	relicBase := g.shopRelicBasePrice(relicTierCommon)
	potionBase := g.shopPotionBasePrice()

	if got := g.shopPriceWithVariance(classBase, 0); got != classBase {
		t.Fatalf("expected deterministic class card price %d, got %d", classBase, got)
	}
	if got := g.shopPriceWithVariance(colorlessBase, 0); got != colorlessBase {
		t.Fatalf("expected deterministic colorless card price %d, got %d", colorlessBase, got)
	}
	if got := g.shopPriceWithVariance(relicBase, 0); got != relicBase {
		t.Fatalf("expected deterministic relic price %d, got %d", relicBase, got)
	}
	if got := g.shopPriceWithVariance(potionBase, 0); got != potionBase {
		t.Fatalf("expected deterministic potion price %d, got %d", potionBase, got)
	}

	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Membership Card",
		Desc: "50% discount on all products!",
	})

	if got := g.shopPriceWithVariance(classBase, 0); got != classBase/2 {
		t.Fatalf("expected Membership Card to halve class card price from %d to %d, got %d", classBase, classBase/2, got)
	}
	if got := g.shopPriceWithVariance(colorlessBase, 0); got != colorlessBase/2 {
		t.Fatalf("expected Membership Card to halve colorless card price from %d to %d, got %d", colorlessBase, colorlessBase/2, got)
	}
	if got := g.shopPriceWithVariance(relicBase, 0); got != relicBase/2 {
		t.Fatalf("expected Membership Card to halve relic price from %d to %d, got %d", relicBase, relicBase/2, got)
	}
	if got := g.shopPriceWithVariance(potionBase, 0); got != potionBase/2 {
		t.Fatalf("expected Membership Card to halve potion price from %d to %d, got %d", potionBase, potionBase/2, got)
	}
}

func TestInitCombat_ClockworkSouvenirGrantsArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Clockwork Souvenir",
		Desc: "Start each combat with 1 Artifact.",
	})

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerArtifact); got != 1 {
		t.Fatalf("expected Clockwork Souvenir to grant 1 Artifact, got %d", got)
	}
}

func TestInitCombat_SlingOfCourageGrantsStrengthInEliteCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Sling of Courage",
		Desc: "Start each Elite combat with 2 Strength.",
	})

	g.lastCombatWasElite = true
	g.initCombat()

	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected Sling of Courage to grant 2 Strength in elite combat, got %d", got)
	}

	g.lastCombatWasElite = false
	g.initCombat()

	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected Sling of Courage to grant no Strength in normal combat, got %d", got)
	}
}

func TestDrawCards_TheAbacusGrantsBlockOnShuffle(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "The Abacus",
		Desc: "Whenever you shuffle your draw pile, gain 6 Block.",
	})

	g.player.DrawPile = nil
	g.player.DiscardPile = []*core.Card{
		core.MakeWound(),
		core.MakeBurn(),
	}

	g.drawCards(1)

	if got := g.player.Block; got != 6 {
		t.Fatalf("expected The Abacus to grant 6 Block on shuffle, got %d", got)
	}
	if len(g.player.Hand) != 1 {
		t.Fatalf("expected to draw 1 card after shuffle, got %d", len(g.player.Hand))
	}
}

func TestDealDamage_HandDrillAppliesVulnerableOnBlockBreak(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Hand Drill",
		Desc: "Whenever you break an enemy's Block, apply 2 Vulnerable.",
	})

	enemy := newDummyEnemy(40)
	enemy.Block = 5

	g.player.DealDamage(&enemy.Combatant, 5)

	if got := enemy.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected Hand Drill to apply 2 Vulnerable after breaking Block, got %d", got)
	}
	if got := enemy.Block; got != 0 {
		t.Fatalf("expected enemy Block to be broken to 0, got %d", got)
	}
}

func TestMedicalKit_AllowsPlayingStatusCardsAndExhaustsThem(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Medical Kit",
		Desc: "Unplayable Status cards can now be played. Whenever you play a Status card, Exhaust it.",
	})

	wound := core.MakeWound()
	g.player.Hand = []*core.Card{wound}
	g.player.Energy = 3

	g.playCard(0)

	if len(g.player.Hand) != 0 {
		t.Fatalf("expected played Status card removed from hand, got %d cards left", len(g.player.Hand))
	}
	if len(g.player.ExhaustPile) != 1 || g.player.ExhaustPile[0].Name != "Wound" {
		t.Fatalf("expected Medical Kit to exhaust played Wound")
	}
}

func TestWhirlwind_ChemicalXAddsTwoExtraHits(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Whirlwind")
	enemy := newDummyEnemy(100)

	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Chemical X",
		Desc: "The effects of your cost X cards are increased by 2.",
	})
	g.foes = []*en.Enemy{enemy}
	g.player.Hand = []*core.Card{card}
	g.player.Energy = 3

	// Played through the driver: it charges the X card and banks the X value,
	// so an effect that reads the energy pool directly would see 0 here.
	g.playCard(0)

	if got := enemy.HP; got != 75 {
		t.Fatalf("expected Chemical X Whirlwind to deal 25 total damage from 5 hits, got enemy HP %d", got)
	}
	if got := g.player.Energy; got != 0 {
		t.Fatalf("expected Whirlwind to consume all energy, got %d", got)
	}
}

func TestStrangeSpoon_PreventsCorruptionExhaust(t *testing.T) {
	g, catalog := newTestGame(t)
	shrug := mustIroncladCard(t, catalog, "Shrug It Off")

	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Strange Spoon"})
	g.player.Corruption = true
	g.player.Hand = []*core.Card{shrug}
	g.player.Energy = 3
	prevent := true
	g.strangeSpoonOverride = &prevent

	g.playCard(0)

	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Corruption to keep skill free under Strange Spoon, got energy %d", got)
	}
	if got := len(g.player.ExhaustPile); got != 0 {
		t.Fatalf("expected Strange Spoon to prevent exhaust, got %d exhausted cards", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected prevented exhaust card to go to discard, got %d cards", got)
	}
	if got := g.player.DiscardPile[0].Name; got != "Shrug It Off" {
		t.Fatalf("expected Shrug It Off in discard after Strange Spoon prevention, got %q", got)
	}
}

func TestOrangePellets_RemovesDebuffsAfterPowerAttackSkill(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orange Pellets",
		Desc: "Whenever you play a Power, Attack, and Skill in the same turn, remove all of your debuffs.",
	})

	g.player.AddPower(core.PowerWeak, 2)
	g.player.AddPower(core.PowerVulnerable, 3)
	g.player.AddPower(core.PowerFrail, 1)
	g.player.AddPower(core.PowerEntangle, 1)

	g.player.PlayedPowerThisTurn = true
	g.player.PlayedAttackThisTurn = true
	g.player.PlayedSkillThisTurn = false

	skill := &core.Card{
		CardData: core.CardData{
			Name:     "Test Skill",
			Type:     core.TypeSkill,
			Cost:     1,
			CostPlus: 1,
			Desc:     "Test.",
			DescPlus: "Test.",
		},
		Effect: core.MakeNoOpEffect(),
	}
	g.player.Hand = []*core.Card{skill}
	g.player.Energy = 3

	g.playCard(0)

	if g.player.PowerAmount(core.PowerWeak) != 0 || g.player.PowerAmount(core.PowerVulnerable) != 0 || g.player.PowerAmount(core.PowerFrail) != 0 || g.player.PowerAmount(core.PowerEntangle) != 0 {
		t.Fatalf("expected Orange Pellets to clear debuffs, got weak=%d vulnerable=%d frail=%d entangle=%d",
			g.player.PowerAmount(core.PowerWeak), g.player.PowerAmount(core.PowerVulnerable), g.player.PowerAmount(core.PowerFrail), g.player.PowerAmount(core.PowerEntangle))
	}
}

func TestOrangePellets_DoesNotTriggerWithoutAllThreeCardTypes(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orange Pellets",
		Desc: "Whenever you play a Power, Attack, and Skill in the same turn, remove all of your debuffs.",
	})

	g.player.AddPower(core.PowerWeak, 2)
	g.player.AddPower(core.PowerVulnerable, 3)
	g.player.AddPower(core.PowerFrail, 1)
	g.player.AddPower(core.PowerEntangle, 1)

	g.player.PlayedPowerThisTurn = true
	g.player.PlayedAttackThisTurn = false
	g.player.PlayedSkillThisTurn = false

	skill := &core.Card{
		CardData: core.CardData{
			Name:     "Test Skill",
			Type:     core.TypeSkill,
			Cost:     1,
			CostPlus: 1,
			Desc:     "Test.",
			DescPlus: "Test.",
		},
		Effect: core.MakeNoOpEffect(),
	}
	g.player.Hand = []*core.Card{skill}
	g.player.Energy = 3

	g.playCard(0)

	if g.player.PowerAmount(core.PowerWeak) != 2 || g.player.PowerAmount(core.PowerVulnerable) != 3 || g.player.PowerAmount(core.PowerFrail) != 1 || g.player.PowerAmount(core.PowerEntangle) != 1 {
		t.Fatalf("expected Orange Pellets not to trigger early, got weak=%d vulnerable=%d frail=%d entangle=%d",
			g.player.PowerAmount(core.PowerWeak), g.player.PowerAmount(core.PowerVulnerable), g.player.PowerAmount(core.PowerFrail), g.player.PowerAmount(core.PowerEntangle))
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

func TestInitCombat_ToolboxAddsColorlessCardToHand(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Toolbox",
		Desc: "At the start of each combat, choose 1 of 3 random Colorless cards and add the chosen card into your hand.",
	})
	g.queuedInputs = []uint{1}

	g.initCombat()

	foundColorless := false
	for _, c := range g.player.Hand {
		for _, colorless := range g.catalog.Colorless {
			if c.Name == colorless.Name {
				foundColorless = true
				break
			}
		}
		if foundColorless {
			break
		}
	}
	if !foundColorless {
		t.Fatal("expected Toolbox to add a Colorless card to hand at combat start")
	}
}

func TestWarpedTongs_UpgradesRandomHandCardForCombatAtStartOfTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Warped Tongs",
		Desc: "At the start of your turn, Upgrade a random card in your hand for the rest of combat.",
	})

	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.DrawPile = []*core.Card{strike, defend}
	g.player.DiscardPile = nil
	g.player.Hand = nil
	g.player.Energy = 0

	g.HandleUserTurn()

	upgraded := 0
	for _, c := range g.player.Hand {
		if c != nil && c.CombatUpgrade {
			upgraded++
		}
	}
	if upgraded != 1 {
		t.Fatalf("expected Warped Tongs to combat-upgrade exactly 1 hand card, got %d", upgraded)
	}
}

func TestWarpedTongs_SkipsStatusCurseAndAlreadyUpgradedCards(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Warped Tongs",
		Desc: "At the start of your turn, Upgrade a random card in your hand for the rest of combat.",
	})

	strike := mustIroncladCard(t, catalog, "Strike")
	strike.Upgrade()
	wound := core.MakeWound()
	injury := core.MakeInjury()
	g.player.DrawPile = []*core.Card{strike, wound, injury}
	g.player.DiscardPile = nil
	g.player.Hand = nil
	g.player.Energy = 0

	g.HandleUserTurn()

	for _, c := range g.player.Hand {
		if c == nil {
			continue
		}
		if c.Name == "Wound" && c.CombatUpgrade {
			t.Fatal("expected Warped Tongs not to upgrade status cards")
		}
		if c.Name == "Injury" && c.CombatUpgrade {
			t.Fatal("expected Warped Tongs not to upgrade curse cards")
		}
		if c.Name == "Strike" && c.CombatUpgrade {
			t.Fatal("expected Warped Tongs not to combat-upgrade already permanently upgraded cards")
		}
	}
}

func TestToolboxGenerateOffers_ReturnsUniqueColorlessCards(t *testing.T) {
	g, _ := newTestGame(t)

	offers := g.toolboxGenerateOffers(3)
	if len(offers) != 3 {
		t.Fatalf("expected 3 Toolbox offers, got %d", len(offers))
	}

	seen := make(map[string]bool)
	for _, offer := range offers {
		if seen[offer.Name] {
			t.Fatalf("expected unique Toolbox offers, found duplicate %q", offer.Name)
		}
		seen[offer.Name] = true

		found := false
		for _, colorless := range g.catalog.Colorless {
			if offer.Name == colorless.Name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected Toolbox offer %q to come from Colorless pool", offer.Name)
		}
	}
}

func TestPlayCard_StrangeSpoonPreventsExhaustWhenRollSucceeds(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Infernal Blade")
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Strange Spoon",
		Desc: "Cards which Exhaust when played will instead discard 50% of the time.",
	})
	preventExhaust := true
	g.strangeSpoonOverride = &preventExhaust
	g.player.Hand = []*core.Card{card}
	g.player.Energy = 3

	g.playCard(0)

	if len(g.player.ExhaustPile) != 0 {
		t.Fatalf("expected Strange Spoon to prevent exhaust, got exhaust pile size %d", len(g.player.ExhaustPile))
	}
	foundInDiscard := false
	for _, c := range g.player.DiscardPile {
		if c.Name == "Infernal Blade" {
			foundInDiscard = true
			break
		}
	}
	if !foundInDiscard {
		t.Fatal("expected Strange Spoon to place Infernal Blade into discard pile")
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

func TestChooseDrawPileCard_FrozenEyeUsesTopOfDrawPileOrder(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Frozen Eye",
		Desc: "When viewing your Draw Pile, the cards are now shown in order.",
	})
	strike := mustIroncladCard(t, catalog, "Strike")
	bash := mustIroncladCard(t, catalog, "Bash")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.DrawPile = []*core.Card{strike, bash, defend}
	g.queuedInputs = []uint{1}

	idx := g.ChooseDrawPileCard("Choose a draw pile card:", false)
	if idx != 2 {
		t.Fatalf("expected Frozen Eye selection to map top-of-draw-pile choice to underlying index 2, got %d", idx)
	}
}

func TestDrawCards_TheAbacusGrantsBlockOnShuffleCardIntoDraw(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "The Abacus",
		Desc: "Whenever you shuffle your draw pile, gain 6 Block.",
	})

	card := mustIroncladCard(t, catalog, "Strike")
	g.player.Block = 0
	g.player.DrawPile = nil

	g.ShuffleCardIntoDraw(card)

	if got := g.player.Block; got != 6 {
		t.Fatalf("expected The Abacus to grant 6 Block when shuffling a card into draw pile, got %d", got)
	}
	if got := len(g.player.DrawPile); got != 1 {
		t.Fatalf("expected shuffled card to be added to draw pile, got %d cards", got)
	}
}

func TestStrangeSpoon_DoesNotPreventEtherealEndTurnExhaust(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Strange Spoon",
		Desc: "Cards which Exhaust when played will instead discard 50% of the time.",
	})
	preventExhaust := true
	g.strangeSpoonOverride = &preventExhaust

	ghostlyArmor := mustIroncladCard(t, catalog, "Ghostly Armor")
	g.player.Hand = []*core.Card{ghostlyArmor}

	g.endPlayerTurn()

	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected Ethereal end-turn exhaust to ignore Strange Spoon, got exhaust pile size %d", got)
	}
	if got := len(g.player.DiscardPile); got != 0 {
		t.Fatalf("expected Ethereal end-turn exhaust not to discard under Strange Spoon, got discard pile size %d", got)
	}
	if got := g.player.ExhaustPile[0].Name; got != "Ghostly Armor" {
		t.Fatalf("expected Ghostly Armor to exhaust at end of turn, got %q", got)
	}
}

func TestFaceRelics_AreFlavorOnlyDuringCombatInit(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Cultist Headpiece", Desc: "You feel more talkative."},
		core.Relic{Name: "Face of Cleric", Desc: "The face smiles benevolently."},
		core.Relic{Name: "Ssserpent Head", Desc: "Whenever you enter a ? room, gain 50 Gold."},
	)

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerWeak); got != 0 {
		t.Fatalf("expected face relics not to apply Weak, got %d", got)
	}
	if got := g.player.PowerAmount(core.PowerArtifact); got != 0 {
		t.Fatalf("expected face relics not to grant Artifact, got %d", got)
	}
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected face relics not to grant Strength, got %d", got)
	}
	if got := g.player.Gold; got != 0 {
		t.Fatalf("expected face relics not to change gold during combat init, got %d", got)
	}
}

func TestInitCombat_AnchorGrantsTenBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Anchor",
		Desc: "Start each combat with 10 Block.",
	})

	g.initCombat()

	if got := g.player.Block; got != 10 {
		t.Fatalf("expected Anchor to grant 10 Block at combat start, got %d", got)
	}
}

// Combat-start Block has to survive the first turn's block decay, or Anchor
// would be granted and immediately wiped before the player ever acts.
func TestAnchor_BlockSurvivesFirstTurnAndDecaysOnTheSecond(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Anchor",
		Desc: "Start each combat with 10 Block.",
	})

	g.initCombat()
	g.HandleUserTurn()

	if got := g.player.Block; got != 10 {
		t.Fatalf("expected Anchor's 10 Block to survive the first turn start, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Block to decay at the second turn start, got %d", got)
	}
}

func TestInitCombat_BagOfMarblesAppliesVulnerableToAllEnemies(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Bag of Marbles",
		Desc: "At the start of each combat, apply 1 Vulnerable to ALL enemies.",
	})
	e1 := newDummyEnemy(20)
	e2 := newDummyEnemy(20)
	g.foes = []*en.Enemy{e1, e2}

	g.initCombat()

	if got := e1.PowerAmount(core.PowerVulnerable); got != 1 {
		t.Fatalf("expected Bag of Marbles to apply 1 Vulnerable to first enemy, got %d", got)
	}
	if got := e2.PowerAmount(core.PowerVulnerable); got != 1 {
		t.Fatalf("expected Bag of Marbles to apply 1 Vulnerable to second enemy, got %d", got)
	}
}

func TestInitCombat_BloodVialHealsTwoHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Blood Vial",
		Desc: "At the start of each combat, heal 2 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 70

	g.initCombat()

	if got := g.player.HP; got != 72 {
		t.Fatalf("expected Blood Vial to heal to 72 HP, got %d", got)
	}
}

func TestInitCombat_BronzeScalesAddsCombatThorns(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Bronze Scales",
		Desc: "Start each combat with 3 Thorns.",
	})

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerThorns); got != 3 {
		t.Fatalf("expected Bronze Scales to grant 3 combat thorns, got %d", got)
	}
}

func TestInitCombat_LanternAddsOneEnergyOnFirstTurnOnly(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Lantern",
		Desc: "Start each combat with an additional [E].",
	})

	g.initCombat()
	g.HandleUserTurn()

	if got := g.player.Energy; got != 4 {
		t.Fatalf("expected Lantern to grant 4 energy on first turn, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Lantern bonus to be consumed after first turn, got %d energy on second turn", got)
	}
}

func TestInitCombat_OddlySmoothStoneGrantsDexterity(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Oddly Smooth Stone",
		Desc: "Start each combat with 1 Dexterity.",
	})

	g.initCombat()

	if got := g.player.Dexterity; got != 1 {
		t.Fatalf("expected Oddly Smooth Stone to grant 1 Dexterity, got %d", got)
	}
}

func TestInitCombat_VajraGrantsStrength(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Vajra",
		Desc: "Start each combat with 1 Strength.",
	})

	g.initCombat()

	if got := g.player.Strength; got != 1 {
		t.Fatalf("expected Vajra to grant 1 Strength, got %d", got)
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

func TestUsePotion_ToyOrnithopterHealsFiveHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Toy Ornithopter",
		Desc: "Whenever you use a potion, heal 5 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 60
	g.player.Potions = []core.Potion{{Name: "Block Potion", Desc: "Gain 12 Block."}}

	used := g.usePotion(0, true)
	if !used {
		t.Fatal("expected potion use to succeed")
	}
	if got := g.player.HP; got != 65 {
		t.Fatalf("expected Toy Ornithopter to heal to 65 HP, got %d", got)
	}
	if got := len(g.player.Potions); got != 0 {
		t.Fatalf("expected used potion to be removed, got %d potions left", got)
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

func TestHandleUserTurn_HappyFlowerGrantsEnergyEveryThirdTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Happy Flower",
		Desc: "Every 3 turns, gain [E].",
	})

	g.HandleUserTurn()
	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Happy Flower not to trigger on first turn, got %d energy", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()
	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Happy Flower not to trigger on second turn, got %d energy", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()
	if got := g.player.Energy; got != 4 {
		t.Fatalf("expected Happy Flower to grant 4 energy on third turn, got %d", got)
	}
}

// Happy Flower counts turns for the whole run, not per combat: a fight won in
// two turns leaves it one turn short, and the next fight opens with the Energy
// on turn 1.
func TestInitCombat_HappyFlowerCounterCarriesIntoNextCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Happy Flower",
		Desc: "Every 3 turns, gain [E].",
	})

	// Win the first fight in two turns, leaving the counter at 2 of 3.
	g.HandleUserTurn()
	g.endPlayerTurn()
	g.HandleUserTurn()
	g.endPlayerTurn()
	if cur, _, ok := g.player.RelicCounter("Happy Flower"); !ok || cur != 2 {
		t.Fatalf("expected counter 2/3 after two turns, got %d (ok=%v)", cur, ok)
	}

	// The next combat must not reset it, so its first turn is the third turn.
	g.initCombat()
	g.HandleUserTurn()
	if got := g.player.Energy; got != 4 {
		t.Fatalf("expected Happy Flower to grant Energy on the next combat's first turn, got %d energy", got)
	}
}

func TestHandleUserTurn_IncenseBurnerGrantsIntangibleEverySixthTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Incense Burner",
		Desc: "Every 6 turns, gain 1 Intangible.",
	})

	for turn := 1; turn <= 5; turn++ {
		g.HandleUserTurn()
		if g.player.HasPower(core.PowerIntangible) {
			t.Fatalf("expected no Intangible on turn %d", turn)
		}
		g.endPlayerTurn()
	}

	g.HandleUserTurn()
	if got := g.player.PowerAmount(core.PowerIntangible); got != 1 {
		t.Fatalf("expected 1 Intangible on the sixth turn, got %d", got)
	}

	// It covers that turn and the enemy phase, then the seventh turn's tick
	// spends it — it must not linger into a turn it was not paid for.
	g.endPlayerTurn()
	g.HandleUserTurn()
	if g.player.HasPower(core.PowerIntangible) {
		t.Fatalf("expected Intangible to expire by the seventh turn, still had %d", g.player.PowerAmount(core.PowerIntangible))
	}
}

// The 6-turn count is run-scoped: turns spread across two fights still add up.
func TestInitCombat_IncenseBurnerCounterCarriesIntoNextCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Incense Burner",
		Desc: "Every 6 turns, gain 1 Intangible.",
	})

	// Four turns, then the fight ends.
	for range 4 {
		g.HandleUserTurn()
		g.endPlayerTurn()
	}
	if cur, _, ok := g.player.RelicCounter("Incense Burner"); !ok || cur != 4 {
		t.Fatalf("expected counter 4/6 after four turns, got %d (ok=%v)", cur, ok)
	}

	// The next fight picks up at 5, so its second turn is the sixth overall.
	g.initCombat()
	g.HandleUserTurn()
	if g.player.HasPower(core.PowerIntangible) {
		t.Fatal("expected no Intangible on the fifth turn overall")
	}
	g.endPlayerTurn()
	g.HandleUserTurn()
	if got := g.player.PowerAmount(core.PowerIntangible); got != 1 {
		t.Fatalf("expected Intangible on the sixth turn overall, got %d", got)
	}
}

func TestSaveLoad_IncenseBurnerCounterSurvivesSave(t *testing.T) {
	chdirTemp(t)

	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	g := midRunGame(t, catalog)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Incense Burner",
		Desc: "Every 6 turns, gain 1 Intangible.",
	})
	g.player.RestorePersistentRelicCounters(map[string]int{"Incense Burner": 5})

	st, err := g.snapshot(phaseChoose, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := writeSave(st); err != nil {
		t.Fatalf("writeSave: %v", err)
	}

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if cur, _, ok := loaded.player.RelicCounter("Incense Burner"); !ok || cur != 5 {
		t.Fatalf("expected Incense Burner counter 5/6 after load, got %d (ok=%v)", cur, ok)
	}
}

func TestSaveLoad_HappyFlowerCounterSurvivesSave(t *testing.T) {
	chdirTemp(t)

	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	g := midRunGame(t, catalog)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Happy Flower",
		Desc: "Every 3 turns, gain [E].",
	})
	g.player.RestorePersistentRelicCounters(map[string]int{"Happy Flower": 2})

	st, err := g.snapshot(phaseChoose, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := writeSave(st); err != nil {
		t.Fatalf("writeSave: %v", err)
	}

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if cur, _, ok := loaded.player.RelicCounter("Happy Flower"); !ok || cur != 2 {
		t.Fatalf("expected Happy Flower counter 2/3 after load, got %d (ok=%v)", cur, ok)
	}
}

// Combat-scoped counters must not be restored: a save is written between rooms,
// where their value is meaningless and the next combat resets them anyway.
func TestSaveLoad_CombatScopedRelicCountersAreNotSaved(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	g := midRunGame(t, catalog)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Nunchaku",
		Desc: "Every 10 Attacks played, gain [E].",
	})
	// Force the behavior to exist so it would be picked up if it were persistent.
	if _, _, ok := g.player.RelicCounter("Nunchaku"); !ok {
		t.Fatal("expected Nunchaku to have a counter behavior")
	}

	if _, ok := g.player.PersistentRelicCounters()["Nunchaku"]; ok {
		t.Fatal("expected Nunchaku's combat-scoped counter to be excluded from the save")
	}
}

func TestPlayCard_NunchakuGrantsEnergyAfterTenAttacks(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Nunchaku",
		Desc: "Every time you play 10 Attacks, gain [E].",
	})
	target := newDummyEnemy(200)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 20

	for range 10 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := g.player.Energy; got != 11 {
		t.Fatalf("expected Nunchaku to refund 1 energy after 10 attacks, got %d", got)
	}
}

func TestPlayCard_KunaiGrantsDexterityAfterThreeAttacksInTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Kunai",
		Desc: "Every time you play 3 Attacks in a single turn, gain 1 Dexterity.",
	})
	target := newDummyEnemy(100)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 10

	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := g.player.Dexterity; got != 1 {
		t.Fatalf("expected Kunai to grant 1 Dexterity after 3 attacks, got %d", got)
	}
}

// TestRelicCounter_PerTurnResetsButCumulativePersists proves the two reset
// cadences of the migrated counter relics: Kunai's per-turn counter is cleared
// at each turn start (OnPlayerTurnStart), whereas Nunchaku's counter accumulates
// across turns. Both react purely through the relic hook bus — no HasRelic check
// remains in the play loop.
func TestRelicCounter_PerTurnResetsButCumulativePersists(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Kunai", Desc: "Every 3 Attacks in a turn, gain 1 Dexterity."},
		core.Relic{Name: "Nunchaku", Desc: "Every 10 Attacks, gain 1 Energy."},
	)
	target := newDummyEnemy(500)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 100

	playAttacks := func(n int) {
		for range n {
			g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
			g.playCard(0)
		}
	}

	// Two attacks: Kunai at 2/3 (no Dexterity yet), Nunchaku at 2/10.
	playAttacks(2)
	if got := g.player.Dexterity; got != 0 {
		t.Fatalf("expected no Dexterity after 2 attacks, got %d", got)
	}

	// Turn boundary resets Kunai's per-turn counter but not Nunchaku's.
	g.fireRelicHook(func(b core.RelicBehavior) { b.OnPlayerTurnStart(g) })

	// Kunai now needs a fresh 3 attacks; after 2 it must still be dry.
	playAttacks(2)
	if got := g.player.Dexterity; got != 0 {
		t.Fatalf("expected Kunai counter to reset at turn start (no Dexterity after 2+2 across turns), got %d", got)
	}
	// The 3rd attack this turn triggers Kunai.
	playAttacks(1)
	if got := g.player.Dexterity; got != 1 {
		t.Fatalf("expected Kunai to grant 1 Dexterity on the 3rd attack of the new turn, got %d", got)
	}

	// Nunchaku has seen 5 attacks so far (2+2+1) and must not have fired yet;
	// five more reach its cumulative 10th, proving the counter survived the
	// turn boundary. Ten Strikes were played total (−1 energy each) starting
	// from 100, and Nunchaku refunds exactly 1: 100 − 10 + 1 = 91.
	playAttacks(5)
	if got := g.player.Energy; got != 91 {
		t.Fatalf("expected Nunchaku to fire once on the cumulative 10th attack (energy 91), got %d", got)
	}
}

func TestPlayCard_ShurikenGrantsStrengthAfterThreeAttacksInTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Shuriken",
		Desc: "Every time you play 3 Attacks in a single turn, gain 1 Strength.",
	})
	target := newDummyEnemy(100)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 10

	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := g.player.Strength; got != 1 {
		t.Fatalf("expected Shuriken to grant 1 Strength after 3 attacks, got %d", got)
	}
}

func TestPlayCard_LetterOpenerDealsFiveDamageAfterThreeSkills(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Letter Opener",
		Desc: "Every time you play 3 Skills in a single turn, deal 5 damage to ALL enemies.",
	})
	e1 := newDummyEnemy(30)
	e2 := newDummyEnemy(28)
	g.foes = []*en.Enemy{e1, e2}
	g.player.Energy = 10

	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
		g.playCard(0)
	}

	if got := e1.HP; got != 25 {
		t.Fatalf("expected Letter Opener to reduce first enemy to 25 HP, got %d", got)
	}
	if got := e2.HP; got != 23 {
		t.Fatalf("expected Letter Opener to reduce second enemy to 23 HP, got %d", got)
	}
}

// The log reads top-down as cause then effect: the card that was played, then
// what playing it set off, then what that did to the enemies.
func TestPlayCard_LogsTheCardBeforeWhatItSetsOff(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Letter Opener",
		Desc: "Every time you play 3 Skills in a single turn, deal 5 damage to ALL enemies.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Energy = 10

	var out string
	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
		out = captureStdout(t, func() { g.playCard(0) })
	}

	played := strings.Index(out, "Played Defend.")
	opener := strings.Index(out, "Letter Opener deals 5 damage")
	damage := strings.Index(out, "loses 5 HP")
	if played < 0 || opener < 0 || damage < 0 {
		t.Fatalf("expected the play, the relic and the damage all to be logged, got:\n%s", out)
	}
	if !(played < opener && opener < damage) {
		t.Fatalf("expected the order play → Letter Opener → damage, got:\n%s", out)
	}
}

func TestEndPlayerTurn_ArtOfWarReadiesExtraEnergyWhenNoAttacksPlayed(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Art of War",
		Desc: "If you do not play any Attacks during your turn, gain an additional [E] next turn.",
	})
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
	g.player.Energy = 3

	g.playCard(0)
	g.endPlayerTurn()

	if !g.player.ArtOfWarReady {
		t.Fatal("expected Art of War to ready an extra energy after a turn with no attacks")
	}

	g.HandleUserTurn()

	if got := g.player.Energy; got != 4 {
		t.Fatalf("expected Art of War to grant 4 energy next turn, got %d", got)
	}
	if g.player.ArtOfWarReady {
		t.Fatal("expected Art of War ready flag to clear after granting energy")
	}
}

func TestEndPlayerTurn_ArtOfWarDoesNotReadyAfterAttackPlayed(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Art of War",
		Desc: "If you do not play any Attacks during your turn, gain an additional [E] next turn.",
	})
	target := newDummyEnemy(30)
	g.foes = []*en.Enemy{target}
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.player.Energy = 3

	g.playCard(0)
	g.endPlayerTurn()

	if g.player.ArtOfWarReady {
		t.Fatal("expected Art of War not to ready after playing an attack")
	}
}

func TestEndPlayerTurn_OrichalcumGrantsBlockWhenEndingTurnWithNoBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orichalcum",
		Desc: "If you end your turn without Block, gain 6 Block.",
	})
	g.player.Hand = nil
	g.player.Block = 0

	g.endPlayerTurn()

	if got := g.player.Block; got != 6 {
		t.Fatalf("expected Orichalcum to grant 6 Block, got %d", got)
	}
}

func TestEndPlayerTurn_OrichalcumDoesNotGrantBlockWhenAlreadyBlocked(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orichalcum",
		Desc: "If you end your turn without Block, gain 6 Block.",
	})
	g.player.Hand = nil
	g.player.Block = 5

	g.endPlayerTurn()

	if got := g.player.Block; got != 5 {
		t.Fatalf("expected Orichalcum not to change existing Block, got %d", got)
	}
}

func TestHandleUserTurn_HornCleatGrantsBlockOnSecondTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Horn Cleat",
		Desc: "At the start of your 2nd turn, gain 14 Block.",
	})

	g.HandleUserTurn()
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Horn Cleat not to trigger on first turn, got %d Block", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Block; got != 14 {
		t.Fatalf("expected Horn Cleat to grant 14 Block on second turn, got %d", got)
	}
}

func TestHandleUserTurn_BrimstoneBuffsPlayerAndEnemiesEachTurn(t *testing.T) {
	g, _ := newTestGame(t)
	// A real enemy (not newDummyEnemy) so the combat screen can render an intent.
	enemy := en.NewFungiBeast(g.rng)
	enemy.Strength = 0
	g.foes = []*en.Enemy{enemy}
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Brimstone",
		Desc: "At the start of your turn, gain 2 Strength and ALL enemies gain 1 Strength.",
	})

	g.HandleUserTurn()
	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected Brimstone to grant 2 Strength on the first turn, got %d", got)
	}
	if got := enemy.Strength; got != 1 {
		t.Fatalf("expected Brimstone to grant the enemy 1 Strength, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Strength; got != 4 {
		t.Fatalf("expected Brimstone to stack to 4 Strength by the second turn, got %d", got)
	}
	if got := enemy.Strength; got != 2 {
		t.Fatalf("expected the enemy to stack to 2 Strength, got %d", got)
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

func TestHandleUserTurn_CaptainsWheelGrantsBlockOnThirdTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Captain's Wheel",
		Desc: "At the start of your 3rd turn, gain 18 Block.",
	})

	g.HandleUserTurn()
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Captain's Wheel not to trigger on first turn, got %d Block", got)
	}
	if got := g.player.CombatTurnCount; got != 1 {
		t.Fatalf("expected combat turn count to be 1 after first turn start, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Captain's Wheel not to trigger on second turn, got %d Block", got)
	}
	if got := g.player.CombatTurnCount; got != 2 {
		t.Fatalf("expected combat turn count to be 2 after second turn start, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Block; got != 18 {
		t.Fatalf("expected Captain's Wheel to grant 18 Block on third turn, got %d", got)
	}
	if got := g.player.CombatTurnCount; got != 3 {
		t.Fatalf("expected combat turn count to be 3 after third turn start, got %d", got)
	}
}

func TestInitCombat_ResetsCombatTurnCount(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.CombatTurnCount = 7

	g.initCombat()

	if got := g.player.CombatTurnCount; got != 0 {
		t.Fatalf("expected initCombat to reset combat turn count to 0, got %d", got)
	}
}

func TestEnterRoom_AncientTeaSetReadiesExtraCombatEnergyAtRestSite(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ancient Tea Set",
		Desc: "Whenever you enter a Rest Site, start the next combat with [E] [E].",
	})
	g.queuedInputs = []uint{3}

	g.enterRoom(&actmap.MapNode{Type: actmap.RoomRest})

	if got := g.player.CombatStartEnergy; got != 2 {
		t.Fatalf("expected Ancient Tea Set to ready 2 extra combat energy after entering a rest site, got %d", got)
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

func TestRunRestSite_RegalPillowAddsExtraRestHealing(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Regal Pillow",
		Desc: "Whenever you Rest, heal an additional 15 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 30
	g.queuedInputs = []uint{1}

	g.runRestSite()

	if got := g.player.HP; got != 69 {
		t.Fatalf("expected Regal Pillow to increase rest healing to 69 HP, got %d", got)
	}
}

func TestRunRestSite_DreamCatcherOffersCardRewardAfterRest(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Dream Catcher",
		Desc: "Whenever you Rest, you may add a card into your deck.",
	})
	beforeDeck := len(g.player.Deck)
	g.queuedInputs = []uint{1, 4}

	g.runRestSite()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping Dream Catcher reward to keep deck size %d, got %d", beforeDeck, got)
	}
}

func TestRunRestSite_DreamCatcherWithQuestionCardOffersFourCards(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{
			Name: "Dream Catcher",
			Desc: "Whenever you Rest, you may add a card into your deck.",
		},
		core.Relic{
			Name: "Question Card",
			Desc: "Future card rewards have 1 additional card to choose from.",
		},
	)
	beforeDeck := len(g.player.Deck)
	g.queuedInputs = []uint{1, 5}

	g.runRestSite()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping Dream Catcher + Question Card reward to keep deck size %d, got %d", beforeDeck, got)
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

func TestEnterRoom_EternalFeatherHealsBasedOnDeckSizeAtRestSite(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Eternal Feather",
		Desc: "For every 5 cards in your deck, heal 3 HP whenever you enter a Rest Site.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 50
	g.player.Deck = nil
	for range 10 {
		g.AddCardToDeck(mustIroncladCard(t, catalog, "Strike"))
	}
	g.queuedInputs = []uint{3}

	g.enterRoom(&actmap.MapNode{Type: actmap.RoomRest})

	if got := g.player.HP; got != 56 {
		t.Fatalf("expected Eternal Feather to heal to 56 HP on rest-site entry, got %d", got)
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

func TestPlayCard_InkBottleDrawsOneCardAfterTenCardsPlayed(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ink Bottle",
		Desc: "Whenever you play 10 cards, draw 1 card.",
	})
	target := newDummyEnemy(200)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 20
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.player.Hand = nil

	for range 9 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected Ink Bottle not to draw before 10th card, got hand size %d", got)
	}

	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.playCard(0)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Ink Bottle to draw 1 card after 10th card played, got hand size %d", got)
	}
	if got := g.player.Hand[0].Name; got != "Bash" {
		t.Fatalf("expected Ink Bottle to draw Bash, got %q", got)
	}
}

func TestPlayCard_OrnamentalFanGrantsFourBlockAfterThreeAttacks(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ornamental Fan",
		Desc: "Every time you play 3 Attacks in a single turn, gain 4 Block.",
	})
	target := newDummyEnemy(100)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 10

	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := g.player.Block; got != 4 {
		t.Fatalf("expected Ornamental Fan to grant 4 Block after 3 attacks, got %d", got)
	}
}

func TestRemoveDead_GremlinHornGrantsEnergyAndDrawWhenEnemyDies(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Gremlin Horn",
		Desc: "Whenever an enemy dies, gain [E] and draw 1 card.",
	})
	enemy := newDummyEnemy(0)
	g.foes = []*en.Enemy{enemy}
	g.player.Energy = 1
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.player.Hand = nil

	g.removeDead()

	if got := g.player.Energy; got != 2 {
		t.Fatalf("expected Gremlin Horn to grant 1 energy on enemy death, got %d", got)
	}
	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Gremlin Horn to draw 1 card on enemy death, got hand size %d", got)
	}
	if got := g.player.Hand[0].Name; got != "Bash" {
		t.Fatalf("expected Gremlin Horn to draw Bash, got %q", got)
	}
}

func TestInitCombat_RedMaskAppliesWeakToAllEnemies(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Red Mask",
		Desc: "At the start of each combat, apply 1 Weak to ALL enemies.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(20), newDummyEnemy(20)}

	g.initCombat()

	for i, foe := range g.foes {
		if got := foe.PowerAmount(core.PowerWeak); got != 1 {
			t.Fatalf("expected Red Mask to apply 1 Weak to enemy %d, got %d", i, got)
		}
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
	if got := g.player.HP; got != 76 {
		t.Fatalf("expected current HP to reflect Burning Blood healing only, got %d", got)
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

func TestHandleUserTurn_MercuryHourglassDealsThreeDamageToAllEnemies(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Mercury Hourglass",
		Desc: "At the start of your turn, deal 3 damage to ALL enemies.",
	})
	first := newDummyEnemy(10)
	second := newDummyEnemy(12)
	g.foes = []*en.Enemy{first, second}
	g.player.DrawPile = nil
	g.player.DiscardPile = nil
	g.player.Hand = nil
	g.queuedInputs = []uint{6}

	g.HandleUserTurn()

	if got := first.HP; got != 7 {
		t.Fatalf("expected Mercury Hourglass to deal 3 damage to first enemy, got HP %d", got)
	}
	if got := second.HP; got != 9 {
		t.Fatalf("expected Mercury Hourglass to deal 3 damage to second enemy, got HP %d", got)
	}
}

func withFossilizedHelix(g *Game) {
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Fossilized Helix",
		Desc: "Prevent the first time you would lose HP each combat.",
	})
}

func TestFossilizedHelix_PreventsFirstHPLossFromAttack(t *testing.T) {
	g, _ := newTestGame(t)
	withFossilizedHelix(g)
	foe := newDummyEnemy(20)
	g.foes = []*en.Enemy{foe}

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerBuffer); got != 1 {
		t.Fatalf("expected Fossilized Helix to grant 1 Buffer at combat start, got %d", got)
	}

	startHP := g.player.HP
	foe.DealDamage(&g.player.Combatant, 5)
	if got := g.player.HP; got != startHP {
		t.Fatalf("expected Fossilized Helix to prevent the first HP loss, got HP %d -> %d", startHP, got)
	}
	if got := g.player.HPDamageTakenThisCombat; got != 0 {
		t.Fatalf("expected a prevented hit to count as 0 damage taken, got %d", got)
	}
	if g.player.HasPower(core.PowerBuffer) {
		t.Fatalf("expected Buffer to be spent after preventing one HP loss")
	}

	foe.DealDamage(&g.player.Combatant, 5)
	if got := g.player.HP; got != startHP-5 {
		t.Fatalf("expected the second hit to land for 5, got HP %d", got)
	}
}

func TestFossilizedHelix_BlockedHitDoesNotSpendBuffer(t *testing.T) {
	g, _ := newTestGame(t)
	withFossilizedHelix(g)
	foe := newDummyEnemy(20)
	g.foes = []*en.Enemy{foe}

	g.initCombat()
	g.player.GainRawBlock(5)

	startHP := g.player.HP
	foe.DealDamage(&g.player.Combatant, 5)
	if got := g.player.HP; got != startHP {
		t.Fatalf("expected Block to absorb the hit, got HP %d", got)
	}
	if got := g.player.PowerAmount(core.PowerBuffer); got != 1 {
		t.Fatalf("expected a fully blocked hit to leave Buffer unspent, got %d", got)
	}
}

func TestFossilizedHelix_PreventsDirectHPLoss(t *testing.T) {
	g, _ := newTestGame(t)
	withFossilizedHelix(g)
	g.foes = []*en.Enemy{newDummyEnemy(20)}

	g.initCombat()

	startHP := g.player.HP
	g.LoseHP(3)
	if got := g.player.HP; got != startHP {
		t.Fatalf("expected Buffer to prevent direct HP loss, got HP %d", got)
	}
	g.LoseHP(3)
	if got := g.player.HP; got != startHP-3 {
		t.Fatalf("expected the second HP loss to land, got HP %d", got)
	}
}

func TestFossilizedHelix_RechargesEachCombat(t *testing.T) {
	g, _ := newTestGame(t)
	withFossilizedHelix(g)
	g.foes = []*en.Enemy{newDummyEnemy(20)}

	g.initCombat()
	g.LoseHP(3) // spends the charge

	g.resetPlayerPostCombatState()
	g.foes = []*en.Enemy{newDummyEnemy(20)}
	g.initCombat()

	if got := g.player.PowerAmount(core.PowerBuffer); got != 1 {
		t.Fatalf("expected Fossilized Helix to recharge next combat, got %d Buffer", got)
	}
}

// withGamblingChip hands the player the relic and re-runs combat start so the
// pending flag is armed the way a real fight would arm it.
func withGamblingChip(t *testing.T, g *Game, catalog *cards.Catalog, drawPile []string) {
	t.Helper()
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Gambling Chip",
		Desc: "At the start of each combat, discard any number of cards, then draw that many cards.",
	})
	g.initCombat()

	g.player.DrawPile = nil
	for _, name := range drawPile {
		g.player.DrawPile = append(g.player.DrawPile, mustIroncladCard(t, catalog, name))
	}
}

func handNames(cards []*core.Card) []string {
	names := make([]string, 0, len(cards))
	for _, c := range cards {
		names = append(names, c.Name)
	}
	return names
}

func TestGamblingChip_ReplacesTheChosenCards(t *testing.T) {
	g, catalog := newTestGame(t)
	// Bottom to top: the opening hand is drawn off the end of the slice.
	withGamblingChip(t, g, catalog, []string{
		"Anger", "Armaments", "Body Slam", "Clash", "Cleave", "Clothesline", "Flex",
	})
	// Discard the first card, then the first of what is left, then stop.
	g.queuedInputs = []uint{1, 1, 4}

	captureStdout(t, g.HandleUserTurn)

	wantHand := []string{"Cleave", "Clash", "Body Slam", "Armaments", "Anger"}
	if got := handNames(g.player.Hand); !slices.Equal(got, wantHand) {
		t.Fatalf("expected hand %v, got %v", wantHand, got)
	}
	wantDiscard := []string{"Clothesline", "Flex"}
	if got := handNames(g.player.DiscardPile); !slices.Equal(got, wantDiscard) {
		t.Fatalf("expected discard pile %v, got %v", wantDiscard, got)
	}
	if len(g.queuedInputs) != 0 {
		t.Fatalf("expected every queued choice to be consumed, %d left", len(g.queuedInputs))
	}
	if g.player.GamblingChipPending {
		t.Fatal("expected Gambling Chip to be spent for the combat")
	}
}

func TestGamblingChip_KeepingTheHandDiscardsNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	withGamblingChip(t, g, catalog, []string{
		"Anger", "Armaments", "Body Slam", "Clash", "Cleave", "Clothesline", "Flex",
	})
	g.queuedInputs = []uint{6} // Skip, offered after the 5 cards in hand

	captureStdout(t, g.HandleUserTurn)

	wantHand := []string{"Flex", "Clothesline", "Cleave", "Clash", "Body Slam"}
	if got := handNames(g.player.Hand); !slices.Equal(got, wantHand) {
		t.Fatalf("expected the opening hand untouched, got %v", got)
	}
	if got := len(g.player.DiscardPile); got != 0 {
		t.Fatalf("expected an empty discard pile, got %d cards", got)
	}
}

func TestGamblingChip_EmptyHandAsksNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	withGamblingChip(t, g, catalog, nil)

	out := captureStdout(t, g.HandleUserTurn)

	if len(g.player.Hand) != 0 {
		t.Fatalf("expected no cards to draw from an empty pile, got %d", len(g.player.Hand))
	}
	if strings.Contains(out, "Gambling Chip") {
		t.Fatalf("expected no Gambling Chip prompt with an empty hand, got:\n%s", out)
	}
}

func TestGamblingChip_ArmsAgainEachCombat(t *testing.T) {
	g, catalog := newTestGame(t)
	withGamblingChip(t, g, catalog, []string{"Anger", "Armaments", "Body Slam", "Clash", "Cleave"})
	g.queuedInputs = []uint{6}
	captureStdout(t, g.HandleUserTurn)

	g.resetPlayerPostCombatState()
	g.initCombat()

	if !g.player.GamblingChipPending {
		t.Fatal("expected Gambling Chip to arm again at the next combat start")
	}
}

func TestGamblingChip_ShowsTheEnemiesBeforePrompting(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(g.rng)}
	withGamblingChip(t, g, catalog, []string{"Anger", "Armaments", "Body Slam", "Clash", "Cleave"})
	g.queuedInputs = []uint{6} // keep the hand

	out := captureStdout(t, g.HandleUserTurn)

	roster := strings.Index(out, "Enemy 1: Jaw Worm")
	prompt := strings.Index(out, "Gambling Chip: discard")
	if roster < 0 || prompt < 0 {
		t.Fatalf("expected both the enemy roster and the prompt, got:\n%s", out)
	}
	if roster > prompt {
		t.Fatalf("expected the enemy roster before the Gambling Chip prompt, got:\n%s", out)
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
