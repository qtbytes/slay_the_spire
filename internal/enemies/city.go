package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The City's ordinary residents (Act 2). Numbers are Ascension 0, from
// data/act2.md and the wiki's per-enemy pages.
//
// Three of them lean on powers the Exordium never needed: Flying (Byrd),
// Plated Armor (Shelled Parasite) and Malleable (Snake Plant). Those live in
// core/power.go — an enemy here only applies them and reads them back.

// NewByrd creates a Byrd (25–30 HP), airborne until enough attacks land.
//
// Airborne it rolls Peck 50 % / Caw 30 % / Swoop 20 %, never using Caw or Swoop
// twice running nor Peck three times. Knocked out of the air it loses a turn,
// headbutts, then takes off again.
func NewByrd(rng *core.Rng) *Enemy {
	const (
		idxPeck = iota
		idxCaw
		idxSwoop
		idxHeadbutt
		idxGoAirborne
		idxStunned
	)
	const flyingStacks = 3

	hp := uint(25 + rng.Intn(6)) // 25–30
	prevIdx, streak := -1, 0
	grounded := false

	// Turn 1 is Peck or Caw only — never Swoop — at 62.5% / 37.5%, i.e. 5:3.
	opening := idxPeck
	if core.WeightedIndex(rng, []int{5, 3}) == 1 {
		opening = idxCaw
	}

	byrd := &Enemy{
		Combatant: core.Combatant{
			Name:   "Byrd",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: opening,
		selectNext: func(rng *core.Rng, current int) int {
			// Grounded: lose the turn, headbutt, then climb back up.
			switch current {
			case idxStunned:
				return idxHeadbutt
			case idxHeadbutt:
				return idxGoAirborne
			}

			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{50, 30, 20} // [Peck, Caw, Swoop]
			if prevIdx == idxPeck && streak >= 2 {
				w[idxPeck] = 0
			}
			if prevIdx == idxCaw {
				w[idxCaw] = 0
			}
			if prevIdx == idxSwoop {
				w[idxSwoop] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Peck",
				Intent: IntentAttack,
				Hits:   5,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 5 {
						e.DealDamage(&target.Combatant, 1)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 1)
				},
			},
			{
				// index 1
				Name:   "Caw",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ApplyBuff(&e.Combatant, core.BuffStrength, 1)
					fmt.Printf("  %v caws and gains 1 Strength.\n", e.Name)
				},
			},
			{
				// index 2
				Name:   "Swoop",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 12)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 12)
				},
			},
			{
				// index 3
				Name:   "Headbutt",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 3)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 3)
				},
			},
			{
				// index 4
				Name:   "Go Airborne",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					grounded = false
					e.AddPower(core.PowerFlying, flyingStacks)
					fmt.Printf("  %v takes to the air again. (Flying %d)\n", e.Name, e.PowerAmount(core.PowerFlying))
				},
			},
			{
				// index 5
				Name:   "Stunned",
				Intent: IntentStun,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v flaps on the ground, stunned.\n", e.Name)
				},
			},
		},
	}
	byrd.AddPower(core.PowerFlying, flyingStacks)

	// Losing the last Flying stack interrupts whatever was planned: the fall is
	// the Byrd's next turn, so the intent flips as soon as the stacks run out.
	byrd.Refresh = func(e *Enemy, _ *core.Role) {
		if e.PowerAmount(core.PowerFlying) > 0 || grounded {
			return
		}
		grounded = true
		prevIdx, streak = -1, 0
		e.currentIdx = idxStunned
	}
	return byrd
}

