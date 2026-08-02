package game

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The shrines every act's pool draws from (event_shrines.go).

// deckContains reports whether the deck holds a card by that name.
func deckContains(deck []*core.Card, name string) bool {
	return slices.ContainsFunc(deck, func(c *core.Card) bool { return c != nil && c.Name == name })
}

func TestGoldenShrinePrayChoiceGainsGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99

	choice := NewGoldenShrineEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 199 {
		t.Fatalf("expected Golden Shrine Pray to raise gold to 199, got %d", got)
	}
}

func TestGoldenShrineDesecrateAddsRegretAndGold(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	beforeDeck := len(g.player.Deck)

	choice := NewGoldenShrineEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 374 {
		t.Fatalf("expected Golden Shrine Desecrate to raise gold to 374, got %d", got)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Golden Shrine Desecrate to add Regret, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Regret").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected Golden Shrine Desecrate to add %q", want)
	}
}

func TestPurifierRemovesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewPurifierEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != 1 {
		t.Fatalf("expected Purifier to remove one card, got deck size %d", got)
	}
	if got := g.player.Deck[0].Name; got != "Strike" {
		t.Fatalf("expected Purifier to remove Bash and leave Strike, got %q", got)
	}
}

func TestTransmogrifierTransformsChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewTransmogrifierEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != 2 {
		t.Fatalf("expected Transmogrifier to keep deck size 2, got %d", got)
	}
	// Bash (chosen) is removed and the new card is appended at the end; the
	// unchosen Strike shifts to the front.
	if got := g.player.Deck[0].Name; got != "Strike" {
		t.Fatalf("expected unchosen Strike to shift to the front, got %q", got)
	}
	if got := g.player.Deck[1].Name; got == "Bash" {
		t.Fatalf("expected Bash to be transformed into a different card, got %q", got)
	}
}

func TestUpgradeShrineUpgradesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewUpgradeShrineEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if !g.player.Deck[0].Upgraded {
		t.Fatal("expected Upgrade Shrine to upgrade chosen Bash")
	}
	if g.player.Deck[1].Upgraded {
		t.Fatal("expected Upgrade Shrine to leave unchosen Strike unupgraded")
	}
}

func TestLabFindSomePotionsAddsThreePotions(t *testing.T) {
	g, _ := newTestGame(t)

	choice := NewLabEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.CurrentPotions()); got != 3 {
		t.Fatalf("expected Lab to add 3 potions, got %d", got)
	}
	for _, potion := range g.CurrentPotions() {
		if potion.Name == "" {
			t.Fatal("expected Lab to add only named potions")
		}
	}
}

// The three potions are a reward screen, not a delivery: they are listed, taken
// one at a time, and whatever is left when you leave stays on the shelf.
func TestLab_PotionsAreOfferedAndCanBeLeft(t *testing.T) {
	g, _ := newTestGame(t)
	g.testNoInput = false // so the queued rows are what answers the screen
	g.player.Potions = nil
	// Claim the first, then leave the other two.
	g.queuedInputs = []uint{1, 3}

	out := captureStdout(t, func() { LabPotionShelf{count: 3}.Apply(g) })

	if got := len(g.CurrentPotions()); got != 1 {
		t.Fatalf("expected only the claimed potion on the belt, got %d", got)
	}
	if !strings.Contains(out, "The Lab's shelves hold:") {
		t.Fatalf("expected the shelf to be listed, got:\n%s", out)
	}
	if !strings.Contains(out, "Leave") {
		t.Fatalf("expected a way off the screen, got:\n%s", out)
	}
	if !strings.Contains(out, "You leave the rest of the potions behind.") {
		t.Fatalf("expected leaving to be reported, got:\n%s", out)
	}
}

