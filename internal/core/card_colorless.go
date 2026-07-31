package core

import "fmt"

func chooseOneOfThreeRandomColorlessToHand(g interface {
	PileMutationAndRandomCardSource
}, chooser interface {
	ChooseCardFromSlice(string, []*Card, bool) int
}, card *Card) {
	if g == nil || chooser == nil {
		return
	}
	offers := g.RandomColorlessCards(3)
	if len(offers) == 0 {
		return
	}
	choice := chooser.ChooseCardFromSlice("Choose 1 of 3 random cards to add into your hand:", offers, true)
	if choice < 0 || choice >= len(offers) {
		return
	}
	selected := offers[choice]
	if selected == nil {
		return
	}
	selected.SetTempCost(0)
	if card != nil && card.IsUpgraded() {
		selected.Upgrade()
	}
	g.AddCardToHand(selected)
}

func moveHandCardToDrawBottomAtZeroCost(g HandSelectionAndPileMutationState, idx int) {
	if g == nil {
		return
	}
	hand := g.CurrentHand()
	if idx < 0 || idx >= len(hand) {
		return
	}
	target := hand[idx]
	if target == nil {
		return
	}
	target.SetCombatCost(0)
	g.MoveHandToDrawBottom(idx)
}

func exhaustChosenHandCards(g HandSelectionAndPileMutationState, prompt string, limit int) {
	if g == nil || limit <= 0 || len(g.CurrentHand()) == 0 {
		return
	}
	selected := g.ChooseCardsFromHand(prompt, min(limit, len(g.CurrentHand())))
	for i := len(selected) - 1; i >= 0; i-- {
		g.ExhaustHandCard(selected[i])
	}
}

func MakeMadness() *Card {
	return &Card{
		CardData: CardData{
			Name:     "Madness",
			Type:     TypeSkill,
			Rarity:   RarityUncommon,
			Cost:     1,
			CostPlus: 0,
			Desc:     "A random card in your hand costs 0 for the rest of combat. Exhaust.",
			DescPlus: "A random card in your hand costs 0 for the rest of combat. Exhaust.",
			Exhaust:  true,
		},
		Effect: ResolveCardEffect("Madness"),
	}
}

func addRandomCardsToHand(g PileMutationState, cards []*Card, tempCost *int) {
	addRandomCardsToHandAtTempCost(g, cards, tempCost)
}

func shuffleRandomCardsIntoDraw(g PileMutationState, cards []*Card, combatCost *int) {
	shuffleRandomCardsIntoDrawAtCombatCost(g, cards, combatCost)
}

