package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The Exordium's own events (event_exordium.go).

// deadAdventurerGame builds a headless game for the Dead Adventurer search,
// with combat suppressed (skipCombatLoop) so an ambush doesn't drive a real
// fight during the test.
func deadAdventurerGame(t *testing.T, catalog *cards.Catalog, seed uint64) *Game {
	t.Helper()
	g := &Game{
		rng:            core.NewRng(seed),
		catalog:        catalog,
		testNoInput:    true,
		skipCombatLoop: true,
	}
	g.player = NewIronclad(catalog)
	return g
}

func TestBigFishBananaHealsOneThirdMaxHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.MAX_HP = 90

	choice := NewBigFishEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	// A third of 90 is 30, not the 29 a flat 33% would heal.
	if got := g.player.HP; got != 50 {
		t.Fatalf("expected Big Fish Banana to heal to 50 HP, got %d", got)
	}
}

func TestBigFishDonutAddsMaxHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 40
	g.player.MAX_HP = 80

	choice := NewBigFishEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.MAX_HP; got != 85 {
		t.Fatalf("expected Big Fish Donut to raise max HP to 85, got %d", got)
	}
	if got := g.player.HP; got != 45 {
		t.Fatalf("expected Big Fish Donut to also heal current HP by 5 to 45, got %d", got)
	}
}

func TestBigFishBoxAddsRegretAndRelic(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)
	beforeRelics := len(g.player.Relics)

	choice := NewBigFishEvent().Choices[2]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Big Fish Box to add Regret to deck, got deck size %d -> %d", beforeDeck, got)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Big Fish Box to add a relic, got relic count %d -> %d", beforeRelics, got)
	}
	want := mustCurseCard(t, catalog, "Regret").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected Big Fish Box to add %q, got %q", want, got)
	}
}

func TestSsssserpentAgreeAddsDoubtAndGold(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	beforeDeck := len(g.player.Deck)

	choice := NewSsssserpentEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 274 {
		t.Fatalf("expected The Ssssserpent Agree to raise gold to 274, got %d", got)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected The Ssssserpent Agree to add Doubt, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Doubt").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected The Ssssserpent Agree to add %q, got %q", want, got)
	}
}

func TestLivingWallForgetRemovesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewLivingWallEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != 1 {
		t.Fatalf("expected Living Wall Forget to remove one card, got deck size %d", got)
	}
	if got := g.player.Deck[0].Name; got != "Bash" {
		t.Fatalf("expected Living Wall Forget to remove Strike and leave Bash, got %q", got)
	}
}

func TestLivingWallChangeTransformsChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewLivingWallEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Deck[0].Name; got != "Bash" {
		t.Fatalf("expected Living Wall Change to leave unchosen Bash unchanged, got %q", got)
	}
	if got := g.player.Deck[1].Name; got == "Strike" {
		t.Fatalf("expected Living Wall Change to transform chosen Strike")
	}
}

func TestLivingWallGrowUpgradesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewLivingWallEvent().Choices[2]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if g.player.Deck[0].Upgraded {
		t.Fatal("expected Living Wall Grow to leave unchosen Bash unupgraded")
	}
	if !g.player.Deck[1].Upgraded {
		t.Fatal("expected Living Wall Grow to upgrade chosen Strike")
	}
}

func TestClericHealCostsGoldAndHeals(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.player.HP = 20
	g.player.MAX_HP = 80

	choice := NewClericEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 64 {
		t.Fatalf("expected Cleric Heal to reduce gold to 64, got %d", got)
	}
	if got := g.player.HP; got != 40 {
		t.Fatalf("expected Cleric Heal to heal to 40 HP, got %d", got)
	}
}

func TestClericPurifyCostsGoldAndRemovesCard(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewClericEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 49 {
		t.Fatalf("expected Cleric Purify to reduce gold to 49, got %d", got)
	}
	if got := len(g.player.Deck); got != 1 {
		t.Fatalf("expected Cleric Purify to remove one card, got deck size %d", got)
	}
	if got := g.player.Deck[0].Name; got != "Strike" {
		t.Fatalf("expected Cleric Purify to remove Bash and leave Strike, got %q", got)
	}
}