// A full belt is a reason to leave a potion on the shelf, not a prompt to throw
// one away: the screen is left with everything still on it and nothing is
// discarded.
func TestLab_FullBeltCanWalkAwayWithoutDiscarding(t *testing.T) {
	g, _ := newTestGame(t)
	g.testNoInput = false
	held := []core.Potion{{Name: "Fire Potion"}, {Name: "Block Potion"}, {Name: "Fear Potion"}}
	g.player.Potions = append([]core.Potion(nil), held...)
	g.queuedInputs = []uint{4} // Leave, straight away

	out := captureStdout(t, func() { LabPotionShelf{count: 3}.Apply(g) })

	if got := len(g.CurrentPotions()); got != len(held) {
		t.Fatalf("expected the belt untouched, %d potions on it", got)
	}
	for i, potion := range g.CurrentPotions() {
		if potion.Name != held[i].Name {
			t.Fatalf("expected %s still held, got %s", held[i].Name, potion.Name)
		}
	}
	if strings.Contains(out, "Discard a potion") {
		t.Fatalf("expected no swap prompt for a screen that was left, got:\n%s", out)
	}
}

// Claiming with a full belt still offers the swap, and backing out of it puts
// the potion back on the shelf rather than giving it up: the screen is still
// holding all three.
func TestLab_BackingOutOfTheSwapKeepsThePotionOnTheShelf(t *testing.T) {
	g, _ := newTestGame(t)
	g.testNoInput = false
	g.player.Potions = []core.Potion{{Name: "Fire Potion"}, {Name: "Block Potion"}, {Name: "Fear Potion"}}
	g.queuedInputs = []uint{1}                   // claim the first potion
	g.queuedKeys = []byte{keyEsc, '4', '4', '4'} // back out of the swap, then leave

	out := captureStdout(t, func() { LabPotionShelf{count: 3}.Apply(g) })

	if got := len(g.CurrentPotions()); got != 3 {
		t.Fatalf("expected the belt unchanged, %d potions on it", got)
	}
	// Three rows and a Leave, twice: the potion backed out of is still listed.
	if got := strings.Count(out, "    4. Leave"); got != 2 {
		t.Fatalf("expected the shelf to still hold all three, got:\n%s", out)
	}
}

func TestWomanInBlueRequiresAtLeast50Gold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 49

	event := NewWomanInBlueEvent()
	if event.CanShow == nil {
		t.Fatal("expected The Woman in Blue to define a prerequisite")
	}
	if event.CanShow(g) {
		t.Fatal("expected The Woman in Blue to be unavailable below 50 gold")
	}

	g.player.Gold = 50
	if !event.CanShow(g) {
		t.Fatal("expected The Woman in Blue to be available at 50 gold")
	}
}

func TestWomanInBlueBuyOnePotionCosts20GoldAndAddsOnePotion(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.queuedInputs = []uint{1}

	choice := NewWomanInBlueEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 79 {
		t.Fatalf("expected Buy 1 Potion to reduce gold to 79, got %d", got)
	}
	if got := len(g.CurrentPotions()); got != 1 {
		t.Fatalf("expected Buy 1 Potion to add 1 potion, got %d", got)
	}
}

func TestWomanInBlueBuyTwoPotionsCosts30GoldAndAddsTwoPotions(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.queuedInputs = []uint{1, 1}

	choice := NewWomanInBlueEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 69 {
		t.Fatalf("expected Buy 2 Potions to reduce gold to 69, got %d", got)
	}
	if got := len(g.CurrentPotions()); got != 2 {
		t.Fatalf("expected Buy 2 Potions to add 2 potions, got %d", got)
	}
}

func TestWomanInBlueBuyThreePotionsCosts40GoldAndAddsThreePotions(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.queuedInputs = []uint{1, 1, 1}

	choice := NewWomanInBlueEvent().Choices[2]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 59 {
		t.Fatalf("expected Buy 3 Potions to reduce gold to 59, got %d", got)
	}
	if got := len(g.CurrentPotions()); got != 3 {
		t.Fatalf("expected Buy 3 Potions to add 3 potions, got %d", got)
	}
}

func TestWeMeetAgainGivePotionRemovesPotionAndAddsRelic(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{
		{Name: "Attack Potion"},
		{Name: "Block Potion"},
	}
	beforeRelics := len(g.player.Relics)
	g.queuedInputs = []uint{2}

	choice := NewWeMeetAgainEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.CurrentPotions()); got != 1 {
		t.Fatalf("expected Give Potion to remove one potion, got %d", got)
	}
	if got := g.CurrentPotions()[0].Name; got != "Attack Potion" {
		t.Fatalf("expected Give Potion to remove the chosen Block Potion, got remaining %q", got)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Give Potion to add one relic, got %d -> %d", beforeRelics, got)
	}
}

