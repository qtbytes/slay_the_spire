package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// NewCultist creates a Cultist enemy with seeded random HP (48–54).
//
// Action pattern:
//   - Turn 1 : Incantation — gains 3 Ritual
//   - Turn 2+: Dark Strike  — deals 6 (+Strength) damage (repeats forever)
func NewCultist(rng *core.Rng) *Enemy {
	hp := uint(48 + rng.Intn(7)) // 48–54
	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Cultist",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // always starts with Incantation
		selectNext: func(_ *core.Rng, current int) int {
			// After Incantation (0), always use Dark Strike (1) forever
			return 1
		},
		actions: []EnemyAction{
			{
				Name:   "Incantation",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ApplyBuff(&e.Combatant, core.BuffRitual, 3)
					fmt.Printf("  %v gains 3 Ritual.\n", e.Name)
				},
			},
			{
				Name:   "Dark Strike",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 6)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 6)
				},
			},
		},
	}
}
