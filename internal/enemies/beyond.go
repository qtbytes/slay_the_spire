package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The Beyond's ordinary residents (Act 3). Numbers are Ascension 0, from
// act3.md and data/enemies.md.
//
// Where the City's enemies defended themselves (Flying, Plated Armor,
// Malleable), the Beyond's mostly punish time: the Transient fades on a timer,
// the Exploder burns a fuse, the Orb Walker grows every turn, and a Darkling
// you have already killed gets back up while its kin live. Those traits are
// Powers (core/power_beyond.go); an enemy here only applies them and reads
// them back.

// shuffleIntoDraw drops cards into the player's draw pile at random depths —
// where the Beyond's status-slingers put theirs, as opposed to the discard pile
// the City's used.
func shuffleIntoDraw(rng *core.Rng, player *core.Role, cards ...*core.Card) {
	for _, c := range cards {
		if c == nil {
			continue
		}
		i := 0
		if n := len(player.DrawPile); n > 0 {
			i = rng.Intn(n + 1)
		}
		player.DrawPile = append(player.DrawPile, nil)
		copy(player.DrawPile[i+1:], player.DrawPile[i:])
		player.DrawPile[i] = c
	}
}

// NewDarkling creates a Darkling (48–56 HP). They come in threes and are Life
// Linked: felling one only lays it out half-dead, and it climbs back to half
// health a turn later unless its kin fall with it.
//
// canChomp is false for the middle Darkling of the trio, which has no Chomp and
// splits its turns evenly between Nip and Harden instead.
func NewDarkling(rng *core.Rng, canChomp bool) *Enemy {
	const (
		idxNip = iota
		idxChomp
		idxHarden
		idxHalfDead
		idxReincarnate
	)

	hp := uint(48 + rng.Intn(9)) // 48–56
	// Nip's damage is rolled once, at the start of the fight, and holds for it.
	nip := uint(7 + rng.Intn(5)) // 7–11

	prevIdx, streak := -1, 0
	halfDead := false

	// Turn 1 is Nip or Harden, evenly.
	opening := idxNip
	if rng.Intn(2) == 1 {
		opening = idxHarden
	}

	d := &Enemy{
		Combatant: core.Combatant{
			Name:   "Darkling",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: opening,
		selectNext: func(rng *core.Rng, current int) int {
			// Being felled interrupts the pattern entirely: lie there a turn, then
			// come back, then resume as if from the start.
			switch current {
			case idxHalfDead:
				return idxReincarnate
			case idxReincarnate:
				prevIdx, streak = -1, 0
				if canChomp {
					return core.WeightedIndex(rng, []int{30, 40, 30})
				}
				return core.WeightedIndex(rng, []int{50, 0, 50})
			}

			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}

			w := []int{30, 40, 30} // [Nip, Chomp, Harden]
			if !canChomp {
				w = []int{50, 0, 50}
			}
			// Chomp and Harden never run back to back; Nip never three deep.
			if prevIdx == idxChomp {
				w[idxChomp] = 0
			}
			if prevIdx == idxHarden {
				w[idxHarden] = 0
			}
			if prevIdx == idxNip && streak >= 2 {
				w[idxNip] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Nip",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, nip)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, int(nip))
				},
			},
			{
				// index 1
				Name:   "Chomp",
				Intent: IntentAttack,
				Hits:   2,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 2 {
						e.DealDamage(&target.Combatant, 8)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 8)
				},
			},
			{
				// index 2
				Name:   "Harden",
				Intent: IntentDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					e.GainBlock(12)
					fmt.Printf("  %v hardens. (Block %d)\n", e.Name, e.Block)
				},
			},
			{
				// index 3
				Name:   "Half-Dead",
				Intent: IntentUnknown,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v lies broken, held together by the Life Link.\n", e.Name)
				},
			},
			{
				// index 4
				Name:   "Reincarnate",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					halfDead = false
					// It comes back as it was: what was stacked on the body that
					// fell — the Vulnerable that felled it, a Weak, the Strength
					// a Disarm took off — does not come back with it. The Life
					// Link is kept, because the Link is what raised it.
					cleared := e.ResetStatuses(core.PowerLifeLink)
					e.HP = max(1, e.MAX_HP/2)
					if cleared {
						fmt.Printf("  %v reincarnates, shedding everything it carried. (%d/%d)\n", e.Name, e.HP, e.MAX_HP)
						return
					}
					fmt.Printf("  %v reincarnates. (%d/%d)\n", e.Name, e.HP, e.MAX_HP)
				},
			},
		},
	}
	d.AddPower(core.PowerLifeLink, 1)

	// The Life Link holds only while one of its kin is still standing. Checked
	// against the live foe list, so the trio dying together stays dead.
	d.Undying = func(e *Enemy) bool {
		if e.Allies == nil {
			return false
		}
		for _, ally := range *e.Allies {
			if ally != e && ally != nil && ally.HP > 0 {
				return true
			}
		}
		return false
	}

	// Falling over replaces whatever the Darkling had lined up, so the player
	// sees Reincarnate coming rather than being surprised by it.
	d.Refresh = func(e *Enemy, _ *core.Role) {
		if e.HP > 0 || halfDead {
			return
		}
		halfDead = true
		e.Block = 0
		e.currentIdx = idxHalfDead
	}
	return d
}

