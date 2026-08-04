package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

func runStartOfTurnEffects(g *Game) {
	g.player.PlayedAttackThisTurn = false
	g.player.PlayedSkillThisTurn = false
	g.player.PlayedPowerThisTurn = false
	if !g.player.Barricade {
		g.player.Block = 0
	}
	if g.player.NoBlockFromCardsTurns > 0 {
		g.player.NoBlockFromCardsTurns--
	}
	g.player.TickDebuffDurationsPlayer()
	g.player.Energy = g.player.MaxEnergy
	g.player.TickPowersStartOfTurn(g)
	drawCount := 5
	if len(g.player.DrawPile) > 0 {
		drawCount = min(drawCount, len(g.player.DrawPile)-1)
	} else {
		drawCount = 0
	}
	g.drawCards(drawCount)
	if g.player.MagnetismCount > 0 {
		for range g.player.MagnetismCount {
			if len(g.player.Hand) >= 10 {
				break
			}
			colorless := g.RandomColorlessCard()
			if colorless == nil {
				continue
			}
			g.AddCardToHand(colorless)
		}
	}
	if g.player.MayhemActive && len(g.player.DrawPile) > 0 {
		g.PlayTopDrawCardDirect(true)
	}
}

func TestResolveCardEffect_SmokeAcrossSplitFiles(t *testing.T) {
	tests := []struct {
		name string
		card string
	}{
		{name: "ironclad", card: "Strike"},
		{name: "colorless", card: "Discovery"},
		{name: "status", card: "Burn"},
		{name: "curse", card: "Injury"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			effect := core.ResolveCardEffect(tt.card)
			if effect == nil {
				t.Fatalf("expected resolver for %q to return a non-nil effect", tt.card)
			}
		})
	}
}

func TestDeepBreath_ShufflesHandAndDiscardIntoDrawAndDrawsOne(t *testing.T) {
	g, catalog := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Deep Breath",
		Type:     core.TypeSkill,
		Rarity:   core.RarityUncommon,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Shuffle your hand into your draw pile. Then shuffle your discard pile into your draw pile. Draw 1 card.",
		DescPlus: "Shuffle your hand into your draw pile. Then shuffle your discard pile into your draw pile. Draw 2 cards.",
	}, core.ResolveCardEffect("Deep Breath"))
	strike := mustIroncladCard(t, catalog, "Strike")
	bash := mustIroncladCard(t, catalog, "Bash")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.Hand = []*core.Card{strike}
	g.player.DiscardPile = []*core.Card{bash, defend}
	g.player.DrawPile = nil

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.DiscardPile); got != 0 {
		t.Fatalf("expected Deep Breath to empty discard pile, got discard size %d", got)
	}
	if got := len(g.player.Hand); got != 2 {
		t.Fatalf("expected Deep Breath to draw 1 card into hand, got hand size %d", got)
	}
	if got := len(g.player.DrawPile); got != 1 {
		t.Fatalf("expected Deep Breath to leave 2 cards in draw pile after drawing, got %d", got)
	}
}

func TestEnlightenment_ReducesOnlyCostsAboveOneThisTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Enlightenment",
		Type:     core.TypeSkill,
		Rarity:   core.RarityCommon,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Reduce the cost of cards in your hand to 1 this turn.",
		DescPlus: "Reduce the cost of cards in your hand to 1 this combat.",
	}, core.ResolveCardEffect("Enlightenment"))
	strike := mustIroncladCard(t, catalog, "Strike")
	bash := mustIroncladCard(t, catalog, "Bash")
	whirlwind := mustIroncladCard(t, catalog, "Whirlwind")
	g.player.Hand = []*core.Card{strike, bash, whirlwind}

	card.Effect(g, g.player, nil, card)

	if got := strike.EffectiveCost(); got != 1 {
		t.Fatalf("expected 1-cost Strike to remain 1, got %d", got)
	}
	if got := bash.EffectiveCost(); got != 1 {
		t.Fatalf("expected 2-cost Bash to be reduced to 1, got %d", got)
	}
	if got := whirlwind.EffectiveCost(); got != core.CostX {
		t.Fatalf("expected X-cost Whirlwind to remain X, got %d", got)
	}
}

func TestEnlightenmentPlus_ReducesCostsForCombat(t *testing.T) {
	g, catalog := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Enlightenment",
		Type:     core.TypeSkill,
		Rarity:   core.RarityCommon,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Reduce the cost of cards in your hand to 1 this turn.",
		DescPlus: "Reduce the cost of cards in your hand to 1 this combat.",
	}, core.ResolveCardEffect("Enlightenment"))
	card.Upgrade()
	bash := mustIroncladCard(t, catalog, "Bash")
	g.player.Hand = []*core.Card{bash}

	card.Effect(g, g.player, nil, card)

	if got := bash.EffectiveCost(); got != 1 {
		t.Fatalf("expected Enlightenment+ to reduce Bash to cost 1 for combat, got %d", got)
	}
	if bash.TempCost != nil {
		t.Fatal("expected Enlightenment+ to use combat cost reduction, not temporary cost")
	}
}

func TestPanicButton_SetsNoBlockFromCardsTurns(t *testing.T) {
	g, _ := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Panic Button",
		Type:     core.TypeSkill,
		Rarity:   core.RarityUncommon,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Gain 30 Block. You cannot gain Block from cards for 2 turns. Exhaust.",
		DescPlus: "",
		Exhaust:  true,
	}, core.ResolveCardEffect("Panic Button"))

	card.Effect(g, g.player, nil, card)

	if got := g.player.Block; got != 30 {
		t.Fatalf("expected Panic Button to grant 30 Block, got %d", got)
	}
	if got := g.player.NoBlockFromCardsTurns; got != 2 {
		t.Fatalf("expected Panic Button to set no-block-from-cards turns to 2, got %d", got)
	}
}