// NewChosen creates a Chosen (95–98 HP), the City's caster.
//
// It opens Poke → Hex, then alternates a debuff turn (Debilitate or Drain) with
// an attack turn (Poke or Zap).
func NewChosen(rng *core.Rng) *Enemy {
	const (
		idxPoke = iota
		idxHex
		idxDebilitate
		idxDrain
		idxZap
	)

	hp := uint(95 + rng.Intn(4)) // 95–98
	step := 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Chosen",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: idxPoke,
		selectNext: func(rng *core.Rng, _ int) int {
			step++
			switch {
			case step == 1:
				return idxHex
			case step%2 == 0: // debuff turn
				if rng.Intn(2) == 0 {
					return idxDebilitate
				}
				return idxDrain
			default: // attack turn
				if rng.Intn(100) < 60 {
					return idxPoke
				}
				return idxZap
			}
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Poke",
				Intent: IntentAttack,
				Hits:   2,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 2 {
						e.DealDamage(&target.Combatant, 5)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 5)
				},
			},
			{
				// index 1
				Name:   "Hex",
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					// Through ApplyBuff, not AddPower, so an Artifact charge can
					// absorb it like any other debuff the Chosen lands.
					if !e.ApplyBuff(&target.Combatant, core.BuffHex, 1) {
						return
					}
					fmt.Printf("  %v hexes %v: non-Attack cards now shuffle Dazed into your draw pile.\n", e.Name, target.Name)
				},
			},
			{
				// index 2
				Name:   "Debilitate",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 2)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 3
				Name:   "Drain",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 3)
					e.ApplyBuff(&e.Combatant, core.BuffStrength, 3)
					fmt.Printf("  %v drains %v: 3 Weak, and gains 3 Strength.\n", e.Name, target.Name)
				},
			},
			{
				// index 4
				Name:   "Zap",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 18)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 18)
				},
			},
		},
	}
}

// NewShelledParasite creates a Shelled Parasite (68–71 HP) behind Plated Armor
// 14. It never opens with Fell, then rolls Double Strike 40 % / Life Suck 40 % /
// Fell 20 %, and loses the turn its armour finally cracks.
func NewShelledParasite(rng *core.Rng) *Enemy {
	const (
		idxDoubleStrike = iota
		idxLifeSuck
		idxFell
		idxStunned
	)

	// The shell is already on when the fight opens. Plated Armor only plates its
	// owner at the end of a turn, so without this the first player turn would
	// meet a bare parasite and every turn after it a 14-Block one — the one turn
	// the armour is advertised but not there.
	const platedArmor = 14

	hp := uint(68 + rng.Intn(4)) // 68–71
	prevIdx, streak := -1, 0
	armourBroken := false

	// Turn 1 is an even split between Double Strike and Life Suck.
	opening := idxDoubleStrike
	if rng.Intn(2) == 1 {
		opening = idxLifeSuck
	}

	sp := &Enemy{
		Combatant: core.Combatant{
			Name:   "Shelled Parasite",
			HP:     hp,
			MAX_HP: hp,
			Block:  platedArmor,
		},
		currentIdx: opening,
		selectNext: func(rng *core.Rng, current int) int {
			if current == idxStunned {
				// The stun costs one turn; the pattern resumes afterwards.
				prevIdx, streak = -1, 0
			} else if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{40, 40, 20} // [Double Strike, Life Suck, Fell]
			if prevIdx == idxDoubleStrike && streak >= 2 {
				w[idxDoubleStrike] = 0
			}
			if prevIdx == idxLifeSuck && streak >= 2 {
				w[idxLifeSuck] = 0
			}
			if prevIdx == idxFell {
				w[idxFell] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Double Strike",
				Intent: IntentAttack,
				Hits:   2,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 2 {
						e.DealDamage(&target.Combatant, 6)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 6)
				},
			},
			{
				// index 1
				Name:   "Life Suck",
				Intent: IntentAttackBuff,
				Effect: func(e *Enemy, target *core.Role) {
					before := target.HP
					e.DealDamage(&target.Combatant, 10)
					if healed := before - target.HP; healed > 0 {
						e.HP = min(e.HP+healed, e.MAX_HP)
						fmt.Printf("  %v drinks the wound and heals %d HP. (%d/%d)\n", e.Name, healed, e.HP, e.MAX_HP)
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 2
				Name:   "Fell",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 18)
					e.ApplyBuff(&target.Combatant, core.BuffFrail, 2)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 18)
				},
			},
			{
				// index 3
				Name:   "Stunned",
				Intent: IntentStun,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v recoils from its shattered armour.\n", e.Name)
				},
			},
		},
	}
	sp.AddPower(core.PowerPlatedArmor, platedArmor)

	// Cracking the shell costs the parasite its next turn — once per combat.
	sp.Refresh = func(e *Enemy, _ *core.Role) {
		if armourBroken || e.PowerAmount(core.PowerPlatedArmor) > 0 {
			return
		}
		armourBroken = true
		e.currentIdx = idxStunned
	}
	return sp
}

