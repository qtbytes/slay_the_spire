package core

func resolveCurseCardEffect(name string) CardEffect {
	switch name {
	case "Injury", "Writhe", "Doubt", "Regret", "Pain", "Normality":
		return MakeNoOpEffect()
	case "Shame":
		return func(g GameState, r, _ *Role, card *Card) {
			if r == nil {
				return
			}
			r.ApplyBuff(r, BuffFrail, 1)
		}
	case "Decay":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			g.LoseHP(2)
		}
	default:
		return nil
	}
}

func MakeInjury() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Injury",
			Type:       TypeCurse,
			Rarity:     RarityBasic,
			Cost:       -2,
			CostPlus:   -2,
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
			Rarity:     RarityBasic,
			Cost:       -2,
			CostPlus:   -2,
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
			Rarity:     RarityBasic,
			Cost:       -2,
			CostPlus:   -2,
			Desc:       "Innate. Unplayable.",
			DescPlus:   "Innate. Unplayable.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Writhe"),
	}
}

func MakeDecay() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Decay",
			Type:       TypeCurse,
			Rarity:     RarityBasic,
			Cost:       -2,
			CostPlus:   -2,
			Desc:       "Unplayable. At the end of your turn, lose 2 HP.",
			DescPlus:   "Unplayable. At the end of your turn, lose 2 HP.",
			Unplayable: true,
		},
		Effect: ResolveCardEffect("Decay"),
	}
}
