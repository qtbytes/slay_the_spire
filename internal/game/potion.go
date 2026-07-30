package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

func (g *Game) relicPotionHealAmount() int {
	if g == nil || g.player == nil {
		return 0
	}
	if core.HasRelic(g.player.Relics, "Toy Ornithopter") {
		return 5
	}
	return 0
}

func (g *Game) CurrentPotions() []core.Potion {
	if g == nil || g.player == nil {
		return nil
	}
	return g.player.Potions
}

// maxPotionSlots is the potion belt capacity: 3, plus 2 with the Potion Belt relic.
func (g *Game) maxPotionSlots() int {
	slots := 3
	if g != nil && g.player != nil && core.HasRelic(g.player.Relics, "Potion Belt") {
		slots += 2
	}
	return slots
}

func (g *Game) PotionSummary() string {
	slots := g.maxPotionSlots()
	potions := g.CurrentPotions()

	parts := make([]string, 0, len(potions))
	for _, potion := range potions {
		if potion.Name == "" {
			continue
		}
		parts = append(parts, potion.Name)
	}
	if len(parts) == 0 {
		return fmt.Sprintf("0/%d", slots)
	}
	return fmt.Sprintf("%d/%d [%s]", len(potions), slots, strings.Join(parts, ", "))
}

// AddPotion adds a potion to the belt. If the belt is full it offers to discard
// an existing potion to make room (across all gain sources: rewards, events,
// shops); declining skips the new potion.
func (g *Game) AddPotion(potion core.Potion) bool {
	if g == nil || g.player == nil || potion.Name == "" {
		return false
	}
	if core.HasRelic(g.player.Relics, "Sozu") {
		fmt.Printf("  Sozu drains the %s away.\n", potion.Name)
		return false
	}
	if len(g.player.Potions) >= g.maxPotionSlots() {
		return g.offerPotionSwap(potion)
	}
	g.player.Potions = append(g.player.Potions, potion)
	fmt.Printf("  Obtained potion: %v.\n", potion)
	return true
}

// offerPotionSwap prompts the player to discard a held potion to make room for
// incoming, or keep their current belt (skipping incoming). Returns whether
// incoming was taken.
func (g *Game) offerPotionSwap(incoming core.Potion) bool {
	fmt.Printf("  Potion belt is full. Discard a potion to make room for %s?\n", incoming.Name)
	for i, potion := range g.player.Potions {
		fmt.Printf("    %d. Discard %s\n", i+1, potion.Name)
	}
	keep := len(g.player.Potions) + 1
	fmt.Printf("    %d. Keep current potions (skip %s)\n", keep, incoming.Name)

	choice := int(g.Read(uint8(keep)))
	if choice < 1 || choice > len(g.player.Potions) {
		fmt.Printf("  Left %s behind.\n", incoming.Name)
		return false
	}
	discarded := g.player.Potions[choice-1]
	g.player.Potions[choice-1] = incoming
	fmt.Printf("  Discarded %s and obtained %v.\n", discarded.Name, incoming)
	return true
}

func (g *Game) RemovePotionAt(idx int) bool {
	if g == nil || g.player == nil {
		return false
	}
	next, ok := core.RemovePotionAt(g.player.Potions, idx)
	if !ok {
		return false
	}
	removed := g.player.Potions[idx]
	g.player.Potions = next
	fmt.Printf("  Removed potion: %s.\n", removed.Name)
	return true
}

// potionPool is every potion this run can find: the whole list, minus the
// potions that belong to another character.
func (g *Game) potionPool() []core.Potion {
	if g == nil || g.player == nil {
		return core.BasicPotionPool()
	}
	return core.PotionsForClass(core.BasicPotionPool(), g.player.Name)
}

// rollWeightedPotion rolls a potion at the 65/25/10 tier odds — what a combat
// drop, the merchant's shelf and an Entropic Brew hand over.
func (g *Game) rollWeightedPotion() core.Potion {
	if g == nil || g.rng == nil {
		return core.Potion{}
	}
	return core.RandomPotionFrom(g.rng, g.potionPool())
}

// rollUniformPotion rolls a potion ignoring the tiers, which is how the Cauldron,
// Tiny House and the events that hand one over do it (global_statistics.md names
// those as the exceptions to the rarity odds).
func (g *Game) rollUniformPotion() core.Potion {
	if g == nil || g.rng == nil {
		return core.Potion{}
	}
	return core.UniformPotionFrom(g.rng, g.potionPool())
}

func (g *Game) rollCombatPotionReward(force bool) (core.Potion, bool) {
	if g == nil || g.rng == nil {
		return core.Potion{}, false
	}
	if g.potionDropChance <= 0 {
		g.potionDropChance = 40
	}
	if !force && g.rng.Intn(100) >= g.potionDropChance {
		g.potionDropChance = min(g.potionDropChance+10, 100)
		return core.Potion{}, false
	}
	g.potionDropChance = max(g.potionDropChance-10, 0)
	potion := g.rollWeightedPotion()
	if potion.Name == "" {
		return core.Potion{}, false
	}
	return potion, true
}