// NewOrbWalker creates an Orb Walker (90–96 HP). It gains 3 Strength at the end
// of every turn, so the fight is a race: what it opens with is the least it
// will ever hit for.
func NewOrbWalker(rng *core.Rng) *Enemy {
	const (
		idxLaser = iota
		idxClaw
	)

	hp := uint(90 + rng.Intn(7)) // 90–96
	prevIdx, streak := -1, 0

	walker := &Enemy{
		Combatant: core.Combatant{
			Name:   "Orb Walker",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: core.WeightedIndex(rng, []int{60, 40}),
		selectNext: func(rng *core.Rng, current int) int {
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{60, 40} // [Laser, Claw]
			if streak >= 2 {
				w[prevIdx] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Laser",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
					shuffleIntoDraw(rng, target, core.MakeBurn())
					target.DiscardPile = append(target.DiscardPile, core.MakeBurn())
					fmt.Printf("  %v sears a Burn into your draw pile and another into your discard.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 1
				Name:   "Claw",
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
	walker.AddPower(core.PowerStrengthUp, 3)
	return walker
}

// NewRepulsor creates a Repulsor (29–35 HP), one of the Beyond's three Shapes.
// It mostly ignores you and fills your draw pile with Dazed.
func NewRepulsor(rng *core.Rng) *Enemy {
	const (
		idxBash = iota
		idxRepulse
	)

	hp := uint(29 + rng.Intn(7)) // 29–35
	prev := -1

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Repulsor",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: core.WeightedIndex(rng, []int{20, 80}),
		selectNext: func(rng *core.Rng, current int) int {
			prev = current
			w := []int{20, 80} // [Bash, Repulse]
			if prev == idxBash {
				w[idxBash] = 0 // never twice running
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Bash",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 11)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 11)
				},
			},
			{
				// index 1
				Name:   "Repulse",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					shuffleIntoDraw(rng, target, core.MakeDazed(), core.MakeDazed())
					fmt.Printf("  %v shoves 2 Dazed into your draw pile.\n", e.Name)
				},
			},
		},
	}
}

// exploderFuse is how many turns an Exploder lasts before detonating.
const exploderFuse = 3

// NewExploder creates an Exploder (30 HP), the Shape that is a countdown: two
// swipes, then it blows itself up in your face for 30.
func NewExploder(rng *core.Rng) *Enemy {
	const (
		idxSlam = iota
		idxExplode
	)

	hp := uint(30)
	turn := 0

	e := &Enemy{
		Combatant: core.Combatant{
			Name:   "Exploder",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: idxSlam,
		selectNext: func(_ *core.Rng, _ int) int {
			turn++
			if turn >= exploderFuse-1 {
				return idxExplode
			}
			return idxSlam
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Slam",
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
				Name:   "Explode",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 30)
					fmt.Printf("  %v is consumed by its own blast.\n", e.Name)
					e.HP = 0
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 30)
				},
			},
		},
	}
	e.AddPower(core.PowerExplosive, exploderFuse)
	return e
}

