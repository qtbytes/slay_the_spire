package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The Beyond's three bosses (data/bosses.md). Each one attacks a different
// habit: the Awakened One punishes Powers and has to be killed twice, Donu and
// Deca punish leaving either of the pair alive, and the Time Eater punishes
// playing a lot of cards.

// ── The Awakened One ──────────────────────────────────────────────────────────

// awakenedStage2HP is the health its second form rises with.
const awakenedStage2HP = 300

// NewAwakenedOne creates the Awakened One's first form (300 HP). Killing it
// only wakes it: it rises again at full health, without its Curiosity but with
// a far heavier move set.
func NewAwakenedOne(rng *core.Rng) *Enemy {
	const (
		idxSlash = iota
		idxSoulStrike
		idxRebirth
		idxDarkEcho
		idxSludge
		idxTackle
	)

	stage := 1
	prevIdx, streak := -1, 0
	risen := false

	a := &Enemy{
		Combatant: core.Combatant{
			Name:   "Awakened One",
			HP:     300,
			MAX_HP: 300,
		},
		currentIdx: idxSlash, // always begins with Slash
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Slash",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 20)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 20)
				},
			},
			{
				// index 1
				Name:   "Soul Strike",
				Intent: IntentAttack,
				Hits:   4,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 4 {
						e.DealDamage(&target.Combatant, 6)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 6)
				},
			},
			{
				// index 2
				Name:   "Rebirth",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					stage = 2
					prevIdx, streak = -1, 0
					e.MAX_HP = awakenedStage2HP
					e.HP = awakenedStage2HP
					e.Block = 0
					// It sheds everything that was done to it, and its interest in
					// your Powers with it.
					e.ClearDebuffs()
					e.RemovePower(core.PowerCuriosity)
					e.RemovePower(core.PowerUnawakened)
					fmt.Printf("  %v awakens in earnest. (%d/%d)\n", e.Name, e.HP, e.MAX_HP)
				},
			},
			{
				// index 3
				Name:   "Dark Echo",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 40)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 40)
				},
			},
			{
				// index 4
				Name:   "Sludge",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 18)
					shuffleIntoDraw(rng, target, core.MakeVoid())
					fmt.Printf("  %v pours a Void into your draw pile.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 18)
				},
			},
			{
				// index 5
				Name:   "Tackle",
				Intent: IntentAttack,
				Hits:   3,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 3 {
						e.DealDamage(&target.Combatant, 10)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
		},
	}

	a.selectNext = func(rng *core.Rng, current int) int {
		if current == idxRebirth {
			return idxDarkEcho // the second form always opens with Dark Echo
		}
		if current == prevIdx {
			streak++
		} else {
			streak = 1
			prevIdx = current
		}
		if stage == 1 {
			w := []int{75, 25, 0, 0, 0, 0} // [Slash, Soul Strike, …]
			if prevIdx == idxSoulStrike {
				w[idxSoulStrike] = 0
			}
			if prevIdx == idxSlash && streak >= 2 {
				w[idxSlash] = 0
			}
			return core.WeightedIndex(rng, w)
		}
		w := []int{0, 0, 0, 0, 50, 50} // [… Sludge, Tackle]
		if streak >= 2 && (prevIdx == idxSludge || prevIdx == idxTackle) {
			w[prevIdx] = 0
		}
		return core.WeightedIndex(rng, w)
	}

	a.Strength = 2
	a.AddPower(core.PowerRegenerate, 10)
	a.AddPower(core.PowerCuriosity, 1)
	a.AddPower(core.PowerUnawakened, 1)

	// Curiosity: every Power the player commits to feeds it.
	a.OnPlayerCardPlayed = func(e *Enemy, _ *core.Role, cardType core.CardType) {
		amount := e.PowerAmount(core.PowerCuriosity)
		if cardType != core.TypePower || amount <= 0 {
			return
		}
		e.ApplyBuff(&e.Combatant, core.BuffStrength, amount)
		fmt.Printf("  %v's Curiosity feeds on your Power. (Strength %d)\n", e.Name, e.Strength)
	}

	// The first form does not die, it falls over — once.
	a.Undying = func(e *Enemy) bool { return stage == 1 }
	a.Refresh = func(e *Enemy, _ *core.Role) {
		if e.HP > 0 || risen || stage != 1 {
			return
		}
		risen = true
		e.Block = 0
		e.currentIdx = idxRebirth
	}
	return a
}

// NewAwakenedOneEncounter builds the boss as it is fought: the Awakened One
// flanked by the two Cultists whose ritual raised it.
func NewAwakenedOneEncounter(rng *core.Rng) []*Enemy {
	return []*Enemy{NewCultist(rng), NewAwakenedOne(rng), NewCultist(rng)}
}

// ── Donu and Deca ─────────────────────────────────────────────────────────────

// NewDonu creates Donu (250 HP), the half of the pair that hands out Strength.
// Both halves open with Artifact 2, so the first two debuffs you land on either
// of them are wasted.
func NewDonu(_ *core.Rng) *Enemy {
	const (
		idxCircleOfPower = iota
		idxBeam
	)

	donu := &Enemy{
		Combatant: core.Combatant{
			Name:   "Donu",
			HP:     250,
			MAX_HP: 250,
		},
		currentIdx: idxCircleOfPower, // always begins with Circle of Power
		selectNext: func(_ *core.Rng, current int) int {
			if current == idxCircleOfPower {
				return idxBeam
			}
			return idxCircleOfPower
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Circle of Power",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					forEachOfThePair(e, func(member *Enemy) {
						e.ApplyBuff(&member.Combatant, core.BuffStrength, 3)
					})
					fmt.Printf("  %v grants the pair 3 Strength.\n", e.Name)
				},
			},
			{
				// index 1
				Name:   "Beam",
				Intent: IntentAttack,
				Hits:   2,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 2 {
						e.DealDamage(&target.Combatant, 10)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
		},
	}
	donu.AddPower(core.PowerArtifact, 2)
	return donu
}

