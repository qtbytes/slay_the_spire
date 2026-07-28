package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The City's elites (Act 2): the Slavers' Taskmaster, the Gremlin Leader, and
// the Book of Stabbing. Ascension 0 numbers, from data/act2.md and the wiki.

// NewTaskmaster creates a Taskmaster (54–59 HP), the whip hand of the Slavers
// encounter. Every turn is Scouring Whip: damage plus a Wound in the discard.
func NewTaskmaster(rng *core.Rng) *Enemy {
	hp := uint(54 + rng.Intn(6)) // 54–59

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Taskmaster",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		selectNext: func(_ *core.Rng, _ int) int { return 0 },
		actions: []EnemyAction{
			{
				Name:   "Scouring Whip",
				Intent: IntentAttackDefend,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 7)
					target.DiscardPile = append(target.DiscardPile, core.MakeWound())
					fmt.Printf("  %v lashes out: 1 Wound into your discard.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 7)
				},
			},
		},
	}
}

// NewGremlinLeader creates a Gremlin Leader (140–147 HP). It fights behind
// gremlins: rallying more when they run out, encouraging the ones it has, and
// stabbing when it would rather not do either.
//
// Move odds follow how many gremlins are still standing:
//   - none : Rally 75 % / Stab 25 %
//   - one  : Rally 50-62 % with Encourage or Stab filling the rest
//   - two+ : Encourage 66 % / Stab 34 %
//
// It never repeats a move, and never fields more than three gremlins.
func NewGremlinLeader(rng *core.Rng) *Enemy {
	const (
		idxEncourage = iota
		idxStab
		idxRally
	)
	const maxGremlins = 3

	hp := uint(140 + rng.Intn(8)) // 140–147

	// The construction RNG is captured so Rally can roll up its reinforcements
	// mid-combat, where actions have no rng of their own.
	summonRng := rng

	gl := &Enemy{
		Combatant: core.Combatant{
			Name:   "Gremlin Leader",
			HP:     hp,
			MAX_HP: hp,
		},
		InnateDesc: "Rallies more gremlins to its side",
		currentIdx: idxStab,
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Encourage",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					for _, ally := range livingAllies(e) {
						ally.ApplyBuff(&ally.Combatant, core.BuffStrength, 3)
						if ally != e {
							ally.GainBlock(6)
						}
					}
					fmt.Printf("  %v barks orders: every gremlin gains 3 Strength and 6 Block.\n", e.Name)
				},
			},
			{
				// index 1
				Name:   "Stab",
				Intent: IntentAttack,
				Hits:   3,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 3 {
						e.DealDamage(&target.Combatant, 6)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 6)
				},
			},
			{
				// index 2
				Name:   "Rally!",
				Intent: IntentUnknown,
				Effect: func(e *Enemy, _ *core.Role) {
					room := maxGremlins - len(minionsOf(e))
					summoned := 0
					for range min(2, max(0, room)) {
						e.Summon(randomSmallGremlin(summonRng))
						summoned++
					}
					if summoned == 0 {
						fmt.Printf("  %v calls out, but no gremlin answers.\n", e.Name)
						return
					}
					fmt.Printf("  %v rallies %d more gremlin(s) to the fight!\n", e.Name, summoned)
				},
			},
		},
	}
	gl.selectNext = func(rng *core.Rng, current int) int {
		var w []int
		switch len(minionsOf(gl)) {
		case 0:
			w = []int{0, 25, 75} // [Encourage, Stab, Rally]
		case 1:
			if current == idxEncourage {
				w = []int{0, 50, 50}
			} else {
				w = []int{375, 0, 625} // 37.5 % Encourage / 62.5 % Rally
			}
		default:
			w = []int{66, 34, 0}
		}
		// Never the same move twice running.
		if current >= 0 && current < len(w) {
			w[current] = 0
		}
		return core.WeightedIndex(rng, w)
	}
	return gl
}

// NewGremlinLeaderEncounter builds the Gremlin Leader elite: the leader plus the
// two gremlins it starts the fight with.
func NewGremlinLeaderEncounter(rng *core.Rng) []*Enemy {
	return []*Enemy{
		randomSmallGremlin(rng),
		randomSmallGremlin(rng),
		NewGremlinLeader(rng),
	}
}