func init() {
	RegisterCardEffects(map[string]CardEffect{
		// The Intangible is the whole of Apparition: Ethereal and Exhaust are
		// flags the card data carries, and the turn it covers is this. Granted
		// through GainIntangible, so it arrives armed — it covers the enemy phase
		// that follows and expires at the next tick, which is what one turn of
		// Intangible means.
		"Apparition": func(_ GameState, r *Role, _ *Combatant, _ *Card) {
			if r == nil {
				return
			}
			r.GainIntangible(1)
			fmt.Printf("  %s flickers out of phase. (Intangible %d)\n",
				r.Name, r.PowerAmount(PowerIntangible))
		},
		// Bite is what the Vampires leave you with in place of your Strikes: the
		// same swing, and a sip of it back. The heal is a flat 2 whatever the
		// blow actually did, so a Bite into a full Block still feeds you.
		"Bite": func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 7, 8)))
			if g != nil {
				g.Heal(upgradedValue(card, 2, 3))
			}
		},
		// J.A.X. is the Augmenter's sample: 3 HP for Strength, free to play and
		// gone as soon as it is. The HP is lost to a card, so Rupture and the
		// rest of that family count it.
		"J.A.X.": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g != nil {
				g.LoseHP(3)
				g.RecordLoseHPFromCard(3)
			}
			if r != nil {
				r.ApplyBuff(&r.Combatant, BuffStrength, upgradedValue(card, 2, 3))
			}
		},
		// Mind Blast throws the draw pile at them: however many cards are left in
		// it is the hit, and an empty pile is a wasted card. The upgrade buys the
		// cost down rather than the damage up, so both sides read the pile.
		"Mind Blast": func(_ GameState, r *Role, target *Combatant, _ *Card) {
			if r == nil {
				return
			}
			r.DealDamage(target, uint(len(r.DrawPile)))
		},
		"Madness": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			candidates := make([]*Card, 0, len(g.CurrentHand()))
			for _, c := range g.CurrentHand() {
				if c != nil && c != card {
					candidates = append(candidates, c)
				}
			}
			if len(candidates) == 0 {
				return
			}

			target := candidates[g.RandomIndex(len(candidates))]
			target.SetCombatCost(0)
		},
		"Bandage Up": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			heal := 4
			if card != nil && card.IsUpgraded() {
				heal = 6
			}
			g.Heal(heal)
		},
		"Blind": func(g GameState, r *Role, target *Combatant, card *Card) {
			if target == nil {
				return
			}
			amt := 2
			if card != nil && card.IsUpgraded() {
				amt = 3
			}
			r.ApplyBuff(target, BuffWeak, amt)
		},
		"Dark Shackles": func(g GameState, r *Role, target *Combatant, card *Card) {
			if target == nil {
				return
			}
			amt := -9
			if card != nil && card.IsUpgraded() {
				amt = -15
			}
			// The loss is only for the turn, so the target carries the restore
			// itself: Gain Strength hands it back at the end of its own turn,
			// after the attack the shackles were bought to blunt. Only banked if
			// the loss actually landed — an Artifact charge absorbing it would
			// otherwise hand the enemy the Strength back as a gain.
			if r.ApplyBuff(target, BuffStrength, amt) {
				target.AddPower(PowerGainStrength, -amt)
			}
		},
		"Deep Breath": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			g.MoveDiscardToDraw()
			g.ShuffleDraw()
			draw := 1
			if card != nil && card.IsUpgraded() {
				draw = 2
			}
			g.DrawCards(draw)
		},
		"Discovery": func(g GameState, r *Role, _ *Combatant, card *Card) {
			switch chooser := g.(type) {
			case interface {
				ChooseCardFromSlice(string, []*Card, bool) int
			}:
				chooseOneOfThreeRandomColorlessToHand(g, chooser, card)
			}
		},
		"Dramatic Entrance": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			dmg := 8
			if card != nil && card.IsUpgraded() {
				dmg = 12
			}
			g.ForEachEnemy(func(e *Combatant) {
				r.DealDamage(e, uint(dmg))
			})
		},
		"Chrysalis": func(g GameState, r *Role, _ *Combatant, card *Card) {
			count := 3
			if card != nil && card.IsUpgraded() {
				count = 5
			}
			zero := 0
			shuffleRandomCardsIntoDraw(g, g.RandomCardsByType(TypeSkill, count), &zero)
		},
		"Forethought": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			if card != nil && card.IsUpgraded() {
				selected := g.ChooseCardsFromHand("Choose any number of cards to put on the bottom of your draw pile. They cost 0 until played.", len(g.CurrentHand()))
				for i := len(selected) - 1; i >= 0; i-- {
					moveHandCardToDrawBottomAtZeroCost(g, selected[i])
				}
				return
			}
			idx := g.ChooseHandCard("Choose a card to put on the bottom of your draw pile. It costs 0 until played.", true)
			if idx >= 0 {
				moveHandCardToDrawBottomAtZeroCost(g, idx)
			}
		},
		"Impatience": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			for _, c := range g.CurrentHand() {
				if c != nil && c.Type == TypeAttack {
					return
				}
			}
			draw := 2
			if card != nil && card.IsUpgraded() {
				draw = 3
			}
			g.DrawCards(draw)
		},
		"Enlightenment": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			for _, c := range g.CurrentHand() {
				if c == nil || c.Unplayable {
					continue
				}
				cost := c.EffectiveCost()
				if cost > 1 {
					if card != nil && card.IsUpgraded() {
						c.SetCombatCost(1)
					} else {
						c.SetTempCost(1)
					}
				}
			}
		},
		"Finesse": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if r != nil {
				r.GainBlock(2)
			}
			if g != nil {
				g.DrawCards(1)
			}
		},
		"Flash of Steel": func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, 3)
			if g != nil {
				g.DrawCards(1)
			}
		},
		"Good Instincts": func(g GameState, r *Role, _ *Combatant, card *Card) {
			block := 6
			if card != nil && card.IsUpgraded() {
				block = 9
			}
			if r != nil {
				r.GainBlock(uint(block))
			}
		},
		"Jack of All Trades": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			count := 1
			if card != nil && card.IsUpgraded() {
				count = 2
			}
			for range count {
				random := g.RandomColorlessCard()
				if random == nil {
					continue
				}
				g.AddCardToHand(random)
			}
		},
		"Hand of Greed": func(g GameState, r *Role, target *Combatant, card *Card) {
			if target == nil {
				return
			}
			dmg := 20
			reward := 20
			if card != nil && card.IsUpgraded() {
				dmg = 25
				reward = 25
			}
			hpBefore := target.HP
			blockBefore := target.Block
			r.DealDamage(target, uint(dmg))
			if g == nil {
				return
			}
			g.RecordAttackResult(target, hpBefore, target.HP, blockBefore)
			if g.LastAttackWasFatal() {
				g.GainGold(reward)
			}
		},
		"Magnetism": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.MagnetismCount = 1
			if card != nil && card.IsUpgraded() {
				r.MagnetismCount = 2
			}
		},
		"Panacea": func(g GameState, r *Role, _ *Combatant, card *Card) {
			amt := 1
			if card != nil && card.IsUpgraded() {
				amt = 2
			}
			r.ApplyBuff(&r.Combatant, BuffArtifact, amt)
		},
		"Panic Button": func(g GameState, r *Role, _ *Combatant, card *Card) {
			block := 30
			if card != nil && card.IsUpgraded() {
				block = 40
			}
			r.GainBlock(uint(block))
			r.NoBlockFromCardsTurns = 2
		},
		"Purity": func(g GameState, r *Role, _ *Combatant, card *Card) {
			exhaustChosenHandCards(g, "Choose cards to Exhaust.", upgradedValue(card, 3, 5))
		},
		"Panache": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.PanacheDamage = 10
			if card != nil && card.IsUpgraded() {
				r.PanacheDamage = 14
			}
			if r.PanacheDamage == 0 {
				r.PanacheCardsPlayed = 0
			}
		},
		"Sadistic Nature": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.SadisticNature = 5
			if card != nil && card.IsUpgraded() {
				r.SadisticNature = 7
			}
		},
		"Swift Strike": MakeAttackEffect(7, 10),
		"Trip": func(g GameState, r *Role, target *Combatant, card *Card) {
			if g == nil {
				return
			}
			if card != nil && card.IsUpgraded() {
				g.ForEachEnemy(func(e *Combatant) {
					r.ApplyBuff(e, BuffVulnerable, 2)
				})
				return
			}
			if target == nil {
				return
			}
			r.ApplyBuff(target, BuffVulnerable, 2)
		},
		"Apotheosis": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			upgradeIfPlayable := func(c *Card) {
				if c == nil || c.Type == TypeStatus {
					return
				}
				c.Upgrade()
			}
			for _, c := range g.CurrentHand() {
				upgradeIfPlayable(c)
			}
			for _, c := range g.CurrentDrawPile() {
				upgradeIfPlayable(c)
			}
			for _, c := range g.CurrentDiscard() {
				upgradeIfPlayable(c)
			}
			for _, c := range g.CurrentExhaust() {
				upgradeIfPlayable(c)
			}
		},
		"Master of Strategy": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			draw := 3
			if card != nil && card.IsUpgraded() {
				draw = 4
			}
			g.DrawCards(draw)
		},
		"Mayhem": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.MayhemActive = true
		},
		"Metamorphosis": func(g GameState, r *Role, _ *Combatant, card *Card) {
			count := 3
			if card != nil && card.IsUpgraded() {
				count = 5
			}
			zero := 0
			shuffleRandomCardsIntoDraw(g, g.RandomCardsByType(TypeAttack, count), &zero)
		},
		"The Bomb": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.TheBombTurns = 3
			r.TheBombDamage = 40
			if card != nil && card.IsUpgraded() {
				r.TheBombDamage = 50
			}
		},
		"Thinking Ahead": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			g.DrawCards(2)
			if len(g.CurrentHand()) == 0 {
				return
			}
			idx := g.ChooseHandCard("Put a card from your hand on top of your draw pile:", false)
			if idx >= 0 {
				g.MoveHandToDrawTop(idx)
			}
		},
		"Transmutation": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			count := g.XCostEnergy()
			if count <= 0 {
				return
			}
			zero := 0
			if card != nil && card.IsUpgraded() {
				addRandomCardsToHand(g, g.RandomColorlessCardsUpgraded(count), &zero)
				return
			}
			addRandomCardsToHand(g, g.RandomColorlessCards(count), &zero)
		},
		"Violence": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			count := 3
			if card != nil && card.IsUpgraded() {
				count = 4
			}
			drawPile := g.CurrentDrawPile()
			if len(drawPile) == 0 {
				return
			}

			selectedIdxs := make([]int, 0, count)
			for i, c := range drawPile {
				if c != nil && c.Type == TypeAttack {
					selectedIdxs = append(selectedIdxs, i)
					if len(selectedIdxs) >= count {
						break
					}
				}
			}

			for i := len(selectedIdxs) - 1; i >= 0; i-- {
				idx := selectedIdxs[i]
				if idx < 0 || idx >= len(g.CurrentDrawPile()) {
					continue
				}
				drawPile = g.CurrentDrawPile()
				selected := drawPile[idx]
				if selected == nil || selected.Type != TypeAttack {
					continue
				}
				updated := append([]*Card{}, drawPile[:idx]...)
				updated = append(updated, drawPile[idx+1:]...)
				switch state := g.(type) {
				case interface{ SetDrawPile([]*Card) }:
					state.SetDrawPile(updated)
					g.AddCardToHand(selected)
				}
			}
		},
		"Secret Technique": func(g GameState, r *Role, _ *Combatant, card *Card) {
			selected := chooseDrawPileCardByType(g, "Choose a Skill from your draw pile:", true, TypeSkill)
			if selected == nil {
				return
			}
			g.AddCardToHand(selected)
		},
		"Secret Weapon": func(g GameState, r *Role, _ *Combatant, card *Card) {
			selected := chooseDrawPileCardByType(g, "Choose an Attack from your draw pile:", true, TypeAttack)
			if selected == nil {
				return
			}
			g.AddCardToHand(selected)
		},
	})
}