func TestWeMeetAgainGiveGoldLosesGoldWithinRangeAndAddsRelic(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 120
	beforeRelics := len(g.player.Relics)

	choice := NewWeMeetAgainEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	lost := 120 - g.player.Gold
	if lost < 50 || lost > 120 {
		t.Fatalf("expected Give Gold to lose 50-120 gold, lost %d", lost)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Give Gold to add one relic, got %d -> %d", beforeRelics, got)
	}
}

// The card is the player's to choose — "lose a chosen card" — and the choice is
// offered over what the stranger will take: not a Basic, not a Curse, and not
// one the deck cannot part with. It used to take one at random, so the only
// decision was whether to pay in cards at all.
func TestWeMeetAgainGiveCard_LetsThePlayerChooseWhatToGive(t *testing.T) {
	g, catalog := newTestGame(t)
	strike := mustIroncladCard(t, catalog, "Strike") // Basic
	regret := mustCurseCard(t, catalog, "Regret")    // Curse
	bottled := mustIroncladCard(t, catalog, "Bash")  // held in a bottle
	bottled.Bottled = true
	inflame := mustIroncladCard(t, catalog, "Inflame") // and the one on offer
	cleave := mustIroncladCard(t, catalog, "Cleave")   // and this one
	g.player.Deck = []*core.Card{strike, regret, bottled, inflame, cleave}
	beforeRelics := len(g.player.Relics)
	g.queuedInputs = []uint{2} // the second card offered, which is Cleave

	choice := NewWeMeetAgainEvent().Choices[2]
	out := captureStdout(t, func() {
		for _, action := range choice.Actions {
			action.Apply(g)
		}
	})

	for _, unoffered := range []string{"Strike", "Regret", "Bash"} {
		if strings.Contains(out, unoffered) {
			t.Fatalf("expected %s not to be on offer, got:\n%s", unoffered, out)
		}
	}
	if got := len(g.player.Deck); got != 4 {
		t.Fatalf("expected one card given away, deck is %d:\n%s", got, out)
	}
	if slices.ContainsFunc(g.player.Deck, func(c *core.Card) bool { return c.Name == "Cleave" }) {
		t.Fatalf("expected the chosen card to be the one that left, got:\n%s", out)
	}
	if !slices.ContainsFunc(g.player.Deck, func(c *core.Card) bool { return c.Name == "Inflame" }) {
		t.Fatal("expected the card that was not chosen to stay")
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Give Card to pay a relic, got %d -> %d", beforeRelics, got)
	}
}

// A deck with nothing the stranger will take is not asked for a card: the option
// is not on the menu at all.
func TestWeMeetAgainGiveCard_IsNotOfferedWithNothingToGive(t *testing.T) {
	g, catalog := newTestGame(t)
	bottled := mustIroncladCard(t, catalog, "Bash")
	bottled.Bottled = true
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustCurseCard(t, catalog, "Regret"),
		bottled,
	}

	for _, c := range g.player.Deck {
		if meetingCardOffer(c) {
			t.Fatalf("expected %s to be off the table", c.Name)
		}
	}
	// And the one card that is takeable puts the option back.
	g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Inflame"))
	if !slices.ContainsFunc(g.player.Deck, meetingCardOffer) {
		t.Fatal("expected a plain card to be takeable")
	}
}

func TestWeMeetAgainAttackDoesNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	g.player.Potions = []core.Potion{{Name: "Attack Potion"}}
	bash := mustIroncladCard(t, catalog, "Bash")
	g.player.Deck = []*core.Card{bash}
	beforeRelics := len(g.player.Relics)
	beforeGold := g.player.Gold
	beforePotions := len(g.player.Potions)
	beforeDeck := len(g.player.Deck)

	choice := NewWeMeetAgainEvent().Choices[3]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if g.player.Gold != beforeGold {
		t.Fatalf("expected Attack to leave gold unchanged at %d, got %d", beforeGold, g.player.Gold)
	}
	if len(g.player.Potions) != beforePotions {
		t.Fatalf("expected Attack to leave potions unchanged at %d, got %d", beforePotions, len(g.player.Potions))
	}
	if len(g.player.Deck) != beforeDeck {
		t.Fatalf("expected Attack to leave deck size unchanged at %d, got %d", beforeDeck, len(g.player.Deck))
	}
	if len(g.player.Relics) != beforeRelics {
		t.Fatalf("expected Attack to leave relic count unchanged at %d, got %d", beforeRelics, len(g.player.Relics))
	}
}

