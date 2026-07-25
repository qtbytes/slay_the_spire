package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/core"
)

func makeBurn(upgraded bool) *core.Card {
	b := core.MakeBurn()
	if upgraded {
		b.Upgrade()
	}
	return b
}

// NewSlimeBoss creates the Act 1 Slime Boss.
//
// Behavior:
//   - Cycles Goop Spray -> Preparing -> Slam.
//   - When at 50% HP or below, splits into one Spike Slime (L) and one Acid Slime (L).
//   - Each child inherits the boss's current HP.
func NewSlimeBoss(rng *core.Rng) *Enemy {
	hp := uint(140) // fixed (A9: 150)

	sb := &Enemy{
		Combatant: core.Combatant{
			Name:   "Slime Boss",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0,
		SplitHP:    hp / 2,
		selectNext: func(_ *core.Rng, current int) int {
			switch current {
			case 0:
				return 1 // Goop Spray -> Preparing
			case 1:
				return 2 // Preparing -> Slam
			default:
				return 0 // Slam -> Goop Spray
			}
		},
		actions: []EnemyAction{
			{
				Name:   "Goop Spray",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					target.DiscardPile = append(target.DiscardPile,
						core.MakeSlimed(), core.MakeSlimed(), core.MakeSlimed())
					fmt.Printf("  %v sprays goop: adds 3 Slimed to your discard.\n", e.Name)
				},
			},
			{
				Name:   "Preparing",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v is preparing a massive slam!\n", e.Name)
				},
			},
			{
				Name:   "Slam",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 35)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 35)
				},
			},
		},
	}

	sb.OnSplit = func(e *Enemy, rng *core.Rng) []*Enemy {
		fmt.Printf("  %v splits into a Spike Slime (L) and an Acid Slime (L)!\n", e.Name)

		childHP := e.HP

		spike := NewSpikeSlimeL(rng)
		acid := NewAcidSlimeL(rng)

		spike.HP, spike.MAX_HP = childHP, childHP
		acid.HP, acid.MAX_HP = childHP, childHP
		// Re-key each child's split threshold off its inherited HP; otherwise it
		// keeps the value computed from its own construction RNG and re-splits at
		// the wrong HP.
		spike.SplitHP = childHP / 2
		acid.SplitHP = childHP / 2

		return []*Enemy{spike, acid}
	}

	return sb
}

// NewHexaghost creates the Act 1 Hexaghost.
//
// Behavior:
//   - Always begins with Activate, then Divider.
//   - Afterwards cycles:
//     Sear -> Tackle -> Sear -> Inflame -> Tackle -> Sear -> Inferno
//   - Divider damage is based on the player's current HP:
//     H = (player current HP / 12) + 1, repeated 6 times.
//   - Inferno adds 3 Burn to the discard and empowers future Sear burns.
//   - Sear adds Burn+ after Inferno has been used.
func NewHexaghost(rng *core.Rng) *Enemy {
	hp := uint(250) // fixed (A9: 264)

	seq := []int{1, 3, 4, 3, 2, 4, 3, 5} // Divider, Sear, Tackle, Sear, Inflame, Tackle, Sear, Inferno
	pos := 0
	infernoUsed := false

	upgradeBurnsInPile := func(pile []*core.Card) {
		core.UpgradeBurns(pile)
	}

	hg := &Enemy{
		Combatant: core.Combatant{
			Name:   "Hexaghost",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // Activate
		selectNext: func(_ *core.Rng, current int) int {
			if current == 0 {
				return seq[0]
			}
			pos++
			if pos >= len(seq) {
				pos = 1 // keep Divider only as the first post-activate move
			}
			return seq[pos]
		},
		actions: []EnemyAction{
			{
				Name:   "Activate",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v ignites its ghostly flames.\n", e.Name)
				},
			},
			{
				Name:   "Divider",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					h := int(target.HP)/12 + 1
					for range 6 {
						e.DealDamage(&target.Combatant, uint(h))
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					h := int(target.HP)/12 + 1
					return e.CalcDamage(&target.Combatant, h)
				},
				Hits: 6,
			},
			{
				Name:   "Inflame",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					e.ApplyBuff(&e.Combatant, core.BuffStrength, 2)
					e.GainBlock(12)
					fmt.Printf("  %v inflames itself: gains 2 Strength and 12 Block.\n", e.Name)
				},
			},
			{
				Name:   "Sear",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 6)
					target.DiscardPile = append(target.DiscardPile, makeBurn(infernoUsed))
					if infernoUsed {
						fmt.Printf("  %v sears you: adds 1 Burn+ to your discard.\n", e.Name)
					} else {
						fmt.Printf("  %v sears you: adds 1 Burn to your discard.\n", e.Name)
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 6)
				},
			},
			{
				Name:   "Tackle",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 5)
					e.DealDamage(&target.Combatant, 5)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 5)
				},
				Hits: 2,
			},
			{
				Name:   "Inferno",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					for range 6 {
						e.DealDamage(&target.Combatant, 2)
					}
					// Add the 3 Burns first, then upgrade all Burns — including the
					// ones just added — so Inferno truly empowers every Burn.
					target.DiscardPile = append(target.DiscardPile,
						makeBurn(false), makeBurn(false), makeBurn(false))
					upgradeBurnsInPile(target.Hand)
					upgradeBurnsInPile(target.DrawPile)
					upgradeBurnsInPile(target.DiscardPile)
					infernoUsed = true
					fmt.Printf("  %v unleashes Inferno: upgrades Burns in your draw/discard piles, adds 3 Burn to your discard, and empowers future burns.\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 2)
				},
				Hits: 6,
			},
		},
	}

	return hg
}

