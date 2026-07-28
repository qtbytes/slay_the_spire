package enemies

import (
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The Masked Bandits — Pointy, Romeo and Bear — appear only in the City's
// Masked Bandits event, never in a normal encounter pool. Each has a fixed
// opening move and then alternates, so the fight is fully readable once the
// first round is over.

// NewPointy creates Pointy (30 HP), the simplest of the three: the same
// two-hit jab every turn, forever.
func NewPointy(rng *core.Rng) *Enemy {
	const hp = 30

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Pointy",
			HP:     hp,
			MAX_HP: hp,
		},
		selectNext: func(*core.Rng, int) int { return 0 },
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Pointy Special",
				Intent: IntentAttack,
				Hits:   2,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 2 {
						e.DealDamage(&target.Combatant, 5)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 5)
				},
			},
		},
	}
}

// NewRomeo creates Romeo (35–39 HP). He opens by taunting, then alternates the
// weakening slash with the heavier cross slash.
func NewRomeo(rng *core.Rng) *Enemy {
	hp := uint(35 + rng.Intn(5)) // 35–39

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Romeo",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // always opens with Mock
		selectNext: func(_ *core.Rng, current int) int {
			// Mock → Agonizing Slash → Cross Slash → Agonizing Slash → …
			if current == 1 {
				return 2
			}
			return 1
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Mock",
				Intent: IntentBuff,
				Effect: func(e *Enemy, target *core.Role) {
					// Pure taunt: it costs the player nothing but the turn.
				},
			},
			{
				// index 1
				Name:   "Agonizing Slash",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 2)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 2
				Name:   "Cross Slash",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 15)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 15)
				},
			},
		},
	}
}

// NewBear creates Bear (38–42 HP). It opens with the hug that saps your
// Dexterity, then alternates a blocking lunge with a heavy maul — which is why
// it is the one worth killing first.
func NewBear(rng *core.Rng) *Enemy {
	hp := uint(38 + rng.Intn(5)) // 38–42

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Bear",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // always opens with Bear Hug
		selectNext: func(_ *core.Rng, current int) int {
			// Bear Hug → Lunge → Maul → Lunge → …
			if current == 1 {
				return 2
			}
			return 1
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Bear Hug",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffDexterity, -2)
				},
			},
			{
				// index 1
				Name:   "Lunge",
				Intent: IntentAttackDefend,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 9)
					e.GainBlock(9)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 9)
				},
			},
			{
				// index 2
				Name:   "Maul",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 18)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 18)
				},
			},
		},
	}
}
