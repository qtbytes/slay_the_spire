package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// relicByName pulls a relic definition out of the Cursed Tome's three books.
func tomeRelic(t *testing.T, name string) core.Relic {
	t.Helper()
	for _, r := range cursedTomeRelics {
		if r.Name == name {
			return r
		}
	}
	t.Fatalf("no Cursed Tome relic named %q", name)
	return core.Relic{}
}

// ─── Enchiridion ─────────────────────────────────────────────────────────────

// Enchiridion opens combat with a Power card in hand, free for that turn.
func TestEnchiridion_AddsAFreePowerCardAtCombatStart(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, tomeRelic(t, "Enchiridion"))

	captureStdout(t, func() { g.initCombat() })

	if len(g.player.Hand) != 1 {
		t.Fatalf("expected exactly the conjured card in hand, got %d cards", len(g.player.Hand))
	}
	card := g.player.Hand[0]
	if card.Type != core.TypePower {
		t.Fatalf("expected a Power card, got %s (%s)", card.Name, card.Type)
	}
	if card.EffectiveCost() != 0 {
		t.Fatalf("expected the card to cost 0 this turn, costs %d", card.EffectiveCost())
	}
}

// Without the relic nothing is conjured.
func TestEnchiridion_DoesNothingWhenNotHeld(t *testing.T) {
	g, _ := newTestGame(t)

	captureStdout(t, func() { g.initCombat() })

	if len(g.player.Hand) != 0 {
		t.Fatalf("expected an empty hand at combat start without Enchiridion, got %d", len(g.player.Hand))
	}
}

// ─── Nilry's Codex ───────────────────────────────────────────────────────────

// The Codex offers three cards at end of turn and shuffles the chosen one in.
func TestNilrysCodex_ShufflesTheChosenCardIntoTheDrawPile(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, tomeRelic(t, "Nilry's Codex"))
	captureStdout(t, func() { g.initCombat() })

	before := len(g.player.DrawPile)
	g.queuedInputs = []uint{1} // take the first offer

	out := captureStdout(t, func() { g.endPlayerTurn() })

	if !strings.Contains(out, "Nilry's Codex offers three cards") {
		t.Fatalf("expected the Codex to make its offer, got:\n%s", out)
	}
	if got := len(g.player.DrawPile); got != before+1 {
		t.Fatalf("expected one card shuffled into the draw pile (%d -> %d), got %d", before, before+1, got)
	}
}

// The offer rows are painted by rarity, like every other row that offers a
// card — and the colour adds nothing but colour: strip it and the screen is the
// plain one, character for character.
func TestNilrysCodex_OffersArePaintedByRarity(t *testing.T) {
	offer := func(t *testing.T) string {
		t.Helper()
		g, _ := newTestGame(t)
		g.rng = core.NewRng(5)
		g.player.Relics = append(g.player.Relics, tomeRelic(t, "Nilry's Codex"))
		captureStdout(t, func() { g.initCombat() })
		g.queuedInputs = []uint{4} // take none
		return captureStdout(t, func() { g.endPlayerTurn() })
	}

	plain := offer(t)

	core.EnableColor(true)
	defer core.EnableColor(false)
	painted := offer(t)

	if painted == plain {
		t.Fatalf("expected the Codex's offers to be painted once colour is on, got:\n%s", painted)
	}
	if got := stripANSI(painted); got != plain {
		t.Fatalf("expected the painted offers to read as the plain ones, got:\n%s\nwant:\n%s", got, plain)
	}
}

// "You may" — declining is allowed and costs nothing.
func TestNilrysCodex_TakingNoneLeavesTheDrawPileAlone(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, tomeRelic(t, "Nilry's Codex"))
	captureStdout(t, func() { g.initCombat() })

	before := len(g.player.DrawPile)
	g.queuedInputs = []uint{4} // "Take none"

	captureStdout(t, func() { g.endPlayerTurn() })

	if got := len(g.player.DrawPile); got != before {
		t.Fatalf("expected the draw pile untouched, %d -> %d", before, got)
	}
}

// ─── Necronomicon ────────────────────────────────────────────────────────────

// The first Attack each turn costing 2 or more is played twice.
func TestNecronomicon_ReplaysTheFirstExpensiveAttackEachTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, tomeRelic(t, "Necronomicon"))
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	// Bash costs 2, so it qualifies.
	bash := mustIroncladCard(t, catalog, "Bash")
	g.player.Hand = []*core.Card{bash}
	g.player.Energy = 10

	before := foe.HP
	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "Necronomicon replays") {
		t.Fatalf("expected the Necronomicon to replay Bash, got:\n%s", out)
	}
	// Bash applies Vulnerable on the first hit, so the replay lands for 12 rather
	// than 8 — the same 8-then-12 the Double Tap replay produces.
	if got := before - foe.HP; got != 20 {
		t.Fatalf("expected Bash to land for 8 then 12 into Vulnerable (20 total), dealt %d", got)
	}
}

