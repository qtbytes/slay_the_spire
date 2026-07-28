package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

func applyCurlUp(e *Enemy, rng *core.Rng) {
	curlUp := uint(3 + rng.Intn(5)) // 3–7
	triggered := false
	e.InnateDesc = fmt.Sprintf("Curl Up %d", curlUp)
	e.OnAttackSequenceLoseHP = func(amount int) {
		if amount <= 0 || triggered || e.HP == 0 {
			return
		}
		triggered = true
		e.GainBlock(curlUp)
		e.InnateDesc = ""
		fmt.Printf("  %v curls up and gains %d Block.\n", e.Name, curlUp)
	}
}

// NewRedLouse creates a Red Louse with seeded random HP (10–15) and
// a per-instance bite damage (5–7).
//
// Action pattern:
//   - idx 0: Grow — gains 3 Strength                (25 %)
//   - idx 1: Bite — deals biteDmg damage             (75 %)
//
// Neither action can be used 3 times in a row. Starts with Bite.
func NewRedLouse(rng *core.Rng) *Enemy {
	hp := uint(10 + rng.Intn(6)) // 10–15
	biteDmg := 5 + rng.Intn(3)   // 5–7, fixed at construction

	prevIdx, streak := -1, 0

	e := &Enemy{
		Combatant: core.Combatant{
			Name:   "Red Louse",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 1, // always opens with Bite
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{25, 75} // [Grow, Bite]
			// Neither can be used 3 times in a row.
			if prevIdx == 0 && streak >= 2 {
				w[0] = 0
			}
			if prevIdx == 1 && streak >= 2 {
				w[1] = 0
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
					fmt.Printf("  %v grows: gains 3 Strength. (Strength: %d)\n", e.Name, e.Strength)
				},
			},
			{
				// index 1
				Name:   "Bite",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, uint(biteDmg))
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, biteDmg)
				},
			},
		},
	}
	applyCurlUp(e, rng)
	return e
}

// NewGreenLouse creates a Green Louse with seeded random HP (11–17) and
// a per-instance bite damage (5–7).
//
// Action pattern:
//   - idx 0: Spit Web — applies 2 Weak to target    (25 %)
//   - idx 1: Bite     — deals biteDmg damage         (75 %)
//
// Neither action can be used 3 times in a row. Starts with Bite.
func NewGreenLouse(rng *core.Rng) *Enemy {
	hp := uint(11 + rng.Intn(7)) // 11–17
	biteDmg := 5 + rng.Intn(3)   // 5–7, fixed at construction

	prevIdx, streak := -1, 0

	e := &Enemy{
		Combatant: core.Combatant{
			Name:   "Green Louse",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 1, // always opens with Bite
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{25, 75} // [Spit Web, Bite]
			// Neither can be used 3 times in a row.
			if prevIdx == 0 && streak >= 2 {
				w[0] = 0
			}
			if prevIdx == 1 && streak >= 2 {
				w[1] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Spit Web",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 2)
					fmt.Printf("  %v spits web at %v: applies 2 Weak.\n", e.Name, target.Name)
				},
			},
			{
				// index 1
				Name:   "Bite",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, uint(biteDmg))
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, biteDmg)
				},
			},
		},
	}
	applyCurlUp(e, rng)
	return e
}

// NewRedOrGreenLouse returns either a Red Louse or a Green Louse with equal
// probability (50/50), using the provided rng for both the choice and the
// enemy's own seeded construction.
func NewRedOrGreenLouse(rng *core.Rng) *Enemy {
	if rng.Intn(2) == 0 {
		return NewRedLouse(rng)
	}
	return NewGreenLouse(rng)
}