func (g *Game) randomPotionOffers(count int) []core.Potion {
	if g == nil || g.rng == nil || count <= 0 {
		return nil
	}
	pool := g.potionPool()
	if len(pool) == 0 {
		return nil
	}

	offers := make([]core.Potion, 0, count)
	used := make(map[string]bool, count)
	for len(offers) < count && len(used) < len(pool) {
		potion := pool[g.rng.Intn(len(pool))]
		if used[potion.Name] {
			continue
		}
		used[potion.Name] = true
		offers = append(offers, potion)
	}
	return offers
}

func (g *Game) choosePotionOffer(prompt string, offers []core.Potion, allowSkip bool) int {
	if len(offers) == 0 {
		return -1
	}
	fmt.Println(prompt)
	for i, potion := range offers {
		fmt.Printf("    %d. %s\n", i+1, potion)
	}
	limit := len(offers)
	if allowSkip {
		limit++
		fmt.Printf("    %d. Skip\n", limit)
	}
	choice := int(g.Read(uint8(limit))) - 1
	if allowSkip && choice == len(offers) {
		return -1
	}
	return choice
}

func (g *Game) choosePotionFromInventory(prompt string, allowSkip bool) int {
	if g == nil || g.player == nil || len(g.player.Potions) == 0 {
		return -1
	}
	fmt.Println(prompt)
	for i, potion := range g.player.Potions {
		fmt.Printf("    %d. %s\n", i+1, potion)
	}
	limit := len(g.player.Potions)
	if allowSkip {
		limit++
		fmt.Printf("    %d. Skip\n", limit)
	}
	choice := int(g.Read(uint8(limit))) - 1
	if allowSkip && choice == len(g.player.Potions) {
		return -1
	}
	return choice
}

// potionUsableOutsideCombat reports whether a potion can be used on the map /
// rest sites. Only Blood Potion (plus Fruit Juice and Entropic Brew, which are
// not in the basic pool) qualify; every other potion is combat-only.
func potionUsableOutsideCombat(name string) bool {
	switch name {
	case "Blood Potion", "Fruit Juice", "Entropic Brew":
		return true
	}
	return false
}

// potionUsefulOutsideCombat reports whether drinking potion p on the map right
// now would actually do something, so the [V] prompt and picker only surface a
// potion that has an effect here — a Blood Potion is wasted at full HP, an
// Entropic Brew pointless with no empty slots.
func (g *Game) potionUsefulOutsideCombat(p core.Potion) bool {
	if !potionUsableOutsideCombat(p.Name) {
		return false
	}
	switch p.Name {
	case "Blood Potion":
		return g.player.HP < g.player.MAX_HP
	case "Entropic Brew":
		return len(g.CurrentPotions()) < g.maxPotionSlots()
	default: // Fruit Juice permanently raises Max HP, always worthwhile
		return true
	}
}

// hasOutOfCombatPotion reports whether any held potion is worth using on the map.
func (g *Game) hasOutOfCombatPotion() bool {
	if g == nil || g.player == nil {
		return false
	}
	for _, p := range g.player.Potions {
		if g.potionUsefulOutsideCombat(p) {
			return true
		}
	}
	return false
}

// useOutOfCombatPotion lets the player pick and drink a map-usable potion.
func (g *Game) useOutOfCombatPotion() {
	usable := make([]int, 0, len(g.player.Potions))
	for i, p := range g.player.Potions {
		if g.potionUsefulOutsideCombat(p) {
			usable = append(usable, i)
		}
	}
	if len(usable) == 0 {
		fmt.Println("  You have no potions you can use here.")
		return
	}
	fmt.Println("  Use a potion:")
	for n, idx := range usable {
		fmt.Printf("    %d. %s\n", n+1, g.player.Potions[idx])
	}
	fmt.Printf("    %d. Cancel\n", len(usable)+1)
	// One digit only: this menu is reached with 'v' from whatever prompt is
	// waiting, and must not feed a digit into that prompt's own numbering.
	choice := int(g.readSingleDigit(uint8(len(usable) + 1)))
	if choice < 1 || choice > len(usable) {
		return
	}
	g.usePotion(usable[choice-1], false)
}

// potionPotency is the multiplier Sacred Bark applies to everything a potion
// does: damage, Block, buff stacks, healing, cards drawn or offered.
func (g *Game) potionPotency() int {
	if g != nil && g.player != nil && core.HasRelic(g.player.Relics, "Sacred Bark") {
		return 2
	}
	return 1
}