func TestTripPlus_AppliesVulnerableToAllEnemies(t *testing.T) {
	g, _ := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Trip",
		Type:     core.TypeSkill,
		Rarity:   core.RarityCommon,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Apply 2 Vulnerable.",
		DescPlus: "Apply 2 Vulnerable to ALL enemies.",
	}, core.ResolveCardEffect("Trip"))
	card.Upgrade()
	e1 := newDummyEnemy(20)
	e2 := newDummyEnemy(20)
	g.foes = []*en.Enemy{e1, e2}

	card.Effect(g, g.player, &e1.Combatant, card)

	if got := e1.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected upgraded Trip to apply 2 Vulnerable to first enemy, got %d", got)
	}
	if got := e2.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected upgraded Trip to apply 2 Vulnerable to second enemy, got %d", got)
	}
}

func TestApotheosis_UpgradesAllCombatPiles(t *testing.T) {
	g, catalog := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Apotheosis",
		Type:     core.TypeSkill,
		Rarity:   core.RarityRare,
		Cost:     2,
		CostPlus: 1,
		Desc:     "Upgrade ALL your cards for the rest of combat. Exhaust.",
		DescPlus: "",
		Exhaust:  true,
	}, core.ResolveCardEffect("Apotheosis"))
	handCard := mustIroncladCard(t, catalog, "Strike")
	drawCard := mustIroncladCard(t, catalog, "Bash")
	discardCard := mustIroncladCard(t, catalog, "Defend")
	exhaustCard := mustIroncladCard(t, catalog, "Clash")
	statusCard := core.MakeBurn()
	g.player.Hand = []*core.Card{handCard}
	g.player.DrawPile = []*core.Card{drawCard}
	g.player.DiscardPile = []*core.Card{discardCard}
	g.player.ExhaustPile = []*core.Card{exhaustCard, statusCard}

	card.Effect(g, g.player, nil, card)

	if !handCard.Upgraded || !drawCard.Upgraded || !discardCard.Upgraded || !exhaustCard.Upgraded {
		t.Fatal("expected Apotheosis to upgrade non-status cards in all combat piles")
	}
	if statusCard.Upgraded {
		t.Fatal("expected Apotheosis not to upgrade status cards")
	}
}

func TestSecretTechnique_MovesSkillFromDrawPileToHand(t *testing.T) {
	g, catalog := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Secret Technique",
		Type:     core.TypeSkill,
		Rarity:   core.RarityRare,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Put a Skill from your draw pile into your hand. Exhaust.",
		DescPlus: "Put a Skill from your draw pile into your hand.",
		Exhaust:  true,
	}, core.ResolveCardEffect("Secret Technique"))
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.DrawPile = []*core.Card{strike, defend}
	g.queuedInputs = []uint{1}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Secret Technique to move one card to hand, got %d", got)
	}
	if got := g.player.Hand[0].Name; got != "Defend" {
		t.Fatalf("expected Secret Technique to move Skill Defend to hand, got %q", got)
	}
}

func TestSecretWeapon_MovesAttackFromDrawPileToHand(t *testing.T) {
	g, catalog := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Secret Weapon",
		Type:     core.TypeSkill,
		Rarity:   core.RarityRare,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Put an Attack from your draw pile into your hand. Exhaust.",
		DescPlus: "Put an Attack from your draw pile into your hand.",
		Exhaust:  true,
	}, core.ResolveCardEffect("Secret Weapon"))
	defend := mustIroncladCard(t, catalog, "Defend")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.DrawPile = []*core.Card{defend, strike}
	g.queuedInputs = []uint{1}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Secret Weapon to move one card to hand, got %d", got)
	}
	if got := g.player.Hand[0].Name; got != "Strike" {
		t.Fatalf("expected Secret Weapon to move Attack Strike to hand, got %q", got)
	}
}

func TestDiscovery_AddsChosenRandomCardToHandAtZeroCost(t *testing.T) {
	g, _ := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Discovery",
		Type:     core.TypeSkill,
		Rarity:   core.RarityUncommon,
		Cost:     1,
		CostPlus: 0,
		Desc:     "Choose 1 of 3 random cards to add into your hand. It costs 0 this turn. Exhaust.",
		DescPlus: "Choose 1 of 3 random cards to add into your hand. It costs 0 this turn.",
		Exhaust:  true,
	}, core.ResolveCardEffect("Discovery"))
	g.queuedInputs = []uint{1}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Discovery to add one card to hand, got %d", got)
	}
	if got := g.player.Hand[0].EffectiveCost(); got != 0 {
		t.Fatalf("expected Discovery card to cost 0 this turn, got %d", got)
	}
}

func TestForethought_PutsChosenCardOnTopOfDrawPileAtZeroCombatCost(t *testing.T) {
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
	g.player.Hand = []*core.Card{strike, bash}
	g.player.DrawPile = nil
	g.queuedInputs = []uint{2}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Forethought to leave one card in hand, got %d", got)
	}
	if got := len(g.player.DrawPile); got != 1 {
		t.Fatalf("expected Forethought to move one card to draw pile, got %d", got)
	}
	if got := g.player.DrawPile[len(g.player.DrawPile)-1].Name; got != "Bash" {
		t.Fatalf("expected Forethought to move Bash to draw pile, got %q", got)
	}
	if got := bash.EffectiveCost(); got != 0 {
		t.Fatalf("expected Forethought to set Bash cost to 0 until played, got %d", got)
	}
}

func TestImpatience_DrawsOnlyWhenNoAttacksInHand(t *testing.T) {
	g, catalog := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Impatience",
		Type:     core.TypeSkill,
		Rarity:   core.RarityUncommon,
		Cost:     0,
		CostPlus: 0,
		Desc:     "If you have no Attacks in your hand, draw 2 cards.",
		DescPlus: "If you have no Attacks in your hand, draw 3 cards.",
	}, core.ResolveCardEffect("Impatience"))
	defend := mustIroncladCard(t, catalog, "Defend")
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Hand = []*core.Card{defend}
	g.player.DrawPile = []*core.Card{bash, strike}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected Impatience to draw 2 cards when no Attacks are in hand, got hand size %d", got)
	}

	g.player.Hand = []*core.Card{strike}
	g.player.DrawPile = []*core.Card{bash, defend}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Impatience not to draw when an Attack is in hand, got hand size %d", got)
	}
}

