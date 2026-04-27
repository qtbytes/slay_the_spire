package main

import (
	"fmt"
	"strings"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

// initCombat copies the deck into a freshly shuffled draw pile and
// resets all per-fight card state. Call once at the start of each combat.
func (g *Game) initCombat() {
	g.role.DrawPile = make([]*core.Card, len(g.role.Deck))
	copy(g.role.DrawPile, g.role.Deck)
	core.Shuffle(g.rng, g.role.DrawPile)
	g.role.Hand = nil
	g.role.DiscardPile = nil
	g.role.ExhaustPile = nil
	g.playedAttackThisTurn = false
	g.playedSkillThisTurn = false
	g.playedPowerThisTurn = false
	g.toolboxPending = core.HasRelic(g.role.Relics, "Toolbox")
	g.lastAttackFatal = false
	g.lastAttackUnblockedDamage = 0
	g.lastPlayedCard = nil
	g.lastCardExhausted = nil
	g.currentEnemyAttacker = nil
	g.attackCards = g.attackCards[:0]
	for _, c := range g.role.Pool.Common {
		if c.Type == core.TypeAttack {
			g.attackCards = append(g.attackCards, c)
		}
	}
	for _, c := range g.role.Pool.Uncommon {
		if c.Type == core.TypeAttack {
			g.attackCards = append(g.attackCards, c)
		}
	}
	for _, c := range g.role.Pool.Rare {
		if c.Type == core.TypeAttack {
			g.attackCards = append(g.attackCards, c)
		}
	}

	g.role.Block = 0
	g.role.FrailCount = 0
	g.role.WeakCount = 0
	g.role.VulnerableCount = 0
	g.role.Ritual = 0
	g.role.EntangleCount = 0
	g.role.ArtifactCount = 0
	g.role.Strength = 0
	g.role.Dexterity = 0
	g.role.Focus = 0
	g.role.TempStrengthLoss = 0
	g.role.CannotDrawThisTurn = false
	g.role.HPDamageTakenThisCombat = 0
	g.role.ArmamentsAllThisCombat = false
	g.role.DarkEmbrace = 0
	g.role.CombustDamage = 0
	g.role.Metallicize = 0
	g.role.FeelNoPain = 0
	g.role.FireBreathing = 0
	g.role.FlameBarrier = 0
	g.role.Rage = 0
	g.role.Rupture = 0
	g.role.Evolve = 0
	g.role.Juggernaut = 0
	g.role.DemonForm = 0
	g.role.Berserk = 0
	g.role.DoubleTapCharges = 0
	g.role.Barricade = false
	g.role.Brutality = false
	g.role.Corruption = false

	g.role.OnCardExhausted = nil
	g.role.OnCardDrawn = nil
	g.role.OnGainBlock = nil
	g.role.OnLoseHP = nil
	g.role.OnAttackSequenceLoseHP = nil
	g.role.OnAttacked = nil

	if core.HasRelic(g.role.Relics, "Clockwork Souvenir") {
		g.role.ApplyBuff(core.BuffArtifact, 1)
	}
	if core.HasRelic(g.role.Relics, "Sling of Courage") && g.lastCombatWasElite {
		g.role.ApplyBuff(core.BuffStrength, 2)
	}

	g.installCombatHooks()

	if g.toolboxPending {
		g.resolveToolbox()
	}
}

// installCombatHooks wires player-side combat hooks used by Ironclad cards.
func (g *Game) installCombatHooks() {
	g.role.OnCardExhausted = func() {
		if g.role.FeelNoPain > 0 {
			g.role.GainBlock(uint(g.role.FeelNoPain))
			fmt.Printf("  Feel No Pain grants %d Block.\n", g.role.FeelNoPain)
		}
		if g.role.DarkEmbrace > 0 {
			g.drawCards(g.role.DarkEmbrace)
			fmt.Printf("  Dark Embrace draws %d card(s).\n", g.role.DarkEmbrace)
		}
	}

	g.role.OnCardDrawn = func(c *core.Card) {
		if c == nil {
			return
		}
		if c.Type == core.TypeStatus && g.role.Evolve > 0 {
			g.drawCards(g.role.Evolve)
			fmt.Printf("  Evolve draws %d card(s).\n", g.role.Evolve)
		}
		if (c.Type == core.TypeStatus || c.Type == core.TypeCurse) && g.role.FireBreathing > 0 {
			for _, foe := range g.foes {
				g.dealRawDamageToEnemy(&foe.Role, g.role.FireBreathing)
			}
			fmt.Printf("  Fire Breathing deals %d damage to all enemies.\n", g.role.FireBreathing)
			g.checkSplits()
			g.removeDead()
		}
	}

	g.role.OnGainBlock = func(amount uint) {
		if g.role.Juggernaut > 0 {
			target := g.RandomEnemy()
			if target != nil {
				g.dealRawDamageToEnemy(target, g.role.Juggernaut)
				fmt.Printf("  Juggernaut deals %d damage.\n", g.role.Juggernaut)
				g.checkSplits()
				g.removeDead()
			}
		}
	}

	g.role.OnLoseHP = func(amount int) {
		if g.lastPlayedCard != nil && g.role.Rupture > 0 {
			g.role.ApplyBuff(core.BuffStrength, g.role.Rupture)
			fmt.Printf("  Rupture grants %d Strength.\n", g.role.Rupture)
		}
	}

	g.role.OnAttacked = func(damage int) {
		if g.role.FlameBarrier > 0 && g.currentEnemyAttacker != nil {
			g.currentEnemyAttacker.HP = uint(max(0, int(g.currentEnemyAttacker.HP)-g.role.FlameBarrier))
			fmt.Printf("  Flame Barrier deals %d damage back to %s.\n", g.role.FlameBarrier, g.currentEnemyAttacker.Name)
		}
	}
}

// drawCards draws up to n cards from the draw pile into the hand.
// When the draw pile is empty it reshuffles the discard pile into it first.
func (g *Game) drawCards(n int) {
	if g.role.CannotDrawThisTurn {
		fmt.Println("  You cannot draw additional cards this turn.")
		return
	}
	for range n {
		if len(g.role.DrawPile) == 0 {
			if len(g.role.DiscardPile) == 0 {
				return // truly out of cards
			}
			g.role.DrawPile = g.role.DiscardPile
			g.role.DiscardPile = nil
			core.Shuffle(g.rng, g.role.DrawPile)
			fmt.Println("(Reshuffled discard pile into draw pile.)")
			if core.HasRelic(g.role.Relics, "The Abacus") {
				g.role.GainBlock(6)
				fmt.Println("  The Abacus grants 6 Block.")
			}
		}
		top := len(g.role.DrawPile) - 1
		card := g.role.DrawPile[top]
		g.role.Hand = append(g.role.Hand, card)
		g.role.DrawPile = g.role.DrawPile[:top]
		if g.role.OnCardDrawn != nil {
			g.role.OnCardDrawn(card)
		}
	}
}

func (g *Game) DrawCards(n int) {
	g.drawCards(n)
}

func (g *Game) GainEnergy(n int) {
	g.energy += n
	fmt.Printf("  Gained %d Energy. (%d/%d)\n", n, g.energy, g.maxEnergy)
}

func (g *Game) LoseHP(amount int) {
	if amount <= 0 {
		return
	}
	old := g.role.HP
	g.role.HP = uint(max(0, int(g.role.HP)-amount))
	lost := int(old - g.role.HP)
	if lost > 0 {
		g.role.HPDamageTakenThisCombat += lost
		if g.role.OnLoseHP != nil {
			g.role.OnLoseHP(lost)
		}
		fmt.Printf("  You lose %d HP. (%d/%d)\n", lost, g.role.HP, g.role.MAX_HP)
	}
}

func (g *Game) Heal(amount int) {
	if amount <= 0 {
		return
	}
	old := g.role.HP
	g.role.HP = min(g.role.HP+uint(amount), g.role.MAX_HP)
	fmt.Printf("  Healed %d HP. (%d/%d)\n", g.role.HP-old, g.role.HP, g.role.MAX_HP)
}

func (g *Game) AddCardToHand(card *core.Card) {
	if card == nil {
		return
	}
	g.role.Hand = append(g.role.Hand, card)
	fmt.Printf("  %s added to your hand.\n", card.Name)
}

func (g *Game) AddCardToDiscard(card *core.Card) {
	if card == nil {
		return
	}
	g.role.DiscardPile = append(g.role.DiscardPile, card)
	fmt.Printf("  %s added to your discard pile.\n", card.Name)
}

func (g *Game) AddCardToDrawTop(card *core.Card) {
	if card == nil {
		return
	}
	g.role.DrawPile = append(g.role.DrawPile, card)
	fmt.Printf("  %s placed on top of your draw pile.\n", card.Name)
}

func (g *Game) ShuffleCardIntoDraw(card *core.Card) {
	if card == nil {
		return
	}
	g.role.DrawPile = append(g.role.DrawPile, card)
	core.Shuffle(g.rng, g.role.DrawPile)
	fmt.Printf("  %s shuffled into your draw pile.\n", card.Name)
}

func (g *Game) recordExhaust(card *core.Card) {
	if card == nil {
		return
	}
	g.role.ExhaustPile = append(g.role.ExhaustPile, card)
	g.RecordCardExhausted(card)
	fmt.Printf("  (%v exhausted.)\n", card.Name)
}

func (g *Game) ExhaustHandCard(idx int) *core.Card {
	if idx < 0 || idx >= len(g.role.Hand) {
		return nil
	}
	card := g.role.Hand[idx]
	g.role.Hand = append(g.role.Hand[:idx], g.role.Hand[idx+1:]...)
	g.recordExhaust(card)
	return card
}

func (g *Game) ExhaustRandomHandCard() *core.Card {
	if len(g.role.Hand) == 0 {
		return nil
	}
	idx := g.rng.Intn(len(g.role.Hand))
	return g.ExhaustHandCard(idx)
}

func (g *Game) MoveDiscardToDrawTop(idx int) *core.Card {
	if idx < 0 || idx >= len(g.role.DiscardPile) {
		return nil
	}
	card := g.role.DiscardPile[idx]
	g.role.DiscardPile = append(g.role.DiscardPile[:idx], g.role.DiscardPile[idx+1:]...)
	g.AddCardToDrawTop(card)
	return card
}

func (g *Game) MoveHandToDrawTop(idx int) *core.Card {
	if idx < 0 || idx >= len(g.role.Hand) {
		return nil
	}
	card := g.role.Hand[idx]
	g.role.Hand = append(g.role.Hand[:idx], g.role.Hand[idx+1:]...)
	g.AddCardToDrawTop(card)
	return card
}

func (g *Game) MoveExhaustToHand(idx int) *core.Card {
	if idx < 0 || idx >= len(g.role.ExhaustPile) {
		return nil
	}
	card := g.role.ExhaustPile[idx]
	g.role.ExhaustPile = append(g.role.ExhaustPile[:idx], g.role.ExhaustPile[idx+1:]...)
	g.AddCardToHand(card)
	return card
}

func (g *Game) MoveDrawTopToHand() *core.Card {
	if len(g.role.DrawPile) == 0 {
		return nil
	}
	top := len(g.role.DrawPile) - 1
	card := g.role.DrawPile[top]
	g.role.DrawPile = g.role.DrawPile[:top]
	g.AddCardToHand(card)
	return card
}

func (g *Game) UpgradeHandCard(idx int) {
	if idx < 0 || idx >= len(g.role.Hand) {
		return
	}
	g.role.Hand[idx].Upgrade()
	fmt.Printf("  Upgraded %s.\n", g.role.Hand[idx].Name)
}

func (g *Game) UpgradeAllHandCards() {
	for _, c := range g.role.Hand {
		c.Upgrade()
	}
	fmt.Println("  Upgraded all cards in hand.")
}

func (g *Game) UpgradeDeckCard(idx int) {
	if idx < 0 || idx >= len(g.role.Deck) {
		return
	}
	g.role.Deck[idx].Upgrade()
	fmt.Printf("  Upgraded %s in your deck.\n", g.role.Deck[idx].Name)
}

func (g *Game) ForEachEnemy(fn func(*core.Role)) {
	for _, foe := range g.foes {
		if foe.HP > 0 {
			fn(&foe.Role)
		}
	}
}

func (g *Game) RandomEnemy() *core.Role {
	living := make([]*core.Role, 0, len(g.foes))
	for _, foe := range g.foes {
		if foe.HP > 0 {
			living = append(living, &foe.Role)
		}
	}
	if len(living) == 0 {
		return nil
	}
	return living[g.rng.Intn(len(living))]
}

func (g *Game) EnemyCount() int {
	count := 0
	for _, foe := range g.foes {
		if foe.HP > 0 {
			count++
		}
	}
	return count
}

func (g *Game) EnemyIntendsToAttack(target *core.Role) bool {
	for _, foe := range g.foes {
		if &foe.Role == target {
			intent := foe.Intent(g.role)
			return len(intent) >= 6 && intent[len(intent)-3:] == "dmg"
		}
	}
	return false
}

func (g *Game) CurrentEnergy() int {
	return g.energy
}

func (g *Game) SetCurrentEnergy(n int) {
	g.energy = max(0, n)
}

func (g *Game) CurrentHand() []*core.Card {
	return g.role.Hand
}

func (g *Game) CurrentDiscard() []*core.Card {
	return g.role.DiscardPile
}

func (g *Game) CurrentExhaust() []*core.Card {
	return g.role.ExhaustPile
}

func (g *Game) CurrentDrawPile() []*core.Card {
	return g.role.DrawPile
}

func (g *Game) RecordCardPlayed(card *core.Card) {
	g.lastPlayedCard = card
}

func (g *Game) RecordCardExhausted(card *core.Card) {
	g.lastCardExhausted = card
	if g.lastCardExhausted != nil && g.lastCardExhausted.Name == "Sentinel" {
		energy := 2
		if g.lastCardExhausted.Upgraded {
			energy = 3
		}
		g.GainEnergy(energy)
		fmt.Printf("  Sentinel grants %d Energy.\n", energy)
	}
	if g.role.OnCardExhausted != nil {
		g.role.OnCardExhausted()
	}
}

func (g *Game) RecordLoseHPFromCard(amount int) {
	if amount <= 0 {
		return
	}
	if g.role.Rupture > 0 {
		g.role.ApplyBuff(core.BuffStrength, g.role.Rupture)
		fmt.Printf("  Rupture grants %d Strength.\n", g.role.Rupture)
	}
	for _, c := range g.role.Hand {
		if c.Name == "Blood for Blood" {
			next := max(0, c.EffectiveCost()-1)
			c.SetCombatCost(next)
		}
	}
	for _, c := range g.role.DrawPile {
		if c.Name == "Blood for Blood" {
			next := max(0, c.EffectiveCost()-1)
			c.SetCombatCost(next)
		}
	}
	for _, c := range g.role.DiscardPile {
		if c.Name == "Blood for Blood" {
			next := max(0, c.EffectiveCost()-1)
			c.SetCombatCost(next)
		}
	}
	for _, c := range g.role.ExhaustPile {
		if c.Name == "Blood for Blood" {
			next := max(0, c.EffectiveCost()-1)
			c.SetCombatCost(next)
		}
	}
}

func (g *Game) LastAttackWasFatal() bool {
	return g.lastAttackFatal
}

func (g *Game) LastAttackUnblockedDamage() int {
	return g.lastAttackUnblockedDamage
}

func (g *Game) RecordAttackResult(target *core.Role, hpBefore, hpAfter, blockBefore uint) {
	if target == nil {
		g.lastAttackFatal = false
		g.lastAttackUnblockedDamage = 0
		return
	}
	g.lastAttackUnblockedDamage = max(int(hpBefore-hpAfter), 0)
	g.lastAttackFatal = hpBefore > 0 && hpAfter == 0
}

func (g *Game) RandomAttackCard() *core.Card {
	if len(g.attackCards) == 0 {
		return nil
	}
	data := g.attackCards[g.rng.Intn(len(g.attackCards))]
	card := core.NewCard(data, core.ResolveCardEffect(data.Name))
	card.SetTempCost(0)
	return card
}

func (g *Game) dealRawDamageToEnemy(target *core.Role, dmg int) {
	if target == nil {
		return
	}
	g.role.DealDamage(target, uint(dmg))
}

// playCard plays the card at handIdx: deducts energy, resolves targeting,
// runs the card effect, then moves the card to the discard or exhaust pile.
func (g *Game) playCard(handIdx int) {
	card := g.role.Hand[handIdx]
	g.role.Hand = append(g.role.Hand[:handIdx], g.role.Hand[handIdx+1:]...)

	cost := card.EffectiveCost()
	if g.role.Corruption && card.Type == core.TypeSkill {
		cost = 0
	}
	if cost == CostX {
		cost = g.energy
	}
	g.energy -= cost
	g.RecordCardPlayed(card)

	switch card.Type {
	case core.TypeAttack:
		g.playedAttackThisTurn = true
		if g.role.Rage > 0 {
			g.role.GainBlock(uint(g.role.Rage))
		}
	case core.TypeSkill:
		g.playedSkillThisTurn = true
	case core.TypePower:
		g.playedPowerThisTurn = true
	}

	if core.HasRelic(g.role.Relics, "Orange Pellets") &&
		g.playedAttackThisTurn && g.playedSkillThisTurn && g.playedPowerThisTurn {
		g.role.FrailCount = 0
		g.role.WeakCount = 0
		g.role.VulnerableCount = 0
		g.role.EntangleCount = 0
		fmt.Println("  Orange Pellets removes your debuffs.")
		g.playedAttackThisTurn = false
		g.playedSkillThisTurn = false
		g.playedPowerThisTurn = false
	}

	resolve := func() {
		if card.Type == core.TypeAttack {
			if !card.AOE && !card.Random {
				target := g.chooseTarget()
				if target != nil {
					target.BeginAttackSequence()
					defer target.EndAttackSequence()
				}
				card.Effect(g, g.role, target, card)
			} else {
				for _, foe := range g.foes {
					if foe != nil && foe.HP > 0 {
						foe.BeginAttackSequence()
						defer foe.EndAttackSequence()
					}
				}
				card.Effect(g, g.role, nil, card)
			}
		} else {
			card.Effect(g, g.role, nil, card)
		}
	}

	resolve()
	if card.Type == core.TypeAttack && g.role.DoubleTapCharges > 0 {
		g.role.DoubleTapCharges--
		fmt.Printf("  Double Tap replays %v.\n", card.Name)
		resolve()
	}

	fmt.Printf("  Played %v.\n", card.Name)

	shouldExhaust := card.Exhaust
	if g.role.Corruption && card.Type == core.TypeSkill {
		shouldExhaust = true
	}
	if core.HasRelic(g.role.Relics, "Medical Kit") && card.Type == core.TypeStatus {
		shouldExhaust = true
	}

	if shouldExhaust {
		preventExhaust := false
		if core.HasRelic(g.role.Relics, "Strange Spoon") {
			if g.strangeSpoonOverride != nil {
				preventExhaust = *g.strangeSpoonOverride
			} else {
				preventExhaust = g.rng.Intn(2) == 0
			}
		}
		if preventExhaust {
			g.role.DiscardPile = append(g.role.DiscardPile, card)
			fmt.Printf("  Strange Spoon prevents %v from exhausting.\n", card.Name)
		} else {
			g.recordExhaust(card)
		}
	} else {
		g.role.DiscardPile = append(g.role.DiscardPile, card)
	}

	card.ClearTempCost()

	g.checkSplits()
	g.removeDead()
}

// endPlayerTurn discards the remaining hand (Ethereal cards are exhausted instead)
// and decrements all status-effect durations by one.
func (g *Game) endPlayerTurn() {
	for _, c := range g.role.Hand {
		if c.Name == "Burn" {
			burnDmg := 2
			if c.Upgraded {
				burnDmg = 4
			}
			g.LoseHP(burnDmg)
		}
		if c.Ethereal {
			g.recordExhaust(c)
		} else {
			c.ClearTempCost()
			g.role.DiscardPile = append(g.role.DiscardPile, c)
		}
	}
	g.role.Hand = nil

	if g.role.TempStrengthLoss > 0 {
		g.role.ApplyBuff(core.BuffStrength, -g.role.TempStrengthLoss)
		g.role.TempStrengthLoss = 0
	}
	g.role.CannotDrawThisTurn = false
	g.role.Rage = 0
	g.role.FlameBarrier = 0

	if g.role.CombustDamage > 0 {
		g.LoseHP(1)
		for _, foe := range g.foes {
			g.dealRawDamageToEnemy(&foe.Role, g.role.CombustDamage)
		}
		fmt.Printf("  Combust deals %d damage to all enemies.\n", g.role.CombustDamage)
		g.checkSplits()
		g.removeDead()
	}
	if g.role.Metallicize > 0 {
		g.role.GainBlock(uint(g.role.Metallicize))
		fmt.Printf("  Metallicize grants %d Block.\n", g.role.Metallicize)
	}

	if g.role.WeakCount > 0 {
		g.role.WeakCount--
	}
	if g.role.VulnerableCount > 0 {
		g.role.VulnerableCount--
	}
	if g.role.FrailCount > 0 {
		g.role.FrailCount--
	}
}

// HandleUserTurn runs the player's full turn:
//  1. Reset block and refill energy.
//  2. Draw up to 5 cards.
//  3. Loop: render state, wait for a keypress, play a card or end the turn.
//  4. On end-turn: discard hand, tick statuses.
func (g *Game) HandleUserTurn() {
	g.playedAttackThisTurn = false
	g.playedSkillThisTurn = false
	g.playedPowerThisTurn = false
	if !g.role.Barricade {
		g.role.Block = 0
	}
	g.energy = g.maxEnergy
	if g.role.Berserk > 0 {
		g.energy += g.role.Berserk
	}
	if g.role.DemonForm > 0 {
		g.role.ApplyBuff(core.BuffStrength, g.role.DemonForm)
	}
	if g.role.Brutality {
		g.LoseHP(1)
		g.drawCards(1)
	}
	g.drawCards(5)

	for {
		if len(g.foes) == 0 {
			return
		}
		g.printCombatState()

		key := g.ReadKey()
		switch {
		case key == keyMap && g.actMap != nil:
			g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)

		case key == keyDeck:
			g.printDeckView()
		case key == keyDrawPile:
			g.printPileView("Draw Pile", g.role.DrawPile, core.HasRelic(g.role.Relics, "Frozen Eye"))
		case key == keyDiscardPile:
			g.printPileView("Discard Pile", g.role.DiscardPile, true)
		case key == keyExhaustPile:
			g.printPileView("Exhaust Pile", g.role.ExhaustPile, true)

		case key == keyEndTurn:
			g.endPlayerTurn()
			return
		case key == keyQuit:
			g.role.HP = 0
			return
		case key >= '1' && key <= '9':
			idx := int(key - '1')
			if idx >= len(g.role.Hand) {
				fmt.Println("  No card at that position.")
				continue
			}
			card := g.role.Hand[idx]
			cost := card.EffectiveCost()
			if g.role.Corruption && card.Type == core.TypeSkill {
				cost = 0
			}
			if cost == CostX && g.energy <= 0 {
				fmt.Println("  Need at least 1 energy for X-cost.")
				continue
			}
			if cost >= 0 && cost > g.energy {
				fmt.Printf("  Need %d energy, have %d.\n", cost, g.energy)
				continue
			}
			if card.Unplayable && !(core.HasRelic(g.role.Relics, "Medical Kit") && card.Type == core.TypeStatus) {
				fmt.Printf("  %v is unplayable.\n", card.Name)
				continue
			}
			if card.Name == "Clash" {
				ok := true
				for i, hc := range g.role.Hand {
					if i == idx {
						continue
					}
					if hc.Type != core.TypeAttack {
						ok = false
						break
					}
				}
				if !ok {
					fmt.Println("  Clash can only be played if every card in your hand is an Attack.")
					continue
				}
			}
			if card.Type == core.TypeAttack && g.role.EntangleCount > 0 {
				fmt.Println("  You are Entangled! Cannot play Attack cards.")
				continue
			}
			g.playCard(idx)
			for _, foe := range g.foes {
				if foe.OnPlayerCardPlayed != nil {
					foe.OnPlayerCardPlayed(foe, card.Type)
				}
			}
			g.checkSplits()
			g.removeDead()
			if len(g.foes) == 0 {
				return
			}
		}
	}
}

