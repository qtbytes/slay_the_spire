package core

func init() {
	registerNoOpCards("Slimed", "Dazed", "Wound", "Burn", "Void")
}

func MakeSlimed() *Card {
	return &Card{
		CardData: CardData{
			Name:        "Slimed",
			Type:        TypeStatus,
			Rarity:      RarityCommon,
			Cost:        1,
			CostPlus:    1,
			Desc:        "Exhaust.",
			DescPlus:    "Exhaust.",
			Exhaust:     true,
			ExhaustPlus: true,
		},
		Effect: ResolveCardEffect("Slimed"),
	}
}

func MakeDazed() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Dazed",
			Type:       TypeStatus,
			Rarity:     RarityCommon,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Unplayable. Ethereal.",
			DescPlus:   "Unplayable. Ethereal.",
			Unplayable: true,
			Ethereal:   true,
		},
		Effect: ResolveCardEffect("Dazed"),
	}
}

func MakeWound() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Wound",
			Type:       TypeStatus,
			Rarity:     RarityCommon,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Unplayable.",
			DescPlus:   "Unplayable.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Wound"),
	}
}

// MakeVoid builds the Void status: it cannot be played, it evaporates at the
// end of the turn, and drawing it costs a point of Energy. The driver spends
// the Energy as the card is drawn (see Game.drawCards) — nothing about a card
// sitting in hand can do it.
func MakeVoid() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Void",
			Type:       TypeStatus,
			Rarity:     RarityCommon,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Unplayable. Ethereal. Whenever this card is drawn, lose 1 Energy.",
			DescPlus:   "Unplayable. Ethereal. Whenever this card is drawn, lose 1 Energy.",
			Unplayable: true,
			Ethereal:   true,
		},
		Effect: ResolveCardEffect("Void"),
	}
}

func MakeBurn() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Burn",
			Type:       TypeStatus,
			Rarity:     RarityCommon,
			Cost:       CostUnplayable,
			CostPlus:   CostUnplayable,
			Desc:       "Unplayable. At the end of your turn, take 2 damage.",
			DescPlus:   "Unplayable. At the end of your turn, take 4 damage.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Burn"),
	}
}
