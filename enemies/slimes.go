package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/core"
)

// NewSpikeSlimeS creates a small Spike Slime with seeded random HP (10–14).
//
// Action pattern:
//   - idx 0: Tackle — deals 5 damage (always)
func NewSpikeSlimeS(rng *core.Rng) *Enemy {
	hp := uint(10 + rng.Intn(5)) // 10–14
	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Spike Slime (S)",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		selectNext: func(_ *core.Rng, _ int) int { return 0 },
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 5)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 5)
				},
			},
		},
	}
}

// NewAcidSlimeS creates a small Acid Slime with seeded random HP (8–12).
//
// Action pattern (strictly alternates):
//   - idx 0: Tackle — deals 3 damage
//   - idx 1: Lick   — applies 1 Weak to target
//
// Starting action is chosen randomly (50/50).
func NewAcidSlimeS(rng *core.Rng) *Enemy {
	hp := uint(8 + rng.Intn(5)) // 8–12
	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Acid Slime (S)",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: rng.Intn(2),
		selectNext: func(_ *core.Rng, current int) int { return 1 - current },
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 3)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 3)
				},
			},
			{
				// index 1
				Name:   "Lick",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 1)
					fmt.Printf("  %v licks %v: applies 1 Weak.\n", e.Name, target.Name)
				},
			},
		},
	}
}

// NewSpikeSlimeM creates a medium Spike Slime with seeded random HP (28–32).
//
// Action pattern:
//   - idx 0: Flame Tackle — deals 8 damage, adds 1 Slimed to discard (30 %)
//   - idx 1: Lick         — applies 1 Frail to target                 (70 %)
//
// Neither action can be used 3 times in a row.
func NewSpikeSlimeM(rng *core.Rng) *Enemy {
	hp := uint(28 + rng.Intn(5)) // 28–32

	prevIdx, streak := -1, 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Spike Slime (M)",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{30, 70} // [Flame Tackle, Lick]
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
				Name:   "Flame Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 8)
					target.DiscardPile = append(target.DiscardPile, core.MakeSlimed())
					fmt.Printf("  %v adds 1 Slimed to your discard.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 8)
				},
			},
			{
				// index 1
				Name:   "Lick",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffFrail, 1)
					fmt.Printf("  %v licks %v: applies 1 Frail.\n", e.Name, target.Name)
				},
			},
		},
	}
}

// NewAcidSlimeM creates a medium Acid Slime with seeded random HP (28–32).
//
// Action pattern:
//   - idx 0: Corrosive Spit — deals 7 damage, adds 1 Slimed to discard (30 %)
//   - idx 1: Tackle         — deals 10 damage                           (40 %)
//   - idx 2: Lick           — applies 1 Weak to target                  (30 %)
//
// Tackle cannot be used twice in a row.
// Corrosive Spit and Lick cannot be used 3 times in a row.
func NewAcidSlimeM(rng *core.Rng) *Enemy {
	hp := uint(28 + rng.Intn(5)) // 28–32

	prevIdx, streak := -1, 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Acid Slime (M)",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{30, 40, 30} // [Corrosive Spit, Tackle, Lick]
			// Tackle: no 2 in a row.
			if prevIdx == 1 && streak >= 1 {
				w[1] = 0
			}
			// Corrosive Spit and Lick: no 3 in a row.
			if prevIdx == 0 && streak >= 2 {
				w[0] = 0
			}
			if prevIdx == 2 && streak >= 2 {
				w[2] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Corrosive Spit",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 7)
					target.DiscardPile = append(target.DiscardPile, core.MakeSlimed())
					fmt.Printf("  %v adds 1 Slimed to your discard.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 7)
				},
			},
			{
				// index 1
				Name:   "Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 2
				Name:   "Lick",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 1)
					fmt.Printf("  %v licks %v: applies 1 Weak.\n", e.Name, target.Name)
				},
			},
		},
	}
}

