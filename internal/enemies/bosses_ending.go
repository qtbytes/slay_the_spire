package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The Ending's one boss (data/bosses.md): the Corrupt Heart, which the whole
// climb has been leading to.
//
// It is the only fight in the game with a clock on both sides. Invincible 300
// rations how much of it you may destroy per turn, so 750 HP cannot be removed
// in fewer than three turns however large your hits are; Beat of Death charges
// you for every card you play; and every third turn from the fourth on it takes
// another buff off a list that ends in Strength 50. The deck that wins is the
// one that hits the cap every turn from the first.

// heartInvincible is the most damage the Heart will take in a single turn.
const heartInvincible = 300

// heartBeatOfDeath is the HP each card the player plays costs them.
const heartBeatOfDeath = 1

// NewCorruptHeart creates the Corrupt Heart (750 HP).
func NewCorruptHeart(rng *core.Rng) *Enemy {
	const (
		idxBloodShots = iota
		idxEcho
		idxDebilitate
		idxBuff
	)

	const (
		bloodShotsDamage = 2
		bloodShotsHits   = 12
		echoDamage       = 40
		debilitateStacks = 2
		buffStrength     = 2
	)

	// turn counts the turns already taken, so turn+1 is the one being chosen.
	turn := 0
	// buffs counts how many times it has taken the Buff move, which is what
	// picks the extra buff off the list.
	buffs := 0

	// A stab is a hit that also leaves a Wound once the Heart has taken Painful
	// Stabs off its buff list — before that it is an ordinary hit.
	stab := func(e *Enemy, target *core.Role, damage int) {
		e.DealDamage(&target.Combatant, uint(damage))
		if e.HasPower(core.PowerPainfulStabs) {
			target.DiscardPile = append(target.DiscardPile, core.MakeWound())
		}
	}

	heart := &Enemy{
		Combatant: core.Combatant{
			Name:   "Corrupt Heart",
			HP:     750,
			MAX_HP: 750,
		},
		currentIdx: idxDebilitate, // always begins with Debilitate
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Blood Shots",
				Intent: IntentAttack,
				Hits:   bloodShotsHits,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range bloodShotsHits {
						stab(e, target, bloodShotsDamage)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, bloodShotsDamage)
				},
			},
			{
				// index 1
				Name:   "Echo",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					stab(e, target, echoDamage)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, echoDamage)
				},
			},
			{
				// index 2
				Name:   "Debilitate",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, debilitateStacks)
					e.ApplyBuff(&target.Combatant, core.BuffWeak, debilitateStacks)
					e.ApplyBuff(&target.Combatant, core.BuffFrail, debilitateStacks)
					fmt.Printf("  %v burdens you with %d Vulnerable, %d Weak and %d Frail.\n",
						e.Name, debilitateStacks, debilitateStacks, debilitateStacks)
					// One of every status card in the game, shuffled into the draw
					// pile — the opening turn costs you the deck you built.
					shuffleIntoDraw(rng, target,
						core.MakeSlimed(),
						core.MakeWound(),
						core.MakeBurn(),
						core.MakeDazed(),
						core.MakeVoid(),
					)
					fmt.Printf("  %v shuffles one of every status card into your draw pile.\n", e.Name)
				},
			},
			{
				// index 3
				Name:   "Buff",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					buffs++
					// Whatever Strength has been taken off it is handed straight
					// back, before the buff proper.
					e.RemovePower(core.PowerLoseStrength)
					if e.Strength < 0 {
						e.Strength = 0
						fmt.Printf("  %v shrugs off its lost Strength.\n", e.Name)
					}
					e.ApplyBuff(&e.Combatant, core.BuffStrength, buffStrength)
					fmt.Printf("  %v gains %d Strength. (Strength %d)\n", e.Name, buffStrength, e.Strength)

					switch buffs {
					case 1:
						e.AddPower(core.PowerArtifact, 2)
						fmt.Printf("  %v gains Artifact 2.\n", e.Name)
					case 2:
						e.AddPower(core.PowerBeatOfDeath, heartBeatOfDeath)
						fmt.Printf("  %v's Beat of Death quickens. (Beat of Death %d)\n",
							e.Name, e.PowerAmount(core.PowerBeatOfDeath))
					case 3:
						e.AddPower(core.PowerPainfulStabs, 1)
						fmt.Printf("  %v gains Painful Stabs: every hit now leaves a Wound.\n", e.Name)
					case 4:
						e.ApplyBuff(&e.Combatant, core.BuffStrength, 10)
						fmt.Printf("  %v gains 10 Strength. (Strength %d)\n", e.Name, e.Strength)
					default:
						e.ApplyBuff(&e.Combatant, core.BuffStrength, 50)
						fmt.Printf("  %v gains 50 Strength. (Strength %d)\n", e.Name, e.Strength)
					}
				},
			},
		},
	}

	// Debilitate opens; from the fourth turn on every third turn is a Buff; the
	// turns between come in pairs of Blood Shots and Echo, in one order or the
	// other.
	heart.selectNext = func(rng *core.Rng, current int) int {
		turn++
		next := turn + 1
		switch {
		case next >= 4 && next%3 == 1: // turns 4, 7, 10 …
			return idxBuff
		case next%3 == 0: // the second half of a pair
			if current == idxBloodShots {
				return idxEcho
			}
			return idxBloodShots
		default: // the first half of a pair
			return rng.Intn(2)
		}
	}

	heart.AddPower(core.PowerInvincible, heartInvincible)
	heart.AddPower(core.PowerBeatOfDeath, heartBeatOfDeath)

	// Beat of Death: every card the player commits costs them HP, Block first.
	heart.OnPlayerCardPlayed = func(e *Enemy, target *core.Role, _ core.CardType) {
		amount := e.PowerAmount(core.PowerBeatOfDeath)
		if amount <= 0 || e.HP == 0 {
			return
		}
		ctx := e.PowerCtx()
		if ctx == nil {
			return
		}
		fmt.Printf("  %v's Beat of Death costs you %d.\n", e.Name, amount)
		ctx.DealRawDamageToRole(&target.Combatant, amount)
	}

	// No InnateDesc: both traits are powers, and each already names and explains
	// itself on the Heart's status line.
	return heart
}
