package main

import "fmt"

// NewCultist creates a Cultist enemy with seeded random HP (48–54).
//
// Action pattern:
//   - Turn 1 : Incantation — gains 3 Ritual
//   - Turn 2+: Dark Strike  — deals 6 (+Strength) damage (repeats forever)
func NewCultist(rng *Rng) *Enemy {
	hp := uint(48 + rng.Intn(7)) // 48–54
	return &Enemy{
		Role: Role{
			name:   "Cultist",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // always starts with Incantation
		selectNext: func(_ *Rng, current int) int {
			// After Incantation (0), always use Dark Strike (1) forever
			return 1
		},
		actions: []EnemyAction{
			{
				Name:   "Incantation",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *Role) {
					e.Ritual += 3
					fmt.Printf("%v gains 3 Ritual.\n", e.name)
				},
			},
			{
				Name:   "Dark Strike",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *Role) {
					dmg := max(0, 6+e.Strength)
					fmt.Printf("%v deals %d damage.\n", e.name, dmg)
					e.DealDemage(target, uint(dmg))
				},
			},
		},
	}
}