// runCombat executes a full combat loop using whatever is in g.foes.
// Returns when the player or all enemies are dead.
func (g *Game) runCombat() {
	// Wire the gold-steal callback so Looter's Thievery deducts from g.Gold.
	g.role.OnGoldStolen = func(amount int) {
		if amount > g.Gold {
			amount = g.Gold
		}
		g.Gold -= amount
		fmt.Printf("  An enemy steals %d gold! (Gold remaining: %d)\n", amount, g.Gold)
	}
	defer func() { g.role.OnGoldStolen = nil }()

	for {
		// ── Player turn ──────────────────────────────────────────────────
		g.HandleUserTurn()
		if g.role.HP <= 0 {
			return
		}

		// Remove enemies that died during the player's turn (safety pass).
		g.removeDead()

		if len(g.foes) == 0 {
			fmt.Println("\n  Victory!")
			g.grantCombatRewards()
			return
		}

		// ── Enemy turn ───────────────────────────────────────────────────
		for _, e := range g.foes {
			g.currentEnemyAttacker = e
			e.TakeTurn(g.role, g.rng)
			g.currentEnemyAttacker = nil
		}

		g.removeDead()

		// Tick enemy status durations at end of their turn.
		for _, e := range g.foes {
			if e.WeakCount > 0 {
				e.WeakCount--
			}
			if e.VulnerableCount > 0 {
				e.VulnerableCount--
			}
			if e.FrailCount > 0 {
				e.FrailCount--
			}
			if e.Block > 0 {
				if e.Name == "Lagavulin" && strings.Contains(e.InnateDesc, "Metallicize 8 (while asleep)") {
					continue
				}
				e.Block = 0
			}
		}

		if g.role.HP <= 0 {
			return
		}
	}
}