// spikerMaxBuffs is how many times a Spiker will sharpen itself before it gives
// up and simply attacks.
const spikerMaxBuffs = 6

// NewSpiker creates a Spiker (42–56 HP), the Shape that punishes you for
// hitting it — and sharpens itself between swipes.
func NewSpiker(rng *core.Rng) *Enemy {
	const (
		idxCut = iota
		idxSpike
	)

	hp := uint(42 + rng.Intn(15)) // 42–56
	prev := -1
	buffs := 0

	spiker := &Enemy{
		Combatant: core.Combatant{
			Name:   "Spiker",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: rng.Intn(2),
		selectNext: func(rng *core.Rng, current int) int {
			prev = current
			w := []int{50, 50} // [Cut, Spike]
			if prev == idxCut {
				w[idxCut] = 0 // never two cuts running
			}
			if buffs >= spikerMaxBuffs {
				w[idxSpike] = 0
				w[idxCut] = 50 // out of spikes: it just swings
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Cut",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 7)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 7)
				},
			},
			{
				// index 1
				Name:   "Spike",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					buffs++
					e.AddPower(core.PowerThorns, 2)
					fmt.Printf("  %v sharpens itself. (Thorns %d)\n", e.Name, e.PowerAmount(core.PowerThorns))
				},
			},
		},
	}
	spiker.AddPower(core.PowerThorns, 3)
	return spiker
}

// NewMaw creates The Maw (300 HP). It opens by making you Weak and Frail, then
// alternates between a flat 25 and a Nom that grows with every turn of the
// fight — the longer you take, the worse the swallowing gets.
func NewMaw(rng *core.Rng) *Enemy {
	const (
		idxRoar = iota
		idxDrool
		idxSlam
		idxNom
	)

	turn := 0

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "The Maw",
			HP:     300,
			MAX_HP: 300,
		},
		currentIdx: idxRoar, // always opens with Roar
		selectNext: func(rng *core.Rng, current int) int {
			switch current {
			case idxNom:
				return idxDrool // Drool always follows Nom
			case idxSlam:
				if rng.Intn(2) == 0 {
					return idxNom
				}
				return idxDrool
			default: // Roar and Drool both lead into Slam or Nom
				if rng.Intn(2) == 0 {
					return idxSlam
				}
				return idxNom
			}
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Roar",
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 3)
					e.ApplyBuff(&target.Combatant, core.BuffFrail, 3)
					fmt.Printf("  %v roars: 3 Weak and 3 Frail.\n", e.Name)
				},
			},
			{
				// index 1
				Name:   "Drool",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ApplyBuff(&e.Combatant, core.BuffStrength, 3)
					fmt.Printf("  %v drools and gains 3 Strength. (Strength %d)\n", e.Name, e.Strength)
				},
			},
			{
				// index 2
				Name:   "Slam",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 25)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 25)
				},
			},
			{
				// index 3
				Name:   "Nom",
				Intent: IntentAttack,
				Hits:   1,
				Effect: func(e *Enemy, target *core.Role) {
					hits := mawNomHits(turn)
					e.BeginAttackSequence()
					for range hits {
						e.DealDamage(&target.Combatant, 5)
					}
					e.EndAttackSequence()
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 5)
				},
			},
		},
		// Nom's bite count follows the turn number, so the counter has to advance
		// with the fight rather than with the move.
		PostTurn: func(e *Enemy) { turn++ },
		Refresh: func(e *Enemy, _ *core.Role) {
			e.actions[idxNom].Hits = mawNomHits(turn)
		},
	}
}

// mawNomHits is how many 5-damage bites a Nom lands on the given turn: half the
// turn number, rounded up (T in data/enemies.md), and never fewer than one.
func mawNomHits(turn int) int {
	return max(1, (turn+2)/2)
}

