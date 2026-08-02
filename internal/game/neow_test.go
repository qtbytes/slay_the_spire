package game

import (
	"os"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// neowOfferLabels renders the offer as the player reads it.
func neowOfferLabels(offers []neowOffer) []string {
	labels := make([]string, 0, len(offers))
	for _, o := range offers {
		labels = append(labels, o.String())
	}
	return labels
}

// The shortlist: a run whose predecessor never reached the Exordium's boss is
// given two blessings and no bargain.
func TestNeow_ShortlistIsMaxHPOrTheLament(t *testing.T) {
	g, _ := newTestGame(t)
	g.neowStandard = false

	labels := neowOfferLabels(g.neowOffers())
	want := []string{
		"Gain 8 Max HP.",
		"Gain Neow's Lament. Enemies in your next 3 combats have 1 HP.",
	}
	if len(labels) != len(want) {
		t.Fatalf("expected 2 blessings on the shortlist, got %d: %v", len(labels), labels)
	}
	for i := range want {
		if labels[i] != want[i] {
			t.Fatalf("row %d: expected %q, got %q", i+1, want[i], labels[i])
		}
	}
}

// The Max HP figure is the class's own — 8 for the Ironclad — rather than a
// share of Max HP, which is what it used to be.
func TestNeow_MaxHPBlessingIsTheClassFigure(t *testing.T) {
	g, _ := newTestGame(t)
	g.neowStandard = false
	g.queuedInputs = []uint{1}

	captureStdout(t, func() { g.runNeow() })

	if got := g.player.MAX_HP; got != 88 {
		t.Fatalf("expected 80 + 8 Max HP, got %d", got)
	}
	if got := ironcladCharacter.NeowMaxHP; got != 8 {
		t.Fatalf("expected the Ironclad's blessing to be 8, got %d", got)
	}
}

// The standard offer is four rows, and the last of them is always the swap.
func TestNeow_StandardOffersFourWithTheBossSwapLast(t *testing.T) {
	for seed := range uint64(40) {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.neowStandard = true

		labels := neowOfferLabels(g.neowOffers())
		if len(labels) != 4 {
			t.Fatalf("seed %d: expected 4 blessings, got %d: %v", seed, len(labels), labels)
		}
		if labels[3] != "Replace your starter relic with a random Boss relic." {
			t.Fatalf("seed %d: expected the boss swap last, got %q", seed, labels[3])
		}
	}
}

// Each of the first two rows is rolled from its own list: the first is always
// something done to the deck or a card put into it, the second always a plain
// upside with no price attached.
func TestNeow_TheFirstTwoRowsComeFromTheirOwnLists(t *testing.T) {
	cardBlessings := map[string]bool{
		"Remove a card from your deck.":                true,
		"Transform a card in your deck.":               true,
		"Upgrade a card in your deck.":                 true,
		"Choose 1 of 3 cards to add to your deck.":     true,
		"Choose an Uncommon Colorless card to obtain.": true,
		"Obtain a random Rare card.":                   true,
	}
	gifts := map[string]bool{
		"Gain 8 Max HP.": true,
		"Gain Neow's Lament. Enemies in your next 3 combats have 1 HP.": true,
		"Obtain a random common relic.":                                 true,
		"Gain 100 gold.":                                                true,
		"Obtain 3 random potions.":                                      true,
	}

	seenCards, seenGifts := map[string]bool{}, map[string]bool{}
	for seed := range uint64(120) {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.neowStandard = true

		labels := neowOfferLabels(g.neowOffers())
		if !cardBlessings[labels[0]] {
			t.Fatalf("seed %d: %q is not a card blessing", seed, labels[0])
		}
		if !gifts[labels[1]] {
			t.Fatalf("seed %d: %q is not a plain blessing", seed, labels[1])
		}
		seenCards[labels[0]] = true
		seenGifts[labels[1]] = true
	}
	// Every option of both lists should turn up over that many rolls; a list that
	// can only ever offer some of itself is the bug this catches.
	if len(seenCards) != len(cardBlessings) {
		t.Fatalf("expected all %d card blessings to be reachable, saw %d", len(cardBlessings), len(seenCards))
	}
	if len(seenGifts) != len(gifts) {
		t.Fatalf("expected all %d plain blessings to be reachable, saw %d", len(gifts), len(seenGifts))
	}
}

// The bargain is always a price and a prize, and never one of the three pairs
// that would cancel out: a Curse does not buy two removals, gold given up does
// not buy gold, and Max HP given up does not buy Max HP.
func TestNeow_TheBargainNeverPairsAPriceWithItsOwnUndoing(t *testing.T) {
	prices := []string{
		"Lose 8 Max HP.",
		"Lose 24 HP.",
		"Lose all your Gold.",
	}
	isPrice := func(label string) bool {
		if strings.HasPrefix(label, "Become Cursed: ") {
			return true
		}
		for _, p := range prices {
			if label == p {
				return true
			}
		}
		return false
	}

	seenPrices := map[string]bool{}
	for seed := range uint64(200) {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.neowStandard = true

		bargain := g.neowOffers()[2]
		if len(bargain.actions) < 2 {
			t.Fatalf("seed %d: expected a price and a prize, got %q", seed, bargain)
		}
		price := bargain.actions[0].String()
		prize := neowOffer{actions: bargain.actions[1:]}.String()
		if !isPrice(price) {
			t.Fatalf("seed %d: %q is not one of Neow's prices", seed, price)
		}
		seenPrices[price] = true

		switch {
		case strings.HasPrefix(price, "Become Cursed: ") && strings.Contains(prize, "Remove"):
			t.Fatalf("seed %d: a Curse must not buy removals — %q", seed, bargain)
		case price == "Lose all your Gold." && strings.Contains(prize, "gold"):
			t.Fatalf("seed %d: lost gold must not buy gold — %q", seed, bargain)
		case price == "Lose 8 Max HP." && strings.Contains(prize, "Max HP"):
			t.Fatalf("seed %d: lost Max HP must not buy Max HP — %q", seed, bargain)
		}
	}
	if len(seenPrices) < 4 {
		t.Fatalf("expected all four prices to turn up, saw %v", seenPrices)
	}
}

// The curse a bargain deals is one of the ten anything may deal, never one of
// the four that belong to something — two of which cannot be removed at all.
func TestNeow_TheCurseIsNeverAnUnremovableOne(t *testing.T) {
	g, _ := newTestGame(t)
	special := map[string]bool{
		"Ascender's Bane": true, "Curse of the Bell": true,
		"Necronomicurse": true, "Pride": true,
	}

	pool := g.randomCursePool()
	if len(pool) != 10 {
		t.Fatalf("expected the ten dealable curses, got %d", len(pool))
	}
	for _, c := range pool {
		if special[c.Name] {
			t.Fatalf("%s belongs to what deals it and must not be rolled", c.Name)
		}
	}

	for range 200 {
		if name := g.randomCurseName(); special[name] {
			t.Fatalf("rolled %s", name)
		}
	}
}

// "Take X damage" is three for every ten HP the player has, rounded down — 24
// off a full Ironclad, and it reads off current HP rather than Max.
func TestNeow_DamagePriceIsThreePerTenCurrentHP(t *testing.T) {
	g, _ := newTestGame(t)
	if got := neowDamage(g.player); got != 24 {
		t.Fatalf("expected 24 damage at 80 HP, got %d", got)
	}
	g.player.HP = 39
	if got := neowDamage(g.player); got != 9 {
		t.Fatalf("expected 9 damage at 39 HP, got %d", got)
	}
	g.player.HP = 9
	if got := neowDamage(g.player); got != 0 {
		t.Fatalf("expected nothing at 9 HP, got %d", got)
	}
}

// The bargain's larger Max HP gain is twice the plain blessing's.
func TestNeow_TheBargainsMaxHPIsDoubleTheBlessings(t *testing.T) {
	g, _ := newTestGame(t)
	found := ""
	for _, prize := range g.neowPrizes(priceDamage) {
		if strings.Contains(prize.String(), "Max HP") {
			found = prize.String()
		}
	}
	if found != "Gain 16 Max HP." {
		t.Fatalf("expected the bargain to offer 16 Max HP, got %q", found)
	}
}

// Lose all your Gold takes the purse to nothing, whatever is in it.
func TestNeow_LoseAllGoldEmptiesThePurse(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99

	out := captureStdout(t, func() { neowLoseAllGold{}.Apply(g) })

	if g.player.Gold != 0 {
		t.Fatalf("expected an empty purse, got %d", g.player.Gold)
	}
	if !strings.Contains(out, "Lost 99 gold.") {
		t.Fatalf("expected the loss to be reported, got:\n%s", out)
	}
}

// The purse is filled before Neow is asked. A gold blessing used to be paid out
// and then overwritten by the run's starting 99 a moment later.
func TestNeow_GoldIsInThePurseBeforeSheAsks(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{1}

	captureStdout(t, func() { g.openRun() })

	if got := g.player.Gold; got != startingGold {
		t.Fatalf("expected the run to open with %d gold, got %d", startingGold, got)
	}
}

// The two-card prizes ask twice and take two cards.
func TestNeow_RemoveTwoCardsAsksTwice(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Deck)
	g.queuedInputs = []uint{1, 1}

	out := captureStdout(t, func() { RemoveChosenDeckCard{count: 2}.Apply(g) })

	if got := len(g.player.Deck); got != before-2 {
		t.Fatalf("expected 2 cards gone, deck %d -> %d", before, got)
	}
	if got := strings.Count(out, "Choose a card to remove:"); got != 2 {
		t.Fatalf("expected 2 prompts, got %d:\n%s", got, out)
	}
	if label := (RemoveChosenDeckCard{count: 2}).String(); label != "Remove 2 cards from your deck." {
		t.Fatalf("unexpected label %q", label)
	}
}