func TestJackOfAllTrades_AddsRandomColorlessCardsToHand(t *testing.T) {
	g, _ := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Jack of All Trades",
		Type:     core.TypeSkill,
		Rarity:   core.RarityUncommon,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Add 1 random Colorless card into your hand. Exhaust.",
		DescPlus: "Add 2 random Colorless cards into your hand. Exhaust.",
		Exhaust:  true,
	}, core.ResolveCardEffect("Jack of All Trades"))

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Jack of All Trades to add 1 random Colorless card, got %d", got)
	}

	card.Upgrade()
	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected Jack of All Trades+ to add 2 more random Colorless cards, got hand size %d", got)
	}
}

func TestPurity_ExhaustsChosenCardsFromHand(t *testing.T) {
	g, catalog := newTestGame(t)
	card := core.NewCard(core.CardData{
		Name:     "Purity",
		Type:     core.TypeSkill,
		Rarity:   core.RarityUncommon,
		Cost:     0,
		CostPlus: 0,
		Desc:     "Exhaust up to 3 cards in your hand. Exhaust.",
		DescPlus: "Exhaust up to 5 cards in your hand. Exhaust.",
		Exhaust:  true,
	}, core.ResolveCardEffect("Purity"))
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	bash := mustIroncladCard(t, catalog, "Bash")
	g.player.Hand = []*core.Card{strike, defend, bash}
	g.queuedInputs = []uint{1, 2, 3}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Purity to exhaust 2 chosen cards, got hand size %d", got)
	}
	if got := len(g.player.ExhaustPile); got != 2 {
		t.Fatalf("expected Purity to move 2 cards to exhaust pile, got %d", got)
	}
	if got := g.player.Hand[0].Name; got != "Bash" {
		t.Fatalf("expected Bash to remain in hand, got %q", got)
	}
}

func TestChrysalis_ShufflesZeroCostSkillsIntoDrawPile(t *testing.T) {
	g, _ := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Chrysalis")
	before := len(g.player.DrawPile)

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.DrawPile); got != before+3 {
		t.Fatalf("expected Chrysalis to add 3 skills into draw pile, got size %d -> %d", before, got)
	}
	added := 0
	for i, c := range g.player.DrawPile {
		if c == nil {
			t.Fatalf("expected Chrysalis draw pile card %d to be non-nil", i)
		}
		if c.Type == core.TypeSkill && c.EffectiveCost() == 0 {
			added++
		}
	}
	if added < 3 {
		t.Fatalf("expected Chrysalis to add at least 3 zero-cost skills to draw pile, found %d", added)
	}
}

func TestHandOfGreed_GainsGoldOnlyOnFatalHit(t *testing.T) {
	t.Run("fatal hit grants gold", func(t *testing.T) {
		g, _ := newTestGame(t)
		card := mustColorlessCard(t, g.catalog, "Hand of Greed")
		target := newDummyEnemy(20)
		g.foes = []*en.Enemy{target}
		g.player.Gold = 10

		card.Effect(g, g.player, &target.Combatant, card)

		if got := target.HP; got != 0 {
			t.Fatalf("expected Hand of Greed to kill 20 HP target, got %d HP", got)
		}
		if got := g.player.Gold; got != 30 {
			t.Fatalf("expected fatal Hand of Greed to grant 20 gold, got %d", got)
		}
	})

	t.Run("non-fatal hit grants no gold", func(t *testing.T) {
		g, _ := newTestGame(t)
		card := mustColorlessCard(t, g.catalog, "Hand of Greed")
		target := newDummyEnemy(25)
		g.foes = []*en.Enemy{target}
		g.player.Gold = 10

		card.Effect(g, g.player, &target.Combatant, card)

		if got := target.HP; got != 5 {
			t.Fatalf("expected Hand of Greed to leave 25 HP target at 5 HP, got %d", got)
		}
		if got := g.player.Gold; got != 10 {
			t.Fatalf("expected non-fatal Hand of Greed to grant no gold, got %d", got)
		}
	})
}

func TestMagnetism_AddsColorlessCardsAtStartOfTurn(t *testing.T) {
	g, _ := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Magnetism")
	g.player.Hand = nil
	g.player.DrawPile = nil
	g.player.DiscardPile = nil

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected Magnetism not to add a card immediately, got hand size %d", got)
	}
	if got := g.player.MagnetismCount; got != 1 {
		t.Fatalf("expected Magnetism to set player magnetism count to 1, got %d", got)
	}

	runStartOfTurnEffects(g)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Magnetism to add 1 colorless card at start of turn, got hand size %d", got)
	}
	if g.player.Hand[0] == nil {
		t.Fatal("expected Magnetism-added card to be non-nil")
	}
}

func TestMagnetismPlus_AddsTwoColorlessCardsAtStartOfTurn(t *testing.T) {
	g, _ := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Magnetism")
	card.Upgrade()
	g.player.Hand = nil
	g.player.DrawPile = nil
	g.player.DiscardPile = nil

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected Magnetism+ not to add cards immediately, got hand size %d", got)
	}
	if got := g.player.MagnetismCount; got != 2 {
		t.Fatalf("expected Magnetism+ to set player magnetism count to 2, got %d", got)
	}

	runStartOfTurnEffects(g)

	if got := len(g.player.Hand); got != 2 {
		t.Fatalf("expected Magnetism+ to add 2 colorless cards at start of turn, got hand size %d", got)
	}
	for i, c := range g.player.Hand {
		if c == nil {
			t.Fatalf("expected Magnetism+-added card %d to be non-nil", i)
		}
	}
}

func TestMayhem_PlaysTopDrawCardDirectlyAtStartOfTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Mayhem")
	strike := mustIroncladCard(t, catalog, "Strike")
	bash := mustIroncladCard(t, catalog, "Bash")
	target := newDummyEnemy(20)
	g.foes = []*en.Enemy{target}
	g.player.Hand = nil
	g.player.DrawPile = []*core.Card{strike, bash}
	g.player.DiscardPile = nil

	card.Effect(g, g.player, nil, card)

	if !g.player.MayhemActive {
		t.Fatal("expected Mayhem to activate persistent power state")
	}
	if got := len(g.player.DrawPile); got != 2 {
		t.Fatalf("expected Mayhem not to play immediately, draw pile size = %d", got)
	}
	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected Mayhem not to add card to hand immediately, got %d", got)
	}
	if got := target.HP; got != 20 {
		t.Fatalf("expected Mayhem not to affect enemies immediately, got target HP %d", got)
	}

	g.PlayTopDrawCardDirect(true)

	if got := target.HP; got != 12 {
		t.Fatalf("expected Mayhem direct top-draw play to deal 8 damage from top-card Bash, got target HP %d", got)
	}
	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected Mayhem to play top draw card directly without adding it to hand, got %d cards in hand", got)
	}
	if got := len(g.player.DrawPile); got != 1 {
		t.Fatalf("expected Mayhem to consume exactly one top draw card, got draw pile size %d", got)
	}
	if got := g.player.DrawPile[0].Name; got != "Strike" {
		t.Fatalf("expected remaining draw pile card to be Strike after top-card Bash was played, got %q", got)
	}
}