// NewSpireGrowth creates a Spire Growth (170 HP). Its Constrict does not wear
// off, so every turn it stays on costs the same damage again — and once you are
// already Constricted it stops asking and starts smashing.
func NewSpireGrowth(rng *core.Rng) *Enemy {
	const (
		idxQuickTackle = iota
		idxSmash
		idxConstrict
	)

	prevIdx, streak := -1, 0

	// barred reports whether an attack has already gone twice running: neither
	// attack may run three deep. (Constrict is not an attack and cannot repeat at
	// all, so the rule never reaches it.)
	barred := func(idx int) bool { return idx == prevIdx && streak >= 2 }

	// insteadOfConstrict is what the grip's half of the coin comes down as when
	// the grip cannot land: a Smash, unless Smash has itself just gone twice.
	insteadOfConstrict := func() int {
		if barred(idxSmash) {
			return idxQuickTackle
		}
		return idxSmash
	}

	growth := &Enemy{
		Combatant: core.Combatant{
			Name:   "Spire Growth",
			HP:     170,
			MAX_HP: 170,
		},
		// Turn one flips the same coin every later turn flips: the tackle or the
		// grip. Smash cannot open, because Smash is only ever what a grip that
		// cannot land turns into, and on turn one every grip lands.
		currentIdx: []int{idxQuickTackle, idxConstrict}[rng.Intn(2)],
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Quick Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 16)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 16)
				},
			},
			{
				// index 1
				Name:   "Smash",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 22)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 22)
				},
			},
			{
				// index 2
				Name:   "Constrict",
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					// A grip an Artifact tore off never landed: announcing it
					// anyway read as "(Constricted 0)".
					if e.ApplyBuff(&target.Combatant, core.BuffConstricted, 10) {
						fmt.Printf("  %v wraps around you. (Constricted %d)\n",
							e.Name, target.PowerAmount(core.PowerConstricted))
					}
				},
			},
		},
	}

	// Every turn is one coin flip: half the time the tackle, half the time the
	// grip. Smash is never rolled for — it is what the grip's half comes down as
	// when the grip cannot land, which is why a player who keeps shaking the grip
	// off is the only one who sees the bigger hit.
	growth.selectNext = func(rng *core.Rng, current int) int {
		if current == prevIdx {
			streak++
		} else {
			streak = 1
			prevIdx = current
		}
		if rng.Intn(2) == 0 && !barred(idxQuickTackle) {
			return idxQuickTackle
		}
		// The grip's half. A grip cannot follow a grip.
		if current == idxConstrict {
			return insteadOfConstrict()
		}
		return idxConstrict
	}
	// The other half of "a grip that cannot land becomes a Smash": the player is
	// Constricted already. This is checked as the intent is read rather than when
	// the move was picked, so cleansing the grip in the meantime brings it back.
	// Constricted never wears off on its own, so in practice this is what limits
	// the Growth to one grip per fight.
	growth.Refresh = func(e *Enemy, target *core.Role) {
		if e.currentIdx != idxConstrict || target == nil {
			return
		}
		if target.PowerAmount(core.PowerConstricted) > 0 {
			e.currentIdx = insteadOfConstrict()
		}
	}
	return growth
}

// NewTransient creates a Transient (999 HP). Its health is a joke — Fading is
// what kills it, five turns in — but its attack climbs by 10 every turn, and
// Shifting means the only way to blunt it is to hurt it.
func NewTransient(_ *core.Rng) *Enemy {
	turn := 1
	shifted := 0

	t := &Enemy{
		Combatant: core.Combatant{
			Name:   "Transient",
			HP:     999,
			MAX_HP: 999,
		},
		currentIdx: 0,
		selectNext: func(_ *core.Rng, _ int) int { return 0 },
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Attack",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, uint(transientDamage(turn)))
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, transientDamage(turn))
				},
			},
		},
	}
	t.AddPower(core.PowerFading, 5)
	t.AddPower(core.PowerShifting, 1)

	// Shifting: every point of HP it loses is a point of Strength gone until its
	// own turn is over, so damage dealt to it is also damage prevented.
	t.OnLoseHP = func(amount int) {
		if amount <= 0 {
			return
		}
		shifted += amount
		t.Strength -= amount
		fmt.Printf("  %v shifts. (Strength %d)\n", t.Name, t.Strength)
	}
	t.PostTurn = func(e *Enemy) {
		turn++
		if shifted > 0 {
			e.Strength += shifted
			shifted = 0
		}
	}
	return t
}