// The mark that decides the offer outlives the run that set it, and describes
// the run before this one: taken once, it is gone for the run after.
func TestNeow_TheBossMarkOutlivesOneRunOnly(t *testing.T) {
	chdirTemp(t)
	g, _ := newTestGame(t)
	g.testNoInput = false // this game writes files, as a played one does
	g.act = 1

	if g.takeLastRunsBossMark() {
		t.Fatal("expected a first run to get the shortlist")
	}

	g.markReachedFirstBoss()
	if !g.takeLastRunsBossMark() {
		t.Fatal("expected the run that reached the boss to earn the next one four blessings")
	}
	// Taking it cleared it: a run that quits early leaves the shortlist behind.
	if g.takeLastRunsBossMark() {
		t.Fatal("expected the mark to be spent by the run that read it")
	}
}

// Only the Exordium's boss counts. Reaching a later act's is reaching past the
// one the mark is about, and the mark was already set on the way there.
func TestNeow_OnlyTheExordiumsBossSetsTheMark(t *testing.T) {
	chdirTemp(t)
	g, _ := newTestGame(t)
	g.testNoInput = false
	g.act = 3

	g.markReachedFirstBoss()

	if g.takeLastRunsBossMark() {
		t.Fatal("expected Act 3's boss not to write the mark")
	}
}

// A headless game neither reads nor writes the profile: tests must not depend on
// the player's files, nor leave anything behind in them.
func TestNeow_HeadlessGamesLeaveTheProfileAlone(t *testing.T) {
	chdirTemp(t)
	g, _ := newTestGame(t)
	g.act = 1

	g.markReachedFirstBoss()

	if _, err := os.Stat(profilePath()); err == nil {
		t.Fatal("expected no profile written by a headless game")
	}
	if g.takeLastRunsBossMark() {
		t.Fatal("expected a headless game to read nothing")
	}
}
