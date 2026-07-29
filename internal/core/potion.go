package core

import "fmt"

type Potion struct {
	Name string
	Desc string
}

func (p Potion) String() string {
	if p.Desc == "" {
		return p.Name
	}
	return fmt.Sprintf("%s — %s", p.Name, NormalizeEnergy(p.Desc))
}

func HasPotion(potions []Potion, name string) bool {
	for _, p := range potions {
		if p.Name == name {
			return true
		}
	}
	return false
}

func RemovePotion(potions []Potion, name string) ([]Potion, bool) {
	for i, p := range potions {
		if p.Name == name {
			return append(potions[:i], potions[i+1:]...), true
		}
	}
	return potions, false
}

func RemovePotionAt(potions []Potion, idx int) ([]Potion, bool) {
	if idx < 0 || idx >= len(potions) {
		return potions, false
	}
	return append(potions[:idx], potions[idx+1:]...), true
}

func BasicPotionPool() []Potion {
	return []Potion{
		{
			Name: "Attack Potion",
			Desc: "Choose 1 of 3 random Attack cards to add to your hand this turn. It costs 0 this turn.",
		},
		{
			Name: "Block Potion",
			Desc: "Gain 12 Block.",
		},
		{
			Name: "Blood Potion",
			Desc: "Heal 20% of your Max HP.",
		},
		{
			Name: "Dexterity Potion",
			Desc: "Gain 2 Dexterity.",
		},
		{
			Name: "Energy Potion",
			Desc: "Gain 2 Energy.",
		},
		{
			Name: "Explosive Potion",
			Desc: "Deal 10 damage to ALL enemies.",
		},
		{
			Name: "Fear Potion",
			Desc: "Apply 3 Vulnerable.",
		},
		{
			Name: "Fire Potion",
			Desc: "Deal 20 damage.",
		},
		{
			Name: "Flex Potion",
			Desc: "Gain 5 Strength this turn.",
		},
		{
			Name: "Power Potion",
			Desc: "Choose 1 of 3 random Power cards to add to your hand this turn. It costs 0 this turn.",
		},
		{
			Name: "Skill Potion",
			Desc: "Choose 1 of 3 random Skill cards to add to your hand this turn. It costs 0 this turn.",
		},
		{
			Name: "Speed Potion",
			Desc: "Gain 5 Dexterity this turn.",
		},
		{
			Name: "Strength Potion",
			Desc: "Gain 2 Strength.",
		},
		{
			Name: "Swift Potion",
			Desc: "Draw 3 cards.",
		},
		{
			Name: "Weak Potion",
			Desc: "Apply 3 Weak.",
		},
	}
}

func RandomPotion(rng interface{ Intn(int) int }) Potion {
	pool := BasicPotionPool()
	if len(pool) == 0 {
		return Potion{}
	}
	return pool[rng.Intn(len(pool))]
}

type PotionHolder interface {
	CurrentPotions() []Potion
	AddPotion(Potion) bool
	RemovePotionAt(idx int) bool
}