func (g *Game) usePotion(idx int, inCombat bool) bool {
	if g == nil || g.player == nil || idx < 0 || idx >= len(g.player.Potions) {
		return false
	}

	potion := g.player.Potions[idx]
	if !inCombat && !potionUsableOutsideCombat(potion.Name) {
		fmt.Printf("  %s can only be used in combat.\n", potion.Name)
		return false
	}
	used := false
	// Sacred Bark doubles every number a potion produces.
	potency := g.potionPotency()
	if potency > 1 {
		fmt.Println("  Sacred Bark doubles the potion's effect.")
	}

	switch potion.Name {
	case "Block Potion":
		block := 12 * potency
		g.player.GainRawBlock(uint(block))
		fmt.Printf("  Block Potion grants %d Block.\n", block)
		used = true

	case "Blood Potion":
		g.Heal(max(1, int(g.player.MAX_HP)/5*potency)) // heal 20% of Max HP
		used = true

	case "Dexterity Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffDexterity, 2*potency)
		fmt.Printf("  Dexterity Potion grants %d Dexterity.\n", 2*potency)
		used = true

	case "Energy Potion":
		g.GainEnergy(2 * potency)
		used = true

	case "Explosive Potion":
		fmt.Printf("  Explosive Potion deals %d damage to all enemies.\n", 10*potency)
		for _, foe := range g.foes {
			g.dealRawDamageToEnemy(&foe.Combatant, 10*potency)
		}
		g.queueSplits()
		g.removeDead()
		used = true

	case "Fear Potion":
		target := g.chooseTarget()
		if target == nil {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		g.player.ApplyBuff(target, core.BuffVulnerable, 3*potency)
		fmt.Printf("  Fear Potion applies %d Vulnerable to %s.\n", 3*potency, target.Name)
		used = true

	case "Fire Potion":
		target := g.chooseTarget()
		if target == nil {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		fmt.Printf("  Fire Potion deals %d damage to %s.\n", 20*potency, target.Name)
		g.dealRawDamageToEnemy(target, 20*potency)
		g.queueSplits()
		g.removeDead()
		used = true

	case "Flex Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffStrength, 5*potency)
		fmt.Printf("  Flex Potion grants %d Strength this turn.\n", 5*potency)
		g.player.OweStatLoss(core.BuffStrength, 5*potency)
		used = true

	case "Speed Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffDexterity, 5*potency)
		fmt.Printf("  Speed Potion grants %d Dexterity this turn.\n", 5*potency)
		g.player.OweStatLoss(core.BuffDexterity, 5*potency)
		used = true

	case "Ancient Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffArtifact, 2*potency)
		fmt.Printf("  Ancient Potion grants %d Artifact.\n", 2*potency)
		used = true

	case "Distilled Chaos":
		// The top cards play themselves, in the order the pile hands them over,
		// and go to the discard like any card played. A fight that ends part-way
		// through stops the rest.
		played := 0
		for range 3 * potency {
			if len(g.player.DrawPile) == 0 {
				break
			}
			top := g.player.DrawPile[len(g.player.DrawPile)-1]
			if top != nil {
				fmt.Printf("  Distilled Chaos plays %s.\n", cardMenuName(top))
			}
			g.PlayTopDrawCardDirect(false)
			played++
			if len(g.foes) == 0 || g.player.HP == 0 {
				break
			}
		}
		if played == 0 {
			fmt.Println("  Your draw pile is empty.")
			return false
		}
		used = true

	case "Duplication Potion":
		g.player.DuplicationCharges += potency
		if potency > 1 {
			fmt.Printf("  Duplication Potion: your next %d cards are played twice this turn.\n", potency)
		} else {
			fmt.Println("  Duplication Potion: your next card is played twice this turn.")
		}
		used = true

	case "Elixir":
		// Any number of cards, and nothing is forced: skipping the prompt leaves
		// the hand alone and the potion undrunk.
		if len(g.player.Hand) == 0 {
			fmt.Println("  You have no cards to exhaust.")
			return false
		}
		picks := g.ChooseCardsFromHand("Choose a card to exhaust (Skip to keep the rest):", len(g.player.Hand))
		if len(picks) == 0 {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		// Descending, so an exhaust cannot shift the index of one still to come.
		slices.SortFunc(picks, func(a, b int) int { return b - a })
		for _, idx := range picks {
			g.ExhaustHandCard(idx)
		}
		used = true

	case "Essence of Steel":
		g.player.AddPower(core.PowerPlatedArmor, 4*potency)
		fmt.Printf("  Essence of Steel grants %d Plated Armor.\n", 4*potency)
		used = true

	case "Gambler's Brew":
		if len(g.player.Hand) == 0 {
			fmt.Println("  You have no cards to discard.")
			return false
		}
		picks := g.ChooseCardsFromHand("Choose a card to discard (Skip to keep the rest):", len(g.player.Hand))
		if len(picks) == 0 {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		discarded := g.discardHandCards(picks)
		if len(discarded) == 0 {
			return false
		}
		names := make([]string, 0, len(discarded))
		for _, c := range discarded {
			names = append(names, cardMenuName(c))
		}
		fmt.Printf("  Gambler's Brew discards %s.\n", strings.Join(names, ", "))
		g.drawCards(len(discarded))
		used = true

	case "Liquid Bronze":
		g.player.AddPower(core.PowerThorns, 3*potency)
		fmt.Printf("  Liquid Bronze grants %d Thorns.\n", 3*potency)
		used = true

	case "Liquid Memories":
		if len(g.player.DiscardPile) == 0 {
			fmt.Println("  Your discard pile is empty.")
			return false
		}
		// Sacred Bark remembers one card more.
		for range potency {
			if len(g.player.DiscardPile) == 0 {
				break
			}
			pick := g.ChooseCardFromSlice("  Choose a card to return to your hand:", g.player.DiscardPile, true)
			if pick < 0 {
				break
			}
			card := g.player.DiscardPile[pick]
			g.player.DiscardPile = append(g.player.DiscardPile[:pick], g.player.DiscardPile[pick+1:]...)
			if card == nil {
				continue
			}
			card.SetTempCost(0)
			g.AddCardToHand(card)
			fmt.Printf("  Liquid Memories returns %s to your hand, free this turn.\n", cardMenuName(card))
			used = true
		}
		if !used {
			fmt.Println("  Cancelled potion use.")
			return false
		}

	case "Regen Potion":
		g.player.AddPower(core.PowerRegeneration, 5*potency)
		fmt.Printf("  Regen Potion grants %d Regeneration.\n", 5*potency)
		used = true

	case "Strength Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffStrength, 2*potency)
		fmt.Printf("  Strength Potion grants %d Strength.\n", 2*potency)
		used = true

	case "Swift Potion":
		g.drawCards(3 * potency)
		used = true

	case "Weak Potion":
		target := g.chooseTarget()
		if target == nil {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		g.player.ApplyBuff(target, core.BuffWeak, 3*potency)
		fmt.Printf("  Weak Potion applies %d Weak to %s.\n", 3*potency, target.Name)
		used = true

	// The four potions that conjure a card: one type each, chosen from three.
	case "Attack Potion", "Power Potion", "Skill Potion", "Colorless Potion":
		var offers []*core.Card
		switch potion.Name {
		case "Attack Potion":
			for range 3 {
				if c := g.RandomAttackCard(); c != nil {
					c.SetTempCost(0)
					offers = append(offers, c)
				}
			}
		case "Colorless Potion":
			for range 3 {
				if c := g.RandomColorlessCard(); c != nil {
					c.SetTempCost(0)
					offers = append(offers, c)
				}
			}
		case "Power Potion":
			for range 3 {
				if c := g.RandomPowerCard(); c != nil {
					c.SetTempCost(0)
					offers = append(offers, c)
				}
			}
		case "Skill Potion":
			for range 3 {
				if c := g.RandomSkillCard(); c != nil {
					c.SetTempCost(0)
					offers = append(offers, c)
				}
			}
		}
		if len(offers) == 0 {
			fmt.Println("  No valid cards were generated.")
			return false
		}

		// Sacred Bark hands over two of the three rather than one.
		for taken := 0; taken < potency && len(offers) > 0; taken++ {
			fmt.Printf("  Choose 1 of %d cards from %s:\n", len(offers), potion.Name)
			for i, c := range offers {
				name := c.Name
				desc := c.Desc
				if c.Upgraded {
					name += "+"
					desc = c.DescPlus
				}
				fmt.Printf("    %d. [%s] %-20s %s\n", i+1, formatCost(c.EffectiveCost()), name, desc)
			}
			fmt.Printf("    %d. Skip\n", len(offers)+1)

			pick := int(g.Read(uint8(len(offers)+1))) - 1
			if pick < 0 || pick >= len(offers) {
				break
			}
			chosen := offers[pick]
			offers = append(offers[:pick], offers[pick+1:]...)
			g.AddCardToHand(chosen)
			fmt.Printf("  %s adds %s to your hand.\n", potion.Name, chosen.Name)
			used = true
		}
		if !used {
			return false
		}

	default:
		if strings.HasSuffix(potion.Name, "Potion") {
			fmt.Printf("  %s has no combat effect implemented yet.\n", potion.Name)
		} else {
			fmt.Println("  That potion has no combat effect implemented yet.")
		}
		return false
	}

	if !used {
		return false
	}

	if heal := g.relicPotionHealAmount(); heal > 0 {
		g.Heal(heal)
		fmt.Printf("  Toy Ornithopter heals %d HP.\n", heal)
	}

	g.RemovePotionAt(idx)
	return true
}
