package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// NewLagavulin creates a Lagavulin elite enemy with seeded random HP (109–111).
//
// Action pattern:
//   - Turns 1–3: Sleep  — no effect, gains 8 Block each end-of-turn (Metallicize)
//   - Turn 4+  : Attack, Attack, Siphon Soul (repeating cycle)
//
// The enemy starts with 8 innate Block and sleeps for 3 turns before waking.
//
// Waking it early costs it a turn: damage that reaches its HP jolts it awake
// Stunned, and the Attack/Attack/Siphon Soul cycle only starts the turn after.
// Left alone it wakes on its own and opens turn 4 attacking, so breaking the
// sleep is a real tempo gain rather than just an earlier beating.
func NewLagavulin(rng *core.Rng) *Enemy {
	hp := uint(109 + rng.Intn(3)) // 109–111

	awake := false
	sleepTurns := 0
	wakeSeq := []int{1, 1, 2} // Attack, Attack, Siphon Soul
	wakePos := 0

	e := &Enemy{
		Combatant: core.Combatant{
			Name:   "Lagavulin",
			HP:     hp,
			MAX_HP: hp,
			Block:  8, // Innate Block 8
		},
		InnateDesc: "Metallicize 8 (while asleep)",
		currentIdx: 0, // always opens with Sleep
		actions: []EnemyAction{
			{
				// index 0: Sleep
				Name:   "Sleep",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v sleeps...\n", e.Name)
				},
			},
			{
				// index 1: Attack
				Name:   "Attack",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 18)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 18)
				},
			},
			{
				// index 2: Siphon Soul
				Name:   "Siphon Soul",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffStrength, -1)
					e.ApplyBuff(&target.Combatant, core.BuffDexterity, -1)
					fmt.Printf("  %v siphons soul! Target loses 1 Strength and 1 Dexterity.\n", e.Name)
				},
			},
			{
				// index 3: Stunned — the turn lost to being woken early.
				Name:   "Stunned",
				Intent: IntentStun,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v is stunned and loses its turn.\n", e.Name)
				},
			},
		},
	}

	e.selectNext = func(rng *core.Rng, current int) int {
		if !awake {
			sleepTurns++
			if sleepTurns >= 3 {
				awake = true
				e.Block = 0
				e.InnateDesc = ""
				fmt.Printf("  %v wakes up with fury! Metallicize fades.\n", e.Name)
			}
		}
		if awake {
			idx := wakePos % 3
			wakePos++
			return wakeSeq[idx]
		}
		return 0 // Sleep again
	}

	// PostTurn: while asleep, regenerate 8 Block each turn (Metallicize 8).
	e.PostTurn = func(e *Enemy) {
		if !awake {
			e.Block = 8
			fmt.Printf("  %v regenerates 8 Block (Metallicize).\n", e.Name)
		}
	}

	// Innate: if Lagavulin loses HP while asleep, wake it immediately — but
	// startled, not ready. Its next turn is the Stunned one, and the attack
	// cycle starts from the top after that, which is the whole reward for
	// cracking the 8 Block early.
	e.OnLoseHP = func(hpLost int) {
		if !awake && hpLost > 0 {
			awake = true
			wakePos = 0
			e.currentIdx = 3
			e.InnateDesc = ""
			fmt.Printf("  %v wakes up from taking damage, stunned! Metallicize fades.\n", e.Name)
		}
	}

	return e
}