func TestMayhem_RandomlyTargetsOneEnemyWhenTopCardNeedsSingleTarget(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Mayhem")
	strike := mustIroncladCard(t, catalog, "Strike")
	targetA := newDummyEnemy(20)
	targetB := newDummyEnemy(20)

	g.foes = []*en.Enemy{targetA, targetB}
	g.player.Hand = nil
	g.player.DrawPile = []*core.Card{strike}
	g.player.DiscardPile = nil

	card.Effect(g, g.player, nil, card)

	if !g.player.MayhemActive {
		t.Fatal("expected Mayhem to activate persistent power state")
	}

	g.PlayTopDrawCardDirect(true)

	damaged := 0
	if targetA.HP == 14 {
		damaged++
	}
	if targetB.HP == 14 {
		damaged++
	}
	if damaged != 1 {
		t.Fatalf("expected Mayhem to randomly target exactly one enemy with top-card Strike, got HPs %d and %d", targetA.HP, targetB.HP)
	}
	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected Mayhem direct-play path not to add the card to hand, got %d cards", got)
	}
	if got := len(g.player.DrawPile); got != 0 {
		t.Fatalf("expected Mayhem to consume the only draw-pile card, got %d cards left", got)
	}
}

func TestMetamorphosis_ShufflesZeroCostAttacksIntoDrawPile(t *testing.T) {
	g, _ := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Metamorphosis")
	before := len(g.player.DrawPile)

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.DrawPile); got != before+3 {
		t.Fatalf("expected Metamorphosis to add 3 attacks into draw pile, got size %d -> %d", before, got)
	}
	added := 0
	for _, c := range g.player.DrawPile {
		if c != nil && c.Type == core.TypeAttack && c.EffectiveCost() == 0 {
			added++
		}
	}
	if added < 3 {
		t.Fatalf("expected Metamorphosis to add at least 3 zero-cost attacks to draw pile, found %d", added)
	}
}

// Panache counts the five cards that follow it, not the card that lands it: the
// count stands at five to go the moment it resolves. It used to read a tally the
// turn had been keeping all along, so cards played before it counted too.
func TestPanache_CountsTheFiveThatFollowIt(t *testing.T) {
	g, catalog := newTestGame(t)
	target := newDummyEnemy(60)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 10
	g.player.Hand = []*core.Card{
		mustColorlessCard(t, catalog, "Panache"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
	}

	out := captureStdout(t, func() {
		for len(g.player.Hand) > 0 {
			g.playCard(0)
		}
	})

	// Once, on the fifth Strike — not a card early on the fourth.
	if got := strings.Count(out, "Panache deals 10 damage to all enemies."); got != 1 {
		t.Fatalf("expected exactly one blast, got %d:\n%s", got, out)
	}
	// Five Strikes at 6, and the blast: 60 - 30 - 10.
	if got := target.HP; got != 20 {
		t.Fatalf("expected 5 Strikes and one blast (60 → 20), got %d", got)
	}
}

// Cards played before Panache existed are not part of its five.
func TestPanache_IgnoresWhatCameBeforeIt(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.player.Energy = 20
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustColorlessCard(t, catalog, "Panache"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
	}

	out := captureStdout(t, func() {
		for len(g.player.Hand) > 0 {
			g.playCard(0)
		}
	})

	// The three Strikes after it, and no credit for the three before.
	if strings.Contains(out, "Panache deals") {
		t.Fatalf("expected no blast three cards in, got:\n%s", out)
	}
	if buffs := g.activeBuffSummary(); !strings.Contains(buffs, "3/5") {
		t.Fatalf("expected the count to stand at 3 of 5, got %q", buffs)
	}
}

// The five are a turn's worth: the count starts over with each turn.
func TestPanache_CountResetsEachTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.player.Energy = 10
	g.player.Hand = []*core.Card{
		mustColorlessCard(t, catalog, "Panache"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
	}

	captureStdout(t, func() {
		for len(g.player.Hand) > 0 {
			g.playCard(0)
		}
	})
	if buffs := g.activeBuffSummary(); !strings.Contains(buffs, "2/5") {
		t.Fatalf("expected 2 of 5 after two Strikes, got %q", buffs)
	}

	captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })

	if buffs := g.activeBuffSummary(); !strings.Contains(buffs, "0/5") {
		t.Fatalf("expected the new turn to start the count over, got %q", buffs)
	}
}

// And it says so on the buff line, like every other power.
func TestPanache_ShowsAmongTheBuffs(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(60)}
	g.player.Energy = 10
	g.player.Hand = []*core.Card{mustColorlessCard(t, catalog, "Panache")}

	captureStdout(t, func() { g.playCard(0) })

	buffs := g.activeBuffSummary()
	if !strings.Contains(buffs, "Panache 10") {
		t.Fatalf("expected Panache on the buff line, got %q", buffs)
	}
	if !strings.Contains(buffs, "0/5") {
		t.Fatalf("expected the card that landed it not to count, got %q", buffs)
	}
}

