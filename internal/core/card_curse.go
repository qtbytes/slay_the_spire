package core

import "fmt"

func init() {
	registerNoOpCards("Ascender's Bane", "Clumsy", "Curse of the Bell", "Decay",
		"Doubt", "Injury", "Necronomicurse", "Normality", "Pain", "Parasite",
		"Pride", "Regret", "Shame", "Writhe")

	RegisterCardExhaustEffects(map[string]CardExhaustEffect{
		// "There is no escape from this Curse." Exhausting it conjures another
		// copy straight back into hand, so it cannot even be cleared for one
		// combat. A full hand sends the copy to the discard pile instead, which
		// AddCardToHand already does.
		"Necronomicurse": func(g GameState, _ *Role, card *Card) {
			if g == nil || card == nil {
				return
			}
			fmt.Println("  There is no escape from this Curse.")
			g.AddCardToHand(NewCard(card.CardData, ResolveCardEffect(card.Name)))
		},
	})
}

func MakeInjury() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Injury",
			Type:       TypeCurse,
			Rarity:     RarityCurse,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Unplayable.",
			DescPlus:   "Unplayable.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Injury"),
	}
}

func MakeShame() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Shame",
			Type:       TypeCurse,
			Rarity:     RarityCurse,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Unplayable. At the end of your turn, gain 1 Frail.",
			DescPlus:   "Unplayable. At the end of your turn, gain 1 Frail.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Shame"),
	}
}

func MakeWrithe() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Writhe",
			Type:       TypeCurse,
			Rarity:     RarityCurse,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Innate. Unplayable.",
			DescPlus:   "Innate. Unplayable.",
			Unplayable: true,
			Innate:     true,
			InnatePlus: true,
		},
		Effect: ResolveCardEffect("Writhe"),
	}
}

func MakeDecay() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Decay",
			Type:       TypeCurse,
			Rarity:     RarityCurse,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Unplayable. At the end of your turn, lose 2 HP.",
			DescPlus:   "Unplayable. At the end of your turn, lose 2 HP.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Decay"),
	}
}

func MakeClumsy() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Clumsy",
			Type:       TypeCurse,
			Rarity:     RarityCurse,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Unplayable. Ethereal.",
			DescPlus:   "Unplayable. Ethereal.",
			Unplayable: true,
			Ethereal:   true,
		},
		Effect: ResolveCardEffect("Clumsy"),
	}
}

func MakeParasite() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Parasite",
			Type:       TypeCurse,
			Rarity:     RarityCurse,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Unplayable. If transformed or removed from your deck, lose 3 Max HP.",
			DescPlus:   "Unplayable. If transformed or removed from your deck, lose 3 Max HP.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Parasite"),
	}
}

// The three Curses that say on their face that they cannot be removed carry the
// flag that enforces it, the same one the loader infers from that sentence for
// the catalog's copies. Without it the sentence is a bluff: a shop, a shrine or
// an event would take the card the text says it cannot take.
func MakeAscendersBane() *Card {
	return &Card{
		CardData: CardData{
			Name:        "Ascender's Bane",
			Type:        TypeCurse,
			Rarity:      RaritySpecial,
			Cost:        CostUnplayable,
			CostPlus:    CostUnplayable,
			Desc:        "Unplayable. Ethereal. Cannot be removed from your deck.",
			DescPlus:    "Unplayable. Ethereal. Cannot be removed from your deck.",
			Unplayable:  true,
			Unremovable: true,
			Ethereal:    true,
		},
		Effect: ResolveCardEffect("Ascender's Bane"),
	}
}

func MakeCurseOfTheBell() *Card {
	return &Card{
		CardData: CardData{
			Name:        "Curse of the Bell",
			Type:        TypeCurse,
			Rarity:      RaritySpecial,
			Cost:        CostUnplayable,
			CostPlus:    CostUnplayable,
			Desc:        "Unplayable. Cannot be removed from your deck.",
			DescPlus:    "Unplayable. Cannot be removed from your deck.",
			Unplayable:  true,
			Unremovable: true,
		},
		Effect: ResolveCardEffect("Curse of the Bell"),
	}
}

func MakeNecronomicurse() *Card {
	return &Card{
		CardData: CardData{
			Name:        "Necronomicurse",
			Type:        TypeCurse,
			Rarity:      RaritySpecial,
			Cost:        CostUnplayable,
			CostPlus:    CostUnplayable,
			Desc:        "Unplayable. There is no escape from this Curse.",
			DescPlus:    "Unplayable. There is no escape from this Curse.",
			Unplayable:  true,
			Unremovable: true,
		},
		Effect: ResolveCardEffect("Necronomicurse"),
	}
}

func MakePride() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Pride",
			Type:       TypeCurse,
			Rarity:     RaritySpecial,
			Cost:       1,
			CostPlus:   1,
			Desc:       "Innate. At the end of your turn, put a copy of this card on top of your draw pile. Exhaust.",
			DescPlus:   "Innate. At the end of your turn, put a copy of this card on top of your draw pile. Exhaust.",
			Exhaust:    true,
			Innate:     true,
			InnatePlus: true,
		},
		Effect: ResolveCardEffect("Pride"),
	}
}
