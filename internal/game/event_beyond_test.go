package game

import (
	"strings"
	"testing"
	"time"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Every event act3.md lists for The Beyond must actually be in its pool. This
// is the guard against an event being written but never registered — which is
// exactly what had happened to Winding Halls.
func TestAct3Events_CoversTheActsEventList(t *testing.T) {
	pool := eventNames(Act3Events())

	for _, name := range []string{
		// Regular events.
		"Falling", "Mind Bloom", "The Moai Head", "Mysterious Sphere",
		"Sensory Stone", "Tomb of Lord Red Mask", "Winding Halls",
		// Shrines.
		"Bonfire Spirits", "Designer In-Spire", "The Divine Fountain",
		"Duplicator", "Golden Shrine", "Lab", "Match and Keep!",
		"A Note For Yourself", "Ominous Forge", "Purifier", "Secret Portal",
		"Transmogrifier", "Upgrade Shrine", "We Meet Again", "Wheel of Change",
		"The Woman in Blue",
	} {
		if _, ok := pool[name]; !ok {
			t.Errorf("Act 3 pool is missing %q", name)
		}
	}
}

// The Beyond's pool must not leak the earlier acts' own events, nor the one
// shared shrine act3.md drops.
func TestAct3Events_ExcludesWhatTheActDoesNotList(t *testing.T) {
	pool := eventNames(Act3Events())
	for _, name := range []string{
		"Big Fish", "Dead Adventurer", "The Colosseum", "The Nest", "Face Trader",
	} {
		if _, ok := pool[name]; ok {
			t.Errorf("Act 3 pool should not contain %q", name)
		}
	}
}

// Every choice of an event written for The Beyond must describe itself, or the
// event menu prints a blank line where the consequence should be.
func TestAct3Events_EveryChoiceDescribesItself(t *testing.T) {
	own := []EventDef{
		NewFallingEvent(), NewMindBloomEvent(), NewMoaiHeadEvent(),
		NewMysteriousSphereEvent(), NewSensoryStoneEvent(),
		NewTombOfLordRedMaskEvent(), NewSecretPortalEvent(),
	}
	for _, def := range own {
		if len(def.Choices) == 0 {
			t.Errorf("%s has no choices", def.Name)
		}
		for i, choice := range def.Choices {
			if choice.Label == "" {
				t.Errorf("%s choice %d has no label", def.Name, i)
			}
			if choice.Description == "" {
				t.Errorf("%s choice %q has no description", def.Name, choice.Label)
			}
		}
	}
}

// EventsForAct must hand The Beyond its own pool rather than falling through to
// the City's.
func TestEventsForAct_PicksTheBeyondsPool(t *testing.T) {
	if _, ok := eventNames(EventsForAct(3))["Mind Bloom"]; !ok {
		t.Fatal("expected act 3 to draw from the Beyond's pool")
	}
	if _, ok := eventNames(EventsForAct(2))["Mind Bloom"]; ok {
		t.Fatal("expected the City's pool to be untouched")
	}
}

// TestFallingOffersOnlyWhatYouCanLose proves each choice is gated on actually
// owning a card of that type the hole can take, with a do-nothing landing as
// the fallback.
func TestFallingOffersOnlyWhatYouCanLose(t *testing.T) {
	g, catalog := newTestGame(t)
	falling := NewFallingEvent()

	// A starter deck holds Attacks and Skills but no Power, so two of the three
	// are offered. Basics are fair game — losing a Strike down the hole is half
	// the reason to reach for it.
	labels := choiceLabels(availableChoices(g, falling))
	if !labels["Land"] || !labels["Strike"] || labels["Channel"] {
		t.Fatalf("expected Land and Strike but no Channel on a starter deck, got %v", labels)
	}

	// A Power in the deck opens the third.
	g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Inflame"))
	if labels := choiceLabels(availableChoices(g, falling)); !labels["Channel"] {
		t.Fatalf("expected Channel once a Power is in the deck, got %v", labels)
	}

	// Bottled is the one thing the hole cannot take, so bottling the only Power
	// closes it again.
	g.player.Deck[len(g.player.Deck)-1].Bottled = true
	if labels := choiceLabels(availableChoices(g, falling)); labels["Channel"] {
		t.Fatalf("expected a bottled Power to be out of reach, got %v", labels)
	}

	// With nothing at all in the deck, only the empty landing is left.
	g.player.Deck = nil
	offered := availableChoices(g, falling)
	if len(offered) != 1 || offered[0].Description != "Nothing happens." {
		t.Fatalf("expected only the empty landing on an empty deck, got %d choices", len(offered))
	}
}

// What the hole takes is gone, and it is a card of the type reached for.
func TestFallingTakesACardOfTheChosenType(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Shrug It Off"),
		mustIroncladCard(t, catalog, "Strike"),
	}

	captureStdout(t, func() { LoseRandomCardOfType{cardType: core.TypeSkill}.Apply(g) })

	if len(g.player.Deck) != 1 || g.player.Deck[0].Name != "Strike" {
		t.Fatalf("expected the Skill to be the card lost, deck: %v", g.player.Deck)
	}
}

