package main

import "fmt"

// IntentType describes the category of an enemy's next action,
// shown to the player before their turn so they can plan.
type IntentType string

const (
	IntentAttack  IntentType = "Attack"
	IntentBuff    IntentType = "Buff"
	IntentDebuff  IntentType = "Debuff"
	IntentUnknown IntentType = "Unknown"
)

// EnemyAction is a single action an enemy can execute.
type EnemyAction struct {
	Name   string
	Intent IntentType
	Effect func(e *Enemy, target *Role)
}

// Enemy is a Role with a fixed action sequence and a turn counter.
// The last action in the list repeats once reached, so you only need to
// list the unique prefix of the pattern (e.g. [Incantation, DarkStrike]
// means: Incantation once, then DarkStrike forever).
type Enemy struct {
	Role
	actions []EnemyAction
	turn    int
}

// currentAction returns the action for the current turn.
// Once the last action is reached it keeps returning it.
func (e *Enemy) currentAction() EnemyAction {
	i := min(e.turn, len(e.actions)-1)
	return e.actions[i]
}

// Intent returns a short description of what the enemy will do this turn,
// displayed to the player before they take their own turn.
func (e *Enemy) Intent() string {
	a := e.currentAction()
	return fmt.Sprintf("%v (%v)", a.Name, a.Intent)
}

// TakeTurn executes the current action against target, then applies any
// end-of-turn triggers (Ritual → Strength) and advances the turn counter.
func (e *Enemy) TakeTurn(target *Role) {
	a := e.currentAction()
	fmt.Printf("%v uses %v!\n", e.name, a.Name)
	a.Effect(e, target)

	// Ritual triggers at the end of every turn.
	if e.Ritual > 0 {
		e.Strength += int(e.Ritual)
		fmt.Printf("%v gains %d Strength from Ritual. (Strength: %d)\n",
			e.name, e.Ritual, e.Strength)
	}

	e.turn++
}
