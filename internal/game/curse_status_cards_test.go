package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The two catalogs that are not a class's: the curses and the status cards.

// Every Curse and Status the engine builds by hand — the ones an enemy, a relic
// or an event conjures without going through the catalog — has to agree with the
// catalog's copy of the same card. They are the same card; a run cannot have two
// versions of it, one of which sorts, prices or removes differently.
//
// This is what a Wound that cost [0] against the catalog's "Unplayable" looked
// like, and a Parasite filed under Basic rather than Curse.
func TestEngineBuiltCardsMatchTheCatalog(t *testing.T) {
	_, catalog := newTestGame(t)

	built := map[string]*core.Card{
		"Slimed":            core.MakeSlimed(),
		"Dazed":             core.MakeDazed(),
		"Wound":             core.MakeWound(),
		"Void":              core.MakeVoid(),
		"Burn":              core.MakeBurn(),
		"Injury":            core.MakeInjury(),
		"Shame":             core.MakeShame(),
		"Writhe":            core.MakeWrithe(),
		"Decay":             core.MakeDecay(),
		"Clumsy":            core.MakeClumsy(),
		"Parasite":          core.MakeParasite(),
		"Ascender's Bane":   core.MakeAscendersBane(),
		"Curse of the Bell": core.MakeCurseOfTheBell(),
		"Necronomicurse":    core.MakeNecronomicurse(),
		"Pride":             core.MakePride(),
	}

	for name, card := range built {
		t.Run(name, func(t *testing.T) {
			data, ok := catalog.FindCardData(name)
			if !ok {
				t.Fatalf("%s is not in the catalog", name)
			}
			if card.Type != data.Type {
				t.Errorf("type: built %q, catalog %q", card.Type, data.Type)
			}
			if card.Rarity != data.Rarity {
				t.Errorf("rarity: built %q, catalog %q", card.Rarity, data.Rarity)
			}
			if card.Cost != data.Cost || card.CostPlus != data.CostPlus {
				t.Errorf("cost: built %d/%d, catalog %d/%d", card.Cost, card.CostPlus, data.Cost, data.CostPlus)
			}
			if card.Unplayable != data.Unplayable {
				t.Errorf("unplayable: built %v, catalog %v", card.Unplayable, data.Unplayable)
			}
			if card.Unremovable != data.Unremovable {
				t.Errorf("unremovable: built %v, catalog %v", card.Unremovable, data.Unremovable)
			}
		})
	}
}

// The three that say they cannot be removed are held to it by every removal in
// the game, not only by their text.
func TestUnremovableCursesCannotBeOfferedForRemoval(t *testing.T) {
	for _, card := range []*core.Card{core.MakeAscendersBane(), core.MakeCurseOfTheBell(), core.MakeNecronomicurse()} {
		t.Run(card.Name, func(t *testing.T) {
			g, catalog := newTestGame(t)
			// The Strike is the control: it is the row a "1" would take, so a
			// menu that offers the Curse at all is a menu that hands it over.
			g.player.Deck = []*core.Card{card, mustIroncladCard(t, catalog, "Strike")}
			g.queuedInputs = []uint{1}

			idx := g.chooseDeckCard("  remove:", "", removableDeckCards)
			if idx != 1 {
				t.Fatalf("expected the Strike (deck index 1) to be the only card offered, got index %d", idx)
			}
			if meetingCardOffer(card) {
				t.Fatalf("%s was offered to the stranger", card.Name)
			}
		})
	}
}

func TestCurseCards_ResolveCardEffectExists(t *testing.T) {
	tests := []string{
		"Ascender's Bane",
		"Clumsy",
		"Curse of the Bell",
		"Decay",
		"Doubt",
		"Injury",
		"Necronomicurse",
		"Normality",
		"Pain",
		"Parasite",
		"Pride",
		"Regret",
		"Shame",
		"Writhe",
	}

	for _, name := range tests {
		t.Run(name, func(t *testing.T) {
			effect := core.ResolveCardEffect(name)
			if effect == nil {
				t.Fatalf("expected resolver for curse %q to return a non-nil effect", name)
			}
		})
	}
}

