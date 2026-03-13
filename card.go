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

type CardEffect func(r *Role, upgraded bool)

type Card struct {
	CardData
	Effect CardEffect
}

// NewCard combines CardData loaded from the catalog with a behaviour function.
// This is the only constructor needed — data lives in JSON, logic lives in code.
func NewCard(data CardData, effect CardEffect) *Card {
	return &Card{CardData: data, Effect: effect}
}

// FindCard returns the first card in cards whose name matches, and whether it was found.
func FindCard(cards []CardData, name string) (CardData, bool) {
	for _, c := range cards {
		if c.Name == name {
			return c, true
		}
	}
	return CardData{}, false
}

// ---------------------------------------------------------------------------
// Shared basic card effects (Strike and Defend exist for every class)
// ---------------------------------------------------------------------------

// StrikeEffect deals damage scaled by the role's Strength.
//
//	base: 6 damage
//	upgraded: 9 damage
var StrikeEffect CardEffect = func(r *Role, upgraded bool) {
	dmg := 6
	if upgraded {
		dmg = 9
	}
	dmg = max(0, dmg+r.Strength)
	fmt.Printf("Strike deals %d damage\n", dmg)
	r.DealDemage(nil, uint(dmg))
}

// DefendEffect gains Block scaled by the role's Dexterity.
//
//	base: 5 Block
//	upgraded: 8 Block
var DefendEffect CardEffect = func(r *Role, upgraded bool) {
	block := 5
	if upgraded {
		block = 8
	}
	gain := uint(max(0, block+r.Dexterity))
	fmt.Printf("Defend gains %d Block\n", gain)
	r.Block += gain
}

// ---------------------------------------------------------------------------
// Ironclad basic card effects
// ---------------------------------------------------------------------------

// BashEffect deals damage and applies Vulnerable to the target.
//
//	base: 8 damage, 2 Vulnerable
//	upgraded: 10 damage, 3 Vulnerable
var BashEffect CardEffect = func(r *Role, upgraded bool) {
	dmg, vuln := 8, 2
	if upgraded {
		dmg, vuln = 10, 3
	}
	dmg = max(0, dmg+r.Strength)
	fmt.Printf("Bash deals %d damage & applies %d Vulnerable\n", dmg, vuln)
	r.DealDemage(nil, uint(dmg))
	r.DealVulnerable(nil, uint(vuln))
}