// TestMindBloomTradesGoldForHealthByDepth proves the two mutually exclusive
// rewards swap over at the act's seventh row.
func TestMindBloomTradesGoldForHealthByDepth(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3
	bloom := NewMindBloomEvent()

	g.floor = 36 // act floor 2
	labels := choiceLabels(availableChoices(g, bloom))
	if !labels["I am Rich"] || labels["I am Healthy"] {
		t.Fatalf("expected gold early in the act, got %v", labels)
	}

	g.floor = 42 // act floor 8
	labels = choiceLabels(availableChoices(g, bloom))
	if labels["I am Rich"] || !labels["I am Healthy"] {
		t.Fatalf("expected health deeper in the act, got %v", labels)
	}
}

// TestMindBloomIAmAwakeUpgradesEverything proves the reward and its price both
// land: a fully upgraded deck, and no more healing.
func TestMindBloomIAmAwakeUpgradesEverything(t *testing.T) {
	g, _ := newTestGame(t)
	awake := NewMindBloomEvent().Choices[1]

	captureStdout(t, func() {
		for _, action := range awake.Actions {
			action.Apply(g)
		}
	})

	for _, c := range g.player.Deck {
		if c != nil && !c.Upgraded && c.Type != core.TypeCurse {
			t.Fatalf("expected every card upgraded, %s was not", c.Name)
		}
	}
	if !core.HasRelic(g.player.Relics, "Mark of the Bloom") {
		t.Fatal("expected Mark of the Bloom")
	}

	g.player.HP = 10
	captureStdout(t, func() { g.Heal(20) })
	if g.player.HP != 10 {
		t.Fatalf("expected the Mark to refuse the heal, HP %d", g.player.HP)
	}
}

// TestMoaiHeadOnlyAppearsWhenItIsWorthIt proves its two entry conditions.
func TestMoaiHeadOnlyAppearsWhenItIsWorthIt(t *testing.T) {
	g, _ := newTestGame(t)
	head := NewMoaiHeadEvent()

	g.player.MAX_HP, g.player.HP = 80, 80
	if head.CanShow(g) {
		t.Fatal("expected the Moai Head to stay away from a healthy idol-less run")
	}

	g.player.HP = 40
	if !head.CanShow(g) {
		t.Fatal("expected it to appear at half health")
	}

	g.player.HP = 80
	captureStdout(t, func() { g.obtainRelic(core.Relic{Name: "Golden Idol", Desc: "Enemies drop 25% more Gold."}) })
	if !head.CanShow(g) {
		t.Fatal("expected it to appear to anyone carrying a Golden Idol")
	}

	// Offering the idol trades it for gold.
	offer := head.Choices[1]
	g.player.Gold = 0
	captureStdout(t, func() {
		for _, action := range offer.Actions {
			action.Apply(g)
		}
	})
	if core.HasRelic(g.player.Relics, "Golden Idol") {
		t.Fatal("expected the Golden Idol to be eaten")
	}
	if g.player.Gold != 333 {
		t.Fatalf("expected 333 gold, got %d", g.player.Gold)
	}
}

