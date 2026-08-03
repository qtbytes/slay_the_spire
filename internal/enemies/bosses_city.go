package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The City's three bosses (Act 2): Bronze Automaton, The Champ, The Collector.
// HP and move order come from data/bosses.md; the numbers behind each move are
// the wiki's Ascension 0 values.

// NewBronzeAutomaton creates the Bronze Automaton (300 HP, Artifact 3).
//
// Its cycle never varies: Spawn Orbs first, then Flail → Boost → Flail → Boost
// → HYPER BEAM → Stunned, repeating from Flail.
func NewBronzeAutomaton(rng *core.Rng) *Enemy {
	const (
		idxSpawnOrbs = iota
		idxFlail
		idxBoost
		idxHyperBeam
		idxStunned
	)

	// The construction RNG is captured so Spawn Orbs can build its orbs.
	summonRng := rng
	step := 0

	ba := &Enemy{
		Combatant: core.Combatant{
			Name:   "Bronze Automaton",
			HP:     300,
			MAX_HP: 300,
		},
		currentIdx: idxSpawnOrbs,
		selectNext: func(_ *core.Rng, _ int) int {
			step++
			// Flail, Boost, Flail, Boost, HYPER BEAM, Stunned — then round again.
			switch (step - 1) % 6 {
			case 0, 2:
				return idxFlail
			case 1, 3:
				return idxBoost
			case 4:
				return idxHyperBeam
			default:
				return idxStunned
			}
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Spawn Orbs",
				Intent: IntentUnknown,
				Effect: func(e *Enemy, _ *core.Role) {
					e.Summon(NewBronzeOrb(summonRng), NewBronzeOrb(summonRng))
					fmt.Printf("  %v spawns two Bronze Orbs!\n", e.Name)
				},
			},
			{
				// index 1
				Name:   "Flail",
				Intent: IntentAttack,
				Hits:   2,
				Effect: func(e *Enemy, target *core.Role) {
					e.BeginAttackSequence()
					for range 2 {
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
				Name:   "Boost",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ApplyBuff(&e.Combatant, core.BuffStrength, 3)
					e.GainBlock(9)
					fmt.Printf("  %v boosts: 3 Strength and 9 Block.\n", e.Name)
				},
			},
			{
				// index 3
				Name:   "HYPER BEAM",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 45)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 45)
				},
			},
			{
				// index 4
				Name:   "Stunned",
				Intent: IntentStun,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v overheats and seizes up.\n", e.Name)
				},
			},
		},
	}
	ba.AddPower(core.PowerArtifact, 3)
	return ba
}

// NewBronzeOrb creates a Bronze Orb (52–57 HP), the Automaton's escort. It tries
// to lock away your best card once, then splits its time between shielding the
// Automaton and firing on you.
func NewBronzeOrb(rng *core.Rng) *Enemy {
	const (
		idxStasis = iota
		idxSupportBeam
		idxBeam
	)

	hp := uint(52 + rng.Intn(6)) // 52–57
	prevIdx, streak := -1, 0
	stasisUsed := false

	// The opening move is rolled from the same distribution as every other
	// turn — 75% Stasis, 17.5% Support Beam, 7.5% Beam — rather than always
	// being Stasis. Doubled to keep the weights whole.
	opening := core.WeightedIndex(rng, []int{150, 35, 15}) // [Stasis, Support Beam, Beam]

	orb := &Enemy{
		Combatant: core.Combatant{
			Name:   "Bronze Orb",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: opening,
		selectNext: func(rng *core.Rng, current int) int {
			if !stasisUsed && rng.Intn(100) < 75 {
				return idxStasis
			}
			if current == prevIdx {
				streak++
			} else {
				streak = 1
				prevIdx = current
			}
			w := []int{0, 70, 30} // [Stasis, Support Beam, Beam]
			if streak >= 2 && prevIdx > idxStasis {
				w[prevIdx] = 0
			}
			return core.WeightedIndex(rng, w)
		},
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Stasis",
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					stasisUsed = true
					if e.StolenCard != nil {
						return // one card at a time
					}
					card, pile := takeBestCard(target)
					if card == nil {
						fmt.Printf("  %v finds nothing to lock away.\n", e.Name)
						return
					}
					e.StolenCard = card
					fmt.Printf("  %v seals %s away from your %s. Kill the orb to get it back.\n", e.Name, card.Name, pile)
				},
			},
			{
				// index 1
				Name:   "Support Beam",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					ward := livingAlly(e, "Bronze Automaton")
					if ward == nil {
						ward = e
					}
					ward.GainBlock(12)
					fmt.Printf("  %v shields %v. (Block %d)\n", e.Name, ward.Name, ward.Block)
				},
			},
			{
				// index 2
				Name:   "Beam",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 8)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 8)
				},
			},
		},
	}
	// Breaking the orb releases whatever it was holding, straight to your hand.
	orb.OnDeath = func(e *Enemy, player *core.Role) {
		if e.StolenCard == nil || player == nil {
			return
		}
		player.Hand = append(player.Hand, e.StolenCard)
		fmt.Printf("  %s returns to your hand.\n", e.StolenCard.Name)
		e.StolenCard = nil
	}
	return orb
}