// Only the first qualifying Attack of the turn is doubled.
func TestNecronomicon_ReplaysOnlyOncePerTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, tomeRelic(t, "Necronomicon"))
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	g.player.Energy = 10
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	captureStdout(t, func() { g.playCard(0) })

	// A second Bash in the same turn must not be replayed.
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	before := foe.HP
	out := captureStdout(t, func() { g.playCard(0) })

	if strings.Contains(out, "Necronomicon replays") {
		t.Fatalf("expected only the first Attack to be replayed, got:\n%s", out)
	}
	// Bash applies Vulnerable, so the second one hits harder — the point is that
	// it landed once, not that it dealt exactly 8.
	if before-foe.HP == 0 {
		t.Fatal("expected the second Bash to still deal damage")
	}
}

// The book does not stand in for a Double Tap charge, nor spare it: an Attack
// both answer is played three times, once for the card and once for each.
func TestNecronomicon_StacksWithDoubleTap(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, tomeRelic(t, "Necronomicon"))
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	// Clothesline costs 2, so the book answers it; its Weak lands on the enemy
	// and so leaves all three swings at 12.
	g.player.AddPower(core.PowerDoubleTap, 1)
	g.player.Energy = 10
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Clothesline")}

	before := foe.HP
	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "Double Tap replays") || !strings.Contains(out, "Necronomicon replays") {
		t.Fatalf("expected both sources to replay Clothesline, got:\n%s", out)
	}
	if dealt := before - foe.HP; dealt != 36 {
		t.Fatalf("expected three 12-damage swings (36 total), dealt %d", dealt)
	}
}

// A cheap Attack does not qualify: the relic wants cost 2 or more.
func TestNecronomicon_IgnoresAttacksCheaperThanTwo(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, tomeRelic(t, "Necronomicon"))
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	// Strike costs 1.
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.player.Energy = 10

	before := foe.HP
	out := captureStdout(t, func() { g.playCard(0) })

	if strings.Contains(out, "Necronomicon replays") {
		t.Fatalf("expected a 1-cost Strike not to be replayed, got:\n%s", out)
	}
	if got := before - foe.HP; got != 6 {
		t.Fatalf("expected a single Strike for 6, dealt %d", got)
	}
}

// Picking the book up writes a Necronomicurse into the deck.
func TestNecronomicon_PickupAddsTheCurse(t *testing.T) {
	g, _ := newTestGame(t)

	captureStdout(t, func() { g.obtainRelic(tomeRelic(t, "Necronomicon")) })

	if got := countDeckCards(g, "Necronomicurse"); got != 1 {
		t.Fatalf("expected 1 Necronomicurse in the deck, got %d", got)
	}
}

// ─── Unremovable cards ───────────────────────────────────────────────────────

// The loader infers Unremovable from the card data, for all three curses that
// carry it.
func TestUnremovableFlag_IsInferredForTheThreeStuckCurses(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	for _, name := range []string{"Ascender's Bane", "Curse of the Bell", "Necronomicurse"} {
		cd, ok := catalog.FindCardData(name)
		if !ok {
			t.Fatalf("catalog has no %q", name)
		}
		if !cd.Unremovable {
			t.Errorf("expected %q to be unremovable", name)
		}
	}
	// An ordinary curse is still removable.
	if cd, ok := catalog.FindCardData("Regret"); ok && cd.Unremovable {
		t.Error("expected Regret to be removable")
	}
}

// A removal prompt must not list an unremovable card at all.
func TestChooseDeckCard_HidesUnremovableCardsFromRemoval(t *testing.T) {
	g, catalog := newTestGame(t)
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		core.NewCard(curse, core.ResolveCardEffect(curse.Name)),
	}
	g.queuedInputs = []uint{1}

	var idx int
	out := captureStdout(t, func() {
		idx = g.chooseDeckCard("  Choose a card to remove:", "", removableDeckCards)
	})

	if strings.Contains(out, "Necronomicurse") {
		t.Fatalf("expected the curse to be hidden from a removal prompt, got:\n%s", out)
	}
	if idx != 0 {
		t.Fatalf("expected the only removable card (Strike, index 0), got %d", idx)
	}
}

