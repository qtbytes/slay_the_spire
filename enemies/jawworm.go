package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/core"
)

// Action indices — kept as constants so the weights slice order is explicit.
const (
	jawChompIdx  = 0
	jawThrashIdx = 1
	jawBellowIdx = 2
)

// jawWormWeights maps each action index to its percentage chance.
// Chomp 25 %, Thrash 30 %, Bellow 45 %  (sums to 100)
var jawWormWeights = []int{25, 30, 45}

// NewJawWorm creates a Jaw Worm enemy with seeded random HP (40–44).
//
// Action pattern:
//   - Turn 1    : always Chomp
//   - Turn 2+   : weighted random — 45 % Bellow, 30 % Thrash, 25 % Chomp
func NewJawWorm(rng *core.Rng) *Enemy {
	hp := uint(40 + rng.Intn(5)) // 40–44
	return &Enemy{
		Role: core.Role{
			Name:   "Jaw Worm",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: jawChompIdx, // always opens with Chomp
		selectNext: func(rng *core.Rng, _ int) int {
			return core.WeightedIndex(rng, jawWormWeights)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Chomp",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					dmg := max(0, 11+e.Strength)
					fmt.Printf("%v bites for %d damage.\n", e.Name, dmg)
					e.DealDemage(target, uint(dmg))
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(target, 11)
				},
			},
			{
				// index 1
				Name:   "Thrash",
				Intent: IntentAttackDefend,
				Effect: func(e *Enemy, target *core.Role) {
					dmg := max(0, 7+e.Strength)
					fmt.Printf("%v thrashes for %d damage and gains 5 Block.\n", e.Name, dmg)
					e.DealDemage(target, uint(dmg))
					e.Block += 5
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(target, 7)
				},
			},
			{
				// index 2
				Name:   "Bellow",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					e.Strength += 3
					e.Block += 6
					fmt.Printf("%v bellows: gains 3 Strength and 6 Block. (Strength: %d, Block: %d)\n",
						e.Name, e.Strength, e.Block)
				},
			},
		},
	}
}
