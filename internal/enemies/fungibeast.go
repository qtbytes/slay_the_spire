package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// NewFungiBeast creates a Fungi Beast enemy with seeded random HP (22–28).
//
// Action pattern:
//   - Grow (idx 0): gain 3 Strength; cannot be used twice in a row
//   - Bite (idx 1): deal 6 damage;  cannot be used 3 times in a row
//   - Starts on a random action; 40 % Grow / 60 % Bite each turn.
//
// Innate: Spore Cloud — applies 2 Vulnerable to the player on death.
func NewFungiBeast(rng *core.Rng) *Enemy {
	hp := uint(22 + rng.Intn(7)) // 22–28

	prevIdx, streak := -1, 0

	e := &Enemy{
		Combatant: core.Combatant{
			Name:   "Fungi Beast",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: rng.Intn(2), // random first move
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}

			w := []int{40, 60} // [Grow, Bite]
			if prevIdx == 0 && streak >= 1 {
				w[0] = 0 // Grow: no 2 in a row
			}
			if prevIdx == 1 && streak >= 2 {
				w[1] = 0 // Bite: no 3 in a row
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Grow",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ApplyBuff(&e.Combatant, core.BuffStrength, 3)
					fmt.Printf("  %v grows stronger! (Strength: %d)\n", e.Name, e.Strength)
				},
			},
			{
				// index 1
				Name:   "Bite",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 6)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 6)
				},
			},
		},
		InnateDesc: "Spore Cloud (Vulnerable 2 on death)",
	}
	// Innate: Spore Cloud — apply 2 Vulnerable to the player on death.
	e.OnDeath = func(e *Enemy, player *core.Role) {
		e.ApplyBuff(&player.Combatant, core.BuffVulnerable, 2)
		fmt.Printf("  %v releases Spore Cloud! You gain Vulnerable 2.\n", e.Name)
	}
	return e
}