func TestFaceTraderTouchLosesHPAndGainsGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.player.HP = 80
	g.player.MAX_HP = 80

	choice := NewFaceTraderEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 174 {
		t.Fatalf("expected Face Trader Touch to raise gold to 174, got %d", got)
	}
	if got := g.player.HP; got != 72 {
		t.Fatalf("expected Face Trader Touch to reduce HP to 72, got %d", got)
	}
}

func TestFaceTraderTradeAddsOneFaceRelic(t *testing.T) {
	g, _ := newTestGame(t)
	beforeRelics := len(g.player.Relics)

	choice := NewFaceTraderEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Face Trader Trade to add one relic, got %d -> %d", beforeRelics, got)
	}

	gotName := g.player.Relics[len(g.player.Relics)-1].Name
	valid := map[string]bool{
		"Cultist Headpiece":    true,
		"Face of Cleric":       true,
		"Gremlin Visage":       true,
		"N'Loth's Hungry Face": true,
		"Ssserpent Head":       true,
	}
	if !valid[gotName] {
		t.Fatalf("expected Face Trader Trade to grant a face relic, got %q", gotName)
	}
}

func TestOminousForgeRummageAddsPainAndWarpedTongs(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)
	beforeRelics := len(g.player.Relics)

	choice := NewOminousForgeEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Ominous Forge Rummage to add Pain, got deck size %d -> %d", beforeDeck, got)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Ominous Forge Rummage to add Warped Tongs, got relic count %d -> %d", beforeRelics, got)
	}

	wantCurse := mustCurseCard(t, catalog, "Pain").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != wantCurse {
		t.Fatalf("expected Ominous Forge Rummage to add %q, got %q", wantCurse, got)
	}
	if got := g.player.Relics[len(g.player.Relics)-1].Name; got != "Warped Tongs" {
		t.Fatalf("expected Ominous Forge Rummage to add Warped Tongs, got %q", got)
	}
}

func TestOminousForgeForgeUpgradesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewOminousForgeEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if g.player.Deck[0].Upgraded {
		t.Fatal("expected Ominous Forge Forge to leave unchosen Bash unupgraded")
	}
	if !g.player.Deck[1].Upgraded {
		t.Fatal("expected Ominous Forge Forge to upgrade chosen Strike")
	}
}

// A save that has never met the note finds Iron Wave in it.
func TestNoteForYourself_AFreshNoteHoldsIronWave(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Deck)
	g.queuedInputs = []uint{1} // leave the first card of the deck with it

	captureStdout(t, func() { noteExchange{}.Apply(g) })

	if len(g.player.Deck) != before {
		t.Fatalf("expected one card in and one out, deck %d -> %d", before, len(g.player.Deck))
	}
	if !deckContains(g.player.Deck, "Iron Wave") {
		t.Fatalf("expected Iron Wave taken from the note, deck holds %d cards", len(g.player.Deck))
	}
}

// What you leave is what the note holds next: the half of the exchange the event
// is named for, which it used to do nothing about.
func TestNoteForYourself_HoldsTheCardYouLeave(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.queuedInputs = []uint{1} // leave the Bash

	out := captureStdout(t, func() { noteExchange{}.Apply(g) })

	if got := g.storedNoteCard(); got != "Bash" {
		t.Fatalf("expected the note to be holding Bash, got %q", got)
	}
	if !strings.Contains(out, "The note will be holding Bash.") {
		t.Fatalf("expected the exchange to say what was left, got:\n%s", out)
	}
	// And it gives that card back the next time it is found.
	g.queuedInputs = []uint{1}
	captureStdout(t, func() { noteExchange{}.Apply(g) })
	if !deckContains(g.player.Deck, "Bash") {
		t.Fatalf("expected the note to hand Bash back, deck holds %d cards", len(g.player.Deck))
	}
}

