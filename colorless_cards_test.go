package main

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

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
