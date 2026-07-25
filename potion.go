package main

import (
	"fmt"
	"strings"

	"github.com/qtbytes/slay_the_spire/core"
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

func (g *Game) randomPotion() core.Potion {
	if g == nil || g.rng == nil {
		return core.Potion{}
	}
	return core.RandomPotion(g.rng)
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
	potion := g.randomPotion()
	if potion.Name == "" {
		return core.Potion{}, false
	}
	return potion, true
}

func (g *Game) randomPotionOffers(count int) []core.Potion {
	if g == nil || g.rng == nil || count <= 0 {
		return nil
	}
	pool := core.BasicPotionPool()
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
	choice := int(g.Read(uint8(len(usable) + 1)))
	if choice < 1 || choice > len(usable) {
		return
	}
	g.usePotion(usable[choice-1], false)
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

	switch potion.Name {
	case "Block Potion":
		g.player.GainRawBlock(12)
		fmt.Println("  Block Potion grants 12 Block.")
		used = true

	case "Blood Potion":
		g.Heal(max(1, int(g.player.MAX_HP)/5)) // heal 20% of Max HP
		used = true

	case "Dexterity Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffDexterity, 2)
		fmt.Println("  Dexterity Potion grants 2 Dexterity.")
		used = true

	case "Energy Potion":
		g.GainEnergy(2)
		used = true

	case "Explosive Potion":
		fmt.Println("  Explosive Potion deals 10 damage to all enemies.")
		for _, foe := range g.foes {
			g.dealRawDamageToEnemy(&foe.Combatant, 10)
		}
		g.checkSplits()
		g.removeDead()
		used = true

	case "Fear Potion":
		target := g.chooseTarget()
		if target == nil {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		g.player.ApplyBuff(target, core.BuffVulnerable, 3)
		fmt.Printf("  Fear Potion applies 3 Vulnerable to %s.\n", target.Name)
		used = true

	case "Fire Potion":
		target := g.chooseTarget()
		if target == nil {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		fmt.Printf("  Fire Potion deals 20 damage to %s.\n", target.Name)
		g.dealRawDamageToEnemy(target, 20)
		g.checkSplits()
		g.removeDead()
		used = true

	case "Flex Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffStrength, 5)
		g.player.TempStrengthLoss += 5
		fmt.Println("  Flex Potion grants 5 Strength this turn.")
		used = true

	case "Strength Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffStrength, 2)
		fmt.Println("  Strength Potion grants 2 Strength.")
		used = true

	case "Swift Potion":
		g.drawCards(3)
		used = true

	case "Weak Potion":
		target := g.chooseTarget()
		if target == nil {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		g.player.ApplyBuff(target, core.BuffWeak, 3)
		fmt.Printf("  Weak Potion applies 3 Weak to %s.\n", target.Name)
		used = true

	case "Attack Potion", "Power Potion", "Skill Potion":
		var offers []*core.Card
		switch potion.Name {
		case "Attack Potion":
			for range 3 {
				if c := g.RandomAttackCard(); c != nil {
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

		fmt.Printf("  Choose 1 of 3 cards from %s:\n", potion.Name)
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
			return false
		}
		g.AddCardToHand(offers[pick])
		fmt.Printf("  %s adds %s to your hand.\n", potion.Name, offers[pick].Name)
		used = true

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