// The choice names the card the note is holding — which card it is is the whole
// of the decision.
func TestNoteForYourself_ChoiceNamesTheStoredCard(t *testing.T) {
	g, _ := newTestGame(t)
	choice := NewNoteForYourselfEvent().Choices[0]

	if got := g.eventChoiceLine(choice); !strings.Contains(got, "Obtain Iron Wave") {
		t.Fatalf("expected the fresh note's card named, got %q", got)
	}
	// The card's text is shown under the choice, as every other card-granting
	// choice shows what it would add.
	lines := g.grantedCardLines(choice)
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "Iron Wave") {
		t.Fatalf("expected Iron Wave described under the choice, got %v", lines)
	}

	g.storeNoteCard("Bash")
	if got := g.eventChoiceLine(choice); !strings.Contains(got, "Obtain Bash") {
		t.Fatalf("expected the stored card named, got %q", got)
	}
}

// Nothing that may be left behind — a deck of unremovable cards — leaves the
// note holding what it had.
func TestNoteForYourself_KeepsItsCardWhenNothingCanBeLeft(t *testing.T) {
	g, _ := newTestGame(t)
	bane := core.NewCard(g.curseCardData("Ascender's Bane"), core.ResolveCardEffect("Ascender's Bane"))
	g.player.Deck = []*core.Card{bane}
	g.noteCard = "Bash"

	captureStdout(t, func() { noteExchange{}.Apply(g) })

	if got := g.storedNoteCard(); got != "Bash" {
		t.Fatalf("expected the note to keep Bash, got %q", got)
	}
}

// The note outlives the run that wrote it: it is in the profile beside the
// autosave, not in the autosave, which is deleted when a run ends.
func TestNoteForYourself_SurvivesTheRunThatLeftIt(t *testing.T) {
	chdirTemp(t)
	first, catalog := newTestGame(t)
	first.testNoInput = false // a played run writes files
	first.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	first.queuedInputs = []uint{1}

	captureStdout(t, func() { noteExchange{}.Apply(first) })

	next, _ := newTestGame(t)
	next.testNoInput = false
	if got := next.storedNoteCard(); got != "Bash" {
		t.Fatalf("expected a later run to find Bash in the note, got %q", got)
	}

	// Neow reads the same file. Clearing her mark as a run opens must not take
	// the note with it.
	next.takeLastRunsBossMark()
	if got := next.storedNoteCard(); got != "Bash" {
		t.Fatalf("expected the note to survive the run opening, got %q", got)
	}
}

// A headless game leaves the player's profile alone, note included.
func TestNoteForYourself_HeadlessGamesWriteNoProfile(t *testing.T) {
	chdirTemp(t)
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.queuedInputs = []uint{1}

	captureStdout(t, func() { noteExchange{}.Apply(g) })

	if _, err := os.Stat(profilePath()); err == nil {
		t.Fatal("expected no profile written by a headless game")
	}
	// It still remembers within the run, so a test can exercise the exchange.
	if got := g.storedNoteCard(); got != "Bash" {
		t.Fatalf("expected the in-memory note to hold Bash, got %q", got)
	}
}

func TestBonfireSpirits_CurseYieldsRelic_BasicYieldsNothing(t *testing.T) {
	g, catalog := newTestGame(t)

	// Offering a Curse grants Spirit Poop.
	g.player.Deck = []*core.Card{core.MakeInjury()}
	g.queuedInputs = []uint{1}
	bonfireOffer{}.Apply(g)
	if !core.HasRelic(g.player.Relics, "Spirit Poop") {
		t.Fatal("expected offering a Curse to grant Spirit Poop")
	}

	// Offering a Basic card (Strike) heals nothing.
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.player.MAX_HP, g.player.HP = 80, 40
	g.queuedInputs = []uint{1}
	bonfireOffer{}.Apply(g)
	if g.player.HP != 40 {
		t.Fatalf("expected offering a Basic card to heal nothing, HP changed to %d", g.player.HP)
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

// The wheel's riches keep pace with the act it is spun in: 100 in the Exordium,
// 200 in the City, 300 in the Beyond.
func TestWheelOfChange_GoldScalesWithTheAct(t *testing.T) {
	g, _ := newTestGame(t)
	for act, want := range map[int]int{1: 100, 2: 200, 3: 300} {
		g.act = act
		if got := wheelOfChangeGold(g); got != want {
			t.Fatalf("expected %d gold in act %d, got %d", want, act, got)
		}
	}
}
