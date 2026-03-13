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

	Relics []Relic
	pool   *CardPool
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

func (r *Role) DealDemage(target *Role, dmg uint)     {}
func (r *Role) DealVulnerable(target *Role, vul uint) {}
func (r *Role) DealWeak(target *Role, weak uint)      {}
func (r *Role) DealRitual(target *Role, ritual uint)  {}
