package core

import (
	"fmt"
	"strings"
)

func init() {
	RegisterCardEffects(map[string]CardEffect{
		"Bash": func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := upgradedValue(card, 8, 10)
			vuln := upgradedValue(card, 2, 3)
			r.DealDamage(target, uint(dmg))
			r.ApplyBuff(target, BuffVulnerable, vuln)
		},
		"Anger": func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 6, 8)))
			if g != nil && card != nil {
				g.AddCardToDiscard(card.Clone())
			}
		},
		"Armaments": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.GainBlock(5)
			if g == nil {
				return
			}
			if card != nil && card.IsUpgraded() {
				for _, c := range g.CurrentHand() {
					if CanUpgradeForCombat(c) {
						c.UpgradeForCombat()
					}
				}
				return
			}
			// Only upgradable cards are offered, and the choice is mandatory:
			// Armaments always upgrades something if it can. A hand with no
			// valid target skips the prompt entirely instead of showing a menu
			// where every option is a no-op.
			targets := make([]*Card, 0, len(g.CurrentHand()))
			for _, c := range g.CurrentHand() {
				if CanUpgradeForCombat(c) {
					targets = append(targets, c)
				}
			}
			if len(targets) == 0 {
				return
			}
			if idx := g.ChooseCardFromSlice("Upgrade a card in your hand:", targets, false); idx >= 0 && idx < len(targets) {
				targets[idx].UpgradeForCombat()
			}
		},
		"Body Slam": func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, r.Block)
		},
		"Clash": func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 14, 18)))
		},
		"Cleave": func(g GameState, r *Role, _ *Combatant, card *Card) {
			dealDamageToAllEnemies(g, r, upgradedValue(card, 8, 11))
		},
		"Clothesline": func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := upgradedValue(card, 12, 14)
			weak := upgradedValue(card, 2, 3)
			r.DealDamage(target, uint(dmg))
			r.ApplyBuff(target, BuffWeak, weak)
		},
		"Flex": func(g GameState, r *Role, _ *Combatant, card *Card) {
			amt := upgradedValue(card, 2, 4)
			r.ApplyBuff(&r.Combatant, BuffStrength, amt)
			// The Strength is lent for the turn, and the debt is a debuff of its
			// own — an Artifact charge tears it up on the spot.
			r.OweStatLoss(BuffStrength, amt)
		},
		"Havoc": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			g.PlayTopDrawCardDirect(true)
		},
		"Headbutt": func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 9, 12)))
			moveChosenDiscardCardToDrawTop(g, "Put a discard card on top of your draw pile:", false)
		},
		"Heavy Blade": func(g GameState, r *Role, target *Combatant, card *Card) {
			base, mult := 14, 3
			if card != nil && card.IsUpgraded() {
				mult = 5
			}
			// DealDamage -> CalcDamage already adds Strength once, so add only
			// the remaining (mult-1) copies to land on 14 + Strength*mult.
			dmg := max(0, base+r.Strength*(mult-1))
			r.DealDamage(target, uint(dmg))
		},
		"Iron Wave": func(g GameState, r *Role, target *Combatant, card *Card) {
			v := 5
			if card != nil && card.IsUpgraded() {
				v = 7
			}
			r.GainBlock(uint(v))
			r.DealDamage(target, uint(max(0, v)))
		},
		"Perfected Strike": func(g GameState, r *Role, target *Combatant, card *Card) {
			perStrike := 2
			if card != nil && card.IsUpgraded() {
				perStrike = 3
			}
			count := 0
			for _, c := range r.Deck {
				if strings.Contains(c.Name, "Strike") {
					count++
				}
			}
			dmg := 6 + count*perStrike
			r.DealDamage(target, uint(dmg))
		},
		"Pommel Strike": func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 9, 10)))
			drawCardsIfPresent(g, upgradedValue(card, 1, 2))
		},
		"Shrug It Off": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.GainBlock(uint(upgradedValue(card, 8, 11)))
			drawCardsIfPresent(g, 1)
		},
		"Sword Boomerang": func(g GameState, r *Role, _ *Combatant, card *Card) {
			hits := 3
			if card != nil && card.IsUpgraded() {
				hits = 4
			}
			if g == nil {
				return
			}
			for range hits {
				target := g.RandomEnemy()
				if target == nil {
					return
				}
				r.DealDamage(target, 3)
			}
		},
		"Thunderclap": func(g GameState, r *Role, _ *Combatant, card *Card) {
			dealDamageAndApplyBuffToAllEnemies(g, r, upgradedValue(card, 4, 7), BuffVulnerable, 1)
		},
		"True Grit": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.GainBlock(uint(upgradedValue(card, 7, 9)))
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			if card != nil && card.IsUpgraded() {
				exhaustRequiredHandCard(g, "Exhaust a card:")
			} else {
				g.ExhaustRandomHandCard()
			}
		},
		"Twin Strike": func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 5
			if card != nil && card.IsUpgraded() {
				dmg = 7
			}
			r.DealDamage(target, uint(dmg))
			r.DealDamage(target, uint(dmg))
		},
		"Warcry": func(g GameState, r *Role, _ *Combatant, card *Card) {
			drawCardsIfPresent(g, upgradedValue(card, 1, 2))
			moveChosenHandCardToDrawTop(g, "Put a card from your hand on top of your draw pile:", true)
		},
		"Wild Strike": func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 12
			if card != nil && card.IsUpgraded() {
				dmg = 17
			}
			r.DealDamage(target, uint(dmg))
			if g != nil {
				g.ShuffleCardIntoDraw("", MakeWound())
			}
		},
		"Battle Trance": func(g GameState, r *Role, _ *Combatant, card *Card) {
			drawCardsIfPresent(g, upgradedValue(card, 3, 4))
			r.CannotDrawThisTurn = true
		},
		"Blood for Blood": func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 18
			if card != nil && card.IsUpgraded() {
				dmg = 22
			}
			r.DealDamage(target, uint(dmg))
		},
		"Bloodletting": func(g GameState, r *Role, _ *Combatant, card *Card) {
			loseHPAndRecordIfPresent(g, 3)
			gainEnergyIfPresent(g, upgradedValue(card, 2, 3))
		},
		"Burning Pact": func(g GameState, r *Role, _ *Combatant, card *Card) {
			// The exhaust is mandatory, but an empty hand must not swallow the
			// draw — the card is still worth playing with nothing left to burn.
			exhaustRequiredHandCard(g, "Exhaust a card:")
			drawCardsIfPresent(g, upgradedValue(card, 2, 3))
		},
		"Carnage": MakeAttackEffect(20, 28),
		"Combust": func(g GameState, r *Role, _ *Combatant, card *Card) {
			amt := 5
			if card != nil && card.IsUpgraded() {
				amt = 7
			}
			r.AddPower(PowerCombust, amt)
		},
		"Dark Embrace": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerDarkEmbrace, 1)
		},
		"Disarm": func(g GameState, r *Role, target *Combatant, card *Card) {
			amt := 2
			if card != nil && card.IsUpgraded() {
				amt = 3
			}
			r.ApplyBuff(target, BuffStrength, -amt)
		},
		"Dropkick": func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 5, 8)))
			if g != nil && target.PowerAmount(PowerVulnerable) > 0 {
				gainEnergyIfPresent(g, 1)
				drawCardsIfPresent(g, 1)
			}
		},
		"Dual Wield": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			// Only what the card can actually copy is offered, and the choice is
			// mandatory: the card says "choose an Attack or Power", so a Skill is
			// not an answer to it and neither is nothing. A hand holding none
			// says so rather than opening a menu of cards it would refuse.
			targets := make([]*Card, 0, len(g.CurrentHand()))
			for _, c := range g.CurrentHand() {
				if c.Type == TypeAttack || c.Type == TypePower {
					targets = append(targets, c)
				}
			}
			if len(targets) == 0 {
				fmt.Println("  Dual Wield finds no Attack or Power to copy.")
				return
			}
			idx := g.ChooseCardFromSlice("Choose an Attack or Power card:", targets, false)
			if idx < 0 || idx >= len(targets) {
				return
			}
			copies := 1
			if card != nil && card.IsUpgraded() {
				copies = 2
			}
			for range copies {
				g.AddCardToHand(targets[idx].Clone())
			}
		},
		"Entrench": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if r.Block == 0 {
				return
			}
			// Raw, and deliberately so: Entrench doubles the Block already
			// standing rather than granting Block of its own, which is why
			// Dexterity, Frail and a Panic Button's lock all pass it by. Written
			// as a gain rather than as `r.Block *= 2` so it is a Block gain like
			// any other — Juggernaut answers it, and it is announced. Said before
			// the Block lands, so what answers it reads underneath.
			fmt.Printf("  Entrench doubles your Block to %d.\n", r.Block*2)
			r.GainRawBlock(r.Block)
		},
		"Evolve": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerEvolve, upgradedValue(card, 1, 2))
		},
		"Feel No Pain": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerFeelNoPain, upgradedValue(card, 3, 4))
		},
		"Fire Breathing": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerFireBreathing, upgradedValue(card, 6, 10))
		},
		"Flame Barrier": func(g GameState, r *Role, _ *Combatant, card *Card) {
			block, thorns := 12, 4
			if card != nil && card.IsUpgraded() {
				block, thorns = 16, 6
			}
			r.GainBlock(uint(block))
			r.AddPower(PowerFlameBarrier, thorns)
		},
		"Hemokinesis": func(g GameState, r *Role, target *Combatant, card *Card) {
			if g != nil {
				g.LoseHP(2)
				g.RecordLoseHPFromCard(2)
			}
			dmg := 15
			if card != nil && card.IsUpgraded() {
				dmg = 20
			}
			r.DealDamage(target, uint(dmg))
		},
		"Infernal Blade": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			attack := g.RandomAttackCard()
			if attack == nil {
				return
			}
			g.AddCardToHand(attack)
		},
		"Inflame": func(g GameState, r *Role, _ *Combatant, card *Card) {
			amt := 2
			if card != nil && card.IsUpgraded() {
				amt = 3
			}
			r.ApplyBuff(&r.Combatant, BuffStrength, amt)
		},
		"Intimidate": func(g GameState, r *Role, _ *Combatant, card *Card) {
			applyBuffToAllEnemies(g, r, BuffWeak, upgradedValue(card, 1, 2))
		},
		"Metallicize": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerMetallicize, upgradedValue(card, 3, 4))
		},
		"Power Through": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g != nil {
				g.AddCardToHand(MakeWound())
				g.AddCardToHand(MakeWound())
			}
			block := 15
			if card != nil && card.IsUpgraded() {
				block = 20
			}
			r.GainBlock(uint(block))
		},
		"Pummel": func(g GameState, r *Role, target *Combatant, card *Card) {
			hits := 4
			if card != nil && card.IsUpgraded() {
				hits = 5
			}
			for range hits {
				r.DealDamage(target, 2)
			}
		},
		"Rage": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerRage, upgradedValue(card, 3, 5))
		},
		"Rampage": func(g GameState, r *Role, target *Combatant, card *Card) {
			base := 8
			if card != nil {
				base += card.TotalMisc()
			}
			r.DealDamage(target, uint(max(0, base)))
			if card != nil {
				if card.IsUpgraded() {
					card.CombatMisc += 8
				} else {
					card.CombatMisc += 5
				}
			}
		},
		"Reckless Charge": func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 7
			if card != nil && card.IsUpgraded() {
				dmg = 10
			}
			r.DealDamage(target, uint(dmg))
			if g != nil {
				g.ShuffleCardIntoDraw("", MakeDazed())
			}
		},
		"Rupture": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerRupture, upgradedValue(card, 1, 2))
		},
		"Searing Blow": func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(SearingBlowDamage(card)))
		},
		"Second Wind": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			per := 5
			if card != nil && card.IsUpgraded() {
				per = 7
			}
			// One gain per card burned, taken as that card burns rather than as a
			// lump at the end: Dexterity is paid on each, each is a Block gain of
			// its own for Juggernaut to answer, and each is announced under the
			// card it was paid for.
			for i := len(g.CurrentHand()) - 1; i >= 0; i-- {
				if g.CurrentHand()[i].Type != TypeAttack {
					if g.ExhaustHandCard(i) != nil {
						r.GainBlock(uint(per))
					}
				}
			}
		},
		"Seeing Red": func(g GameState, r *Role, _ *Combatant, card *Card) {
			gainEnergyIfPresent(g, 2)
		},
		"Ritual Dagger": func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 15
			if card != nil {
				dmg += card.TotalMisc()
			}
			hpBefore := target.HP
			blockBefore := target.Block
			r.DealDamage(target, uint(dmg))
			if recordAttackResultAndCheckFatal(g, target, hpBefore, target.HP, blockBefore) && card != nil {
				if card.IsUpgraded() {
					card.AddPermanentMisc(5)
				} else {
					card.AddPermanentMisc(3)
				}
			}
		},
		"Shockwave": func(g GameState, r *Role, _ *Combatant, card *Card) {
			amt := upgradedValue(card, 3, 5)
			applyBuffToAllEnemies(g, r, BuffWeak, amt)
			applyBuffToAllEnemies(g, r, BuffVulnerable, amt)
		},
		"Spot Weakness": func(g GameState, r *Role, target *Combatant, card *Card) {
			// Targeted (see CardData.Targeted): playCard passes the chosen enemy.
			if g != nil && g.EnemyIntendsToAttack(target) {
				amt := 3
				if card != nil && card.IsUpgraded() {
					amt = 4
				}
				r.ApplyBuff(&r.Combatant, BuffStrength, amt)
				fmt.Printf("  Spot Weakness grants %d Strength. (%d)\n", amt, r.Strength)
				return
			}
			fmt.Println("  Spot Weakness finds no attacking target.")
		},
		"Uppercut": func(g GameState, r *Role, target *Combatant, card *Card) {
			amt := 1
			if card != nil && card.IsUpgraded() {
				amt = 2
			}
			r.DealDamage(target, 13)
			r.ApplyBuff(target, BuffWeak, amt)
			r.ApplyBuff(target, BuffVulnerable, amt)
		},
		"Whirlwind": func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			hits := g.XCostEnergy()
			dmg := 5
			if card != nil && card.IsUpgraded() {
				dmg = 8
			}
			for range hits {
				g.ForEachEnemy(func(e *Combatant) {
					r.DealDamage(e, uint(dmg))
				})
			}
		},
		"Barricade": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.Barricade = true
		},
		"Berserk": func(g GameState, r *Role, _ *Combatant, card *Card) {
			vuln := 2
			if card != nil && card.IsUpgraded() {
				vuln = 1
			}
			r.ApplyBuff(&r.Combatant, BuffVulnerable, vuln)
			r.AddPower(PowerBerserk, 1)
		},
		"Bludgeon": MakeAttackEffect(32, 42),
		"Brutality": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerBrutality, 1)
		},
		"Corruption": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.Corruption = true
		},
		"Demon Form": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerDemonForm, upgradedValue(card, 2, 3))
		},
		"Double Tap": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerDoubleTap, upgradedValue(card, 1, 2))
		},
		"Exhume": func(g GameState, r *Role, _ *Combatant, card *Card) {
			moveChosenExhaustCardToHand(g, "Put a card from your exhaust pile into your hand:", true)
		},
		"Feed": func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 10
			if card != nil && card.IsUpgraded() {
				dmg = 12
			}
			hpBefore := target.HP
			blockBefore := target.Block
			r.DealDamage(target, uint(dmg))
			// Record this attack so the fatal check reflects Feed's own hit,
			// not whatever a prior card left in LastAttackFatal.
			if recordAttackResultAndCheckFatal(g, target, hpBefore, target.HP, blockBefore) {
				amt := uint(3)
				if card != nil && card.IsUpgraded() {
					amt = 4
				}
				// The Max HP is a gain, the HP that comes with it is a heal: it
				// goes through the driver so a Magic Flower makes it worth half
				// again as much, and Mark of the Bloom refuses it. Raised first,
				// so the heal is not capped by the old maximum.
				r.MAX_HP += amt
				g.Heal(int(amt))
			}
		},
		// Everything that is not an Attack burns, and then the blow lands. In that
		// order: the exhaust is what a Dark Embrace or a Feel No Pain answers, and
		// what it draws is in hand before the damage is dealt.
		"Sever Soul": func(g GameState, r *Role, target *Combatant, card *Card) {
			if g != nil {
				// Back to front, so each removal only shifts cards already passed.
				hand := g.CurrentHand()
				for i := len(hand) - 1; i >= 0; i-- {
					if c := hand[i]; c != nil && c.Type != TypeAttack {
						g.ExhaustHandCard(i)
					}
				}
			}
			r.DealDamage(target, uint(upgradedValue(card, 16, 22)))
		},
		"Fiend Fire": func(g GameState, r *Role, target *Combatant, card *Card) {
			if g == nil {
				return
			}
			exhausted := len(g.CurrentHand())
			for i := len(g.CurrentHand()) - 1; i >= 0; i-- {
				g.ExhaustHandCard(i)
			}
			dmg := 7
			if card != nil && card.IsUpgraded() {
				dmg = 10
			}
			for range exhausted {
				r.DealDamage(target, uint(max(0, dmg)))
			}
		},
		"Immolate": func(g GameState, r *Role, _ *Combatant, card *Card) {
			dmg := 21
			if card != nil && card.IsUpgraded() {
				dmg = 28
			}
			if g != nil {
				g.ForEachEnemy(func(e *Combatant) {
					r.DealDamage(e, uint(max(0, dmg)))
				})
				g.AddCardToDiscard(MakeBurn())
			}
		},
		"Juggernaut": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerJuggernaut, upgradedValue(card, 5, 7))
		},
		"Limit Break": func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.Strength *= 2
		},
		"Offering": func(g GameState, r *Role, _ *Combatant, card *Card) {
			loseHPAndRecordIfPresent(g, 6)
			gainEnergyIfPresent(g, 2)
			drawCardsIfPresent(g, upgradedValue(card, 3, 5))
		},
		"Reaper": func(g GameState, r *Role, _ *Combatant, card *Card) {
			dmg := 4
			if card != nil && card.IsUpgraded() {
				dmg = 5
			}
			if g == nil {
				return
			}
			totalHeal := 0
			g.ForEachEnemy(func(e *Combatant) {
				hpBefore, blockBefore := e.HP, e.Block
				r.DealDamage(e, uint(dmg))
				g.RecordAttackResult(e, hpBefore, e.HP, blockBefore)
				totalHeal += g.LastAttackUnblockedDamage()
			})
			g.Heal(totalHeal)
		},
	})

	// The three whose whole play is Block. Registered from their numbers so the
	// hand tag is the effect's own arithmetic and not a second copy of it.
	RegisterBlockCards(map[string]BlockCard{
		"Ghostly Armor": {10, 13},
		"Sentinel":      {5, 8},
		"Impervious":    {30, 40},
	})
}