// TestTombOfLordRedMaskBothWays proves the tomb sells the mask to someone
// without one and pays out to someone who already has it.
func TestTombOfLordRedMaskBothWays(t *testing.T) {
	g, _ := newTestGame(t)
	tomb := NewTombOfLordRedMaskEvent()

	g.player.Gold = 275
	labels := choiceLabels(availableChoices(g, tomb))
	if !labels["Offer Gold"] || labels["Don the Mask"] {
		t.Fatalf("expected only the offer without the mask, got %v", labels)
	}

	offer := tomb.Choices[0]
	captureStdout(t, func() {
		for _, action := range offer.Actions {
			action.Apply(g)
		}
	})
	if g.player.Gold != 0 || !core.HasRelic(g.player.Relics, "Red Mask") {
		t.Fatalf("expected all gold traded for the mask, gold %d", g.player.Gold)
	}

	labels = choiceLabels(availableChoices(g, tomb))
	if labels["Offer Gold"] || !labels["Don the Mask"] {
		t.Fatalf("expected only the payout once the mask is worn, got %v", labels)
	}
	captureStdout(t, func() { tomb.Choices[1].Actions[0].Apply(g) })
	if g.player.Gold != 222 {
		t.Fatalf("expected 222 gold for donning the mask, got %d", g.player.Gold)
	}
}

// TestSensoryStoneAddsColorlessCards proves each recollection adds exactly one
// card, and that the deeper ones charge for it.
func TestSensoryStoneAddsColorlessCards(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 60
	stone := NewSensoryStoneEvent()

	before := len(g.player.Deck)
	g.queuedInputs = []uint{1, 1, 1}
	captureStdout(t, func() {
		for _, action := range stone.Choices[2].Actions {
			action.Apply(g)
		}
	})
	if got := len(g.player.Deck) - before; got != 3 {
		t.Fatalf("expected 3 recollections to add 3 cards, got %d", got)
	}
	if g.player.HP != 50 {
		t.Fatalf("expected the deepest recall to cost 10 HP, HP %d", g.player.HP)
	}
}

// Each recollection is a card reward, so the relics that resize card rewards
// resize it, it lists no card twice, and it can be turned down.
// https://slay-the-spire.fandom.com/wiki/Sensory_Stone
func TestSensoryStoneRecollectionIsACardReward(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Question Card", Desc: "Card rewards have 1 additional card to choose from.",
	})
	before := len(g.player.Deck)
	g.queuedInputs = []uint{5} // the Skip row, one past the 4 offers

	out := captureStdout(t, func() { RecallColorlessCards{count: 1}.Apply(g) })

	offered := recalledCards(t, out)
	if len(offered) != sensoryStoneOffers+1 {
		t.Fatalf("expected Question Card to add a 4th offer, got %d: %v", len(offered), offered)
	}
	seen := map[string]bool{}
	for _, name := range offered {
		if seen[name] {
			t.Fatalf("expected a reward to list no card twice, got %v", offered)
		}
		seen[name] = true
	}
	if got := len(g.player.Deck); got != before {
		t.Fatalf("expected the memory to be declinable, deck %d -> %d", before, got)
	}
}

// The Wish's three and the rest of the Special colorless cards are made by a
// card or an event, never offered — a memory cannot surface Fame and Fortune.
func TestSensoryStoneNeverOffersSpecialColorlessCards(t *testing.T) {
	g, catalog := newTestGame(t)
	if _, ok := core.FindCard(catalog.Colorless, "Fame and Fortune"); !ok {
		t.Fatal("precondition: Fame and Fortune is a colorless card in the catalog")
	}
	special := map[string]bool{}
	for _, cd := range catalog.Colorless {
		switch cd.Rarity {
		case core.RarityCommon, core.RarityUncommon, core.RarityRare:
		default:
			special[cd.Name] = true
		}
	}

	for range 200 {
		for _, cd := range g.colorlessCardReward(sensoryStoneOffers) {
			if special[cd.Name] {
				t.Fatalf("expected no Special colorless card on offer, got %s", cd.Name)
			}
		}
		// The same pool feeds every random-colorless effect (Discovery,
		// Magnetism, Toolbox), not just the Stone.
		if card := g.RandomColorlessCard(); card != nil && special[card.Name] {
			t.Fatalf("expected no Special colorless card to be conjured, got %s", card.Name)
		}
	}
}

