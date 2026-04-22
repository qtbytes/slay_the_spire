package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/core"
)

// IntentType describes the category of an enemy's next action,
// shown to the player before their turn so they can plan.
type IntentType string

const (
	IntentAttack       IntentType = "Attack"
	IntentBuff         IntentType = "Buff"
	IntentDebuff       IntentType = "Debuff"
	IntentAttackDefend IntentType = "Attack/Defend"
	IntentBuffDefend   IntentType = "Buff/Defend"
)

// EnemyAction is a single action an enemy can execute.
type EnemyAction struct {
	Name   string
	Intent IntentType
	Effect func(e *Enemy, target *core.Role)
}

// Enemy is a Role with a list of possible actions and a pluggable selectNext
// function that decides which action comes next after each turn.
//
// This supports both fixed sequences (Cultist: Incantation → Dark Strike forever)
// and weighted random patterns (Jaw Worm: 45/30/25 weighted roll each turn).
type Enemy struct {
	core.Role
	actions    []EnemyAction
	currentIdx int
	selectNext func(rng *core.Rng, currentIdx int) int
}

// Intent returns a short description of what the enemy will do this turn,
// displayed to the player before they take their own turn.
func (e *Enemy) Intent() string {
	a := e.actions[e.currentIdx]
	return fmt.Sprintf("%v (%v)", a.Name, a.Intent)
}

// TakeTurn executes the current action against target, applies end-of-turn
// triggers (Ritual → Strength gain), then calls selectNext to queue the
// next action.
func (e *Enemy) TakeTurn(target *core.Role, rng *core.Rng) {
	a := e.actions[e.currentIdx]
	fmt.Printf("%v uses %v!\n", e.Name, a.Name)
	a.Effect(e, target)

	// Ritual triggers at the end of every turn.
	if e.Ritual > 0 {
		e.Strength += int(e.Ritual)
		fmt.Printf("%v gains %d Strength from Ritual. (Strength: %d)\n",
			e.Name, e.Ritual, e.Strength)
	}

	e.currentIdx = e.selectNext(rng, e.currentIdx)
}
