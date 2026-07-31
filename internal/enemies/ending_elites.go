package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The Ending's single elite encounter (data/enemies.md): the Spire Shield and
// the Spire Spear, the Spire's own guards, fought together and only together.
//
// They are built as one problem with two halves. The Shield hands the pair
// Block and shaves your Strength; the Spear hands the pair Strength and buries
// your deck in Burns. Kill either one and the other loses half its threat — the
// Shield's Fortify protects nobody, the Spear's Piercer buffs nobody — which is
// what makes the choice of which to kill first the whole fight. Both open with
// Artifact 1, so the first debuff you land on each is wasted.

// spireGuardArtifact is the Artifact each guard opens the fight with.
const spireGuardArtifact = 1

// surroundPlayer is the opening the two guards share. They take a side each, so
// one of them is always behind the player, and Surrounded is the player's half
// of that: whatever is at your back hits half again as hard. Either guard alone
// is enough to keep it — the survivor simply walks round you — so it is applied
// once and never taken back.
//
// Which guard is actually in your back is not decided here: the player turns to
// face whatever they aim at, which is the driver's business (Game.faceEnemy).
func surroundPlayer(_ *Enemy, player *core.Role) {
	if player == nil || player.HasPower(core.PowerSurrounded) {
		return
	}
	player.AddPower(core.PowerSurrounded, 1)
	fmt.Println("  The guards take a side each. You are Surrounded: whatever is at your back strikes half again as hard.")
}

// NewSpireShield creates the Spire Shield (110 HP). It is the defensive half:
// Bash takes a point of Strength off you, Fortify shields the pair, and every
// third turn Smash lands a heavy hit and turns it into Block for itself.
func NewSpireShield(rng *core.Rng) *Enemy {
	const (
		idxBash = iota
		idxFortify
		idxSmash
	)

	const (
		bashDamage   = 12
		fortifyBlock = 30
		smashDamage  = 34
	)

	// turn counts the turns already taken, so turn+1 is the one being chosen.
	turn := 0

	shield := &Enemy{
		Combatant: core.Combatant{
			Name:   "Spire Shield",
			HP:     110,
			MAX_HP: 110,
		},
		// The first turn of a pair is either move, evenly.
		currentIdx: rng.Intn(2),
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Bash",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, bashDamage)
					if e.ApplyBuff(&target.Combatant, core.BuffStrength, -1) {
						fmt.Printf("  %v batters a point of Strength out of you. (Strength %d)\n",
							e.Name, target.Strength)
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, bashDamage)
				},
			},
			{
				// index 1
				Name:   "Fortify",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					forEachTeamMember(e, func(member *Enemy) {
						member.GainBlock(fortifyBlock)
					})
					fmt.Printf("  %v raises the guard: %d Block to the pair.\n", e.Name, fortifyBlock)
				},
			},
			{
				// index 2
				Name:   "Smash",
				Intent: IntentAttackDefend,
				Effect: func(e *Enemy, target *core.Role) {
					// The Block is the swing's own weight — the base damage plus
					// Strength, before anything about you changes what lands.
					block := max(0, smashDamage+e.Strength)
					e.DealDamage(&target.Combatant, smashDamage)
					if block > 0 {
						e.GainBlock(uint(block))
						fmt.Printf("  %v turns the swing into %d Block.\n", e.Name, block)
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, smashDamage)
				},
			},
		},
	}

	// Every third turn is a Smash; the two turns between are Bash and Fortify in
	// one order or the other, decided the first time and answered the second.
	shield.selectNext = func(rng *core.Rng, current int) int {
		turn++
		switch (turn + 1) % 3 {
		case 0: // turns 3, 6, 9 …
			return idxSmash
		case 2: // the second half of a pair: whichever it did not just use
			if current == idxBash {
				return idxFortify
			}
			return idxBash
		default: // the first half of a pair
			return rng.Intn(2)
		}
	}

	shield.AddPower(core.PowerArtifact, spireGuardArtifact)
	// The Shield is the one that opens behind you: the fight starts with the
	// player turned towards the Spear, which is the half that hits. Back is a
	// trait it gives itself, so it is set here rather than in OnCombatStart —
	// and it is worth nothing until the pair's opening surrounds the player.
	shield.AddPower(core.PowerBack, 1)
	// It names itself as it takes that ground: "whatever is at your back" is a
	// rule, and the player should not have to work out which guard it is about.
	shield.OnCombatStart = func(e *Enemy, player *core.Role) {
		surroundPlayer(e, player)
		fmt.Printf("  The %s takes the ground behind you.\n", e.Name)
	}
	return shield
}

// NewSpireSpear creates the Spire Spear (160 HP). It is the offensive half:
// Burn Strike stuffs your discard pile with Burns, Piercer arms the pair with
// Strength, and Skewer — every third turn, starting on the second — cashes that
// Strength in three times over.
func NewSpireSpear(_ *core.Rng) *Enemy {
	const (
		idxBurnStrike = iota
		idxPiercer
		idxSkewer
	)

	const (
		burnStrikeDamage = 5
		burnStrikeHits   = 2
		burnStrikeBurns  = 2
		piercerStrength  = 2
		skewerDamage     = 10
		skewerHits       = 3
	)

	turn := 0

	spear := &Enemy{
		Combatant: core.Combatant{
			Name:   "Spire Spear",
			HP:     160,
			MAX_HP: 160,
		},
		currentIdx: idxBurnStrike, // always starts with Burn Strike
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Burn Strike",
				Intent: IntentAttackDebuff,
				Hits:   burnStrikeHits,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range burnStrikeHits {
						e.DealDamage(&target.Combatant, burnStrikeDamage)
					}
					e.EndAttackSequence()
					for range burnStrikeBurns {
						target.DiscardPile = append(target.DiscardPile, core.MakeBurn())
					}
					fmt.Printf("  %v leaves %d Burn(s) in your discard pile.\n", e.Name, burnStrikeBurns)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, burnStrikeDamage)
				},
			},
			{
				// index 1
				Name:   "Piercer",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					forEachTeamMember(e, func(member *Enemy) {
						e.ApplyBuff(&member.Combatant, core.BuffStrength, piercerStrength)
					})
					fmt.Printf("  %v grants the pair %d Strength.\n", e.Name, piercerStrength)
				},
			},
			{
				// index 2
				Name:   "Skewer",
				Intent: IntentAttack,
				Hits:   skewerHits,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range skewerHits {
						e.DealDamage(&target.Combatant, skewerDamage)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, skewerDamage)
				},
			},
		},
	}

	// Skewer lands on turns 2, 5, 8 …; the two turns between are Burn Strike and
	// Piercer in one order or the other.
	spear.selectNext = func(rng *core.Rng, current int) int {
		turn++
		switch (turn + 1) % 3 {
		case 2: // turns 2, 5, 8 …
			return idxSkewer
		case 1: // the second half of a pair: whichever it did not just use
			if current == idxBurnStrike {
				return idxPiercer
			}
			return idxBurnStrike
		default: // the first half of a pair
			return rng.Intn(2)
		}
	}

	spear.AddPower(core.PowerArtifact, spireGuardArtifact)
	spear.OnCombatStart = surroundPlayer
	return spear
}

// NewSpireGuardiansEncounter builds the Ending's elite as it is fought: the
// Shield on the left, the Spear on the right.
func NewSpireGuardiansEncounter(rng *core.Rng) []*Enemy {
	return []*Enemy{NewSpireShield(rng), NewSpireSpear(rng)}
}