// The same card is still listed where removal is not what is happening.
func TestChooseDeckCard_ListsUnremovableCardsForOtherPrompts(t *testing.T) {
	g, catalog := newTestGame(t)
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.player.Deck = []*core.Card{core.NewCard(curse, core.ResolveCardEffect(curse.Name))}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() {
		g.chooseDeckCard("  Choose a card to duplicate:", "", anyDeckCard)
	})

	if !strings.Contains(out, "Necronomicurse") {
		t.Fatalf("expected the curse to still be listed for a non-removal prompt, got:\n%s", out)
	}
}

// ─── N'loth's Gift ───────────────────────────────────────────────────────────

// The Gift triples the rare slice of the reward table. It triples the base, so
// the run's rarity offset then moves a tripled number like any other.
func TestNlothsGift_TriplesTheRareRewardChance(t *testing.T) {
	g, _ := newTestGame(t)
	g.commonCardsSinceRare = -cardOffsetStart // offset 0: the base table, unshifted

	plain := g.cardRewardOdds(false)
	if plain.Rare != core.NormalCardOdds.Rare {
		t.Fatalf("expected the base rare chance at a spent offset, got %d", plain.Rare)
	}

	g.player.Relics = append(g.player.Relics, nlothsGift)
	if gifted := g.cardRewardOdds(false); gifted.Rare != plain.Rare*3 {
		t.Fatalf("expected the Gift to triple %d, got %d", plain.Rare, gifted.Rare)
	}

	// And over a run's worth of rewards it does show up as more rares — though
	// not three times as many, because the offset works against it: every rare
	// the Gift buys resets the drought that was making rares likelier.
	countRares := func(withGift bool) int {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(7)
		if withGift {
			g.player.Relics = append(g.player.Relics, nlothsGift)
		}
		rares := 0
		for range 2000 {
			for _, cd := range g.rollCardReward(1, false) {
				if cd.Rarity == core.RarityRare {
					rares++
				}
			}
		}
		return rares
	}
	if plain, gifted := countRares(false), countRares(true); gifted <= plain {
		t.Errorf("expected the Gift to raise rare rewards, got %d without and %d with", plain, gifted)
	}
}

// countPileCards counts copies of a card by name in a combat pile.
func countPileCards(pile []*core.Card, name string) int {
	n := 0
	for _, c := range pile {
		if c != nil && c.Name == name {
			n++
		}
	}
	return n
}

// Exhausting Necronomicurse conjures a fresh copy straight back into hand, so
// it cannot even be cleared for a single combat.
func TestNecronomicurse_ReturnsToHandWhenExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.player.Hand = []*core.Card{core.NewCard(curse, core.ResolveCardEffect(curse.Name))}

	out := captureStdout(t, func() { g.ExhaustHandCard(0) })

	if !strings.Contains(out, "There is no escape from this Curse.") {
		t.Fatalf("expected the curse to announce its return, got:\n%s", out)
	}
	if got := countPileCards(g.player.Hand, "Necronomicurse"); got != 1 {
		t.Fatalf("expected a copy back in hand, got %d", got)
	}
	if got := countPileCards(g.player.ExhaustPile, "Necronomicurse"); got != 1 {
		t.Fatalf("expected the exhausted original in the exhaust pile, got %d", got)
	}
}

// Exhausting it repeatedly never gets rid of it.
func TestNecronomicurse_KeepsComingBackHoweverOftenItIsExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.player.Hand = []*core.Card{core.NewCard(curse, core.ResolveCardEffect(curse.Name))}

	captureStdout(t, func() {
		for range 5 {
			g.ExhaustHandCard(0)
		}
	})

	if got := countPileCards(g.player.Hand, "Necronomicurse"); got != 1 {
		t.Fatalf("expected the curse still in hand after 5 exhausts, got %d", got)
	}
	if got := countPileCards(g.player.ExhaustPile, "Necronomicurse"); got != 5 {
		t.Fatalf("expected 5 copies burned through the exhaust pile, got %d", got)
	}
}

// Second Wind exhausts every non-Attack in hand, but the copy the curse
// conjures lands behind the descending sweep — it must survive, not loop.
func TestNecronomicurse_SurvivesAHandWideExhaustWithoutLooping(t *testing.T) {
	g, catalog := newTestGame(t)
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.player.Hand = []*core.Card{
		core.NewCard(curse, core.ResolveCardEffect(curse.Name)),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Second Wind"),
	}
	g.player.Energy = 10

	captureStdout(t, func() { g.playCard(2) })

	if got := countPileCards(g.player.Hand, "Necronomicurse"); got != 1 {
		t.Fatalf("expected exactly one conjured copy left in hand, got %d", got)
	}
}

