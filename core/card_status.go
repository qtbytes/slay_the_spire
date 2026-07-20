package core

func init() { RegisterCardEffectResolver(resolveStatusCardEffect) }

func resolveStatusCardEffect(name string) CardEffect {
	switch name {
	case "Slimed", "Daze", "Wound", "Burn":
		return MakeNoOpEffect()
	default:
		return nil
	}
}

func MakeSlimed() *Card {
	return &Card{
		CardData: CardData{
			Name:     "Slimed",
			Type:     TypeStatus,
			Rarity:   RarityBasic,
			Cost:     1,
			CostPlus: 1,
			Desc:     "Exhaust.",
			DescPlus: "Exhaust.",
			Exhaust:  true,
		},
		Effect: ResolveCardEffect("Slimed"),
	}
}

func MakeDaze() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Daze",
			Type:       TypeStatus,
			Rarity:     RarityBasic,
			Cost:       0,
			CostPlus:   0,
			Desc:       "Unplayable. Ethereal.",
			DescPlus:   "Unplayable. Ethereal.",
			Unplayable: true,
			Ethereal:   true,
		},
		Effect: ResolveCardEffect("Daze"),
	}
}

func MakeWound() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Wound",
			Type:       TypeStatus,
			Rarity:     RarityBasic,
			Cost:       0,
			CostPlus:   0,
			Desc:       "Unplayable.",
			DescPlus:   "Unplayable.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Wound"),
	}
}

func MakeBurn() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Burn",
			Type:       TypeStatus,
			Rarity:     RarityBasic,
			Cost:       0,
			CostPlus:   0,
			Desc:       "Unplayable. At the end of your turn, take 2 damage.",
			DescPlus:   "Unplayable. At the end of your turn, take 4 damage.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Burn"),
	}
}