func TestCurseDoubt_ShowsUnplayableDescriptionInCombatUI(t *testing.T) {
	g, catalog := newTestGame(t)
	doubt := mustCurseCard(t, catalog, "Doubt")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Hand = []*core.Card{strike, doubt}
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	out := captureStdout(t, func() {
		g.printCombatState()
	})

	// Unplayable cards show "U", not their negative cost sentinel.
	if !strings.Contains(out, "! 2. [U] Doubt") {
		t.Fatalf("expected Doubt to render as unplayable in combat UI, got %q", out)
	}
	if !strings.Contains(out, "Unplayable. At the end of your turn, gain 1 Weak.") {
		t.Fatalf("expected Doubt description to be shown in combat UI, got %q", out)
	}
}

// The mark on a hand row means one thing: this cannot be played this turn. A
// Blue Candle makes a Curse playable, so the mark comes off it — while a Status
// with no Medical Kit keeps it, and so does a card the energy will not cover.
func TestHandMark_ACurseTheBlueCandleUnlocksIsNotMarkedUnplayable(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	deal := func() {
		g.player.Hand = []*core.Card{
			mustCurseCard(t, catalog, "Regret"),
			core.MakeWound(),
			mustIroncladCard(t, catalog, "Bash"),
		}
		g.player.Energy = 1
	}

	deal()
	out := captureStdout(t, func() { g.printCombatState() })
	if !strings.Contains(out, "! 1. [U] Regret") {
		t.Fatalf("expected an unplayable Curse to be marked, got:\n%s", out)
	}

	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Blue Candle",
		Desc: "Unplayable Curse cards can now be played. Whenever you play a Curse, lose 1 HP and Exhaust it.",
	})
	deal()
	out = captureStdout(t, func() { g.printCombatState() })

	if !strings.Contains(out, "  1. [0] Regret") || strings.Contains(out, "! 1. [0] Regret") {
		t.Fatalf("expected the Candle to unmark the Curse, got:\n%s", out)
	}
	if !strings.Contains(out, "! 2. [U] Wound") {
		t.Fatalf("expected a Status with no Medical Kit to stay marked, got:\n%s", out)
	}
	if !strings.Contains(out, "! 3. [2] Bash") {
		t.Fatalf("expected the unaffordable Attack to stay marked, got:\n%s", out)
	}
}

func TestCurseDecay_LosesTwoHPAtEndOfTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.Hand = []*core.Card{core.MakeDecay()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 18 {
		t.Fatalf("expected Decay to make player lose 2 HP at end of turn, got %d", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected Decay to move to discard pile, got %d cards", got)
	}
}

// Decay deals damage rather than draining HP, so Block soaks it.
func TestCurseDecay_DamageIsAbsorbedByBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.GainRawBlock(5)
	g.player.Hand = []*core.Card{core.MakeDecay()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 20 {
		t.Fatalf("expected Block to absorb Decay's damage, got HP %d", got)
	}
	if got := g.player.Block; got != 3 {
		t.Fatalf("expected Decay's 2 damage to eat 2 Block, got %d", got)
	}
}

func TestCurseDoubt_AppliesWeakAtEndOfTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	doubt := mustCurseCard(t, catalog, "Doubt")
	g.player.Hand = []*core.Card{doubt}

	g.endPlayerTurn()

	if got := g.player.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected Doubt to apply 1 Weak at end of turn and persist into next turn, got %d", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected Doubt to move to discard pile, got %d cards", got)
	}
}

func TestCurseShame_AppliesFrailAtEndOfTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Hand = []*core.Card{core.MakeShame()}

	g.endPlayerTurn()

	if got := g.player.PowerAmount(core.PowerFrail); got != 1 {
		t.Fatalf("expected Shame to apply 1 Frail at end of turn and persist into next turn, got %d", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected Shame to move to discard pile, got %d cards", got)
	}
}