// A second Panache adds its damage to the first and is otherwise just another
// card played: it does not start a second count, and it does not reset the one
// running — but, unlike the Panache that created the power, it does count.
func TestPanache_StacksDamageAndCountsAsACardPlayed(t *testing.T) {
	g, catalog := newTestGame(t)
	target := newDummyEnemy(200)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 10
	g.player.Hand = []*core.Card{
		mustColorlessCard(t, catalog, "Panache"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustColorlessCard(t, catalog, "Panache"), // third of the five
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
	}

	out := captureStdout(t, func() {
		for len(g.player.Hand) > 0 {
			g.playCard(0)
		}
	})

	if got := strings.Count(out, "Panache deals 20 damage to all enemies."); got != 1 {
		t.Fatalf("expected one blast of the two Panaches' damage, got %d:\n%s", got, out)
	}
	// Four Strikes at 6, and the doubled blast: 200 - 24 - 20.
	if got := target.HP; got != 156 {
		t.Fatalf("expected 4 Strikes and one 20-damage blast (200 → 156), got %d", got)
	}
	if buffs := g.activeBuffSummary(); !strings.Contains(buffs, "Panache 20") {
		t.Fatalf("expected the two to stack to 20 damage, got %q", buffs)
	}
}

func TestSadisticNature_TriggersWhenPlayerAppliesDebuff(t *testing.T) {
	g, _ := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Sadistic Nature")
	trip := mustColorlessCard(t, g.catalog, "Trip")
	target1 := newDummyEnemy(20)
	target2 := newDummyEnemy(20)
	g.foes = []*en.Enemy{target1, target2}

	card.Effect(g, g.player, nil, card)

	if got := g.player.SadisticNature; got != 5 {
		t.Fatalf("expected Sadistic Nature to set damage to 5, got %d", got)
	}

	out := captureStdout(t, func() {
		trip.Effect(g, g.player, &target1.Combatant, trip)
	})

	if !strings.Contains(out, "Sadistic Nature deals 5 damage to all enemies.") {
		t.Fatalf("expected Sadistic Nature trigger log, got %q", out)
	}
	if got := target1.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected Trip to apply 2 Vulnerable to target, got %d", got)
	}
	if got := target1.HP; got != 15 {
		t.Fatalf("expected debuffed target to take only Sadistic Nature raw damage, got %d", got)
	}
	if got := target2.HP; got != 15 {
		t.Fatalf("expected non-debuffed enemy to still take Sadistic Nature raw damage, got %d", got)
	}
}

