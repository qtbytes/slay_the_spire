package main

type Ironclad struct {
	Role
}

func NewIronclad(catalog *CardCatalog) *Ironclad {
	ic := &Ironclad{
		Role: Role{
			id:     1,
			name:   "Ironclad",
			HP:     80,
			MAX_HP: 80,
		},
	}

	// Reward pool: Ironclad cards only — Colorless are not offered as combat rewards.
	ic.pool = NewCardPool(catalog.Ironclad)

	// Starting deck: data from catalog, logic from effect vars.
	strike, _ := FindCard(catalog.Ironclad, "Strike")
	defend, _ := FindCard(catalog.Ironclad, "Defend")
	bash, _ := FindCard(catalog.Ironclad, "Bash")

	for range 5 {
		ic.AddCard(NewCard(strike, StrikeEffect))
	}
	for range 4 {
		ic.AddCard(NewCard(defend, DefendEffect))
	}
	ic.AddCard(NewCard(bash, BashEffect))

	return ic
}