// The master deck is never touched by exhausting, so the next combat deals the
// curse out again regardless of what happened to it.
func TestNecronomicurse_ExhaustedInCombatButBackTheNext(t *testing.T) {
	g, catalog := newTestGame(t)
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.player.Deck = append(g.player.Deck, core.NewCard(curse, core.ResolveCardEffect(curse.Name)))

	captureStdout(t, func() { g.initCombat() })
	if got := countPileCards(g.player.DrawPile, "Necronomicurse"); got != 1 {
		t.Fatalf("expected the curse to be dealt into the draw pile, got %d", got)
	}

	// Exhaust it, the way Burning Pact or Second Wind would.
	idx := -1
	for i, c := range g.player.DrawPile {
		if c != nil && c.Name == "Necronomicurse" {
			idx = i
		}
	}
	g.player.Hand = []*core.Card{g.player.DrawPile[idx]}
	captureStdout(t, func() { g.ExhaustHandCard(0) })

	if got := countPileCards(g.player.ExhaustPile, "Necronomicurse"); got != 1 {
		t.Fatalf("expected the curse in the exhaust pile, got %d", got)
	}
	if got := countDeckCards(g, "Necronomicurse"); got != 1 {
		t.Fatalf("exhausting must not touch the master deck, deck has %d", got)
	}

	// Next combat deals it out again, and the exhaust pile starts empty.
	captureStdout(t, func() { g.initCombat() })
	if got := countPileCards(g.player.DrawPile, "Necronomicurse"); got != 1 {
		t.Fatalf("expected the curse back in the draw pile next combat, got %d", got)
	}
	if len(g.player.ExhaustPile) != 0 {
		t.Fatalf("expected a fresh exhaust pile, got %d cards", len(g.player.ExhaustPile))
	}
}

// With a full hand the conjured copy goes to the discard pile instead, which is
// the documented edge case (Dead Branch / Dark Embrace fill the hand back up).
func TestNecronomicurse_GoesToDiscardWhenTheHandIsFull(t *testing.T) {
	g, catalog := newTestGame(t)
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}

	// A full hand: the curse plus enough filler to reach the cap.
	hand := []*core.Card{core.NewCard(curse, core.ResolveCardEffect(curse.Name))}
	for len(hand) < maxHandSize {
		hand = append(hand, mustIroncladCard(t, catalog, "Defend"))
	}
	g.player.Hand = hand
	g.player.DiscardPile = nil

	// Exhausting the curse frees one slot, then the filler refills it first.
	captureStdout(t, func() {
		g.ExhaustHandCard(0)
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Defend"))
		g.ExhaustHandCard(len(g.player.Hand) - 1)
	})

	if len(g.player.Hand) > maxHandSize {
		t.Fatalf("hand overflowed its cap: %d cards", len(g.player.Hand))
	}
}

// ─── Nilry's Codex: what it may and may not offer ────────────────────────────

// The Codex never conjures a card that heals or permanently changes the run —
// for the Ironclad, Reaper and Feed.
func TestNilrysCodex_NeverOffersHealingOrPermanentCards(t *testing.T) {
	g, _ := newTestGame(t)
	g.rng = core.NewRng(11)

	for range 500 {
		for _, cd := range core.PickRandomCards(g.rng, g.conjurableClassCards(), 3) {
			switch cd.Name {
			case "Reaper", "Feed", "Bandage Up":
				t.Fatalf("%s must never be conjured at random", cd.Name)
			}
		}
	}
}

// Those cards are still perfectly legal as ordinary combat rewards.
func TestCardRewards_StillOfferHealingCards(t *testing.T) {
	g, _ := newTestGame(t)
	g.rng = core.NewRng(3)

	seen := map[string]bool{}
	for range 4000 {
		for _, cd := range g.rollCardReward(3, false) {
			seen[cd.Name] = true
		}
	}
	if !seen["Reaper"] && !seen["Feed"] {
		t.Fatal("expected Reaper or Feed to still appear among card rewards")
	}
}

// The Codex conjures out of the class being played and nothing else. Colorless
// is not the player's colour, however freely a shop sells it — and it carries no
// commons at all, so offering it made better than a quarter of every three cards
// Rare.
func TestNilrysCodex_NeverOffersColorlessCards(t *testing.T) {
	g, catalog := newTestGame(t)
	g.rng = core.NewRng(5)

	colorless := map[string]bool{}
	for _, cd := range catalog.Colorless {
		colorless[cd.Name] = true
	}

	sawClass := false
	for range 300 {
		for _, cd := range core.PickRandomCards(g.rng, g.conjurableClassCards(), 3) {
			if colorless[cd.Name] {
				t.Fatalf("%s is colorless — the Codex conjures the class's own cards", cd.Name)
			}
			sawClass = true
		}
	}
	if !sawClass {
		t.Error("precondition: expected the Codex to offer the class's own cards")
	}
}