func TestTheBomb_DealsDamageAfterThreeEndTurns(t *testing.T) {
	g, _ := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "The Bomb")
	target := newDummyEnemy(60)
	g.foes = []*en.Enemy{target}

	card.Effect(g, g.player, nil, card)

	if got := g.player.PowerAmount(core.PowerTheBomb); got != 1 {
		t.Fatalf("expected The Bomb to light one fuse, got %d", got)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	if got := target.HP; got != 60 {
		t.Fatalf("expected The Bomb not to trigger on first end turn, got target HP %d", got)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	if got := target.HP; got != 60 {
		t.Fatalf("expected The Bomb not to trigger on second end turn, got target HP %d", got)
	}

	out := captureStdout(t, func() {
		g.endPlayerTurn()
	})

	// What The Bomb does is announced above the HP it takes off, not below it.
	blast := strings.Index(out, "The Bomb deals 40 damage to all enemies.")
	if blast < 0 {
		t.Fatalf("expected The Bomb trigger log, got %q", out)
	}
	if loss := strings.Index(out, "Dummy loses 40 HP."); loss < blast {
		t.Fatalf("expected the blast to be announced before the HP it takes off, got:\n%s", out)
	}
	if g.player.HasPower(core.PowerTheBomb) {
		t.Fatalf("expected The Bomb to be spent after going off, got %q", g.activeBuffSummary())
	}
	if got := target.HP; got != 20 {
		t.Fatalf("expected The Bomb to leave target at 20 HP, got %d", got)
	}
}

// A ticking Bomb says so on the buff line, and says how long is left.
func TestTheBomb_ShowsAmongTheBuffs(t *testing.T) {
	g, _ := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "The Bomb")
	g.foes = []*en.Enemy{newDummyEnemy(200)}

	card.Effect(g, g.player, nil, card)

	if buffs := g.activeBuffSummary(); !strings.Contains(buffs, "The Bomb (40 to all in 3 turns)") {
		t.Fatalf("expected The Bomb on the buff line, got %q", buffs)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	if buffs := g.activeBuffSummary(); !strings.Contains(buffs, "40 to all in 2 turns") {
		t.Fatalf("expected the fuse to have burned down a turn, got %q", buffs)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	if buffs := g.activeBuffSummary(); !strings.Contains(buffs, "40 to all at the end of this turn") {
		t.Fatalf("expected the last turn to read as the last turn, got %q", buffs)
	}
}

// Two copies are two fuses, each on its own three turns: the second neither
// resets the first nor folds its damage into it.
func TestTheBomb_SecondCopyIsItsOwnFuse(t *testing.T) {
	g, _ := newTestGame(t)
	first := mustColorlessCard(t, g.catalog, "The Bomb")
	second := mustColorlessCard(t, g.catalog, "The Bomb")
	second.Upgrade()
	target := newDummyEnemy(200)
	g.foes = []*en.Enemy{target}

	first.Effect(g, g.player, nil, first)
	captureStdout(t, func() { g.endPlayerTurn() })
	second.Effect(g, g.player, nil, second)

	if got := g.player.PowerAmount(core.PowerTheBomb); got != 2 {
		t.Fatalf("expected two fuses lit, got %d", got)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	out := captureStdout(t, func() { g.endPlayerTurn() })

	if !strings.Contains(out, "The Bomb deals 40 damage to all enemies.") {
		t.Fatalf("expected the first Bomb to go off on its own third turn, got:\n%s", out)
	}
	if got := target.HP; got != 160 {
		t.Fatalf("expected only the first Bomb to have gone off, got target HP %d", got)
	}
	if got := g.player.PowerAmount(core.PowerTheBomb); got != 1 {
		t.Fatalf("expected the second fuse to still be lit, got %d", got)
	}

	out = captureStdout(t, func() { g.endPlayerTurn() })
	if !strings.Contains(out, "The Bomb deals 50 damage to all enemies.") {
		t.Fatalf("expected the upgraded Bomb to go off a turn later for 50, got:\n%s", out)
	}
	if got := target.HP; got != 110 {
		t.Fatalf("expected the second Bomb to take off its own 50, got target HP %d", got)
	}
}

// Two lit on the same turn have the same three turns to burn, so they burn
// together: one entry on the buff line, and one blast for the sum rather than
// the same sentence twice.
func TestTheBomb_SameTurnCopiesBurnTogether(t *testing.T) {
	g, _ := newTestGame(t)
	first := mustColorlessCard(t, g.catalog, "The Bomb")
	second := mustColorlessCard(t, g.catalog, "The Bomb")
	second.Upgrade()
	target := newDummyEnemy(200)
	g.foes = []*en.Enemy{target}

	first.Effect(g, g.player, nil, first)
	second.Effect(g, g.player, nil, second)

	if got := g.player.PowerAmount(core.PowerTheBomb); got != 1 {
		t.Fatalf("expected the two to share one fuse, got %d", got)
	}
	if buffs := g.activeBuffSummary(); !strings.Contains(buffs, "The Bomb (90 to all in 3 turns)") {
		t.Fatalf("expected one buff-line entry for the 40 and the 50 together, got %q", buffs)
	}

	var out string
	for range 3 {
		out = captureStdout(t, func() { g.endPlayerTurn() })
	}

	if got := strings.Count(out, "The Bomb deals"); got != 1 {
		t.Fatalf("expected one blast announced, got %d in:\n%s", got, out)
	}
	if !strings.Contains(out, "The Bomb deals 90 damage to all enemies.") {
		t.Fatalf("expected the blast to be worth both, got:\n%s", out)
	}
	// One instance of damage, not two: an Intangible enemy would take 1, not 2.
	if got := strings.Count(out, "Dummy loses"); got != 1 {
		t.Fatalf("expected one hit on the enemy, got %d in:\n%s", got, out)
	}
	if got := target.HP; got != 110 {
		t.Fatalf("expected 90 off the enemy, got HP %d", got)
	}
}

// The blast is raw damage: Strength and Vulnerable have no say in it, and only
// Block stands between it and an enemy's HP.
func TestTheBomb_DamageIsRawButBlocked(t *testing.T) {
	g, _ := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "The Bomb")
	weakened := newDummyEnemy(200)
	shielded := newDummyEnemy(200)
	shielded.Block = 10
	g.foes = []*en.Enemy{weakened, shielded}
	g.player.Strength = 5
	weakened.AddPower(core.PowerVulnerable, 3)

	card.Effect(g, g.player, nil, card)
	for range 3 {
		captureStdout(t, func() { g.endPlayerTurn() })
	}

	if got := weakened.HP; got != 160 {
		t.Fatalf("expected Strength and Vulnerable to leave the 40 alone, got HP %d", got)
	}
	if got := shielded.HP; got != 170 {
		t.Fatalf("expected Block to absorb 10 of the 40, got HP %d", got)
	}
}

func TestThinkingAhead_DrawsTwoThenPutsChosenCardOnTopOfDrawPile(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Thinking Ahead")
	strike := mustIroncladCard(t, catalog, "Strike")
	bash := mustIroncladCard(t, catalog, "Bash")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.Hand = nil
	g.player.DrawPile = []*core.Card{strike, bash, defend}
	g.queuedInputs = []uint{2}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Thinking Ahead to leave 1 card in hand after putting 1 back, got %d", got)
	}
	if got := len(g.player.DrawPile); got != 2 {
		t.Fatalf("expected Thinking Ahead to leave 2 cards in draw pile, got %d", got)
	}
	if got := g.player.DrawPile[len(g.player.DrawPile)-1].Name; got != "Bash" {
		t.Fatalf("expected Thinking Ahead to put Bash on top of draw pile, got %q", got)
	}
	if got := g.player.Hand[0].Name; got != "Defend" {
		t.Fatalf("expected Defend to remain in hand, got %q", got)
	}
}

func TestTransmutation_SpendsAllEnergyAndAddsZeroCostColorlessCardsToHand(t *testing.T) {
	g, _ := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Transmutation")
	g.player.Hand = []*core.Card{card}
	g.player.Energy = 3

	// Played through the driver, which is what charges an X card and fixes X.
	g.playCard(0)

	if got := g.player.Energy; got != 0 {
		t.Fatalf("expected Transmutation to spend all energy, got %d", got)
	}
	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected Transmutation to add 3 colorless cards to hand, got %d", got)
	}
	for i, c := range g.player.Hand {
		if c == nil {
			t.Fatalf("expected Transmutation-added card %d to be non-nil", i)
		}
		if got := c.EffectiveCost(); got != 0 {
			t.Fatalf("expected Transmutation-added card %q to cost 0 this turn, got %d", c.Name, got)
		}
	}
}

func TestViolence_MovesAttacksFromDrawPileToHand(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustColorlessCard(t, g.catalog, "Violence")
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	bash := mustIroncladCard(t, catalog, "Bash")
	inflame := mustIroncladCard(t, catalog, "Inflame")
	clash := mustIroncladCard(t, catalog, "Clash")
	g.player.Hand = nil
	g.player.DrawPile = []*core.Card{strike, defend, bash, inflame, clash}

	card.Effect(g, g.player, nil, card)

	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected Violence to move 3 attacks to hand, got %d", got)
	}
	if got := len(g.player.DrawPile); got != 2 {
		t.Fatalf("expected Violence to remove 3 attacks from draw pile, got %d cards left", got)
	}
	for i, c := range g.player.Hand {
		if c == nil {
			t.Fatalf("expected Violence-added hand card %d to be non-nil", i)
		}
		if c.Type != core.TypeAttack {
			t.Fatalf("expected Violence to add only attacks to hand, got %s", c.Type)
		}
	}
	if got := g.player.DrawPile[0].Name; got != "Defend" {
		t.Fatalf("expected Defend to remain in draw pile, got %q", got)
	}
	if got := g.player.DrawPile[1].Name; got != "Inflame" {
		t.Fatalf("expected Inflame to remain in draw pile, got %q", got)
	}
}