// NewDeca creates Deca (250 HP), the half that hands out Block and Dazed.
func NewDeca(_ *core.Rng) *Enemy {
	const (
		idxBeam = iota
		idxSquareOfProtection
	)

	deca := &Enemy{
		Combatant: core.Combatant{
			Name:   "Deca",
			HP:     250,
			MAX_HP: 250,
		},
		currentIdx: idxBeam, // always begins with Beam
		selectNext: func(_ *core.Rng, current int) int {
			if current == idxBeam {
				return idxSquareOfProtection
			}
			return idxBeam
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Beam",
				Intent: IntentAttackDebuff,
				Hits:   2,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 2 {
						e.DealDamage(&target.Combatant, 10)
					}
					e.EndAttackSequence()
					target.DiscardPile = append(target.DiscardPile, core.MakeDaze(), core.MakeDaze())
					fmt.Printf("  %v leaves 2 Dazed in your discard pile.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 1
				Name:   "Square of Protection",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					forEachOfThePair(e, func(member *Enemy) {
						member.GainBlock(16)
					})
					fmt.Printf("  %v shields the pair for 16 Block.\n", e.Name)
				},
			},
		},
	}
	deca.AddPower(core.PowerArtifact, 2)
	return deca
}

// forEachOfThePair applies fn to every living member of the encounter, which is
// what "Team" means on Donu and Deca's moves. Alone, that is just the caller.
func forEachOfThePair(e *Enemy, fn func(*Enemy)) {
	if e == nil {
		return
	}
	if e.Allies == nil {
		fn(e)
		return
	}
	for _, member := range *e.Allies {
		if member != nil && member.HP > 0 {
			fn(member)
		}
	}
}

// NewDonuAndDecaEncounter builds the boss as it is fought: Deca on the left,
// Donu on the right.
func NewDonuAndDecaEncounter(rng *core.Rng) []*Enemy {
	return []*Enemy{NewDeca(rng), NewDonu(rng)}
}

// ── The Time Eater ────────────────────────────────────────────────────────────

// NewTimeEater creates the Time Eater (456 HP). Time Warp is the fight: the
// twelfth card you play in a turn ends that turn where it stands and hands the
// Eater 2 Strength, so a deck that wins by playing everything loses here.
func NewTimeEater(rng *core.Rng) *Enemy {
	const (
		idxRipple = iota
		idxReverberate
		idxHeadSlam
		idxHaste
	)

	prevIdx, streak := -1, 0
	hasted := false

	eater := &Enemy{
		Combatant: core.Combatant{
			Name:   "Time Eater",
			HP:     456,
			MAX_HP: 456,
		},
		currentIdx: core.WeightedIndex(rng, []int{20, 45, 35, 0}),
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Ripple",
				Intent: IntentDebuffDefend,
				Effect: func(e *Enemy, target *core.Role) {
					e.GainBlock(20)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 1)
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 1)
					fmt.Printf("  %v ripples: 20 Block, 1 Vulnerable and 1 Weak.\n", e.Name)
				},
			},
			{
				// index 1
				Name:   "Reverberate",
				Intent: IntentAttack,
				Hits:   3,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 3 {
						e.DealDamage(&target.Combatant, 7)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 7)
				},
			},
			{
				// index 2
				Name:   "Head Slam",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 26)
					e.ApplyBuff(&target.Combatant, core.BuffDrawReduction, 2)
					fmt.Printf("  %v slams: you draw 1 less card for 2 turns.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 26)
				},
			},
			{
				// index 3
				Name:   "Haste",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ClearDebuffs()
					e.HP = max(e.HP, e.MAX_HP/2)
					fmt.Printf("  %v shakes off everything and steadies at %d/%d.\n", e.Name, e.HP, e.MAX_HP)
				},
			},
		},
	}

	eater.selectNext = func(rng *core.Rng, current int) int {
		if current == prevIdx {
			streak++
		} else {
			streak = 1
			prevIdx = current
		}
		w := []int{20, 45, 35, 0} // [Ripple, Reverberate, Head Slam, Haste]
		if prevIdx == idxRipple {
			w[idxRipple] = 0
		}
		if prevIdx == idxHeadSlam {
			w[idxHeadSlam] = 0
		}
		if prevIdx == idxReverberate && streak >= 2 {
			w[idxReverberate] = 0
		}
		return core.WeightedIndex(rng, w)
	}

	// Haste happens once, the moment the Eater is driven under half health, and
	// it interrupts whatever was lined up.
	eater.Refresh = func(e *Enemy, _ *core.Role) {
		if hasted || e.HP == 0 || e.HP*2 >= e.MAX_HP {
			return
		}
		hasted = true
		e.currentIdx = idxHaste
	}

	eater.AddPower(core.PowerTimeWarp, 1)
	eater.OnPlayerCardPlayed = func(e *Enemy, _ *core.Role, _ core.CardType) {
		if !e.TickTimeWarp() {
			return
		}
		e.ApplyBuff(&e.Combatant, core.BuffStrength, 2)
		fmt.Printf("  %v folds time shut: your turn ends and it gains 2 Strength. (Strength %d)\n",
			e.Name, e.Strength)
		if ctx := e.PowerCtx(); ctx != nil {
			ctx.EndPlayerTurn()
		}
	}
	return eater
}
