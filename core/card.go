package core

import "strings"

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

	Upgraded   bool
	AOE        bool // Whether deal damage to ALL enemies
	Random     bool // Whether deal damage to RANDOM enemies
	Exhaust    bool // Whether exhaust after using
	Ethereal   bool // Automatically Exhausted if they are in your hand at the end of your turn
	Unplayable bool // Cannot be played manually
}

type CardEffect func(r, target *Role, upgraded bool)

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
	return func(r, target *Role, upgraded bool) {
		dmg := base
		if upgraded {
			dmg = plus
		}
		r.DealDemage(target, uint(max(0, dmg)))
	}
}

// MakeBlockEffect returns a simple block-gain effect.
// block = base + Dexterity (non-upgraded) or plus + Dexterity (upgraded).
func MakeBlockEffect(base, plus int) CardEffect {
	return func(r, _ *Role, upgraded bool) {
		block := base
		if upgraded {
			block = plus
		}
		r.GainBlock(uint(block))
	}
}

// ---------------------------------------------------------------------------
// Named effect vars — thin wrappers so character files can reference by name.
// ---------------------------------------------------------------------------

// MakeSlimed creates a Slimed status card.
// Added to the player's discard by slime enemy attacks.
func MakeSlimed() *Card {
	return &Card{
		CardData: CardData{
			Name:    "Slimed",
			Type:    TypeStatus,
			Rarity:  RarityBasic,
			Cost:    1,
			Desc:    "Exhaust.",
			Exhaust: true,
		},
		Effect: func(r, _ *Role, _ bool) {
			// Playing it just exhausts it (handled by Exhaust flag).
		},
	}
}

// MakeDaze creates a Daze status card.
// Added to the player's discard by Sentry's Bolt action.
func MakeDaze() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Daze",
			Type:       TypeStatus,
			Rarity:     RarityBasic,
			Cost:       0,
			Desc:       "Unplayable. Ethereal.",
			Unplayable: true,
			Ethereal:   true,
		},
		Effect: func(r, _ *Role, _ bool) {
			// Unplayable — auto-exhausted at end of turn via Ethereal.
		},
	}
}

// MakeWound creates a Wound status card.
func MakeWound() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Wound",
			Type:       TypeStatus,
			Rarity:     RarityBasic,
			Cost:       0,
			Desc:       "Unplayable.",
			Unplayable: true,
		},
		Effect: func(r, _ *Role, _ bool) {},
	}
}

// MakeBurn creates a Burn status card.
func MakeBurn() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Burn",
			Type:       TypeStatus,
			Rarity:     RarityBasic,
			Cost:       0,
			Desc:       "Unplayable. At the end of your turn, take 2 damage.",
			Unplayable: true,
		},
		// TODO: lose HP
		Effect: func(r, _ *Role, _ bool) {},
	}
}

// ResolveCardEffect maps a card name to its current gameplay effect.
// Cards without bespoke logic fall back to a simple no-op effect so they can
// still exist in rewards and decks without crashing the game.
func ResolveCardEffect(name string) CardEffect {
	switch name {
	case "Strike":
		return MakeAttackEffect(6, 9)
	case "Defend":
		return MakeBlockEffect(5, 8)
	case "Bash":
		return func(r, target *Role, upgraded bool) {
			dmg, vuln := 8, 2
			if upgraded {
				dmg, vuln = 10, 3
			}
			dmg = max(0, dmg+r.Strength)
			r.DealDemage(target, uint(dmg))
			target.ApplyBuff(BuffVulnerable, vuln)
		}
	case "Anger":
		return func(r, target *Role, upgraded bool) {
			dmg := 6
			if upgraded {
				dmg = 8
			}
			r.DealDemage(target, uint(dmg))
		}
	case "Body Slam":
		return func(r, target *Role, _ bool) {
			r.DealDemage(target, r.Block)
		}
	case "Cleave":
		return MakeAttackEffect(8, 11)
	case "Clothesline":
		return func(r, target *Role, upgraded bool) {
			dmg, weak := 12, 2
			if upgraded {
				dmg, weak = 14, 3
			}
			r.DealDemage(target, uint(dmg))
			target.ApplyBuff(BuffWeak, weak)
		}
	case "Heavy Blade":
		return func(r, target *Role, upgraded bool) {
			base, mult := 14, 3
			if upgraded {
				mult = 5
			}
			dmg := max(0, base+r.Strength*(mult-1))
			r.DealDemage(target, uint(dmg))
		}
	case "Iron Wave":
		return func(r, target *Role, upgraded bool) {
			v := 5
			if upgraded {
				v = 7
			}
			r.GainBlock(uint(v))
			r.DealDemage(target, uint(v))
		}
	case "Perfected Strike":
		return func(r, target *Role, upgraded bool) {
			perStrike := 2
			if upgraded {
				perStrike = 3
			}
			count := 0
			for _, c := range r.Deck {
				if strings.Contains(c.Name, "Strike") {
					count++
				}
			}
			dmg := 6 + count*perStrike
			r.DealDemage(target, uint(dmg))
		}
	case "Pommel Strike":
		// TODO: Draw cards
		return MakeAttackEffect(9, 10)
	case "Shrug It Off":
		// TODO: Draw cards
		return MakeBlockEffect(8, 11)
	case "Thunderclap":
		return func(r, target *Role, upgraded bool) {
			dmg := 4
			if upgraded {
				dmg = 7
			}
			r.DealDemage(target, uint(dmg))
			target.ApplyBuff(BuffVulnerable, 1)
		}
	case "Twin Strike":
		return func(r, target *Role, upgraded bool) {
			dmg := 5
			if upgraded {
				dmg = 7
			}
			r.DealDemage(target, uint(dmg))
			r.DealDemage(target, uint(dmg))
		}
	case "Wild Strike":
		// TODO: Shuffle a Wound into your draw pile.
		return MakeAttackEffect(12, 17)
	case "Carnage":
		return MakeAttackEffect(20, 28)
	case "Ghostly Armor":
		return MakeBlockEffect(10, 13)
	case "Hemokinesis":
		// TODO: Lose HP
		return MakeAttackEffect(15, 20)
	case "Inflame":
		return func(r, _ *Role, upgraded bool) {
			str := 2
			if upgraded {
				str = 3
			}
			r.ApplyBuff(BuffStrength, str)
		}
	case "Intimidate":
		return func(r, target *Role, upgraded bool) {
			weak := 1
			if upgraded {
				weak = 2
			}
			target.ApplyBuff(BuffWeak, weak)
		}
	case "Pummel":
		return func(r, target *Role, upgraded bool) {
			hits := 4
			if upgraded {
				hits = 5
			}
			for range hits {
				r.DealDemage(target, 2)
			}
		}
	case "Uppercut":
		return func(r, target *Role, upgraded bool) {
			stacks := 1
			if upgraded {
				stacks = 2
			}
			r.DealDemage(target, 13)
			target.ApplyBuff(BuffWeak, stacks)
			target.ApplyBuff(BuffVulnerable, stacks)
		}
	case "Bludgeon":
		return MakeAttackEffect(32, 42)
	case "Impervious":
		return MakeBlockEffect(30, 40)
	case "Limit Break":
		return func(r, _ *Role, _ bool) {
			r.Strength *= 2
		}
	case "Reaper":
		// TODO: Heal HP
		return MakeAttackEffect(4, 5)
	default:
		return func(r, target *Role, upgraded bool) {}
	}
}