func TestClericEventRequiresAtLeast35Gold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 34

	event := NewClericEvent()
	if event.CanShow == nil {
		t.Fatal("expected The Cleric to define a prerequisite")
	}
	if event.CanShow(g) {
		t.Fatal("expected The Cleric to be unavailable below 35 gold")
	}

	g.player.Gold = 35
	if !event.CanShow(g) {
		t.Fatal("expected The Cleric to be available at 35 gold")
	}
}

func TestShiningLightEnterUpgradesTwoCardsAndLosesHP(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.Deck = []*core.Card{bash, strike, defend}

	choice := NewShiningLightEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	upgraded := 0
	for _, c := range g.player.Deck {
		if c.Upgraded {
			upgraded++
		}
	}
	if upgraded != 2 {
		t.Fatalf("expected Shining Light to upgrade 2 cards, got %d", upgraded)
	}
	if got := g.player.HP; got != 64 {
		t.Fatalf("expected Shining Light to reduce HP to 64, got %d", got)
	}
}

func TestWorldOfGoopGatherGoldAddsGoldAndLosesHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.player.HP = 80
	g.player.MAX_HP = 80

	choice := NewWorldOfGoopEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 174 {
		t.Fatalf("expected World of Goop Gather Gold to raise gold to 174, got %d", got)
	}
	if got := g.player.HP; got != 69 {
		t.Fatalf("expected World of Goop Gather Gold to reduce HP to 69, got %d", got)
	}
}

func TestWorldOfGoopLeaveItLosesGoldWithinRange(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99

	choice := NewWorldOfGoopEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	lost := 99 - g.player.Gold
	if lost < 20 || lost > 50 {
		t.Fatalf("expected World of Goop Leave It to lose 20-50 gold, lost %d", lost)
	}
}

func TestMushrooms_EatHeals25PercentAndAddsParasite(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 40
	beforeDeck := len(g.player.Deck)

	ev := NewMushroomsEvent()
	captureStdout(t, func() {
		for _, a := range ev.Choices[1].Actions { // "Eat"
			a.Apply(g)
		}
	})
	if g.player.HP != 60 {
		t.Fatalf("expected Eat to heal 25%% of 80 (40 -> 60), got %d", g.player.HP)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Eat to add a curse, got deck size %d -> %d", beforeDeck, got)
	}
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != "Parasite" {
		t.Fatalf("expected Eat to add Parasite, got %q", got)
	}
}

// Stomping the patch is the only source of the Odd Mushroom, and the fight has
// to be won for it: whoever the mushrooms ate keeps their gold otherwise.
func TestMushrooms_StompPaysOutOddMushroomAndGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.skipCombatLoop = true
	g.player.Gold = 0

	captureStdout(t, func() { mushroomsFight{}.Apply(g) })

	if !core.HasRelic(g.player.Relics, "Odd Mushroom") {
		t.Fatalf("expected Stomp to grant the Odd Mushroom, relics: %v", g.player.Relics)
	}
	if got := g.player.Gold; got < 20 || got > 30 {
		t.Fatalf("expected Stomp to pay 20-30 gold, got %d", got)
	}
}

func TestMushrooms_StompPaysNothingOnDefeat(t *testing.T) {
	g, _ := newTestGame(t)
	g.skipCombatLoop = true
	g.player.Gold = 0
	g.player.HP = 0

	captureStdout(t, func() { mushroomsFight{}.Apply(g) })

	if core.HasRelic(g.player.Relics, "Odd Mushroom") || g.player.Gold != 0 {
		t.Fatalf("expected no loot after dying to the Fungi Beasts, got gold %d relics %v", g.player.Gold, g.player.Relics)
	}
}