// removeDead removes all enemies with HP ≤ 0 from g.foes,
// firing each one's OnDeath hook (if set) before removal.
func (g *Game) removeDead() {
	alive := g.foes[:0]
	for _, e := range g.foes {
		if e.HP <= 0 {
			fmt.Printf("\n  %v has been slain!\n", e.Name)
			if e.Name == "Looter" && e.GoldStolen > 0 {
				g.Gold += e.GoldStolen
				fmt.Printf("  You recover %d stolen gold from the Looter! (Gold: %d)\n", e.GoldStolen, g.Gold)
				e.GoldStolen = 0
			}
			if e.OnDeath != nil {
				e.OnDeath(e, g.role)
			}
		} else {
			alive = append(alive, e)
		}
	}
	g.foes = alive
}

// checkSplits inspects all living enemies and splits any whose HP has fallen
// to or below their SplitHP threshold, replacing them with the returned children.
func (g *Game) checkSplits() {
	changed := false
	newFoes := make([]*en.Enemy, 0, len(g.foes))
	for _, e := range g.foes {
		if e.OnSplit != nil && e.SplitHP > 0 && e.HP > 0 && e.HP <= e.SplitHP {
			children := e.OnSplit(e, g.rng)
			for _, c := range children {
				c.Allies = &g.foes
			}
			newFoes = append(newFoes, children...)
			changed = true
		} else {
			newFoes = append(newFoes, e)
		}
	}
	if changed {
		g.foes = newFoes
		// Re-wire Allies so every enemy sees the updated slice.
		for _, e := range g.foes {
			e.Allies = &g.foes
		}
	}
}

