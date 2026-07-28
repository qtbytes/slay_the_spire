package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// NewGremlinNob creates a Gremlin Nob elite enemy with seeded random HP (82–86).
//
// Action pattern:
//   - Turn 1 : always Bellow — gains 2 Strength
//   - Turn 2+: 33% Skull Bash / 67% Rush; Rush cannot be used 3 times in a row;
//     Bellow is never used again after the opening turn.
func NewGremlinNob(rng *core.Rng) *Enemy {
	hp := uint(82 + rng.Intn(5)) // 82–86

	prevIdx, streak := -1, 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Gremlin Nob",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 2, // always opens with Bellow
		InnateDesc: "",
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}

			w := []int{33, 67, 0} // [SkullBash, Rush, Bellow=never again]
			// Rush: no 3 in a row
			if prevIdx == 1 && streak >= 2 {
				w[1] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Skull Bash",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 6)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 2)
					fmt.Printf("  %v applies 2 Vulnerable to %v.\n", e.Name, target.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 6)
				},
			},
			{
				// index 1
				Name:   "Rush",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 14)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 14)
				},
			},
			{
				// index 2
				Name:   "Bellow",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					// Set up Anger 2: gain 2 Strength whenever player plays a Skill.
					e.OnPlayerCardPlayed = func(e *Enemy, _ *core.Role, ct core.CardType) {
						if ct == core.TypeSkill {
							e.Strength += 2
							fmt.Printf("  %v enrages at your Skill! (Strength: %d)\n", e.Name, e.Strength)
						}
					}
					fmt.Printf("  %v bellows! Gains Anger 2 (gains 2 Strength per Skill card played).\n", e.Name)
				},
			},
		},
	}
}