// transientDamage is the Transient's attack on the given turn: 30, then 10 more
// each turn it survives.
func transientDamage(turn int) int { return 30 + 10*(turn-1) }

// NewWrithingMass creates a Writhing Mass (160 HP). Malleable makes it harder
// to hit the longer you swing, and Reactive means the intent you planned around
// is not the one that lands — hitting it makes it think again.
func NewWrithingMass(rng *core.Rng) *Enemy {
	const (
		idxMegaDebuff = iota
		idxAttackDefend
		idxAttackDebuff
		idxAttack1
		idxAttack2
	)

	prev := -1
	megaUsed := false

	// Weights after the opening move: Mega Debuff 10, Attack/Defend 30,
	// Attack/Debuff 20, Attack 1 30, Attack 2 10.
	roll := func(rng *core.Rng, exclude int) int {
		w := []int{10, 30, 20, 30, 10}
		if megaUsed {
			w[idxMegaDebuff] = 0
		}
		if exclude >= 0 && exclude < len(w) {
			w[exclude] = 0
		}
		return core.WeightedIndex(rng, w)
	}

	mass := &Enemy{
		Combatant: core.Combatant{
			Name:   "Writhing Mass",
			HP:     160,
			MAX_HP: 160,
		},
		// The opening move is one of the three plain attacks, evenly.
		currentIdx: []int{idxAttack1, idxAttack2, idxAttackDebuff}[rng.Intn(3)],
		selectNext: func(rng *core.Rng, current int) int {
			prev = current
			return roll(rng, current)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Implant",
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					megaUsed = true
					target.Deck = append(target.Deck, core.MakeParasite())
					fmt.Printf("  %v implants a Parasite in your deck.\n", e.Name)
				},
			},
			{
				// index 1
				Name:   "Flail",
				Intent: IntentAttackDefend,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 15)
					e.GainBlock(16)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 15)
				},
			},
			{
				// index 2
				Name:   "Wither",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 10)
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 2)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 2)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 10)
				},
			},
			{
				// index 3
				Name:   "Multi-Strike",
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
				// index 4
				Name:   "Strong Strike",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 32)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 32)
				},
			},
		},
	}
	mass.AddPower(core.PowerMalleable, 3)
	mass.AddPower(core.PowerReactive, 1)

	// Reactive: every attack that lands on it makes it pick again. It hangs off
	// the same trigger as its Malleable — the hit itself, before Block has had
	// its say — so a hit the Mass soaks still changes its mind, and a multi-hit
	// card sends it through an intent per hit.
	mass.OnAttacked = func(int) {
		if mass.HP == 0 {
			return
		}
		mass.currentIdx = roll(rng, prev)
		fmt.Printf("  %v recoils and changes its mind.\n", mass.Name)
	}
	return mass
}

// NewJawWormHard creates the Act 3 Jaw Worm: the same worm the Exordium had,
// but it arrives having already Bellowed and picks its opening move freely
// rather than always leading with Chomp.
func NewJawWormHard(rng *core.Rng) *Enemy {
	worm := NewJawWorm(rng)
	worm.ApplyBuff(&worm.Combatant, core.BuffStrength, 3)
	worm.GainBlock(6)
	worm.currentIdx = core.WeightedIndex(rng, []int{25, 30, 45}) // [Chomp, Thrash, Bellow]
	worm.InnateDesc = "Arrives already Bellowed"
	return worm
}
