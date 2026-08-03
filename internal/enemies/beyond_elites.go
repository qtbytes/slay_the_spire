package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The Beyond's three elite encounters (act3.md): the Giant Head, the Nemesis,
// and the Reptomancer with its Daggers. All three punish a slow deck — the
// Giant Head literally, with Slow; the Nemesis by going Intangible on the turns
// you were counting on; the Reptomancer by adding a Dagger whenever you leave
// it a turn to spare.

// giantHeadCountdown is how many turns the Giant Head spends toying with you
// before it starts using It Is Time.
const giantHeadCountdown = 4

// giantHeadRampCap is the most It Is Time's damage climbs to above its base.
const giantHeadRampCap = 30

// NewGiantHead creates the Giant Head (500 HP). For four turns it is nearly
// harmless, and those turns are what its Slow is for: every card played in a
// turn makes attacks land 10 % harder on the Head for the rest of it, which is
// how 500 HP comes down before the countdown is spent. Once it is, It Is Time is
// all the Head does, growing by 5 each time it lands.
func NewGiantHead(rng *core.Rng) *Enemy {
	const (
		idxCount = iota
		idxGlare
		idxItIsTime
	)

	prevIdx, streak := -1, 0
	turn := 0
	ramp := 0

	head := &Enemy{
		Combatant: core.Combatant{
			Name:   "Giant Head",
			HP:     500,
			MAX_HP: 500,
		},
		currentIdx: rng.Intn(2), // Count or Glare, evenly
		selectNext: func(rng *core.Rng, current int) int {
			turn++
			if turn >= giantHeadCountdown {
				return idxItIsTime
			}
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{50, 50, 0} // [Count, Glare, It Is Time]
			if streak >= 2 {
				w[prevIdx] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Count",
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
				Name:   "Glare",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					if e.ApplyBuff(&target.Combatant, core.BuffWeak, 1) {
						fmt.Printf("  %v glares at you. (Weak %d)\n", e.Name, target.PowerAmount(core.PowerWeak))
					}
				},
			},
			{
				// index 2
				Name:   "It Is Time",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, uint(30+ramp))
					if ramp < giantHeadRampCap {
						ramp = min(giantHeadRampCap, ramp+5)
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 30+ramp)
				},
			},
		},
	}
	// Slow is what makes 500 HP killable, and it has to be live before the
	// player's first card rather than after the Head's first turn.
	head.OnCombatStart = func(e *Enemy, player *core.Role) {
		e.ApplyBuff(&e.Combatant, core.BuffSlow, 1)
		fmt.Printf("  %v slows the world down: every card you play lands harder on it this turn.\n", e.Name)
	}
	return head
}

// NewNemesis creates the Nemesis (185 HP). It alternates in and out of
// Intangible, so half the fight is spent waiting for a turn worth spending
// damage on — and Scythe hits for 45 while you wait.
func NewNemesis(rng *core.Rng) *Enemy {
	const (
		idxScorch = iota
		idxTripleAttack
		idxScythe
	)

	prevIdx, streak := -1, 0
	turn := 0

	nemesis := &Enemy{
		Combatant: core.Combatant{
			Name:   "Nemesis",
			HP:     185,
			MAX_HP: 185,
		},
		// The opening turn is the Burn or the triple attack, evenly.
		currentIdx: rng.Intn(2),
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{35, 35, 30} // [Scorch, Triple Attack, Scythe]
			if prevIdx == idxScorch {
				w[idxScorch] = 0
			}
			if prevIdx == idxScythe {
				w[idxScythe] = 0
			}
			if prevIdx == idxTripleAttack && streak >= 2 {
				w[idxTripleAttack] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Scorch",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					target.DiscardPile = append(target.DiscardPile,
						core.MakeBurn(), core.MakeBurn(), core.MakeBurn())
					fmt.Printf("  %v drops 3 Burns into your discard pile.\n", e.Name)
				},
			},
			{
				// index 1
				Name:   "Triple Attack",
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
				Name:   "Scythe",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 45)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 45)
				},
			},
		},
	}

	// Every second turn it phases out. Two stacks, because the enemy duration
	// tick at the end of this very phase spends one — what is left is the single
	// turn of Intangible the player has to fight through.
	nemesis.PostTurn = func(e *Enemy) {
		turn++
		if turn%2 == 1 && e.PowerAmount(core.PowerIntangible) == 0 {
			e.GainIntangible(2)
			fmt.Printf("  %v phases out of reach. (Intangible)\n", e.Name)
		}
	}
	return nemesis
}