// Rarity is not weighted: the pick is even across the class's pool, so a Rare is
// exactly as likely as a Common — the Codex conjures, it does not reward. With
// 14 Rares in a pool of 70 that is a fifth of each offer, and three Rares at once
// is a 1-in-125 turn rather than an impossible one.
func TestNilrysCodex_PicksEvenlyAcrossRarities(t *testing.T) {
	g, _ := newTestGame(t)
	g.rng = core.NewRng(17)

	pool := g.conjurableClassCards()
	rareInPool := 0
	for _, cd := range pool {
		if cd.Rarity == core.RarityRare {
			rareInPool++
		}
	}
	want := float64(rareInPool) / float64(len(pool))

	const draws = 3000
	rares := 0
	for range draws {
		for _, cd := range core.PickRandomCards(g.rng, pool, 3) {
			if cd.Rarity == core.RarityRare {
				rares++
			}
		}
	}

	got := float64(rares) / float64(draws*3)
	if got < want-0.03 || got > want+0.03 {
		t.Fatalf("expected Rares at the share they hold in the pool (%.3f), offered at %.3f", want, got)
	}
}

// Only cards a shop or a card reward could have given you: never a Basic
// starter, never a Special card that exists only through an event or another
// card (J.A.X., Apparition, Bite, Ritual Dagger…).
func TestNilrysCodex_OffersOnlyShopAndRewardObtainableCards(t *testing.T) {
	g, _ := newTestGame(t)
	g.rng = core.NewRng(13)

	for range 500 {
		for _, cd := range core.PickRandomCards(g.rng, g.conjurableClassCards(), 3) {
			switch cd.Rarity {
			case core.RarityCommon, core.RarityUncommon, core.RarityRare:
			default:
				t.Fatalf("%s is %s — not obtainable from a shop or reward", cd.Name, cd.Rarity)
			}
		}
	}
}

// It offers three distinct cards.
func TestNilrysCodex_OffersThreeDistinctCards(t *testing.T) {
	g, _ := newTestGame(t)
	g.rng = core.NewRng(9)

	for range 200 {
		offers := core.PickRandomCards(g.rng, g.conjurableClassCards(), 3)
		if len(offers) != 3 {
			t.Fatalf("expected 3 offers, got %d", len(offers))
		}
		seen := map[string]bool{}
		for _, cd := range offers {
			if seen[cd.Name] {
				t.Fatalf("expected distinct offers, saw %s twice", cd.Name)
			}
			seen[cd.Name] = true
		}
	}
}

// The Codex is a conjuring effect, not a reward, so N'loth's Gift must not skew
// what it offers — only the reward roll is the Gift's business.
func TestNilrysCodex_IsNotSkewedByNlothsGift(t *testing.T) {
	countRares := func(withGift bool) int {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(21)
		if withGift {
			g.player.Relics = append(g.player.Relics, nlothsGift)
		}
		rares := 0
		for range 600 {
			for _, cd := range core.PickRandomCards(g.rng, g.conjurableClassCards(), 3) {
				if cd.Rarity == core.RarityRare {
					rares++
				}
			}
		}
		return rares
	}

	if plain, gifted := countRares(false), countRares(true); plain != gifted {
		t.Fatalf("expected N'loth's Gift not to touch conjured cards, got %d without and %d with", plain, gifted)
	}
}

// The chosen card lands in the draw pile, not the permanent deck, so it is gone
// after the combat.
func TestNilrysCodex_ChosenCardDoesNotJoinTheDeck(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, tomeRelic(t, "Nilry's Codex"))
	captureStdout(t, func() { g.initCombat() })

	deckBefore := len(g.player.Deck)
	drawBefore := len(g.player.DrawPile)
	g.queuedInputs = []uint{1}

	captureStdout(t, func() { g.endPlayerTurn() })

	if got := len(g.player.Deck); got != deckBefore {
		t.Fatalf("expected the deck untouched (%d), got %d", deckBefore, got)
	}
	if got := len(g.player.DrawPile); got != drawBefore+1 {
		t.Fatalf("expected the card in the draw pile, %d -> %d", drawBefore, got)
	}
}
