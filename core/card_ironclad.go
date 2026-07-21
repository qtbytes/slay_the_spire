package core

import (
	"fmt"
	"strings"
)

func init() { RegisterCardEffectResolver(resolveIroncladCardEffect) }

func resolveIroncladCardEffect(name string) CardEffect {
	switch name {
	case "Strike":
		return MakeAttackEffect(6, 9)
	case "Defend":
		return MakeBlockEffect(5, 8)
	case "Bash":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := upgradedValue(card, 8, 10)
			vuln := upgradedValue(card, 2, 3)
			r.DealDamage(target, uint(dmg))
			r.ApplyBuff(target, BuffVulnerable, vuln)
		}
	case "Anger":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 6, 8)))
			if g != nil && card != nil {
				g.AddCardToDiscard(card.Clone())
			}
		}
	case "Armaments":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.GainBlock(5)
			if g == nil {
				return
			}
			upgradeIfPlayable := func(c *Card) {
				if c == nil || c.Type == TypeStatus || c.Type == TypeCurse {
					return
				}
				c.UpgradeForCombat()
			}
			if card != nil && card.Upgraded {
				for _, c := range g.CurrentHand() {
					upgradeIfPlayable(c)
				}
				return
			}
			idx := g.ChooseHandCard("Upgrade a card in your hand:", true)
			if idx >= 0 && idx < len(g.CurrentHand()) {
				upgradeIfPlayable(g.CurrentHand()[idx])
			}
		}
	case "Body Slam":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, r.Block)
		}
	case "Clash":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 14, 18)))
		}
	case "Cleave":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			dealDamageToAllEnemies(g, r, upgradedValue(card, 8, 11))
		}
	case "Clothesline":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := upgradedValue(card, 12, 14)
			weak := upgradedValue(card, 2, 3)
			r.DealDamage(target, uint(dmg))
			r.ApplyBuff(target, BuffWeak, weak)
		}
	case "Flex":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			amt := upgradedValue(card, 2, 4)
			r.ApplyBuff(&r.Combatant, BuffStrength, amt)
			r.TempStrengthLoss += amt
		}
	case "Havoc":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			g.PlayTopDrawCardDirect(true)
		}
	case "Headbutt":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 9, 12)))
			moveChosenDiscardCardToDrawTop(g, "Put a discard card on top of your draw pile:", false)
		}
	case "Heavy Blade":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			base, mult := 14, 3
			if card != nil && card.Upgraded {
				mult = 5
			}
			dmg := max(0, base+r.Strength*mult)
			r.DealDamage(target, uint(dmg))
		}
	case "Iron Wave":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			v := 5
			if card != nil && card.Upgraded {
				v = 7
			}
			r.GainBlock(uint(v))
			r.DealDamage(target, uint(max(0, v)))
		}
	case "Perfected Strike":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			perStrike := 2
			if card != nil && card.Upgraded {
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
		}
	case "Pommel Strike":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 9, 10)))
			drawCardsIfPresent(g, upgradedValue(card, 1, 2))
		}
	case "Shrug It Off":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.GainBlock(uint(upgradedValue(card, 8, 11)))
			drawCardsIfPresent(g, 1)
		}
	case "Sword Boomerang":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			hits := 3
			if card != nil && card.Upgraded {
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
		}
	case "Thunderclap":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			dealDamageAndApplyBuffToAllEnemies(g, r, upgradedValue(card, 4, 7), BuffVulnerable, 1)
		}
	case "True Grit":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.GainBlock(uint(upgradedValue(card, 7, 9)))
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			if card != nil && card.Upgraded {
				exhaustChosenHandCard(g, "Exhaust a card:", true)
			} else {
				g.ExhaustRandomHandCard()
			}
		}
	case "Twin Strike":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 5
			if card != nil && card.Upgraded {
				dmg = 7
			}
			r.DealDamage(target, uint(dmg))
			r.DealDamage(target, uint(dmg))
		}
	case "Warcry":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			drawCardsIfPresent(g, upgradedValue(card, 1, 2))
			moveChosenHandCardToDrawTop(g, "Put a card from your hand on top of your draw pile:", true)
		}
	case "Wild Strike":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 12
			if card != nil && card.Upgraded {
				dmg = 17
			}
			r.DealDamage(target, uint(dmg))
			if g != nil {
				g.ShuffleCardIntoDraw(MakeWound())
			}
		}
	case "Battle Trance":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			drawCardsIfPresent(g, upgradedValue(card, 3, 4))
			r.CannotDrawThisTurn = true
		}
	case "Blood for Blood":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 18
			if card != nil && card.Upgraded {
				dmg = 22
			}
			r.DealDamage(target, uint(dmg))
		}
	case "Bloodletting":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			loseHPAndRecordIfPresent(g, 3)
			gainEnergyIfPresent(g, upgradedValue(card, 2, 3))
		}
	case "Burning Pact":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			if !exhaustChosenHandCard(g, "Exhaust a card:", true) {
				return
			}
			drawCardsIfPresent(g, upgradedValue(card, 2, 3))
		}
	case "Carnage":
		return MakeAttackEffect(20, 28)
	case "Combust":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			amt := 5
			if card != nil && card.Upgraded {
				amt = 7
			}
			r.AddPower(PowerCombust, amt)
		}
	case "Dark Embrace":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerDarkEmbrace, 1)
		}
	case "Disarm":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			amt := 2
			if card != nil && card.Upgraded {
				amt = 3
			}
			r.ApplyBuff(target, BuffStrength, -amt)
		}
	case "Dropkick":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			r.DealDamage(target, uint(upgradedValue(card, 5, 8)))
			if g != nil && target.PowerAmount(PowerVulnerable) > 0 {
				gainEnergyIfPresent(g, 1)
				drawCardsIfPresent(g, 1)
			}
		}
	case "Dual Wield":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			idx := g.ChooseHandCard("Choose an Attack or Power card:", true)
			if idx < 0 {
				return
			}
			src := g.CurrentHand()[idx]
			if src.Type != TypeAttack && src.Type != TypePower {
				return
			}
			copies := 1
			if card != nil && card.Upgraded {
				copies = 2
			}
			for range copies {
				g.AddCardToHand(src.Clone())
			}
		}
	case "Entrench":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.Block *= 2
		}
	case "Evolve":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerEvolve, upgradedValue(card, 1, 2))
		}
	case "Feel No Pain":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerFeelNoPain, upgradedValue(card, 3, 4))
		}
	case "Fire Breathing":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerFireBreathing, upgradedValue(card, 6, 10))
		}
	case "Flame Barrier":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			block, thorns := 12, 4
			if card != nil && card.Upgraded {
				block, thorns = 16, 6
			}
			r.GainBlock(uint(block))
			r.AddPower(PowerFlameBarrier, thorns)
		}
	case "Ghostly Armor":
		return MakeBlockEffect(10, 13)
	case "Hemokinesis":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			if g != nil {
				g.LoseHP(2)
				g.RecordLoseHPFromCard(2)
			}
			dmg := 15
			if card != nil && card.Upgraded {
				dmg = 20
			}
			r.DealDamage(target, uint(dmg))
		}
	case "Infernal Blade":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			attack := g.RandomAttackCard()
			if attack == nil {
				return
			}
			g.AddCardToHand(attack)
		}
	case "Inflame":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			amt := 2
			if card != nil && card.Upgraded {
				amt = 3
			}
			r.ApplyBuff(&r.Combatant, BuffStrength, amt)
		}
	case "Intimidate":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			applyBuffToAllEnemies(g, r, BuffWeak, upgradedValue(card, 1, 2))
		}
	case "Metallicize":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerMetallicize, upgradedValue(card, 3, 4))
		}
	case "Power Through":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g != nil {
				g.AddCardToHand(MakeWound())
				g.AddCardToHand(MakeWound())
			}
			block := 15
			if card != nil && card.Upgraded {
				block = 20
			}
			r.GainBlock(uint(block))
		}
	case "Pummel":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			hits := 4
			if card != nil && card.Upgraded {
				hits = 5
			}
			for range hits {
				r.DealDamage(target, 2)
			}
		}
	case "Rage":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerRage, upgradedValue(card, 3, 5))
		}
	case "Rampage":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			base := 8
			if card != nil {
				base += card.TotalMisc()
			}
			r.DealDamage(target, uint(max(0, base)))
			if card != nil {
				if card.Upgraded {
					card.CombatMisc += 8
				} else {
					card.CombatMisc += 5
				}
			}
		}
	case "Reckless Charge":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 7
			if card != nil && card.Upgraded {
				dmg = 10
			}
			r.DealDamage(target, uint(dmg))
			if g != nil {
				g.ShuffleCardIntoDraw(MakeDaze())
			}
		}
	case "Rupture":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerRupture, upgradedValue(card, 1, 2))
		}
	case "Searing Blow":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 12
			if card != nil {
				dmg += card.TotalMisc()
			}
			r.DealDamage(target, uint(dmg))
		}
	case "Second Wind":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			exhausted := 0
			for i := len(g.CurrentHand()) - 1; i >= 0; i-- {
				if g.CurrentHand()[i].Type != TypeAttack {
					if g.ExhaustHandCard(i) != nil {
						exhausted++
					}
				}
			}
			per := 5
			if card != nil && card.Upgraded {
				per = 7
			}
			r.GainBlock(uint(exhausted * per))
		}
	case "Seeing Red":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			gainEnergyIfPresent(g, 2)
		}
	case "Sentinel":
		return MakeBlockEffect(5, 8)
	case "Ritual Dagger":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 15
			if card != nil {
				dmg += card.TotalMisc()
			}
			hpBefore := target.HP
			blockBefore := target.Block
			r.DealDamage(target, uint(dmg))
			if recordAttackResultAndCheckFatal(g, target, hpBefore, target.HP, blockBefore) && card != nil {
				if card.Upgraded {
					card.AddPermanentMisc(5)
				} else {
					card.AddPermanentMisc(3)
				}
			}
		}
	case "Shockwave":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			amt := upgradedValue(card, 3, 5)
			applyBuffToAllEnemies(g, r, BuffWeak, amt)
			applyBuffToAllEnemies(g, r, BuffVulnerable, amt)
		}
	case "Spot Weakness":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			if g != nil && g.EnemyIntendsToAttack(target) {
				amt := 3
				if card != nil && card.Upgraded {
					amt = 4
				}
				r.ApplyBuff(&r.Combatant, BuffStrength, amt)
				fmt.Printf("  Spot Weakness grants %d Strength. (%d)\n", amt, r.Strength)
				return
			}
			fmt.Println("  Spot Weakness finds no attacking target.")
		}
	case "Uppercut":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			amt := 1
			if card != nil && card.Upgraded {
				amt = 2
			}
			r.DealDamage(target, 13)
			r.ApplyBuff(target, BuffWeak, amt)
			r.ApplyBuff(target, BuffVulnerable, amt)
		}
	case "Whirlwind":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			if g == nil {
				return
			}
			energySpent := g.CurrentEnergy()
			hits := energySpent
			if r != nil && HasRelic(r.Relics, "Chemical X") {
				hits += 2
			}
			g.SetCurrentEnergy(0)
			dmg := 5
			if card != nil && card.Upgraded {
				dmg = 8
			}
			for range hits {
				g.ForEachEnemy(func(e *Combatant) {
					r.DealDamage(e, uint(dmg))
				})
			}
		}
	case "Barricade":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.Barricade = true
		}
	case "Berserk":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			vuln := 2
			if card != nil && card.Upgraded {
				vuln = 1
			}
			r.ApplyBuff(&r.Combatant, BuffVulnerable, vuln)
			r.AddPower(PowerBerserk, 1)
		}
	case "Bludgeon":
		return MakeAttackEffect(32, 42)
	case "Brutality":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerBrutality, 1)
		}
	case "Corruption":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.Corruption = true
		}
	case "Demon Form":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerDemonForm, upgradedValue(card, 2, 3))
		}
	case "Double Tap":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.DoubleTapCharges = 1
			if card != nil && card.Upgraded {
				r.DoubleTapCharges = 2
			}
		}
	case "Exhume":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			moveChosenExhaustCardToHand(g, "Put a card from your exhaust pile into your hand:", true)
		}
	case "Feed":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			dmg := 10
			if card != nil && card.Upgraded {
				dmg = 12
			}
			r.DealDamage(target, uint(dmg))
			if g != nil && g.LastAttackWasFatal() {
				amt := uint(3)
				if card != nil && card.Upgraded {
					amt = 4
				}
				r.MAX_HP += amt
				r.HP = min(r.HP+amt, r.MAX_HP)
			}
		}
	case "Fiend Fire":
		return func(g GameState, r *Role, target *Combatant, card *Card) {
			if g == nil {
				return
			}
			exhausted := len(g.CurrentHand())
			for i := len(g.CurrentHand()) - 1; i >= 0; i-- {
				g.ExhaustHandCard(i)
			}
			dmg := 7
			if card != nil && card.Upgraded {
				dmg = 10
			}
			for range exhausted {
				r.DealDamage(target, uint(max(0, dmg)))
			}
		}
	case "Immolate":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			dmg := 21
			if card != nil && card.Upgraded {
				dmg = 28
			}
			if g != nil {
				g.ForEachEnemy(func(e *Combatant) {
					r.DealDamage(e, uint(max(0, dmg)))
				})
				g.AddCardToDiscard(MakeBurn())
			}
		}
	case "Impervious":
		return MakeBlockEffect(30, 40)
	case "Juggernaut":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.AddPower(PowerJuggernaut, upgradedValue(card, 5, 7))
		}
	case "Limit Break":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			r.Strength *= 2
		}
	case "Offering":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			loseHPAndRecordIfPresent(g, 6)
			gainEnergyIfPresent(g, 2)
			drawCardsIfPresent(g, upgradedValue(card, 3, 5))
		}
	case "Reaper":
		return func(g GameState, r *Role, _ *Combatant, card *Card) {
			dmg := 4
			if card != nil && card.Upgraded {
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
		}
	default:
		return nil
	}
}