// reptomancerMaxDaggers is how many Daggers the Reptomancer keeps in play.
const reptomancerMaxDaggers = 4

// NewReptomancer creates the Reptomancer (180–190 HP). Left alone it keeps
// conjuring Daggers, and every Dagger is 9 damage and a Wound now, or 25 damage
// later when it detonates.
func NewReptomancer(rng *core.Rng) *Enemy {
	const (
		idxSnakeStrike = iota
		idxBigBite
		idxSummon
	)

	hp := uint(180 + rng.Intn(11)) // 180–190
	prevIdx, streak := -1, 0

	rep := &Enemy{
		Combatant: core.Combatant{
			Name:   "Reptomancer",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: idxSummon, // always opens by conjuring
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Snake Strike",
				Intent: IntentAttackDebuff,
				Hits:   2,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 2 {
						e.DealDamage(&target.Combatant, 13)
					}
					e.EndAttackSequence()
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 1)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 13)
				},
			},
			{
				// index 1
				Name:   "Big Bite",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 30)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 30)
				},
			},
			{
				// index 2
				Name:   "Summon",
				Intent: IntentUnknown,
				Effect: func(e *Enemy, _ *core.Role) {
					if livingDaggers(e) >= reptomancerMaxDaggers {
						fmt.Printf("  %v has no room for another Dagger.\n", e.Name)
						return
					}
					e.Summon(NewDagger(rng))
					fmt.Printf("  %v conjures a Dagger.\n", e.Name)
				},
			},
		},
	}

	rep.selectNext = func(rng *core.Rng, current int) int {
		if current == prevIdx {
			streak++
		} else {
			streak = 1
			prevIdx = current
		}
		w := []int{34, 33, 33} // [Snake Strike, Big Bite, Summon]
		if prevIdx == idxSnakeStrike {
			w[idxSnakeStrike] = 0
		}
		if prevIdx == idxBigBite {
			w[idxBigBite] = 0
		}
		if prevIdx == idxSummon && streak >= 2 {
			w[idxSummon] = 0
		}
		return core.WeightedIndex(rng, w)
	}
	// A full nest cannot be added to, so the Summon it rolled becomes a strike.
	rep.Refresh = func(e *Enemy, _ *core.Role) {
		if e.currentIdx == idxSummon && livingDaggers(e) >= reptomancerMaxDaggers {
			e.currentIdx = idxSnakeStrike
		}
	}
	return rep
}

// livingDaggers counts the Daggers still standing beside the Reptomancer.
func livingDaggers(e *Enemy) int {
	if e == nil || e.Allies == nil {
		return 0
	}
	n := 0
	for _, ally := range *e.Allies {
		if ally != nil && ally != e && ally.Name == "Dagger" && ally.HP > 0 {
			n++
		}
	}
	return n
}

// NewDagger creates a Dagger (20–25 HP): one stab with a Wound attached, then
// it detonates for 25 and takes itself with it.
func NewDagger(rng *core.Rng) *Enemy {
	const (
		idxStab = iota
		idxExplode
	)

	hp := uint(20 + rng.Intn(6)) // 20–25

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Dagger",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: idxStab,
		selectNext: func(_ *core.Rng, _ int) int { return idxExplode },
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Stab",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 9)
					target.DiscardPile = append(target.DiscardPile, core.MakeWound())
					fmt.Printf("  %v leaves a Wound in your discard pile.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 9)
				},
			},
			{
				// index 1
				Name:   "Explode",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 25)
					fmt.Printf("  %v shatters.\n", e.Name)
					e.HP = 0
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 25)
				},
			},
		},
	}
}

// NewReptomancerEncounter builds the elite as it is fought: the Reptomancer
// flanked by two Daggers.
func NewReptomancerEncounter(rng *core.Rng) []*Enemy {
	return []*Enemy{NewDagger(rng), NewReptomancer(rng), NewDagger(rng)}
}
