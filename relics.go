package main

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/core"
)

func (g *Game) relicRewardCardCount(base int) int {
	if g == nil || g.player == nil {
		return base
	}
	if core.HasRelic(g.player.Relics, "Question Card") {
		return base + 1
	}
	return base
}

func (g *Game) chooseCardReward(rewards []core.CardData, title string) bool {
	if len(rewards) == 0 {
		return false
	}

	fmt.Println(title)
	for i, c := range rewards {
		fmt.Printf("    %d. %s (%s) [%s] %s\n", i+1, c.Name, c.Type, core.FormatCost(c.Cost), c.Desc)
	}
	fmt.Printf("    %d. Skip\n", len(rewards)+1)

	choice := g.Read(uint8(len(rewards) + 1))
	if choice >= 1 && choice <= uint(len(rewards)) {
		card := rewards[choice-1]
		g.AddCardToDeck(core.NewCard(card, core.ResolveCardEffect(card.Name)))
		fmt.Printf("  Added %s to your deck.\n", card.Name)
		return true
	}

	fmt.Println("  Skipped card reward.")
	return false
}

func (g *Game) applyRelicPickupEffects(relic core.Relic) {
	switch relic.Name {
	case "Lee's Waffle":
		g.player.MAX_HP += 7
		g.player.HP = g.player.MAX_HP
		fmt.Printf("  Lee's Waffle raises your Max HP to %d and fully heals you.\n", g.player.MAX_HP)
	case "Strawberry":
		g.player.MAX_HP += 7
		g.player.HP += 7
		fmt.Printf("  Strawberry raises your Max HP to %d.\n", g.player.MAX_HP)
	case "Pear":
		g.player.MAX_HP += 10
		g.player.HP += 10
		fmt.Printf("  Pear raises your Max HP to %d.\n", g.player.MAX_HP)
	case "Mango":
		g.player.MAX_HP += 14
		g.player.HP += 14
		fmt.Printf("  Mango raises your Max HP to %d.\n", g.player.MAX_HP)
	case "Old Coin":
		fmt.Println("  Old Coin grants 300 gold.")
		g.GainGold(300)
	case "War Paint":
		skills := make([]int, 0, len(g.player.Deck))
		for i, c := range g.player.Deck {
			if c != nil && c.Type == core.TypeSkill && !c.Upgraded {
				skills = append(skills, i)
			}
		}
		for upgraded := 0; upgraded < 2 && len(skills) > 0; upgraded++ {
			choice := g.rng.Intn(len(skills))
			idx := skills[choice]
			g.UpgradeDeckCard(idx)
			skills = append(skills[:choice], skills[choice+1:]...)
		}
	case "Whetstone":
		attacks := make([]int, 0, len(g.player.Deck))
		for i, c := range g.player.Deck {
			if c != nil && c.Type == core.TypeAttack && !c.Upgraded {
				attacks = append(attacks, i)
			}
		}
		for upgraded := 0; upgraded < 2 && len(attacks) > 0; upgraded++ {
			choice := g.rng.Intn(len(attacks))
			idx := attacks[choice]
			g.UpgradeDeckCard(idx)
			attacks = append(attacks[:choice], attacks[choice+1:]...)
		}
	case "Cauldron":
		g.resolveCauldron()
	case "Dolly's Mirror":
		g.resolveDollysMirror()
	case "Orrery":
		g.resolveOrrery()
	}
}

func (g *Game) obtainRelic(relic core.Relic) {
	g.player.Relics = append(g.player.Relics, relic)
	g.applyRelicPickupEffects(relic)
}

// resolveCauldron brews 5 random potions on pickup. AddPotion prompts to
// discard when the belt is full, so a full belt still lets the player keep the
// brews they want.
func (g *Game) resolveCauldron() {
	pool := core.BasicPotionPool()
	if len(pool) == 0 {
		return
	}
	fmt.Println("  Cauldron brews 5 random potions.")
	for range 5 {
		g.AddPotion(pool[g.rng.Intn(len(pool))])
	}
}

func (g *Game) resolveToolbox() {
	if g.catalog == nil || len(g.catalog.Colorless) == 0 {
		return
	}

	offers := g.toolboxGenerateOffers(3)
	if len(offers) == 0 {
		return
	}

	fmt.Println("  Toolbox offers a Colorless card:")
	for i, card := range offers {
		fmt.Printf("    %d. %s [%s] %s\n", i+1, card.Name, core.FormatCost(card.Cost), card.Desc)
	}
	choice := g.Read(uint8(len(offers)))
	card := core.NewCard(offers[choice-1], core.ResolveCardEffect(offers[choice-1].Name))
	g.AddCardToHand(card)
	fmt.Printf("  Toolbox adds %s to your hand.\n", card.Name)
	g.player.ToolboxPending = false
}

func (g *Game) resolveDollysMirror() {
	if len(g.player.Deck) == 0 {
		fmt.Println("  Dolly's Mirror finds no card to copy.")
		return
	}

	fmt.Println("  Dolly's Mirror: choose a card to duplicate:")
	for i, c := range g.player.Deck {
		name := c.Name
		if c.Upgraded {
			name += "+"
		}
		fmt.Printf("    %d. %s\n", i+1, name)
	}
	choice := g.Read(uint8(len(g.player.Deck)))
	copyCard := g.player.Deck[choice-1].Clone()
	g.AddCardToDeck(copyCard)
	fmt.Printf("  Dolly's Mirror duplicates %s.\n", copyCard.Name)
}

func (g *Game) resolveOrrery() {
	if g.player == nil || g.player.Pool == nil {
		return
	}

	const orreryPicks = 5
	fmt.Printf("  Orrery offers %d cards to add to your deck:\n", orreryPicks)
	for i := range orreryPicks {
		rewards := g.player.GenCardReward(g.rng, 3)
		if len(rewards) == 0 {
			return
		}
		// Each pick stands on its own. Skipping one forfeits that card only —
		// the remaining picks still come, so a single unwanted set of three
		// cannot cost the player the rest of the relic.
		g.chooseCardReward(rewards, fmt.Sprintf("  Choose a card to add to your deck (%d of %d):", i+1, orreryPicks))
	}
}