// --- Searing Blow ---------------------------------------------------------
//
// Searing Blow is the one card that upgrades without limit. Each upgrade adds
// one more damage than the previous one did (+4, +5, +6 …), so its damage runs
// 12, 16, 21, 27, 34, … The accumulated bonus lives in the card's Misc, which
// is what its effect and attack preview read, and the upgrade level is derived
// back out of it — there is no separate level field to keep in sync.

const (
	searingBlowName       = "Searing Blow"
	searingBlowBaseDamage = 12
	searingBlowFirstStep  = 4
)

// SearingBlowLevel reports how many times the card has been upgraded.
func SearingBlowLevel(c *Card) int {
	if c == nil {
		return 0
	}
	level, remaining := 0, c.TotalMisc()
	for step := searingBlowFirstStep; remaining >= step; step++ {
		remaining -= step
		level++
	}
	return level
}

// SearingBlowDamage is the card's damage at its current upgrade level.
func SearingBlowDamage(c *Card) int {
	if c == nil {
		return searingBlowBaseDamage
	}
	return searingBlowBaseDamage + c.TotalMisc()
}

// UpgradeSearingBlow applies one upgrade, raising the card's damage by one more
// than the previous upgrade did.
func UpgradeSearingBlow(c *Card) {
	if c == nil {
		return
	}
	c.AddPermanentMisc(SearingBlowLevel(c) + searingBlowFirstStep)
	c.Upgrade()
}

// SearingBlowDesc renders the card's description at its current level. With
// preview set, the damage the next upgrade would reach is shown in parentheses,
// matching the "8 (10)" form the card data uses for ordinary upgrades.
func SearingBlowDesc(c *Card, preview bool) string {
	damage := SearingBlowDamage(c)
	if !preview {
		return fmt.Sprintf("Deal %d damage. Can be Upgraded any number of times.", damage)
	}
	next := damage + SearingBlowLevel(c) + searingBlowFirstStep
	return fmt.Sprintf("Deal %d (%d) damage. Can be Upgraded any number of times.", damage, next)
}
