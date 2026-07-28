package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Action indices — kept as constants so the weights slice order is explicit.
const (
	jawChompIdx  = 0
	jawThrashIdx = 1
	jawBellowIdx = 2
)

// NewJawWorm creates a Jaw Worm enemy with seeded random HP (40–44).
//
// Action pattern:
//   - Turn 1 : always Chomp
//   - Turn 2+: weighted random — 45 % Bellow, 30 % Thrash, 25 % Chomp
//     Constraints: Chomp and Bellow cannot be used twice in a row;
//     Thrash cannot be used three times in a row.
func NewJawWorm(rng *core.Rng) *Enemy {
	hp := uint(40 + rng.Intn(5)) // 40–44

	prevIdx, streak := -1, 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Jaw Worm",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: jawChompIdx, // always opens with Chomp
		selectNext: func(rng *core.Rng, current int) int {
			// Update consecutive-use tracking.
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}

			w := []int{25, 30, 45} // [Chomp, Thrash, Bellow]
			// Chomp / Bellow: no 2 in a row.
			if prevIdx == jawChompIdx && streak >= 1 {
				w[jawChompIdx] = 0
			}
			if prevIdx == jawBellowIdx && streak >= 1 {
				w[jawBellowIdx] = 0
			}
			// Thrash: no 3 in a row.
			if prevIdx == jawThrashIdx && streak >= 2 {
				w[jawThrashIdx] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Chomp",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 11)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 11)
				},
			},
			{
				// index 1
				Name:   "Thrash",
				Intent: IntentAttackDefend,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 7)
					e.GainBlock(5)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 7)
				},
			},
			{
				// index 2
				Name:   "Bellow",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ApplyBuff(&e.Combatant, core.BuffStrength, 3)
					e.GainBlock(6)
					fmt.Printf("  %v bellows: gains 3 Strength and 6 Block. (Strength: %d, Block: %d)\n",
						e.Name, e.Strength, e.Block)
				},
			},
		},
	}
}
