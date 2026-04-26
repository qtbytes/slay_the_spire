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

// NewHexaghost creates the Act 1 Hexaghost.
//
// Simplified implementation notes:
//   - Always begins with Activate, then Divider.
//   - Afterwards cycles:
//     Sear -> Tackle -> Sear -> Inflame -> Tackle -> Sear -> Inferno
//   - Divider damage is based on the player's current HP:
//     H = (player current HP / 12) + 1, repeated 6 times.
func NewHexaghost(rng *core.Rng) *Enemy {
	hp := uint(250 + rng.Intn(15)) // 250-264

	seq := []int{1, 3, 4, 3, 2, 4, 3, 5} // Divider, Sear, Tackle, Sear, Inflame, Tackle, Sear, Inferno
	pos := 0

	return &Enemy{
		Role: core.Role{
			Name:   "Hexaghost",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // Activate
		selectNext: func(_ *core.Rng, current int) int {
			if current == 0 {
				return seq[0]
			}
			pos++
			if pos >= len(seq) {
				pos = 1 // keep Divider only as the first post-activate move
			}
			return seq[pos]
		},
		actions: []EnemyAction{
			{
				Name:   "Activate",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("%v ignites its ghostly flames.\n", e.Name)
				},
			},
			{
				Name:   "Divider",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					h := int(target.HP)/12 + 1
					for range 6 {
						e.DealDamage(target, uint(h))
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					h := int(target.HP)/12 + 1
					return e.CalcDamage(target, h) * 6
				},
			},
			{
				Name:   "Inflame",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ApplyBuff(core.BuffStrength, 2)
					e.GainBlock(12)
					fmt.Printf("%v inflames itself: gains 2 Strength and 12 Block.\n", e.Name)
				},
			},
			{
				Name:   "Sear",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(target, 6)
					target.StatusCards = append(target.StatusCards, core.MakeBurn())
					fmt.Printf("%v sears you: adds 1 Burn to your discard.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(target, 6)
				},
			},
			{
				Name:   "Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(target, 10)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(target, 10)
				},
			},
			{
				Name:   "Inferno",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					for range 6 {
						e.DealDamage(target, 2)
					}
					target.StatusCards = append(target.StatusCards,
						core.MakeBurn(), core.MakeBurn(), core.MakeBurn())
					fmt.Printf("%v unleashes Inferno: adds 3 Burn to your discard.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(target, 2) * 6
				},
			},
		},
	}
}