// recalledCards reads the card names off a recollection's menu.
func recalledCards(t *testing.T, out string) []string {
	t.Helper()
	_, menu, ok := strings.Cut(out, "A memory surfaces. Choose a card to keep:\n")
	if !ok {
		t.Fatalf("expected a recollection menu, got:\n%s", out)
	}
	var names []string
	for _, line := range strings.Split(menu, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasSuffix(line, ". Skip") || line == "" {
			break
		}
		_, rest, ok := strings.Cut(line, ". ")
		if !ok {
			t.Fatalf("expected a numbered offer, got %q", line)
		}
		name, _, ok := strings.Cut(rest, " (")
		if !ok {
			t.Fatalf("expected a named offer, got %q", line)
		}
		names = append(names, name)
	}
	return names
}

// TestSecretPortalSkipsToTheBoss proves the portal sets the flag the act loop
// reads.
func TestSecretPortalSkipsToTheBoss(t *testing.T) {
	g, _ := newTestGame(t)
	portal := NewSecretPortalEvent()

	captureStdout(t, func() { portal.Choices[0].Actions[0].Apply(g) })
	if !g.skipToBoss {
		t.Fatal("expected the portal to send the run to the boss")
	}

	// Leaving does nothing.
	g.skipToBoss = false
	if len(portal.Choices[1].Actions) != 0 {
		t.Fatal("expected leaving the portal to do nothing")
	}
}

// TestNormalityCapsCardsPlayed proves Mind Bloom's curse actually bites: three
// cards a turn while it is in hand, unlimited once it is not.
func TestNormalityCapsCardsPlayed(t *testing.T) {
	g, _ := newTestGame(t)
	normality := core.NewCard(core.CardData{
		Name: "Normality", Type: core.TypeCurse, Unplayable: true,
	}, core.ResolveCardEffect("Normality"))
	g.player.Hand = []*core.Card{normality}

	g.player.CardsPlayedThisTurn = 2
	if g.normalityBlocksPlay() {
		t.Fatal("expected the third card of the turn to still be playable")
	}
	g.player.CardsPlayedThisTurn = 3
	if !g.normalityBlocksPlay() {
		t.Fatal("expected Normality to close the turn down after 3 cards")
	}

	g.player.Hand = nil
	if g.normalityBlocksPlay() {
		t.Fatal("expected the cap to lift once Normality left the hand")
	}
}

// availableChoices filters an event's choices the way runEvent does.
func availableChoices(g *Game, def EventDef) []EventChoice {
	out := make([]EventChoice, 0, len(def.Choices))
	for _, choice := range def.Choices {
		if choice.Prereq == nil || choice.Prereq(g) {
			out = append(out, choice)
		}
	}
	return out
}

func choiceLabels(choices []EventChoice) map[string]bool {
	out := make(map[string]bool, len(choices))
	for _, choice := range choices {
		out[choice.Label] = true
	}
	return out
}

// The Secret Portal is the one event gated on the run clock: 800 seconds of
// play before it will open.
func TestSecretPortalOpensOnlyForASlowRun(t *testing.T) {
	portal := NewSecretPortalEvent()

	g, _ := newTestGame(t)
	if g.runElapsed() != 0 {
		t.Fatalf("expected a game assembled directly to have a stopped clock, got %v", g.runElapsed())
	}
	if portal.CanShow(g) {
		t.Fatal("expected the portal to stay shut for a run that just started")
	}

	// Just short of the gate.
	g.sessionStart = time.Now().Add(-secretPortalDelay + time.Minute)
	if portal.CanShow(g) {
		t.Fatalf("expected the portal to stay shut at %v", g.runElapsed())
	}

	// Past it.
	g.sessionStart = time.Now().Add(-secretPortalDelay - time.Second)
	if !portal.CanShow(g) {
		t.Fatalf("expected the portal to open at %v", g.runElapsed())
	}
}

// The clock counts every sitting, not just the current one: time carried in
// from the save opens the portal on its own.
func TestSecretPortalCountsTimeCarriedFromTheSave(t *testing.T) {
	g, _ := newTestGame(t)
	g.carriedSeconds = int(secretPortalDelay.Seconds())

	if !NewSecretPortalEvent().CanShow(g) {
		t.Fatalf("expected carried time to count toward the gate, elapsed %v", g.runElapsed())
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

	// 12.5% of 80 Max HP is 10, not the 9 a flat 12% would take.
	if got := g.player.HP; got != 70 {
		t.Fatalf("expected Winding Halls Embrace Madness to reduce HP to 70, got %d", got)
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
