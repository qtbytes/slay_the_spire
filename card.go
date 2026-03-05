package main

import "fmt"

type CardType string

const (
	TypeAttack CardType = "Attack"
	TypeSkill  CardType = "Skill"
	TypePower  CardType = "Power"
	TypeStatus CardType = "Status"
	TypeCurse  CardType = "Curse"
)

type Rarity string

const (
	RarityBasic    Rarity = "Basic"
	RarityCommon   Rarity = "Common"
	RarityUncommon Rarity = "Uncommon"
	RarityRare     Rarity = "Rare"
)

type CardData struct {
	Name     string
	Type     CardType
	Rarity   Rarity
	Desc     string
	DescPlus string
	Cost     int
	CostPlus int

	Upgraded bool
	AOE      bool // Whether deal damage to ALL enemies
	Random   bool // Whether deal damage to RANDOM enemies
	Exhaust  bool // Whether exhaust after using
	Ethereal bool // Automatically Exhausted if they are in your hand at the end of your turn
}

func (c CardData) String() string {
	if !c.Upgraded {
		return fmt.Sprintf("%v cost %v energy, %v", c.Name, c.Cost, c.Desc)
	} else {
		return fmt.Sprintf("%v+ cost %v energy, %v", c.Name, c.CostPlus, c.DescPlus)
	}
}

type CardEffect func(r *Role, upgraded bool)
type Card struct {
	CardData
	Effect CardEffect
}

func NewBash() *Card {
	return &Card{
		CardData: CardData{
			Name:     "Bash",
			Rarity:   RarityBasic,
			Type:     TypeAttack,
			Cost:     2,
			CostPlus: 2,
			Desc:     "deal 8 damage, apply 2 Vulnerable",
			DescPlus: "deal 10 damage, apply 3 Vulnerable",
		},
		Effect: func(r *Role, upgraded bool) {
			dmg := 8
			vuln := 2
			if upgraded {
				dmg = 10
				vuln = 3
			}
			dmg = max(0, dmg+r.Strength)
			fmt.Printf("Bash deal %d damage & apply %d vulnerable\n", uint(dmg), vuln)
			r.DealDemage(nil, uint(dmg))
		},
	}
}
