package main

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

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