func TestCurseRegret_LosesHPEqualToCardsInHandAtEndOfTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	regret := mustCurseCard(t, catalog, "Regret")
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.HP = 20
	g.player.Hand = []*core.Card{regret, strike, defend}

	g.endPlayerTurn()

	if got := g.player.HP; got != 17 {
		t.Fatalf("expected Regret to make player lose HP equal to hand size 3, got %d", got)
	}
	if got := len(g.player.DiscardPile); got != 3 {
		t.Fatalf("expected Regret hand to move to discard pile, got %d cards", got)
	}
}

func TestCurseInjury_HasNoEndOfTurnEffect(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.Hand = []*core.Card{core.MakeInjury()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 20 {
		t.Fatalf("expected Injury to have no end-of-turn HP effect, got HP %d", got)
	}
	if got := g.player.PowerAmount(core.PowerWeak); got != 0 {
		t.Fatalf("expected Injury to apply no Weak, got %d", got)
	}
	if got := g.player.PowerAmount(core.PowerFrail); got != 0 {
		t.Fatalf("expected Injury to apply no Frail, got %d", got)
	}
}

func TestCurseWrithe_HasNoEndOfTurnEffect(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.Hand = []*core.Card{core.MakeWrithe()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 20 {
		t.Fatalf("expected Writhe to have no end-of-turn HP effect, got HP %d", got)
	}
	if got := g.player.PowerAmount(core.PowerWeak); got != 0 {
		t.Fatalf("expected Writhe to apply no Weak, got %d", got)
	}
	if got := g.player.PowerAmount(core.PowerFrail); got != 0 {
		t.Fatalf("expected Writhe to apply no Frail, got %d", got)
	}
}

func TestCurseClumsy_IsEtherealAndExhaustsAtEndOfTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Hand = []*core.Card{core.MakeClumsy()}

	g.endPlayerTurn()

	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected Clumsy to exhaust at end of turn, got %d exhausted cards", got)
	}
	if got := len(g.player.DiscardPile); got != 0 {
		t.Fatalf("expected Clumsy not to move to discard pile, got %d cards", got)
	}
	if got := g.player.ExhaustPile[0].Name; got != "Clumsy" {
		t.Fatalf("expected exhausted card to be Clumsy, got %q", got)
	}
}

func TestCurseAscendersBane_IsEtherealAndExhaustsAtEndOfTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Hand = []*core.Card{core.MakeAscendersBane()}

	g.endPlayerTurn()

	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected Ascender's Bane to exhaust at end of turn, got %d exhausted cards", got)
	}
	if got := len(g.player.DiscardPile); got != 0 {
		t.Fatalf("expected Ascender's Bane not to move to discard pile, got %d cards", got)
	}
	if got := g.player.ExhaustPile[0].Name; got != "Ascender's Bane" {
		t.Fatalf("expected exhausted card to be Ascender's Bane, got %q", got)
	}
}

