package core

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
// Generic effect factories — cover the majority of cards in the game.
// Cards with unique mechanics get their own hand-written CardEffect instead.
// ---------------------------------------------------------------------------

// MakeAttackEffect returns a simple single-target attack effect.
// damage = base + Strength (non-upgraded) or plus + Strength (upgraded).
func MakeAttackEffect(base, plus int) CardEffect {
	return func(r *Role, upgraded bool) {
		dmg := base
		if upgraded {
			dmg = plus
		}
		dmg = max(0, dmg+r.Strength)
		r.DealDemage(nil, uint(dmg))
	}
}

// MakeBlockEffect returns a simple block-gain effect.
// block = base + Dexterity (non-upgraded) or plus + Dexterity (upgraded).
func MakeBlockEffect(base, plus int) CardEffect {
	return func(r *Role, upgraded bool) {
		block := base
		if upgraded {
			block = plus
		}
		r.Block += uint(max(0, block+r.Dexterity))
	}
}

// ---------------------------------------------------------------------------
// Named effect vars — thin wrappers so character files can reference by name.
// ---------------------------------------------------------------------------

// StrikeEffect is the shared Strike used by every class (6 / 9 damage).
var StrikeEffect = MakeAttackEffect(6, 9)

// DefendEffect is the shared Defend used by every class (5 / 8 Block).
var DefendEffect = MakeBlockEffect(5, 8)

// ---------------------------------------------------------------------------
// Ironclad basic card effects
// ---------------------------------------------------------------------------

// BashEffect deals damage and applies Vulnerable.
// Bash has a secondary effect (Vulnerable), so it needs a custom implementation.
//
//	base: 8 damage, 2 Vulnerable
//	upgraded: 10 damage, 3 Vulnerable
var BashEffect CardEffect = func(r *Role, upgraded bool) {
	dmg, vuln := 8, 2
	if upgraded {
		dmg, vuln = 10, 3
	}
	dmg = max(0, dmg+r.Strength)
	r.DealDemage(nil, uint(dmg))
	r.DealVulnerable(nil, uint(vuln))
}