// randomSmallGremlin rolls one of the five small gremlins, the pool the leader
// both starts with and rallies from.
func randomSmallGremlin(rng *core.Rng) *Enemy {
	switch rng.Intn(5) {
	case 0:
		return NewFatGremlin(rng)
	case 1:
		return NewSneakyGremlin(rng)
	case 2:
		return NewMadGremlin(rng)
	case 3:
		return NewShieldGremlin(rng)
	default:
		return NewGremlinWizard(rng)
	}
}

// minionsOf returns the leader's living gremlins — every ally but itself.
func minionsOf(e *Enemy) []*Enemy {
	out := make([]*Enemy, 0, 3)
	for _, ally := range livingAllies(e) {
		if ally != e {
			out = append(out, ally)
		}
	}
	return out
}

// NewBookOfStabbing creates a Book of Stabbing (160–163 HP). Painful Stabs puts
// a Wound in the discard for every stab that lands, and Multi Stab grows by one
// hit each time it is used.
func NewBookOfStabbing(rng *core.Rng) *Enemy {
	const (
		idxMultiStab = iota
		idxBigStab
	)

	hp := uint(160 + rng.Intn(4)) // 160–163
	prevIdx, streak := -1, 0
	multiStabUses := 0

	bs := &Enemy{
		Combatant: core.Combatant{
			Name:   "Book of Stabbing",
			HP:     hp,
			MAX_HP: hp,
		},
		InnateDesc: "Painful Stabs (each hit adds a Wound to your discard)",
		currentIdx: idxMultiStab,
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{85, 15} // [Multi Stab, Big Stab]
			if prevIdx == idxMultiStab && streak >= 2 {
				w[idxMultiStab] = 0
			}
			if prevIdx == idxBigStab {
				w[idxBigStab] = 0
			}
			return core.WeightedIndex(rng, w)
		},
	}
	// Painful Stabs: one Wound per hit that lands, whoever the stab came from.
	stab := func(e *Enemy, target *core.Role, damage int) {
		e.DealDamage(&target.Combatant, uint(damage))
		target.DiscardPile = append(target.DiscardPile, core.MakeWound())
	}
	bs.actions = []EnemyAction{
		{
			// index 0 — hits grow with every use: 2, then 3, then 4…
			Name:   "Multi Stab",
			Intent: IntentAttack,
			Hits:   2,
			Effect: func(e *Enemy, target *core.Role) {
				hits := multiStabUses + 2
				multiStabUses++
				e.BeginAttackSequence()
				for range hits {
					stab(e, target, 6)
				}
				e.EndAttackSequence()
				fmt.Printf("  %v stabs %d times: %d Wound(s) into your discard.\n", e.Name, hits, hits)
			},
			Damage: func(e *Enemy, target *core.Role) int {
				return e.CalcDamage(&target.Combatant, 6)
			},
		},
		{
			// index 1
			Name:   "Big Stab",
			Intent: IntentAttack,
			Effect: func(e *Enemy, target *core.Role) {
				stab(e, target, 21)
				fmt.Printf("  %v drives the blade home: 1 Wound into your discard.\n", e.Name)
			},
			Damage: func(e *Enemy, target *core.Role) int {
				return e.CalcDamage(&target.Combatant, 21)
			},
		},
	}
	bs.AddPower(core.PowerPainfulStabs, 1)

	// Multi Stab's hit count is part of the intent, so it has to track the uses.
	bs.Refresh = func(e *Enemy) {
		e.actions[idxMultiStab].Hits = multiStabUses + 2
	}
	return bs
}

// NewSlaversEncounter builds the Slavers elite: Blue Slaver, Taskmaster, Red
// Slaver, in that order (data/act2.md).
func NewSlaversEncounter(rng *core.Rng) []*Enemy {
	return []*Enemy{
		NewBlueSlaver(rng),
		NewTaskmaster(rng),
		NewRedSlaver(rng),
	}
}