// Dark Shackles buys one turn: the enemy swings weakened, then takes its
// Strength back at the end of its own turn rather than carrying the loss for the
// rest of the fight.
func TestDarkShackles_StrengthReturnsAtTheEndOfTheEnemysTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(200)
	foe.Strength = 5
	g.foes = []*en.Enemy{foe}
	g.initCombat()

	shackles := mustColorlessCard(t, catalog, "Dark Shackles")
	captureStdout(t, func() { shackles.Effect(g, g.player, &foe.Combatant, shackles) })

	if foe.Strength != -4 {
		t.Fatalf("expected 9 Strength off a Strength of 5, got %d", foe.Strength)
	}
	if got := foe.PowerAmount(core.PowerGainStrength); got != 9 {
		t.Fatalf("expected the enemy to carry the 9-Strength restore, got %d", got)
	}

	// The end of the enemy's own turn — the same tick runEnemyTurns runs.
	captureStdout(t, func() { foe.TickPowersEndOfTurn(g) })

	if foe.Strength != 5 {
		t.Fatalf("expected the Strength back at the end of the enemy's turn, got %d", foe.Strength)
	}
	if foe.HasPower(core.PowerGainStrength) {
		t.Fatalf("expected the restore to be spent once it fired")
	}

	// And it does not keep giving: a second turn adds nothing.
	captureStdout(t, func() { foe.TickPowersEndOfTurn(g) })
	if foe.Strength != 5 {
		t.Fatalf("expected Strength to stay at 5, got %d", foe.Strength)
	}
}

// An Artifact charge that eats the Strength loss must not leave a restore
// behind, or the shackles would hand the enemy free Strength.
func TestDarkShackles_AbsorbedByArtifactLeavesNoRestore(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(200)
	foe.Strength = 5
	foe.AddPower(core.PowerArtifact, 1)
	g.foes = []*en.Enemy{foe}
	g.initCombat()

	shackles := mustColorlessCard(t, catalog, "Dark Shackles")
	captureStdout(t, func() { shackles.Effect(g, g.player, &foe.Combatant, shackles) })

	if foe.Strength != 5 {
		t.Fatalf("expected Artifact to absorb the loss, got Strength %d", foe.Strength)
	}
	if foe.HasPower(core.PowerGainStrength) {
		t.Fatalf("expected no restore banked when nothing was taken")
	}

	captureStdout(t, func() { foe.TickPowersEndOfTurn(g) })
	if foe.Strength != 5 {
		t.Fatalf("expected Strength to stay at 5, got %d", foe.Strength)
	}
}

// The same, driven through a real enemy phase: the restore is reached by the
// end-of-turn tick runEnemyTurns already runs for every enemy.
func TestDarkShackles_RestoreFiresInTheEnemyPhase(t *testing.T) {
	g, catalog := newTestGame(t)
	mass := en.NewWrithingMass(g.rng)
	g.foes = []*en.Enemy{mass}
	g.initCombat()
	g.player.HP, g.player.MAX_HP = 400, 400

	shackles := mustColorlessCard(t, catalog, "Dark Shackles")
	captureStdout(t, func() { shackles.Effect(g, g.player, &mass.Combatant, shackles) })
	if mass.Strength != -9 {
		t.Fatalf("expected the Mass shackled to -9 Strength, got %d", mass.Strength)
	}

	runEnemyPhase(t, g)

	if mass.Strength != 0 {
		t.Fatalf("expected the Mass to shrug the shackles off after its turn, got %d", mass.Strength)
	}
}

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

// mustCatalogCard builds any card in the catalog by name, for the special ones
// no class pool holds — Apparition is handed out by an event, not drafted.
func mustCatalogCard(t *testing.T, catalog *cards.Catalog, name string) *core.Card {
	t.Helper()
	data, ok := catalog.FindCardData(name)
	if !ok {
		t.Fatalf("missing card %q in the catalog", name)
	}
	return core.NewCard(data, core.ResolveCardEffect(name))
}

// Apparition was registered as a no-op, so the Council of Ghosts' whole payout
// did nothing: five cards that exhausted themselves for free. It grants the
// Intangible turn it advertises, which caps every hit of the enemy phase at 1.
func TestApparition_GrantsAnIntangibleTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 40, 40
	chosen := en.NewChosen(core.NewRng(1)) // opens on Poke, 5 damage twice
	g.foes = []*en.Enemy{chosen}
	g.player.Hand = []*core.Card{mustCatalogCard(t, catalog, "Apparition")}

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.PowerAmount(core.PowerIntangible); got != 1 {
		t.Fatalf("expected Intangible 1, got %d", got)
	}
	// The intent has to say so too, or the player cannot see the turn is safe.
	if intent := chosen.Intent(g.player); !strings.Contains(intent, "1 * 2") {
		t.Fatalf("expected the 5×2 Poke to preview as 1×2 while Intangible, got %q", intent)
	}

	captureStdout(t, func() { g.runEnemyTurns() })

	if got := g.player.HP; got != 38 {
		t.Fatalf("expected two hits capped at 1 HP each, HP %d", got)
	}
}

// It is a buff, and it belongs on the buff line rather than among the debuffs.
func TestApparition_IntangibleReadsAsABuff(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = []*core.Card{mustCatalogCard(t, catalog, "Apparition")}
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	captureStdout(t, func() { g.playCard(0) })

	if buffs := g.activeBuffSummary(); !strings.Contains(buffs, "Intangible 1") {
		t.Fatalf("expected Intangible on the buff line, got %q", buffs)
	}
	if debuffs := g.activeDebuffSummary(); strings.Contains(debuffs, "Intangible") {
		t.Fatalf("expected Intangible not to read as a debuff, got %q", debuffs)
	}
}

// One turn means one: it covers the enemy phase it was played into and is gone
// by the next one.
func TestApparition_LastsOneTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = []*core.Card{mustCatalogCard(t, catalog, "Apparition")}
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	captureStdout(t, func() {
		g.playCard(0)
		g.endPlayerTurn()
		g.runEnemyTurns()
		g.player.TickDebuffDurationsPlayer()
	})

	if g.player.HasPower(core.PowerIntangible) {
		t.Fatalf("expected the Intangible turn to have expired, got %d",
			g.player.PowerAmount(core.PowerIntangible))
	}
}