func TestMushroomsAndDeadAdventurer_GatedToFloor7(t *testing.T) {
	g, _ := newTestGame(t)
	for _, ev := range []EventDef{NewMushroomsEvent(), NewDeadAdventurerEvent()} {
		g.floor = 6
		if ev.CanShow(g) {
			t.Fatalf("expected %q not to show on floor 6", ev.Name)
		}
		g.floor = 7
		if !ev.CanShow(g) {
			t.Fatalf("expected %q to show on floor 7", ev.Name)
		}
	}
}

func TestNewAct1Events_Registered(t *testing.T) {
	names := map[string]bool{}
	for _, ev := range Act1Events() {
		names[ev.Name] = true
	}
	for _, want := range []string{"Mushrooms", "Dead Adventurer", "Bonfire Spirits", "Wheel of Change", "A Note For Yourself"} {
		if !names[want] {
			t.Fatalf("expected %q to be registered in Act1Events", want)
		}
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

// The idol can be declined: three ways to take it, and Leave beside them.
func TestGoldenIdolLeaveTakesNothing(t *testing.T) {
	event := NewGoldenIdolEvent()
	if got := len(event.Choices); got != 4 {
		t.Fatalf("expected Golden Idol to have exactly 4 choices, got %d", got)
	}

	leave := event.Choices[len(event.Choices)-1]
	if leave.Label != "Leave" {
		t.Fatalf("expected the last Golden Idol choice to be Leave, got %q", leave.Label)
	}

	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 80, 80
	beforeDeck, beforeRelics := len(g.player.Deck), len(g.player.Relics)

	captureStdout(t, func() {
		for _, action := range leave.Actions {
			action.Apply(g)
		}
	})

	if len(g.player.Relics) != beforeRelics || len(g.player.Deck) != beforeDeck || g.player.HP != 80 {
		t.Fatalf("expected Leave to change nothing, got HP %d, %d relics, deck %d",
			g.player.HP, len(g.player.Relics), len(g.player.Deck))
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

// The search that gets you ambushed grabs nothing — the killer is faster — but
// the killer is carrying it. Beating it hands over everything the body still
// held, which after a first-search ambush is the whole table: 30 gold, the
// relic, and the one that was never anything. (The fight's own 25–35 gold and
// card reward come from the reward screen, which this headless game skips.)
// https://slaythespire.wiki.gg/wiki/Dead_Adventurer
func TestDeadAdventurer_AmbushPaysOutAfterTheFight(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}

	lootMarkers := []string{"You obtain", "Gained", "gold", "You find nothing of use"}

	found := false
	for seed := uint64(0); seed < 5000 && !found; seed++ {
		g := deadAdventurerGame(t, catalog, seed)
		beforeGold := g.player.Gold
		out := captureStdout(t, func() { deadAdventurerSearch{}.Apply(g) })

		// A first-search ambush shows the ambush line and never reaches the
		// "Keep searching" prompt (which only appears from the 2nd search on).
		ambush := strings.Index(out, "ambushes you!")
		if ambush < 0 || strings.Contains(out, "Keep searching") {
			continue
		}
		found = true

		// Nothing was grabbed before the killer struck.
		for _, marker := range lootMarkers {
			if strings.Contains(out[:ambush], marker) {
				t.Fatalf("seed %d: the ambushed search itself grants no loot, but %q appeared before it:\n%s",
					seed, marker, out)
			}
		}

		// Everything the body held is on the killer: the relic, the 30 gold and
		// the entry that was never anything.
		after := out[ambush:]
		for _, want := range []string{"You find nothing of use", "You find "} {
			if !strings.Contains(after, want) {
				t.Fatalf("seed %d: expected the untouched table to pay out in full, missing %q:\n%s", seed, want, out)
			}
		}
		if gained := g.player.Gold - beforeGold; gained != 30 {
			t.Fatalf("seed %d: expected the table's 30 gold, got %d", seed, gained)
		}
	}

	if !found {
		t.Fatal("no seed produced a first-search ambush within the search budget")
	}
}

// The killer that is a Lagavulin is awake: no Metallicized sleep to hide behind,
// and Siphon Soul on the opening turn.
func TestDeadAdventurer_LagavulinIsAwake(t *testing.T) {
	g, _ := newTestGame(t)
	lagavulin := en.NewLagavulinAwake(g.rng)

	if lagavulin.Block != 0 {
		t.Fatalf("expected no sleeping Block on an awake Lagavulin, got %d", lagavulin.Block)
	}
	if lagavulin.InnateDesc != "" {
		t.Fatalf("expected no Metallicize blurb on an awake Lagavulin, got %q", lagavulin.InnateDesc)
	}
	if intent := lagavulin.Intent(g.player); !strings.Contains(intent, "Siphon Soul") {
		t.Fatalf("expected it to open on Siphon Soul, got %q", intent)
	}

	// And then the ordinary cycle: Attack, Attack, Siphon Soul.
	g.foes = []*en.Enemy{lagavulin}
	want := []string{"Attack", "Attack", "Siphon Soul"}
	captureStdout(t, func() {
		for _, move := range want {
			lagavulin.TakeTurn(g.player, g.rng)
			if intent := lagavulin.Intent(g.player); !strings.Contains(intent, move) {
				t.Fatalf("expected %s next, got %q", move, intent)
			}
		}
	})

	// The sleeping one is untouched.
	asleep := en.NewLagavulin(g.rng)
	if asleep.Block != 8 || asleep.InnateDesc == "" {
		t.Fatalf("expected the ordinary Lagavulin to still sleep behind 8 Block, got %d / %q",
			asleep.Block, asleep.InnateDesc)
	}
}

// A choice the game locks is locked here too. The Wing Statue only breaks for a
// real weapon: an Attack whose printed damage is 10 or more in one hit.
// https://slaythespire.wiki.gg/wiki/Wing_Statue
func TestWingStatue_DestroyNeedsAHeavyAttack(t *testing.T) {
	g, catalog := newTestGame(t)
	statue := NewWingStatueEvent()

	// The starter deck's biggest hit is Bash at 8.
	if labels := choiceLabels(availableChoices(g, statue)); labels["Destroy"] {
		t.Fatalf("expected Destroy locked on a starter deck, got %v", labels)
	}

	// Twin Strike is 5 damage twice: a multi-hit total is not a hit.
	g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Twin Strike"))
	if labels := choiceLabels(availableChoices(g, statue)); labels["Destroy"] {
		t.Fatalf("expected 5×2 not to count as 10, got %v", labels)
	}

	// Clothesline hits for 12.
	g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Clothesline"))
	if labels := choiceLabels(availableChoices(g, statue)); !labels["Destroy"] {
		t.Fatalf("expected Destroy once a 12-damage Attack is in the deck, got %v", labels)
	}
}

// The Cleric charges per service, so each service is gated on its own price:
// 35 to be healed, 50 to be purified.
func TestCleric_EachServiceIsGatedOnItsPrice(t *testing.T) {
	g, _ := newTestGame(t)
	cleric := NewClericEvent()

	g.player.Gold = 40
	labels := choiceLabels(availableChoices(g, cleric))
	if !labels["Heal"] || labels["Purify"] {
		t.Fatalf("expected only the 35-gold heal at 40 gold, got %v", labels)
	}

	g.player.Gold = 50
	if labels := choiceLabels(availableChoices(g, cleric)); !labels["Purify"] {
		t.Fatalf("expected Purify at 50 gold, got %v", labels)
	}
}

// Nothing left to upgrade means nothing to offer: the Living Wall's [Grow] is
// locked on a fully upgraded deck rather than taking the choice and doing
// nothing with it.
func TestLivingWall_GrowNeedsSomethingToUpgrade(t *testing.T) {
	g, _ := newTestGame(t)
	wall := NewLivingWallEvent()

	if labels := choiceLabels(availableChoices(g, wall)); !labels["Grow"] {
		t.Fatalf("expected Grow on a fresh deck, got %v", labels)
	}

	for _, c := range g.player.Deck {
		c.Upgrade()
	}
	if labels := choiceLabels(availableChoices(g, wall)); labels["Grow"] {
		t.Fatalf("expected Grow locked with nothing left to upgrade, got %v", labels)
	}
}
