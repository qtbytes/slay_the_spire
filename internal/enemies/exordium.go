package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The Exordium's ordinary residents (Act 1). Numbers are Ascension 0, from
// data/act1.md and the wiki's per-enemy pages.
//
// They are the plainest fighters in the game: fixed sequences and weighted
// rolls, with Curl Up (the lice) and the slimes' split the only traits that
// need anything from the engine. Several of them climb into the City too — the
// Cultist, the Fungi Beast, the Looter and both Slavers all show up in Act 2's
// pools, which is why they live here rather than in city.go.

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
				Intent: IntentAttackDebuff,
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
				Intent: IntentAttackDebuff,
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
				Intent: IntentAttackDebuff,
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
				Intent: IntentAttackDebuff,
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
		return []*Enemy{left, right}
	}
	return al
}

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
				Intent: IntentDefend,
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
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffEntangle, 1)
					fmt.Printf("  %v entangles you! You cannot play Attack cards this combat.\n", e.Name)
				},
			},
		},
	}
}

// NewLooter creates a Looter enemy with seeded random HP (44–48).
//
// Action sequence:
//   - Turn 1 : Mug  (idx 1)
//   - Turn 2 : Mug  (idx 1)
//   - Turn 3 : 50 % Lunge (idx 0) or Smoke Bomb (idx 2)
//   - Turn 4 : Smoke Bomb after Lunge; Escape after Smoke Bomb
//   - Turn 5+: Escape (idx 3) — sets HP to 0 so the enemy is removed
func NewLooter(rng *core.Rng) *Enemy {
	hp := uint(44 + rng.Intn(5)) // 44–48

	step := 0
	looter := &Enemy{
		Combatant: core.Combatant{
			Name:   "Looter",
			HP:     hp,
			MAX_HP: hp,
		},
		InnateDesc: "Thievery 15 (steals 15 gold per hit)",
		currentIdx: 1, // always opens with Mug
		selectNext: func(rng *core.Rng, current int) int {
			step++
			switch step {
			case 1:
				return 1 // second Mug
			case 2:
				// 50 % Lunge, 50 % go straight to Smoke Bomb
				if rng.Intn(2) == 0 {
					return 0 // Lunge
				}
				return 2 // Smoke Bomb
			case 3:
				if current == 0 {
					return 2 // after Lunge → Smoke Bomb
				}
				return 3 // after Smoke Bomb → Escape
			default:
				return 3 // stuck at Escape (combat ends when e.HP == 0)
			}
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Lunge",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 12)
					if target.OnGoldStolen != nil {
						target.OnGoldStolen(15)
						e.GoldStolen += 15
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 12)
				},
			},
			{
				// index 1
				Name:   "Mug",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
					if target.OnGoldStolen != nil {
						target.OnGoldStolen(15)
						e.GoldStolen += 15
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 2
				Name:   "Smoke Bomb",
				Intent: IntentDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					e.GainBlock(6)
					fmt.Printf("  %v prepares to flee!\n", e.Name)
				},
			},
			{
				// index 3
				Name:   "Escape",
				Intent: IntentEscape,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v escapes into the darkness!\n", e.Name)
					e.GoldStolen = 0
					e.InnateDesc = "Escaped"
					e.HP = 0
				},
			},
		},
	}
	return looter
}
