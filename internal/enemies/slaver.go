package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// NewBlueSlaver creates a Blue Slaver enemy with seeded random HP (46–50).
//
// Action pattern:
//   - Rake (idx 0): deal 7 damage and apply Weak 1
//   - Stab (idx 1): deal 12 damage
//   - Starts on a random action; 40 % Rake / 60 % Stab each turn.
//   - Neither action can be used 3 times in a row.
func NewBlueSlaver(rng *core.Rng) *Enemy {
	hp := uint(46 + rng.Intn(5)) // 46–50

	prevIdx, streak := -1, 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Blue Slaver",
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

			w := []int{40, 60} // [Rake, Stab]
			if prevIdx == 0 && streak >= 2 {
				w[0] = 0 // no Rake 3 times in a row
			}
			if prevIdx == 1 && streak >= 2 {
				w[1] = 0 // no Stab 3 times in a row
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Rake",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 7)
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 1)
					fmt.Printf("  %v rakes! (Weak 1 applied)\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 7)
				},
			},
			{
				// index 1
				Name:   "Stab",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 12)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 12)
				},
			},
		},
	}
}

// NewRedSlaver creates a Red Slaver enemy with seeded random HP (46–50).
//
// Action pattern:
//   - Stab   (idx 0): deal 13 damage
//   - Scrape (idx 1): deal 8 damage and apply Vulnerable 1
//   - Entangle (idx 2): apply Weak 2
//
// Phase 1 (pre-Entangle): after each turn there is a 25 % chance to use
// Entangle; otherwise cycles Scrape → Scrape → Stab. Always opens with Stab.
//
// Phase 2 (post-Entangle): 45 % Stab / 55 % Scrape; neither can be used
// 3 times in a row. Entangle is never selected again.
func NewRedSlaver(rng *core.Rng) *Enemy {
	hp := uint(46 + rng.Intn(5)) // 46–50

	entangleUsed, cyclePos := false, 0
	prevIdx2, streak2 := -1, 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Red Slaver",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // always starts with Stab
		selectNext: func(rng *core.Rng, current int) int {
			if current == 2 {
				entangleUsed = true
			}

			if !entangleUsed {
				if rng.Intn(4) == 0 {
					return 2 // 25 % Entangle
				}
				// Cycle: cyclePos 0 → Scrape, 1 → Scrape, 2 → Stab then reset
				next := 1 // Scrape
				if cyclePos == 2 {
					next = 0
					cyclePos = 0
				} else {
					cyclePos++
				}
				return next
			}

			// Post-entangle consecutive tracking (ignore Entangle itself)
			if current != 2 {
				if current == prevIdx2 {
					streak2++
				} else {
					streak2 = 1
					prevIdx2 = current
				}
			}

			w := []int{45, 55, 0} // Stab / Scrape / Entangle-never
			if prevIdx2 == 0 && streak2 >= 2 {
				w[0] = 0 // no Stab 3 times in a row
			}
			if prevIdx2 == 1 && streak2 >= 2 {
				w[1] = 0 // no Scrape 3 times in a row
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Stab",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 13)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 13)
				},
			},
			{
				// index 1
				Name:   "Scrape",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 8)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 1)
					fmt.Printf("  %v scrapes! (Vulnerable 1 applied)\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 8)
				},
			},
			{
				// index 2
				Name:   "Entangle",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffEntangle, 1)
					fmt.Printf("  %v entangles you! You cannot play Attack cards this combat.\n", e.Name)
				},
			},
		},
	}
}
