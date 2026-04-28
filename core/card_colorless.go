package core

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

func addRandomCardsToHand(g GameState, cards []*Card, tempCost *int) {
	if g == nil {
		return
	}
	for _, c := range cards {
		if c == nil {
			continue
		}
		if tempCost != nil {
			c.SetTempCost(*tempCost)
		}
		g.AddCardToHand(c)
	}
}

func shuffleRandomCardsIntoDraw(g GameState, cards []*Card, combatCost *int) {
	if g == nil {
		return
	}
	for _, c := range cards {
		if c == nil {
			continue
		}
		if combatCost != nil {
			c.SetCombatCost(*combatCost)
		}
		g.ShuffleCardIntoDraw(c)
	}
}

func resolveColorlessCardEffect(name string) CardEffect {
	switch name {
	case "Madness":
		return func(g GameState, r, _ *Role, card *Card) {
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
		}
	case "Bandage Up":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			heal := 4
			if card != nil && card.Upgraded {
				heal = 6
			}
			g.Heal(heal)
		}
	case "Blind":
		return func(g GameState, r, target *Role, card *Card) {
			if target == nil {
				return
			}
			amt := 2
			if card != nil && card.Upgraded {
				amt = 3
			}
			target.ApplyBuff(BuffWeak, amt)
			switch state := g.(type) {
			case interface{ ApplySadisticNature(*Role) }:
				state.ApplySadisticNature(target)
			}
		}
	case "Dark Shackles":
		return func(g GameState, r, target *Role, card *Card) {
			if target == nil {
				return
			}
			amt := -9
			if card != nil && card.Upgraded {
				amt = -15
			}
			target.ApplyBuff(BuffStrength, amt)
			target.TempStrengthLoss -= amt
			switch state := g.(type) {
			case interface{ ApplySadisticNature(*Role) }:
				state.ApplySadisticNature(target)
			}
		}
	case "Deep Breath":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			g.MoveDiscardToDraw()
			g.ShuffleDraw()
			draw := 1
			if card != nil && card.Upgraded {
				draw = 2
			}
			g.DrawCards(draw)
		}
	case "Discovery":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			offers := g.RandomColorlessCards(3)
			if len(offers) == 0 {
				return
			}
			choice := -1
			switch state := g.(type) {
			case interface {
				ChooseCardFromSlice(string, []*Card, bool) int
			}:
				choice = state.ChooseCardFromSlice("Choose 1 of 3 random cards to add into your hand:", offers, true)
			}
			if choice < 0 || choice >= len(offers) {
				return
			}
			selected := offers[choice]
			if selected == nil {
				return
			}
			selected.SetTempCost(0)
			if card != nil && card.Upgraded {
				selected.Upgrade()
			}
			g.AddCardToHand(selected)
		}
	case "Dramatic Entrance":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			dmg := 8
			if card != nil && card.Upgraded {
				dmg = 12
			}
			g.ForEachEnemy(func(e *Role) {
				r.DealDamage(e, uint(dmg))
			})
		}
	case "Chrysalis":
		return func(g GameState, r, _ *Role, card *Card) {
			count := 3
			if card != nil && card.Upgraded {
				count = 5
			}
			zero := 0
			shuffleRandomCardsIntoDraw(g, g.RandomCardsByType(TypeSkill, count), &zero)
		}
	case "Forethought":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			apply := func(idx int) {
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
			if card != nil && card.Upgraded {
				selected := g.ChooseCardsFromHand("Choose any number of cards to put on the bottom of your draw pile. They cost 0 until played.", len(g.CurrentHand()))
				for i := len(selected) - 1; i >= 0; i-- {
					apply(selected[i])
				}
				return
			}
			idx := g.ChooseHandCard("Choose a card to put on the bottom of your draw pile. It costs 0 until played.", true)
			if idx >= 0 {
				apply(idx)
			}
		}
	case "Impatience":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			for _, c := range g.CurrentHand() {
				if c != nil && c.Type == TypeAttack {
					return
				}
			}
			draw := 2
			if card != nil && card.Upgraded {
				draw = 3
			}
			g.DrawCards(draw)
		}
	case "Enlightenment":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			for _, c := range g.CurrentHand() {
				if c == nil || c.Unplayable {
					continue
				}
				cost := c.EffectiveCost()
				if cost > 1 {
					if card != nil && card.Upgraded {
						c.SetCombatCost(1)
					} else {
						c.SetTempCost(1)
					}
				}
			}
		}
	case "Finesse":
		return func(g GameState, r, _ *Role, card *Card) {
			if r != nil {
				r.GainBlock(2)
			}
			if g != nil {
				g.DrawCards(1)
			}
		}
	case "Flash of Steel":
		return func(g GameState, r, target *Role, card *Card) {
			r.DealDamage(target, 3)
			if g != nil {
				g.DrawCards(1)
			}
		}
	case "Good Instincts":
		return func(g GameState, r, _ *Role, card *Card) {
			block := 6
			if card != nil && card.Upgraded {
				block = 9
			}
			if r != nil {
				r.GainBlock(uint(block))
			}
		}
	case "Jack of All Trades":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			count := 1
			if card != nil && card.Upgraded {
				count = 2
			}
			for range count {
				random := g.RandomColorlessCard()
				if random == nil {
					continue
				}
				g.AddCardToHand(random)
			}
		}
	case "Hand of Greed":
		return func(g GameState, r, target *Role, card *Card) {
			if target == nil {
				return
			}
			dmg := 20
			reward := 20
			if card != nil && card.Upgraded {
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
		}
	case "Magnetism":
		return func(g GameState, r, _ *Role, card *Card) {
			switch state := g.(type) {
			case interface{ SetMagnetism(int) }:
				amt := 1
				if card != nil && card.Upgraded {
					amt = 2
				}
				state.SetMagnetism(amt)
			}
		}
	case "Panacea":
		return func(g GameState, r, _ *Role, card *Card) {
			amt := 1
			if card != nil && card.Upgraded {
				amt = 2
			}
			r.ApplyBuff(BuffArtifact, amt)
		}
	case "Panic Button":
		return func(g GameState, r, _ *Role, card *Card) {
			block := 30
			if card != nil && card.Upgraded {
				block = 40
			}
			r.GainBlock(uint(block))
			r.NoBlockFromCardsTurns = 2
		}
	case "Purity":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			limit := 3
			if card != nil && card.Upgraded {
				limit = 5
			}
			selected := g.ChooseCardsFromHand("Choose cards to Exhaust.", min(limit, len(g.CurrentHand())))
			for i := len(selected) - 1; i >= 0; i-- {
				g.ExhaustHandCard(selected[i])
			}
		}
	case "Panache":
		return func(g GameState, r, _ *Role, card *Card) {
			switch state := g.(type) {
			case interface{ SetPanache(int) }:
				dmg := 10
				if card != nil && card.Upgraded {
					dmg = 14
				}
				state.SetPanache(dmg)
			}
		}
	case "Sadistic Nature":
		return func(g GameState, r, _ *Role, card *Card) {
			switch state := g.(type) {
			case interface{ SetSadisticNature(int) }:
				dmg := 5
				if card != nil && card.Upgraded {
					dmg = 7
				}
				state.SetSadisticNature(dmg)
			}
		}
	case "Swift Strike":
		return MakeAttackEffect(7, 10)
	case "Trip":
		return func(g GameState, r, target *Role, card *Card) {
			if g == nil {
				return
			}
			if card != nil && card.Upgraded {
				g.ForEachEnemy(func(e *Role) {
					e.ApplyBuff(BuffVulnerable, 2)
					switch state := g.(type) {
					case interface{ ApplySadisticNature(*Role) }:
						state.ApplySadisticNature(e)
					}
				})
				return
			}
			if target == nil {
				return
			}
			target.ApplyBuff(BuffVulnerable, 2)
			switch state := g.(type) {
			case interface{ ApplySadisticNature(*Role) }:
				state.ApplySadisticNature(target)
			}
		}
	case "Apotheosis":
		return func(g GameState, r, _ *Role, card *Card) {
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
		}
	case "Master of Strategy":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			draw := 3
			if card != nil && card.Upgraded {
				draw = 4
			}
			g.DrawCards(draw)
		}
	case "Mayhem":
		return func(g GameState, r, _ *Role, card *Card) {
			switch state := g.(type) {
			case interface{ SetMayhem(bool) }:
				state.SetMayhem(true)
			}
		}
	case "Metamorphosis":
		return func(g GameState, r, _ *Role, card *Card) {
			count := 3
			if card != nil && card.Upgraded {
				count = 5
			}
			zero := 0
			shuffleRandomCardsIntoDraw(g, g.RandomCardsByType(TypeAttack, count), &zero)
		}
	case "The Bomb":
		return func(g GameState, r, _ *Role, card *Card) {
			switch state := g.(type) {
			case interface{ SetTheBomb(turns int, damage int) }:
				dmg := 40
				if card != nil && card.Upgraded {
					dmg = 50
				}
				state.SetTheBomb(3, dmg)
			}
		}
	case "Thinking Ahead":
		return func(g GameState, r, _ *Role, card *Card) {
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
		}
	case "Transmutation":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			count := g.CurrentEnergy()
			if count <= 0 {
				return
			}
			g.SetCurrentEnergy(0)
			zero := 0
			if card != nil && card.Upgraded {
				addRandomCardsToHand(g, g.RandomColorlessCardsUpgraded(count), &zero)
				return
			}
			addRandomCardsToHand(g, g.RandomColorlessCards(count), &zero)
		}
	case "Violence":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			count := 3
			if card != nil && card.Upgraded {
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
		}
	case "Secret Technique":
		return func(g GameState, r, _ *Role, card *Card) {
			selected := chooseDrawPileCardByType(g, "Choose a Skill from your draw pile:", true, TypeSkill)
			if selected == nil {
				return
			}
			g.AddCardToHand(selected)
		}
	case "Secret Weapon":
		return func(g GameState, r, _ *Role, card *Card) {
			selected := chooseDrawPileCardByType(g, "Choose an Attack from your draw pile:", true, TypeAttack)
			if selected == nil {
				return
			}
			g.AddCardToHand(selected)
		}
	default:
		return nil
	}
}
