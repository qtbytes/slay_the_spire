package main

import "github.com/qtbytes/slay_the_spire/core"

type Ironclad struct {
	core.Role
}

func NewIronclad(catalog *CardCatalog) *Ironclad {
	ic := &Ironclad{
		Role: core.Role{
			ID:        1,
			Name:      "Ironclad",
			HP:        80,
			MAX_HP:    80,
			MaxEnergy: 3,
			Relics:    []core.Relic{core.NewBurningBlood()},
		},
	}

	// Reward pool: Ironclad cards only — Colorless are not offered as combat rewards.
	ic.Pool = core.NewCardPool(catalog.Ironclad)

	// Starting deck: data from catalog, logic from effect vars.
	strike, _ := core.FindCard(catalog.Ironclad, "Strike")
	defend, _ := core.FindCard(catalog.Ironclad, "Defend")
	bash, _ := core.FindCard(catalog.Ironclad, "Bash")

	for range 5 {
		ic.AddCard(core.NewCard(strike, core.ResolveCardEffect(strike.Name)))
	}
	for range 4 {
		ic.AddCard(core.NewCard(defend, core.ResolveCardEffect(defend.Name)))
	}
	ic.AddCard(core.NewCard(bash, core.ResolveCardEffect(bash.Name)))

	return ic
}
