package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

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
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					e.GainBlock(6)
					fmt.Printf("  %v prepares to flee!\n", e.Name)
				},
			},
			{
				// index 3
				Name:   "Escape",
				Intent: IntentBuff,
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
