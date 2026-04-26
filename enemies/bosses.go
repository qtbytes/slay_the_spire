package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/core"
)

// NewSlimeBoss creates the Act 1 Slime Boss.
//
// Simplified implementation notes:
//   - Cycles Goop Spray -> Preparing -> Slam.
//   - When at 50% HP or below, splits into one Spike Slime (L) and one Acid Slime (L).
//   - Split children inherit the boss's current HP, divided as evenly as possible.
func NewSlimeBoss(rng *core.Rng) *Enemy {
	hp := uint(140 + rng.Intn(11)) // 140-150

	sb := &Enemy{
		Role: core.Role{
			Name:   "Slime Boss",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		SplitHP:    hp / 2,
		selectNext: func(_ *core.Rng, current int) int {
			switch current {
			case 0:
				return 1 // Goop Spray -> Preparing
			case 1:
				return 2 // Preparing -> Slam
			default:
				return 0 // Slam -> Goop Spray
			}
		},
		actions: []EnemyAction{
			{
				Name:   "Goop Spray",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					target.StatusCards = append(target.StatusCards,
						core.MakeSlimed(), core.MakeSlimed(), core.MakeSlimed())
					fmt.Printf("%v sprays goop: adds 3 Slimed to your discard.\n", e.Name)
				},
			},
			{
				Name:   "Preparing",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("%v is preparing a massive slam!\n", e.Name)
				},
			},
			{
				Name:   "Slam",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(target, 35)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(target, 35)
				},
			},
		},
	}

	sb.OnSplit = func(e *Enemy, rng *core.Rng) []*Enemy {
		fmt.Printf("%v splits into a Spike Slime (L) and an Acid Slime (L)!\n", e.Name)

		leftHP := e.HP / 2
		rightHP := e.HP - leftHP
		if leftHP == 0 {
			leftHP = 1
		}
		if rightHP == 0 {
			rightHP = 1
		}

		spike := NewSpikeSlimeL(rng)
		acid := NewAcidSlimeL(rng)

		spike.HP, spike.MAX_HP = leftHP, leftHP
		acid.HP, acid.MAX_HP = rightHP, rightHP

		return []*Enemy{spike, acid}
	}

	return sb
}

