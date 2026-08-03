package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The Exordium's elites (Act 1): the Gremlin Nob, Lagavulin, and the three
// Sentries. Numbers are Ascension 0, from data/act1.md.
//
// A single Sentry is also one of the City's ordinary encounters ("Sentry and
// Sphere"), so it is built here and used from both acts' pools.

// NewGremlinNob creates a Gremlin Nob elite enemy with seeded random HP (82–86).
//
// Action pattern:
//   - Turn 1 : always Bellow — gains 2 Strength
//   - Turn 2+: 33% Skull Bash / 67% Rush; Rush cannot be used 3 times in a row;
//     Bellow is never used again after the opening turn.
func NewGremlinNob(rng *core.Rng) *Enemy {
	hp := uint(82 + rng.Intn(5)) // 82–86

	prevIdx, streak := -1, 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Gremlin Nob",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 2, // always opens with Bellow
		InnateDesc: "",
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}

			w := []int{33, 67, 0} // [SkullBash, Rush, Bellow=never again]
			// Rush: no 3 in a row
			if prevIdx == 1 && streak >= 2 {
				w[1] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Skull Bash",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 6)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 2)
					fmt.Printf("  %v applies 2 Vulnerable to %v.\n", e.Name, target.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 6)
				},
			},
			{
				// index 1
				Name:   "Rush",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 14)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 14)
				},
			},
			{
				// index 2
				Name:   "Bellow",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					// Set up Anger 2: gain 2 Strength whenever player plays a Skill.
					e.OnPlayerCardPlayed = func(e *Enemy, _ *core.Role, ct core.CardType) {
						if ct == core.TypeSkill {
							e.Strength += 2
							fmt.Printf("  %v enrages at your Skill! (Strength: %d)\n", e.Name, e.Strength)
						}
					}
					fmt.Printf("  %v bellows! Gains Anger 2 (gains 2 Strength per Skill card played).\n", e.Name)
				},
			},
		},
	}
}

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
func NewLagavulin(rng *core.Rng) *Enemy { return newLagavulin(rng, true) }

// NewLagavulinAwake is the Lagavulin that the Dead Adventurer's killer turns out
// to be: no sleep to hide behind and no 8 Block to crack, and it opens on Siphon
// Soul rather than three quiet turns. The same beast, met at the worst moment —
// which is why that event's fight is the one to be careful of.
// https://slay-the-spire.fandom.com/wiki/Dead_Adventurer
func NewLagavulinAwake(rng *core.Rng) *Enemy { return newLagavulin(rng, false) }

func newLagavulin(rng *core.Rng, asleep bool) *Enemy {
	hp := uint(109 + rng.Intn(3)) // 109–111

	awake := !asleep
	sleepTurns := 0
	wakeSeq := []int{1, 1, 2} // Attack, Attack, Siphon Soul
	wakePos := 0

	// Awake, it starts on Siphon Soul and the cycle carries on from there: the
	// Metallicize and the Block it plates are the sleep's, and it is not asleep.
	block, innate, opening := uint(8), "Metallicize 8 (while asleep)", 0
	if awake {
		block, innate, opening = 0, "", 2
	}

	e := &Enemy{
		Combatant: core.Combatant{
			Name:   "Lagavulin",
			HP:     hp,
			MAX_HP: hp,
			Block:  block, // Innate Block 8, while it sleeps
		},
		InnateDesc: innate,
		currentIdx: opening,
		actions: []EnemyAction{
			{
				// index 0: Sleep
				Name:   "Sleep",
				Intent: IntentSleep,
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
				Intent: IntentStrongDebuff,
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

// NewSentry creates a Sentry enemy with seeded random HP (38–42).
//
// Action pattern:
//   - Beam (idx 0): deals 9 damage
//   - Bolt (idx 1): fires a Bolt (2 Dazed into your discard)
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
					target.DiscardPile = append(target.DiscardPile, core.MakeDazed(), core.MakeDazed())
					fmt.Printf("  %v fires a Bolt! (2 Dazed added to your discard)\n", e.Name)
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