// NewSpikeSlimeL creates a large Spike Slime with seeded random HP (64–70).
//
// Action pattern:
//   - idx 0: Flame Tackle — deals 16 damage, adds 2 Slimed to discard (30 %)
//   - idx 1: Lick         — applies 2 Frail to target                  (70 %)
//
// Neither action can be used 3 times in a row.
// Splits into two Spike Slimes (M) at 50 % HP.
func NewSpikeSlimeL(rng *core.Rng) *Enemy {
	hp := uint(64 + rng.Intn(7)) // 64–70

	prevIdx, streak := -1, 0

	sl := &Enemy{
		Combatant: core.Combatant{
			Name:   "Spike Slime (L)",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		SplitHP:    hp / 2,
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{30, 70} // [Flame Tackle, Lick]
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
				Name:   "Flame Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 16)
					target.DiscardPile = append(target.DiscardPile, core.MakeSlimed(), core.MakeSlimed())
					fmt.Printf("  %v adds 2 Slimed to your discard.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 16)
				},
			},
			{
				// index 1
				Name:   "Lick",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffFrail, 2)
					fmt.Printf("  %v licks %v: applies 2 Frail.\n", e.Name, target.Name)
				},
			},
		},
	}
	sl.OnSplit = func(e *Enemy, rng *core.Rng) []*Enemy {
		fmt.Printf("  %v splits into two Spike Slimes (M)!\n", e.Name)
		left := NewSpikeSlimeM(rng)
		right := NewSpikeSlimeM(rng)
		left.HP, left.MAX_HP = e.HP, e.HP
		right.HP, right.MAX_HP = e.HP, e.HP
		left.SkipTurn = true
		right.SkipTurn = true
		return []*Enemy{left, right}
	}
	return sl
}

// NewAcidSlimeL creates a large Acid Slime with seeded random HP (65–69).
//
// Action pattern:
//   - idx 0: Corrosive Spit — deals 11 damage, adds 2 Slimed to discard (30 %)
//   - idx 1: Tackle         — deals 16 damage                            (40 %)
//   - idx 2: Lick           — applies 2 Weak to target                   (30 %)
//
// Tackle cannot be used twice in a row.
// Corrosive Spit and Lick cannot be used 3 times in a row.
// Splits into two Acid Slimes (M) at 50 % HP.
func NewAcidSlimeL(rng *core.Rng) *Enemy {
	hp := uint(65 + rng.Intn(5)) // 65–69

	prevIdx, streak := -1, 0

	al := &Enemy{
		Combatant: core.Combatant{
			Name:   "Acid Slime (L)",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		SplitHP:    hp / 2,
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{30, 40, 30} // [Corrosive Spit, Tackle, Lick]
			// Tackle: no 2 in a row.
			if prevIdx == 1 && streak >= 1 {
				w[1] = 0
			}
			// Corrosive Spit and Lick: no 3 in a row.
			if prevIdx == 0 && streak >= 2 {
				w[0] = 0
			}
			if prevIdx == 2 && streak >= 2 {
				w[2] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Corrosive Spit",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 11)
					target.DiscardPile = append(target.DiscardPile, core.MakeSlimed(), core.MakeSlimed())
					fmt.Printf("  %v adds 2 Slimed to your discard.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 11)
				},
			},
			{
				// index 1
				Name:   "Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 16)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 16)
				},
			},
			{
				// index 2
				Name:   "Lick",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 2)
					fmt.Printf("  %v licks %v: applies 2 Weak.\n", e.Name, target.Name)
				},
			},
		},
	}
	al.OnSplit = func(e *Enemy, rng *core.Rng) []*Enemy {
		fmt.Printf("  %v splits into two Acid Slimes (M)!\n", e.Name)
		left := NewAcidSlimeM(rng)
		right := NewAcidSlimeM(rng)
		left.HP, left.MAX_HP = e.HP, e.HP
		right.HP, right.MAX_HP = e.HP, e.HP
		left.SkipTurn = true
		right.SkipTurn = true
		return []*Enemy{left, right}
	}
	return al
}