// NewSphericGuardian creates a Spheric Guardian: 20 HP behind 40 Block that
// Barricade keeps, and 3 Artifact against debuffs. It opens Activate, then the
// debuff attack, then alternates Slam and Harden forever.
func NewSphericGuardian(_ *core.Rng) *Enemy {
	const (
		idxActivate = iota
		idxAttackDebuff
		idxSlam
		idxHarden
	)

	sg := &Enemy{
		Combatant: core.Combatant{
			Name:   "Spheric Guardian",
			HP:     20,
			MAX_HP: 20,
			Block:  40,
		},
		currentIdx: idxActivate,
		selectNext: func(_ *core.Rng, current int) int {
			switch current {
			case idxActivate:
				return idxAttackDebuff
			case idxHarden:
				return idxSlam
			default:
				return idxHarden
			}
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Activate",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					e.GainBlock(25)
					fmt.Printf("  %v hardens its shell. (Block %d)\n", e.Name, e.Block)
				},
			},
			{
				// index 1
				Name:   "Attack-Debuff",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
					e.ApplyBuff(&target.Combatant, core.BuffFrail, 5)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 2
				Name:   "Slam",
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
			{
				// index 3
				Name:   "Harden",
				Intent: IntentAttackDefend,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
					e.GainBlock(15)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
		},
	}
	sg.AddPower(core.PowerBarricade, 1)
	sg.AddPower(core.PowerArtifact, 3)
	return sg
}

// NewSnakePlant creates a Snake Plant (75–78 HP) with Malleable 3: every attack
// that lands hardens it a little more. Chomp Chomp 65 % / Enfeebling Spores 35 %,
// neither repeated past its limit.
func NewSnakePlant(rng *core.Rng) *Enemy {
	const (
		idxChomp = iota
		idxSpores
	)

	hp := uint(75 + rng.Intn(4)) // 75–78
	prevIdx, streak := -1, 0

	sp := &Enemy{
		Combatant: core.Combatant{
			Name:   "Snake Plant",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: idxChomp,
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{65, 35} // [Chomp Chomp, Enfeebling Spores]
			if prevIdx == idxChomp && streak >= 2 {
				w[idxChomp] = 0
			}
			if prevIdx == idxSpores {
				w[idxSpores] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Chomp Chomp",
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
				// index 1
				Name:   "Enfeebling Spores",
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffFrail, 2)
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 2)
					fmt.Printf("  %v releases spores: 2 Frail and 2 Weak.\n", e.Name)
				},
			},
		},
	}
	sp.AddPower(core.PowerMalleable, 3)
	return sp
}

// NewSnecko creates a Snecko (114–119 HP). Its opening glare confuses the
// player for the rest of the combat; after that it bites 60 % / tail whips 40 %,
// never biting three times running.
func NewSnecko(rng *core.Rng) *Enemy {
	const (
		idxGlare = iota
		idxBite
		idxTailWhip
	)

	hp := uint(114 + rng.Intn(6)) // 114–119
	prevIdx, streak := -1, 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Snecko",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: idxGlare,
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{0, 60, 40} // [Perplexing Glare (once), Bite, Tail Whip]
			if prevIdx == idxBite && streak >= 2 {
				w[idxBite] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Perplexing Glare",
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					// Through ApplyBuff so an Artifact charge can absorb it.
					if !e.ApplyBuff(&target.Combatant, core.BuffConfused, 1) {
						return
					}
					fmt.Printf("  %v stares you down: your card costs are randomized.\n", e.Name)
				},
			},
			{
				// index 1
				Name:   "Bite",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 15)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 15)
				},
			},
			{
				// index 2
				Name:   "Tail Whip",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 8)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 2)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 8)
				},
			},
		},
	}
}