// grantCombatRewards gives post-combat healing from relics, gold, and a card reward.
func (g *Game) grantCombatRewards() {
	if core.HasRelic(g.role.Relics, "Burning Blood") {
		oldHP := g.role.HP
		g.role.HP = min(g.role.HP+6, g.role.MAX_HP)
		fmt.Printf("  Burning Blood heals %d HP. (%d/%d)\n", g.role.HP-oldHP, g.role.HP, g.role.MAX_HP)
	}

	g.role.Block = 0
	g.role.FrailCount = 0
	g.role.WeakCount = 0
	g.role.VulnerableCount = 0
	g.role.Ritual = 0
	g.role.EntangleCount = 0
	g.role.ArtifactCount = 0
	g.role.Strength = 0
	g.role.Dexterity = 0
	g.role.Focus = 0
	g.role.TempStrengthLoss = 0
	g.role.CannotDrawThisTurn = false
	g.role.HPDamageTakenThisCombat = 0
	g.role.ArmamentsAllThisCombat = false
	g.role.DarkEmbrace = 0
	g.role.CombustDamage = 0
	g.role.Metallicize = 0
	g.role.FeelNoPain = 0
	g.role.FireBreathing = 0
	g.role.FlameBarrier = 0
	g.role.Rage = 0
	g.role.Rupture = 0
	g.role.Evolve = 0
	g.role.Juggernaut = 0
	g.role.DemonForm = 0
	g.role.Berserk = 0
	g.role.DoubleTapCharges = 0
	g.role.Barricade = false
	g.role.Brutality = false
	g.role.Corruption = false
	g.role.OnCardExhausted = nil
	g.role.OnCardDrawn = nil
	g.role.OnGainBlock = nil
	g.role.OnLoseHP = nil
	g.role.OnAttackSequenceLoseHP = nil
	g.role.OnAttacked = nil
	g.playedAttackThisTurn = false
	g.playedSkillThisTurn = false
	g.playedPowerThisTurn = false

	goldMin, goldMax := 10, 20
	if g.lastCombatWasElite {
		goldMin, goldMax = 25, 35
	}
	gold := goldMin + g.rng.Intn(goldMax-goldMin+1)
	g.Gold += gold
	fmt.Printf("  You gain %d gold. (Gold: %d)\n", gold, g.Gold)

	rewardCount := 3

	var rewards []core.CardData
	if core.HasRelic(g.role.Relics, "Prismatic Shard") && g.catalog != nil {
		pool := make([]core.CardData, 0, len(g.catalog.Colorless)+len(g.catalog.Ironclad)+len(g.catalog.Silent)+len(g.catalog.Defect)+len(g.catalog.Watcher))
		pool = append(pool, g.catalog.Colorless...)
		pool = append(pool, g.catalog.Ironclad...)
		pool = append(pool, g.catalog.Silent...)
		pool = append(pool, g.catalog.Defect...)
		pool = append(pool, g.catalog.Watcher...)

		seen := make(map[string]bool, rewardCount)
		for len(rewards) < rewardCount && len(seen) < len(pool) {
			card := pool[g.rng.Intn(len(pool))]
			if card.Rarity == core.RarityBasic || card.Unplayable || seen[card.Name] {
				continue
			}
			seen[card.Name] = true
			rewards = append(rewards, card)
		}
	} else {
		rewards = g.role.GenCardReward(g.rng, rewardCount)
	}

	if len(rewards) == 0 {
		return
	}

	fmt.Println("\n  Card reward:")
	for i, c := range rewards {
		fmt.Printf("    %d. %s [%d] %s\n", i+1, c.Name, c.Cost, c.Desc)
	}
	fmt.Printf("    %d. Skip\n", len(rewards)+1)

	choice := g.Read(uint8(len(rewards) + 1))
	if choice >= 1 && choice <= uint(len(rewards)) {
		card := rewards[choice-1]
		g.role.AddCard(core.NewCard(card, core.ResolveCardEffect(card.Name)))
		fmt.Printf("  Added %s to your deck.\n", card.Name)
	} else {
		fmt.Println("  Skipped card reward.")
	}
}
