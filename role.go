package main

import (
	"fmt"
	"strings"
)

type Role struct {
	id     uint
	name   string
	HP     uint
	MAX_HP uint

	Strength  int // Increases damage dealt by Attacks.
	Dexterity int // Increases block given by cards.
	Focus     int

	Block           uint
	WeakCount       uint
	VulnerableCount uint
	Ritual          uint // At end of turn, gain Ritual Strength

	Relics []Relic
	pool   *CardPool
	Deck   []*Card
}

// AddCard appends a card to the role's deck.
func (r *Role) AddCard(c *Card) {
	r.Deck = append(r.Deck, c)
}

// RemoveCard removes the first card in the deck whose name matches.
// Returns true if a card was removed, false if no match was found.
func (r *Role) RemoveCard(name string) bool {
	for i, c := range r.Deck {
		if c.Name == name {
			r.Deck = append(r.Deck[:i], r.Deck[i+1:]...)
			return true
		}
	}
	return false
}

// PrintDeck prints every card in the deck with its index, cost, and description.
func (r *Role) PrintDeck() {
	fmt.Printf("=== %v's Deck (%d cards) ===\n", r.name, len(r.Deck))
	for i, c := range r.Deck {
		name := c.Name
		cost := c.Cost
		desc := c.Desc
		if c.Upgraded {
			name += "+"
			cost = c.CostPlus
			desc = c.DescPlus
		}
		fmt.Printf("  %2d. [%d] %-20s %s\n", i+1, cost, name, desc)
	}
}

// GenCardReward rolls n distinct cards from this role's card pool.
// Pass the run's Rng so results are seed-deterministic.
func (r *Role) GenCardReward(rng *Rng, n int) []CardData {
	return r.pool.RollCards(rng, n)
}

func (r Role) String() string {
	desc := []string{}
	desc = append(desc, r.name)
	desc = append(desc, fmt.Sprintf("HP: %d/%d", r.HP, r.MAX_HP))
	// TODO: ADD relics, cards, energy
	// desc = append(desc, fmt.Sprintf("%d/%d", r.HP, r.MAX_HP))
	return strings.Join(desc, ", ")
}

func (r *Role) New(id uint) {
	r.id = id
	switch id {
	case 1:
		r.name = "Ironclad"
		r.HP = 80
		r.MAX_HP = 80
	case 2:
		r.name = "Silent"
		r.HP = 70
		r.MAX_HP = 70
	case 3:
		r.name = "Defect"
		r.HP = 75
		r.MAX_HP = 75
	default:
		r.name = "Watcher"
		r.HP = 72
		r.MAX_HP = 72
	}
}

// DealDemage applies damage from r to target, accounting for Weak (attacker),
// Vulnerable (target), and Block absorption.
func (r *Role) DealDemage(target *Role, dmg uint) {
	if target == nil {
		return
	}
	d := int(dmg)
	// Weak: attacker deals 25% less damage (floor)
	if r.WeakCount > 0 {
		d = int(float64(d) * 0.75)
	}
	// Vulnerable: target takes 50% more damage (floor)
	if target.VulnerableCount > 0 {
		d = int(float64(d) * 1.5)
	}
	if d <= 0 {
		return
	}
	// Block absorbs damage first
	absorbed := min(target.Block, uint(d))
	target.Block -= absorbed
	if remaining := uint(d) - absorbed; remaining > 0 {
		target.HP = uint(max(0, int(target.HP)-int(remaining)))
	}
}

// DealVulnerable applies vul stacks of Vulnerable to target.
func (r *Role) DealVulnerable(target *Role, vul uint) {
	if target != nil {
		target.VulnerableCount += vul
	}
}

// DealWeak applies weak stacks of Weak to target.
func (r *Role) DealWeak(target *Role, weak uint) {
	if target != nil {
		target.WeakCount += weak
	}
}

// DealRitual applies ritual stacks of Ritual to target.
func (r *Role) DealRitual(target *Role, ritual uint) {
	if target != nil {
		target.Ritual += ritual
	}
}
