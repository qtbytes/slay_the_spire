package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// NewFatGremlin creates a Fat Gremlin enemy with seeded random HP (13–17).
//
// Action pattern: always Smash — deals 4 damage and applies 1 Weak.
func NewFatGremlin(rng *core.Rng) *Enemy {
	hp := uint(13 + rng.Intn(5)) // 13–17
	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Fat Gremlin",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		selectNext: func(_ *core.Rng, _ int) int { return 0 },
		actions: []EnemyAction{
			{
				Name:   "Smash",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 4)
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 1)
					fmt.Printf("  %v applies 1 Weak.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 4)
				},
			},
		},
	}
}

// NewSneakyGremlin creates a Sneaky Gremlin enemy with seeded random HP (10–14).
//
// Action pattern: always Puncture — deals 9 damage.
func NewSneakyGremlin(rng *core.Rng) *Enemy {
	hp := uint(10 + rng.Intn(5)) // 10–14
	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Sneaky Gremlin",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		selectNext: func(_ *core.Rng, _ int) int { return 0 },
		actions: []EnemyAction{
			{
				Name:   "Puncture",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 9)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 9)
				},
			},
		},
	}
}

// NewMadGremlin creates a Mad Gremlin enemy with seeded random HP (20–24).
//
// Action pattern: always Scratch — deals 4 damage.
// Innate: Angry — gains 1 Strength each time this enemy takes HP damage.
func NewMadGremlin(rng *core.Rng) *Enemy {
	hp := uint(20 + rng.Intn(5)) // 20–24
	e := &Enemy{
		Combatant: core.Combatant{
			Name:   "Mad Gremlin",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		selectNext: func(_ *core.Rng, _ int) int { return 0 },
		actions: []EnemyAction{
			{
				Name:   "Scratch",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 4)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 4)
				},
			},
		},
		InnateDesc: "Angry (gains 1 Strength when attacked)",
	}
	// Innate: Angry — gain 1 Strength each time an attack takes HP off this
	// enemy. Only attacks count: potions, powers, and reflected damage do not
	// anger it, which is why this is OnLoseHPFromAttack and not OnLoseHP.
	e.OnLoseHPFromAttack = func(hpLost int) {
		if hpLost > 0 {
			e.Strength++
			fmt.Printf("  %v gets angry and gains 1 Strength! (Strength: %d)\n", e.Name, e.Strength)
		}
	}
	return e
}

// NewGremlinWizard creates a Gremlin Wizard enemy with seeded random HP (21–25).
//
// Action pattern:
//   - First cycle : Charging × 2 → Ultimate Blast
//   - Subsequent  : Charging × 3 → Ultimate Blast; repeats forever
func NewGremlinWizard(rng *core.Rng) *Enemy {
	hp := uint(21 + rng.Intn(5)) // 21–25

	chargesSinceBlast, firstCycle := 0, true

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Gremlin Wizard",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		selectNext: func(_ *core.Rng, current int) int {
			if current == 1 { // just blasted
				firstCycle = false
				chargesSinceBlast = 0
				return 0
			}
			// current == 0 (charging)
			chargesSinceBlast++
			limit := 2
			if !firstCycle {
				limit = 3
			}
			if chargesSinceBlast >= limit {
				return 1
			}
			return 0
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Charging",
				Intent: IntentUnknown,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v is charging...\n", e.Name)
				},
			},
			{
				// index 1
				Name:   "Ultimate Blast",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 25)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 25)
				},
			},
		},
	}
}

// NewShieldGremlin creates a Shield Gremlin enemy with seeded random HP (12–15).
//
// Action pattern:
//   - Protect: give 7 Block to a random alive ally; if none alive, give self 7 Block
//   - Shield Bash: deals 6 damage (used when no allies are alive)
func NewShieldGremlin(rng *core.Rng) *Enemy {
	hp := uint(12 + rng.Intn(4)) // 12–15

	sg := &Enemy{
		Combatant: core.Combatant{
			Name:   "Shield Gremlin",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Protect",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					var targets []*Enemy
					if e.Allies != nil {
						for _, a := range *e.Allies {
							if a != e && a.HP > 0 {
								targets = append(targets, a)
							}
						}
					}
					if len(targets) > 0 {
						t := targets[rng.Intn(len(targets))]
						t.Block += 7
						fmt.Printf("  %v shields %v for 7 Block.\n", e.Name, t.Name)
					} else {
						e.Block += 7
						fmt.Printf("  %v fortifies itself for 7 Block.\n", e.Name)
					}
				},
			},
			{
				// index 1
				Name:   "Shield Bash",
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

	sg.selectNext = func(_ *core.Rng, _ int) int {
		if sg.Allies != nil {
			for _, a := range *sg.Allies {
				if a != sg && a.HP > 0 {
					return 0 // Protect
				}
			}
		}
		return 1 // Shield Bash
	}

	return sg
}

// NewGremlinGang creates a group of 4 gremlins picked randomly from a pool of 8.
//
// Pool: FatGremlin×2, SneakyGremlin×2, MadGremlin×2, ShieldGremlin×1, GremlinWizard×1.
// The pool is shuffled and the first 4 are returned.
func NewGremlinGang(rng *core.Rng) []*Enemy {
	pool := []*Enemy{
		NewFatGremlin(rng), NewFatGremlin(rng),
		NewSneakyGremlin(rng), NewSneakyGremlin(rng),
		NewMadGremlin(rng), NewMadGremlin(rng),
		NewShieldGremlin(rng),
		NewGremlinWizard(rng),
	}
	core.Shuffle(rng, pool)
	return pool[:4]
}