// Bite is what the Vampires trade every Strike for, and it was a no-op — the
// event took the deck apart and gave nothing back. It deals its damage and
// feeds on a flat 2, whatever the blow landed on.
func TestBite_DealsDamageAndHeals(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 40, 80
	foe := newDummyEnemy(30)
	g.foes = []*en.Enemy{foe}
	g.player.Hand = []*core.Card{mustCatalogCard(t, catalog, "Bite")}

	captureStdout(t, func() { g.playCard(0) })

	if got := foe.HP; got != 23 {
		t.Fatalf("expected Bite to deal 7 damage (30 → 23), got %d", got)
	}
	if got := g.player.HP; got != 42 {
		t.Fatalf("expected Bite to heal 2 HP (40 → 42), got %d", got)
	}
}

// Upgraded it bites deeper and drinks more.
func TestBitePlus_DealsEightAndHealsThree(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 40, 80
	foe := newDummyEnemy(30)
	g.foes = []*en.Enemy{foe}
	bite := mustCatalogCard(t, catalog, "Bite")
	bite.Upgrade()
	g.player.Hand = []*core.Card{bite}

	captureStdout(t, func() { g.playCard(0) })

	if got := foe.HP; got != 22 {
		t.Fatalf("expected Bite+ to deal 8 damage (30 → 22), got %d", got)
	}
	if got := g.player.HP; got != 43 {
		t.Fatalf("expected Bite+ to heal 3 HP (40 → 43), got %d", got)
	}
}

// The hand has to price the bite it is about to take, like any other Attack.
func TestBite_PreviewsItsDamage(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.Hand = []*core.Card{mustCatalogCard(t, catalog, "Bite")}

	out := captureStdout(t, func() { g.printCombatState() })

	if !strings.Contains(out, "→ 7 dmg") {
		t.Fatalf("expected the hand to preview Bite's 7 damage, got:\n%s", out)
	}
}

// J.A.X. is the Augmenter's free sample: 3 HP for 2 Strength, and the HP is
// lost to a card, so Rupture and its family count it.
func TestJAX_TradesHPForStrength(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 40, 80
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.AddPower(core.PowerRupture, 1)
	g.player.Hand = []*core.Card{mustCatalogCard(t, catalog, "J.A.X.")}

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.HP; got != 37 {
		t.Fatalf("expected J.A.X. to cost 3 HP (40 → 37), got %d", got)
	}
	// 2 from the card, 1 more from the Rupture that watched it happen.
	if got := g.player.Strength; got != 3 {
		t.Fatalf("expected 2 Strength from J.A.X. and 1 from Rupture, got %d", got)
	}
}

func TestJAXPlus_GivesThreeStrength(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 40, 80
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	jax := mustCatalogCard(t, catalog, "J.A.X.")
	jax.Upgrade()
	g.player.Hand = []*core.Card{jax}

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.Strength; got != 3 {
		t.Fatalf("expected J.A.X.+ to give 3 Strength, got %d", got)
	}
	if got := g.player.HP; got != 37 {
		t.Fatalf("expected the upgrade to still cost 3 HP, got %d", got)
	}
}

// Mind Blast throws the draw pile: the hit is however many cards are left in it,
// and it was resolving to the no-op fallback — an Uncommon colorless card any
// Discovery or Toolbox could hand you, doing nothing at all.
func TestMindBlast_DealsTheDrawPileSize(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(60)
	g.foes = []*en.Enemy{foe}
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	g.player.Hand = []*core.Card{mustCatalogCard(t, catalog, "Mind Blast")}

	captureStdout(t, func() { g.playCard(0) })

	if got := foe.HP; got != 57 {
		t.Fatalf("expected 3 damage for a 3-card draw pile (60 → 57), got %d", got)
	}
}

// An empty pile is a wasted card, and the hand says so before it is played.
func TestMindBlast_PreviewsAndDealsZeroOnAnEmptyPile(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(60)
	g.foes = []*en.Enemy{foe}
	g.player.DrawPile = nil
	g.player.Hand = []*core.Card{mustCatalogCard(t, catalog, "Mind Blast")}

	if got := g.attackDamageTag(g.player.Hand[0]); got != "  → 0 dmg" {
		t.Fatalf("expected the hand to preview 0 for an empty pile, got %q", got)
	}

	captureStdout(t, func() { g.playCard(0) })
	if got := foe.HP; got != 60 {
		t.Fatalf("expected no damage from an empty pile, got %d", got)
	}
}

// The hand prices it off the live pile, the way Body Slam is priced off Block.
func TestMindBlast_PreviewsTheLivePile(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.DrawPile = make([]*core.Card, 7)
	for i := range g.player.DrawPile {
		g.player.DrawPile[i] = mustIroncladCard(t, catalog, "Strike")
	}
	g.player.Hand = []*core.Card{mustCatalogCard(t, catalog, "Mind Blast")}

	out := captureStdout(t, func() { g.printCombatState() })

	if !strings.Contains(out, "→ 7 dmg") {
		t.Fatalf("expected the hand to preview the 7-card pile, got:\n%s", out)
	}
}

// Its printed damage is nothing, so it is no weapon to a Wing Statue however
// full the draw pile happens to be.
func TestMindBlast_IsNotAHeavyAttack(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustCatalogCard(t, catalog, "Mind Blast")}
	g.player.DrawPile = make([]*core.Card, 30)

	if labels := choiceLabels(availableChoices(g, NewWingStatueEvent())); labels["Destroy"] {
		t.Fatalf("expected Mind Blast not to count as a 10-damage Attack, got %v", labels)
	}
}

// Finesse+ is 4 Block, not the 2 it was printed with: the upgrade was written
// into the card's description and nowhere else (data/Slay the Spire
// Reference.xlsx, "Gain 2 (4) Block").
func TestFinesseUpgradeGainsFourBlock(t *testing.T) {
	g, catalog := newTestGame(t)
	finesse := mustColorlessCard(t, catalog, "Finesse")
	finesse.Upgrade()
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.player.Hand = []*core.Card{finesse}
	g.player.Energy = 3
	g.player.Block = 0

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.Block; got != 4 {
		t.Fatalf("expected Finesse+ to grant 4 Block, got %d", got)
	}
	info, ok := core.BlockPreview(g.player, finesse)
	if !ok || info.Amount != 4 {
		t.Fatalf("expected the hand tag to promise 4 Block, got %d (ok=%v)", info.Amount, ok)
	}
}