// takeBestCard removes and returns the highest-rarity card from the player's
// draw pile, or from the discard pile when the draw pile is empty — what Stasis
// steals. The pile it came from is returned for the log.
func takeBestCard(player *core.Role) (*core.Card, string) {
	pile, name := &player.DrawPile, "draw pile"
	if len(*pile) == 0 {
		pile, name = &player.DiscardPile, "discard pile"
	}
	if len(*pile) == 0 {
		return nil, ""
	}

	rank := func(r core.Rarity) int {
		switch r {
		case core.RarityRare:
			return 3
		case core.RarityUncommon:
			return 2
		case core.RarityCommon:
			return 1
		default:
			return 0
		}
	}
	best := 0
	for i, c := range *pile {
		if c != nil && rank(c.Rarity) > rank((*pile)[best].Rarity) {
			best = i
		}
	}
	card := (*pile)[best]
	*pile = append((*pile)[:best], (*pile)[best+1:]...)
	return card, name
}

// NewChamp creates The Champ (420 HP).
//
// Above half health it works through Taunt every fourth turn and otherwise
// rolls Heavy Slash 45 % / Face Slap 25 % / Defensive Stance 15 % / Gloat 15 %,
// never repeating a move and never taking the Stance more than twice all fight.
// Below half it flies into a rage — Anger, then Execute every third turn.
func NewChamp(_ *core.Rng) *Enemy {
	const (
		idxHeavySlash = iota
		idxFaceSlap
		idxDefensiveStance
		idxGloat
		idxTaunt
		idxAnger
		idxExecute
	)

	turn := 0
	stanceUses := 0
	enraged := false
	angerDone := false
	turnsSinceExecute := 0

	champ := &Enemy{
		Combatant: core.Combatant{
			Name:   "The Champ",
			HP:     420,
			MAX_HP: 420,
		},
		InnateDesc: "Enrages below half health",
		currentIdx: idxFaceSlap,
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Heavy Slash",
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
				Name:   "Face Slap",
				Intent: IntentAttackDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 12)
					e.ApplyBuff(&target.Combatant, core.BuffFrail, 2)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 2)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 12)
				},
			},
			{
				// index 2
				Name:   "Defensive Stance",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					stanceUses++
					e.GainBlock(15)
					e.AddPower(core.PowerMetallicize, 5)
					fmt.Printf("  %v takes a defensive stance: 15 Block and Metallicize 5.\n", e.Name)
				},
			},
			{
				// index 3
				Name:   "Gloat",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ApplyBuff(&e.Combatant, core.BuffStrength, 2)
					fmt.Printf("  %v gloats and gains 2 Strength.\n", e.Name)
				},
			},
			{
				// index 4
				Name:   "Taunt",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 2)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 2)
					fmt.Printf("  %v taunts you: 2 Weak and 2 Vulnerable.\n", e.Name)
				},
			},
			{
				// index 5
				Name:   "Anger",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ClearDebuffs()
					e.ApplyBuff(&e.Combatant, core.BuffStrength, 6)
					fmt.Printf("  %v roars, shrugs off every debuff and gains 6 Strength!\n", e.Name)
				},
			},
			{
				// index 6
				Name:   "Execute",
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

	// champFallback is bosses.md's chain for a move the Champ may not use:
	// Defensive Stance → Gloat → Face Slap → Heavy Slash → Face Slap.
	//
	// The whole share of a barred move passes to the one move after it. That is
	// not the same as dropping its weight and renormalising over the rest, which
	// would spread it proportionally: with Heavy Slash barred, Face Slap should
	// inherit all 45 points and answer 70% of rolls, not 45%.
	champFallback := map[int]int{
		idxDefensiveStance: idxGloat,
		idxGloat:           idxFaceSlap,
		idxFaceSlap:        idxHeavySlash,
		idxHeavySlash:      idxFaceSlap,
	}

	// champMoveAllowed reports whether the Champ may use a move this turn: never
	// the same one twice running, and never a third Defensive Stance.
	champMoveAllowed := func(idx, current int) bool {
		if idx == current {
			return false
		}
		return !(idx == idxDefensiveStance && stanceUses >= 2)
	}

	// roll picks one of the four ordinary moves, then walks the fallback chain
	// if that move is barred.
	roll := func(rng *core.Rng, current int) int {
		idx := core.WeightedIndex(rng, []int{45, 25, 15, 15}) // by action index
		// Only one move can be barred by the repeat rule and only Defensive
		// Stance by the cap, so this settles in a step or two; the bound just
		// guarantees termination.
		for range len(champFallback) + 1 {
			if champMoveAllowed(idx, current) {
				return idx
			}
			idx = champFallback[idx]
		}
		return idxHeavySlash
	}

	champ.selectNext = func(rng *core.Rng, current int) int {
		turn++
		if enraged {
			turnsSinceExecute++
			if !angerDone {
				angerDone = true
				return idxExecute // Anger is always followed by Execute
			}
			if turnsSinceExecute >= 3 {
				turnsSinceExecute = 0
				return idxExecute
			}
			return roll(rng, current)
		}
		if turn%4 == 0 {
			return idxTaunt
		}
		return roll(rng, current)
	}

	// Dropping below half health interrupts the plan: the next turn is Anger.
	champ.Refresh = func(e *Enemy, _ *core.Role) {
		if enraged || e.HP == 0 || e.HP*2 > e.MAX_HP {
			return
		}
		enraged = true
		turnsSinceExecute = 0
		e.currentIdx = idxAnger
	}
	return champ
}

