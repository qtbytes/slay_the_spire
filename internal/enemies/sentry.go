package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// NewSentry creates a Sentry enemy with seeded random HP (38–42).
//
// Action pattern:
//   - Beam (idx 0): deals 9 damage
//   - Bolt (idx 1): fires a Bolt (Daze — not yet implemented)
//
// The two actions strictly alternate each turn.
// startWithBolt controls which action is used first.
//
// Sentries start with Artifact 1, which absorbs the first debuff put on them.
func NewSentry(rng *core.Rng, startWithBolt bool) *Enemy {
	hp := uint(38 + rng.Intn(5)) // 38–42

	startIdx := 0
	if startWithBolt {
		startIdx = 1
	}

	e := &Enemy{
		Combatant: core.Combatant{
			Name:   "Sentry",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: startIdx,
		selectNext: func(_ *core.Rng, current int) int {
			return 1 - current // strictly alternates
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Beam",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 9)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 9)
				},
			},
			{
				// index 1
				Name:   "Bolt",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					target.DiscardPile = append(target.DiscardPile, core.MakeDaze(), core.MakeDaze())
					fmt.Printf("  %v fires a Bolt! (2 Daze added to your discard)\n", e.Name)
				},
			},
		},
	}

	e.AddPower(core.PowerArtifact, 1)

	return e
}

// NewThreeSentries creates the three-Sentry elite encounter.
// The sentries open with Bolt / Beam / Bolt respectively, so their
// actions interleave and never all fire the same move on the same turn.
func NewThreeSentries(rng *core.Rng) []*Enemy {
	return []*Enemy{
		NewSentry(rng, true),  // Bolt first
		NewSentry(rng, false), // Beam first
		NewSentry(rng, true),  // Bolt first
	}
}