// NewCenturion creates a Centurion (76–79 HP). It slashes 65 % of the time and
// otherwise shields its Mystic — or, once the Mystic is dead, drops the shield
// and flails instead. Never the same move three times running.
func NewCenturion(rng *core.Rng) *Enemy {
	const (
		idxSlash = iota
		idxProtect
		idxFury
	)

	hp := uint(76 + rng.Intn(4)) // 76–79
	prevIdx, streak := -1, 0

	cn := &Enemy{
		Combatant: core.Combatant{
			Name:   "Centurion",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: idxSlash,
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Slash",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 12)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 12)
				},
			},
			{
				// index 1
				Name:   "Protect",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					ward := livingAlly(e, "Mystic")
					if ward == nil {
						ward = e
					}
					ward.GainBlock(15)
					fmt.Printf("  %v raises its shield over %v. (Block %d)\n", e.Name, ward.Name, ward.Block)
				},
			},
			{
				// index 2
				Name:   "Fury",
				Intent: IntentAttack,
				Hits:   3,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 3 {
						e.DealDamage(&target.Combatant, 6)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 6)
				},
			},
		},
	}
	cn.selectNext = func(rng *core.Rng, current int) int {
		if current == prevIdx {
			streak++
		} else {
			streak = 1
			prevIdx = current
		}
		// With no Mystic left to shield, Protect gives way to Fury.
		second := idxProtect
		if livingAlly(cn, "Mystic") == nil {
			second = idxFury
		}
		w := make([]int, 3)
		w[idxSlash] = 65
		w[second] = 35
		if streak >= 2 && prevIdx >= 0 {
			w[prevIdx] = 0
		}
		return core.WeightedIndex(rng, w)
	}
	return cn
}

// NewMystic creates a Mystic (48–55 HP), the Centurion's healer. It heals the
// pair whenever anyone is missing enough HP to make it worthwhile, and
// otherwise attacks 60 % / buffs 40 %.
func NewMystic(rng *core.Rng) *Enemy {
	const (
		idxAttack = iota
		idxBuff
		idxHeal
	)
	const healAmount = 16

	hp := uint(48 + rng.Intn(8)) // 48–55
	prevIdx, streak := -1, 0

	my := &Enemy{
		Combatant: core.Combatant{
			Name:   "Mystic",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: idxAttack,
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Attack",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 8)
					e.ApplyBuff(&target.Combatant, core.BuffFrail, 2)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 8)
				},
			},
			{
				// index 1
				Name:   "Buff",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					for _, ally := range livingAllies(e) {
						ally.ApplyBuff(&ally.Combatant, core.BuffStrength, 2)
					}
					fmt.Printf("  %v chants: every enemy gains 2 Strength.\n", e.Name)
				},
			},
			{
				// index 2
				Name:   "Heal",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					for _, ally := range livingAllies(e) {
						before := ally.HP
						ally.HP = min(ally.HP+healAmount, ally.MAX_HP)
						if ally.HP > before {
							fmt.Printf("  %v heals %v for %d HP. (%d/%d)\n", e.Name, ally.Name, ally.HP-before, ally.HP, ally.MAX_HP)
						}
					}
				},
			},
		},
	}
	my.selectNext = func(rng *core.Rng, current int) int {
		if current == prevIdx {
			streak++
		} else {
			streak = 1
			prevIdx = current
		}
		// A wounded ally outranks everything else, up to twice running.
		if woundedAlly(my, healAmount) && !(prevIdx == idxHeal && streak >= 2) {
			return idxHeal
		}
		w := []int{60, 40, 0} // [Attack, Buff, Heal]
		if streak >= 2 && prevIdx >= 0 && prevIdx < len(w) {
			w[prevIdx] = 0
		}
		return core.WeightedIndex(rng, w)
	}
	return my
}

// NewMugger creates a Mugger (48–51 HP): a Looter that hits harder and hides
// behind more Block before vanishing with the gold it stole.
//
//   - Turns 1–2: Mug
//   - Turn 3   : 50 % Lunge, else Smoke Bomb
//   - then     : Smoke Bomb after Lunge, Escape after Smoke Bomb
func NewMugger(rng *core.Rng) *Enemy {
	const (
		idxLunge = iota
		idxMug
		idxSmokeBomb
		idxEscape
	)
	const stealPerHit = 15

	hp := uint(48 + rng.Intn(5)) // 48–52
	step := 0

	steal := func(e *Enemy, target *core.Role) {
		if target.OnGoldStolen == nil {
			return
		}
		target.OnGoldStolen(stealPerHit)
		e.GoldStolen += stealPerHit
	}

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Mugger",
			HP:     hp,
			MAX_HP: hp,
		},
		InnateDesc: "Thievery 15 (steals 15 gold per hit)",
		currentIdx: idxMug,
		selectNext: func(rng *core.Rng, current int) int {
			step++
			switch step {
			case 1:
				return idxMug
			case 2:
				if rng.Intn(2) == 0 {
					return idxLunge
				}
				return idxSmokeBomb
			case 3:
				if current == idxLunge {
					return idxSmokeBomb
				}
				return idxEscape
			default:
				return idxEscape
			}
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Lunge",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 16)
					steal(e, target)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 16)
				},
			},
			{
				// index 1
				Name:   "Mug",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
					steal(e, target)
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
					e.GainBlock(11)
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
}