// NewCollector creates The Collector (282 HP).
//
// It opens by summoning Torch Heads and lays down the Mega Debuff on turn 4.
// Otherwise it revives a fallen Torch Head, buffs the group, or throws a
// fireball — never reviving or buffing twice running, nor burning three times.
func NewCollector(rng *core.Rng) *Enemy {
	const (
		idxSpawn = iota
		idxFireball
		idxBuff
		idxMegaDebuff
		idxRevive
	)
	const maxTorchHeads = 2

	summonRng := rng
	turn := 0
	prevIdx, streak := -1, 0

	cl := &Enemy{
		Combatant: core.Combatant{
			Name:   "The Collector",
			HP:     282,
			MAX_HP: 282,
		},
		InnateDesc: "Commands Torch Heads",
		currentIdx: idxSpawn,
		actions: []EnemyAction{
			{
				// index 0
				Name:   "Spawn",
				Intent: IntentUnknown,
				Effect: func(e *Enemy, _ *core.Role) {
					summonTorchHeads(e, summonRng, maxTorchHeads)
				},
			},
			{
				// index 1
				Name:   "Fireball",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 18)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 18)
				},
			},
			{
				// index 2
				Name:   "Buff",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					for _, ally := range livingAllies(e) {
						ally.ApplyBuff(&ally.Combatant, core.BuffStrength, 3)
					}
					e.GainBlock(15)
					fmt.Printf("  %v empowers its court: 3 Strength each, and 15 Block for itself.\n", e.Name)
				},
			},
			{
				// index 3
				Name:   "Mega Debuff",
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 3)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 3)
					e.ApplyBuff(&target.Combatant, core.BuffFrail, 3)
					fmt.Printf("  %v crushes you with 3 Weak, 3 Vulnerable and 3 Frail!\n", e.Name)
				},
			},
			{
				// index 4
				Name:   "Revive",
				Intent: IntentUnknown,
				Effect: func(e *Enemy, _ *core.Role) {
					summonTorchHeads(e, summonRng, maxTorchHeads)
				},
			},
		},
	}
	cl.selectNext = func(rng *core.Rng, current int) int {
		turn++
		if current == prevIdx {
			streak++
		} else {
			streak = 1
			prevIdx = current
		}
		if turn == 3 {
			return idxMegaDebuff // the fourth turn of the fight
		}

		torchHeads := 0
		for _, ally := range livingAllies(cl) {
			if ally.Name == "Torch Head" {
				torchHeads++
			}
		}
		var w []int
		if torchHeads < maxTorchHeads {
			w = []int{0, 45, 30, 0, 25} // [Spawn, Fireball, Buff, Mega Debuff, Revive]
		} else {
			w = []int{0, 70, 30, 0, 0}
		}
		if prevIdx == idxFireball && streak >= 2 {
			w[idxFireball] = 0
		}
		if prevIdx == idxBuff {
			w[idxBuff] = 0
		}
		if prevIdx == idxRevive {
			w[idxRevive] = 0
		}
		if w[idxFireball]+w[idxBuff]+w[idxRevive] == 0 {
			return idxFireball
		}
		return core.WeightedIndex(rng, w)
	}
	return cl
}

// summonTorchHeads tops the Collector's escort back up to max.
func summonTorchHeads(e *Enemy, rng *core.Rng, max int) {
	living := 0
	for _, ally := range livingAllies(e) {
		if ally.Name == "Torch Head" {
			living++
		}
	}
	missing := max - living
	if missing <= 0 {
		fmt.Printf("  %v calls, but its Torch Heads already stand ready.\n", e.Name)
		return
	}
	for range missing {
		e.Summon(NewTorchHead(rng))
	}
	fmt.Printf("  %v summons %d Torch Head(s)!\n", e.Name, missing)
}

// NewTorchHead creates a Torch Head (38–40 HP), the Collector's minion. It only
// ever tackles.
func NewTorchHead(rng *core.Rng) *Enemy {
	hp := uint(38 + rng.Intn(3)) // 38–40

	return &Enemy{
		Combatant: core.Combatant{
			Name:   "Torch Head",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		selectNext: func(_ *core.Rng, _ int) int { return 0 },
		actions: []EnemyAction{
			{
				Name:   "Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 7)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 7)
				},
			},
		},
	}
}