func TestCursePride_CopiesItselfToTopOfDrawPileAtEndOfTurn(t *testing.T) {
	g, _ := newTestGame(t)
	pride := core.MakePride()
	g.player.Hand = []*core.Card{pride}
	g.player.DrawPile = nil

	g.endPlayerTurn()

	if got := len(g.player.DrawPile); got != 1 {
		t.Fatalf("expected Pride to add a copy to draw pile, got %d cards", got)
	}
	if got := g.player.DrawPile[0].Name; got != "Pride" {
		t.Fatalf("expected Pride copy on top of draw pile, got %q", got)
	}
	if got := len(g.player.ExhaustPile); got != 0 {
		t.Fatalf("expected end-of-turn Pride copy behavior without exhausting original, got %d exhausted cards", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected original Pride to move to discard pile, got %d cards", got)
	}
	if got := g.player.DiscardPile[0].Name; got != "Pride" {
		t.Fatalf("expected discarded card to be Pride, got %q", got)
	}
}

func TestCurseParasite_HasNoCombatEndOfTurnEffect(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.Hand = []*core.Card{core.MakeParasite()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 20 {
		t.Fatalf("expected Parasite to have no combat HP effect, got HP %d", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected Parasite to move to discard pile, got %d cards", got)
	}
}

func TestCurseOfTheBell_HasNoCombatEndOfTurnEffect(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.Hand = []*core.Card{core.MakeCurseOfTheBell()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 20 {
		t.Fatalf("expected Curse of the Bell to have no combat HP effect, got HP %d", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected Curse of the Bell to move to discard pile, got %d cards", got)
	}
}

func TestCurseNecronomicurse_HasNoCombatEndOfTurnEffect(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.Hand = []*core.Card{core.MakeNecronomicurse()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 20 {
		t.Fatalf("expected Necronomicurse to have no combat HP effect, got HP %d", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected Necronomicurse to move to discard pile, got %d cards", got)
	}
}

// Burn deals damage at end of turn, so Block absorbs it — it is not direct HP
// loss. A player who blocked for it takes nothing.
func TestBurn_DamageIsAbsorbedByBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.GainRawBlock(6)
	g.player.Hand = []*core.Card{core.MakeBurn()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 20 {
		t.Fatalf("expected Block to absorb Burn's damage, got HP %d", got)
	}
	if got := g.player.Block; got != 4 {
		t.Fatalf("expected Burn's 2 damage to eat 2 Block, got %d", got)
	}
}

// Only the part Block does not cover reaches HP.
func TestBurn_PartialBlockLetsTheRemainderThrough(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.GainRawBlock(1)
	g.player.Hand = []*core.Card{core.MakeBurn()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 19 {
		t.Fatalf("expected 1 of Burn's 2 damage to get through 1 Block, got HP %d", got)
	}
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Burn to consume the Block, got %d", got)
	}
}

func TestBurn_UnblockedDamageCostsHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.Hand = []*core.Card{core.MakeBurn()}

	g.endPlayerTurn()

	if got := g.player.HP; got != 18 {
		t.Fatalf("expected Burn to deal 2 damage with no Block, got HP %d", got)
	}
}

// Regret says "lose HP", not "take damage": Block must not protect against it.
func TestCurseRegret_LosesHPThroughBlock(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP = 20
	g.player.GainRawBlock(10)
	g.player.Hand = []*core.Card{mustCurseCard(t, catalog, "Regret"), core.MakeBurn()}

	g.endPlayerTurn()

	// Regret counts the 2 cards in hand; Burn's 2 damage is absorbed by Block.
	if got := g.player.HP; got != 18 {
		t.Fatalf("expected Regret to drain 2 HP through Block, got HP %d", got)
	}
}

// Pain is the curse that charges for playing anything else: 1 HP for every card
// played while it sits in hand. It was registered as a no-op, so it sat there
// costing nothing.
func TestCursePain_ChargesOneHPPerCardPlayed(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP = 20
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
		mustCurseCard(t, catalog, "Pain"),
	}

	out := captureStdout(t, func() { g.playCard(0) })
	if got := g.player.HP; got != 19 {
		t.Fatalf("expected the first card played to cost 1 HP, got %d", got)
	}
	if !strings.Contains(out, "Pain costs you 1 HP.") {
		t.Fatalf("expected the charge to be announced, got:\n%s", out)
	}

	captureStdout(t, func() { g.playCard(0) })
	if got := g.player.HP; got != 18 {
		t.Fatalf("expected every card played to cost 1 HP, got %d", got)
	}
}

// Two copies charge twice, because each one is charging for the same card.
func TestCursePain_ChargesOncePerCopyInHand(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP = 20
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustCurseCard(t, catalog, "Pain"),
		mustCurseCard(t, catalog, "Pain"),
	}

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.HP; got != 18 {
		t.Fatalf("expected two Pains to cost 2 HP for the one card, got %d", got)
	}
}

// "While in hand" is the whole of it: a Pain in the draw pile charges nothing,
// and a hand holding one costs nothing until something is played.
func TestCursePain_OnlyChargesFromHand(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP = 20
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.DrawPile = []*core.Card{mustCurseCard(t, catalog, "Pain")}
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}

	captureStdout(t, func() { g.playCard(0) })
	if got := g.player.HP; got != 20 {
		t.Fatalf("expected a Pain outside the hand to charge nothing, got %d", got)
	}

	g.player.Hand = []*core.Card{mustCurseCard(t, catalog, "Pain")}
	g.endPlayerTurn()
	if got := g.player.HP; got != 20 {
		t.Fatalf("expected an idle Pain to charge nothing at end of turn, got %d", got)
	}
}

// An event's curse arrives with the catalog's text and flags. Built from the
// name alone, a Pain sat in hand as a bare line saying nothing about what it was
// doing, and a Clumsy was not even Ethereal.
func TestAddCurse_CarriesTheCatalogCard(t *testing.T) {
	g, _ := newTestGame(t)

	out := captureStdout(t, func() {
		AddCurse{name: "Pain"}.Apply(g)
		AddCurse{name: "Clumsy"}.Apply(g)
	})

	added := map[string]*core.Card{}
	for _, c := range g.player.Deck {
		if c != nil && c.Type == core.TypeCurse {
			added[c.Name] = c
		}
	}
	pain, clumsy := added["Pain"], added["Clumsy"]
	if pain == nil || clumsy == nil {
		t.Fatalf("expected both curses in the deck, got %v", added)
	}
	if pain.Desc == "" || !strings.Contains(out, pain.Desc) {
		t.Fatalf("expected Pain to arrive with its text and announce it, desc %q, out:\n%s", pain.Desc, out)
	}
	if !pain.Unplayable {
		t.Fatal("expected the curse to still be unplayable")
	}
	if !clumsy.Ethereal {
		t.Fatal("expected Clumsy to arrive Ethereal, the flag its text carries")
	}
}

// ─── What arrives after the hand has been put away ───────────────────────────

// An Ethereal card exhausts as the turn ends, and the card Dark Embrace draws
// for it arrives after the hand has been swept. It has missed the discard, so it
// stays in hand and is there next turn on top of the five drawn — the whole of
// Dark Embrace's trick with an Ethereal card.
func TestDarkEmbrace_CardDrawnOffAnEtherealExhaustStaysInHand(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Ghostly Armor"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	captureStdout(t, func() { g.endPlayerTurn() })

	if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Bash" {
		t.Fatalf("expected the drawn Bash to stay in hand, got %v", g.player.Hand)
	}
	if len(g.player.ExhaustPile) != 1 || g.player.ExhaustPile[0].Name != "Ghostly Armor" {
		t.Fatalf("expected the Ethereal card exhausted, got %v", g.player.ExhaustPile)
	}
	// The rest of the hand went where it always goes.
	if len(g.player.DiscardPile) != 1 || g.player.DiscardPile[0].Name != "Defend" {
		t.Fatalf("expected only the Defend discarded, got %v", g.player.DiscardPile)
	}
}

// The same for a card that arrives on a Burn's damage rather than an exhaust:
// nothing drawn during the sweep is swept.
func TestRunicCube_CardDrawnOffAnEndOfTurnBurnStaysInHand(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Runic Cube",
		Desc: "Whenever you lose HP, draw 1 card.",
	})
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.player.Hand = []*core.Card{core.MakeBurn()}

	captureStdout(t, func() { g.endPlayerTurn() })

	if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Bash" {
		t.Fatalf("expected the Cube's card to stay in hand, got %v", g.player.Hand)
	}
}

// And the accounting behind both: the hand used to be overwritten with what the
// sweep had gathered, so a card drawn during it left the combat altogether —
// not in hand, not in the discard, not in the draw pile.
func TestEndOfTurn_ACardDrawnWhileTheHandIsSweptIsNotLost(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Strike"),
	}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Ghostly Armor"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	before := len(g.player.Hand) + len(g.player.DrawPile) + len(g.player.DiscardPile) + len(g.player.ExhaustPile)

	captureStdout(t, func() { g.endPlayerTurn() })

	after := len(g.player.Hand) + len(g.player.DrawPile) + len(g.player.DiscardPile) + len(g.player.ExhaustPile)
	if after != before {
		t.Fatalf("expected the %d cards still to be somewhere, found %d", before, after)
	}
}