// ─── Shared ally helpers ─────────────────────────────────────────────────────

// livingAllies returns every enemy still standing in this fight, including e
// itself. A solo enemy (Allies unset) is its own only ally.
func livingAllies(e *Enemy) []*Enemy {
	if e == nil {
		return nil
	}
	if e.Allies == nil {
		return []*Enemy{e}
	}
	out := make([]*Enemy, 0, len(*e.Allies))
	for _, ally := range *e.Allies {
		if ally != nil && ally.HP > 0 {
			out = append(out, ally)
		}
	}
	return out
}

// livingAlly returns the living ally with the given name, or nil.
func livingAlly(e *Enemy, name string) *Enemy {
	for _, ally := range livingAllies(e) {
		if ally != e && ally.Name == name {
			return ally
		}
	}
	return nil
}

// woundedAlly reports whether anyone in the fight is missing at least amount HP.
func woundedAlly(e *Enemy, amount uint) bool {
	for _, ally := range livingAllies(e) {
		if ally.MAX_HP-ally.HP >= amount {
			return true
		}
	}
	return false
}

// The Masked Bandits — Pointy, Romeo and Bear — appear only in the City's
// Masked Bandits event, never in a normal encounter pool. Each has a fixed
// opening move and then alternates, so the fight is fully readable once the
// first round is over.

// NewPointy creates Pointy (30 HP), the simplest of the three: the same
// two-hit jab every turn, forever.
func NewPointy(rng *core.Rng) *Enemy {
	const hp = 30

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Pointy",
			HP:     hp,
			MAX_HP: hp,
		},
		selectNext: func(*core.Rng, int) int { return 0 },
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Pointy Special",
				Intent: IntentAttack,
				Hits:   2,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 2 {
						e.DealDamage(&target.Combatant, 5)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 5)
				},
			},
		},
	}
}

// NewRomeo creates Romeo (35–39 HP). He opens by taunting, then alternates the
// weakening slash with the heavier cross slash.
func NewRomeo(rng *core.Rng) *Enemy {
	hp := uint(35 + rng.Intn(5)) // 35–39

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Romeo",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // always opens with Mock
		selectNext: func(_ *core.Rng, current int) int {
			// Mock → Agonizing Slash → Cross Slash → Agonizing Slash → …
			if current == 1 {
				return 2
			}
			return 1
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Mock",
				Intent: IntentBuff,
				Effect: func(e *Enemy, target *core.Role) {
					// Pure taunt: it costs the player nothing but the turn.
				},
			},
			{
				// index 1
				Name:   "Agonizing Slash",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 2)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 2
				Name:   "Cross Slash",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 15)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 15)
				},
			},
		},
	}
}

// NewBear creates Bear (38–42 HP). It opens with the hug that saps your
// Dexterity, then alternates a blocking lunge with a heavy maul — which is why
// it is the one worth killing first.
func NewBear(rng *core.Rng) *Enemy {
	hp := uint(38 + rng.Intn(5)) // 38–42

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Bear",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // always opens with Bear Hug
		selectNext: func(_ *core.Rng, current int) int {
			// Bear Hug → Lunge → Maul → Lunge → …
			if current == 1 {
				return 2
			}
			return 1
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Bear Hug",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffDexterity, -2)
				},
			},
			{
				// index 1
				Name:   "Lunge",
				Intent: IntentAttackDefend,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 9)
					e.GainBlock(9)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 9)
				},
			},
			{
				// index 2
				Name:   "Maul",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 18)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 18)
				},
			},
		},
	}
}