// NewGuardian creates the Act 1 Guardian.
//
// Behavior:
//   - Starts in Offensive Mode and cycles:
//     Charge Up -> Fierce Bash -> Vent Steam -> Whirlwind
//   - After taking threshold damage, immediately shifts to Defensive Mode,
//     gains 20 Block, then cycles:
//     Close Up -> Roll Attack -> Twin Slam -> back to Offensive Mode
//   - Threshold starts at 30 and increases by 10 after each mode shift.
//   - Sharp Hide deals 3 damage whenever the player attacks while Guardian is defensive.
func NewGuardian(rng *core.Rng) *Enemy {
	hp := uint(240) // fixed (A9: 250)

	offensive := true
	threshold := 30
	damageTakenInMode := 0
	defPos := 0
	offPos := 0

	g := &Enemy{
		Combatant: core.Combatant{
			Name:   "The Guardian",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // Charge Up
		actions: []EnemyAction{
			{
				Name:   "Charge Up",
				Intent: IntentBuffDefend,
				Effect: func(e *Enemy, _ *core.Role) {
					e.GainBlock(9)
					fmt.Printf("  %v charges up and gains 9 Block.\n", e.Name)
				},
			},
			{
				Name:   "Fierce Bash",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 32)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 32)
				},
			},
			{
				Name:   "Vent Steam",
				Intent: IntentDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					e.ApplyBuff(&target.Combatant, core.BuffWeak, 2)
					e.ApplyBuff(&target.Combatant, core.BuffVulnerable, 2)
					fmt.Printf("  %v vents steam: applies 2 Weak and 2 Vulnerable.\n", e.Name)
				},
			},
			{
				Name:   "Whirlwind",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					for range 4 {
						e.DealDamage(&target.Combatant, 5)
					}
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 5)
				},
				Hits: 4,
			},
			{
				Name:   "Close Up",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					fmt.Printf("  %v curls into Defensive Mode. Sharp Hide is active.\n", e.Name)
				},
			},
			{
				Name:   "Roll Attack",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 9)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 9)
				},
			},
			{
				Name:   "Twin Slam",
				Intent: IntentAttack,
				Effect: func(e *Enemy, target *core.Role) {
					e.DealDamage(&target.Combatant, 8)
					e.DealDamage(&target.Combatant, 8)
					offensive = true
					offPos = 2 // next selectNext returns Whirlwind
					e.InnateDesc = ""
					e.OnPlayerCardPlayed = nil
					fmt.Printf("  %v breaks out of Defensive Mode!\n", e.Name)
				},
				Damage: func(e *Enemy, target *core.Role) int {
					return e.CalcDamage(&target.Combatant, 8)
				},
				Hits: 2,
			},
		},
	}

	g.selectNext = func(_ *core.Rng, current int) int {
		if offensive {
			order := []int{0, 1, 2, 3}
			offPos = (offPos + 1) % len(order)
			return order[offPos]
		}
		order := []int{4, 5, 6}
		defPos = (defPos + 1) % len(order)
		return order[defPos]
	}

	g.OnLoseHP = func(hpLost int) {
		if !offensive || hpLost <= 0 {
			return
		}
		damageTakenInMode += hpLost
		if damageTakenInMode >= threshold {
			offensive = false
			damageTakenInMode = 0
			threshold += 10
			defPos = 0
			g.currentIdx = 4 // Close Up
			g.GainBlock(20)
			g.InnateDesc = "Sharp Hide 3 (damages you when you play Attack cards)"
			g.OnPlayerCardPlayed = func(e *Enemy, target *core.Role, cardType core.CardType) {
				if cardType == core.TypeAttack && target != nil {
					fmt.Printf("  %v's Sharp Hide lashes out for 3 damage.\n", e.Name)
					target.TakeRawDamage(3)
				}
			}
			fmt.Printf("  %v shifts into Defensive Mode and gains 20 Block!\n", g.Name)
		}
	}

	return g
}
