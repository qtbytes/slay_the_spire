package enemies

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The Exordium's bosses (Act 1): the Slime Boss, the Hexaghost and the
// Guardian. Numbers are Ascension 0, from data/bosses.md.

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
				Intent: IntentStrongDebuff,
				Effect: func(e *Enemy, target *core.Role) {
					target.DiscardPile = append(target.DiscardPile,
						core.MakeSlimed(), core.MakeSlimed(), core.MakeSlimed())
					fmt.Printf("  %v sprays goop: adds 3 Slimed to your discard.\n", e.Name)
				},
			},
			{
				Name:   "Preparing",
				Intent: IntentUnknown,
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
				Intent: IntentUnknown,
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
				Intent: IntentAttackDebuff,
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
				Intent: IntentAttackDebuff,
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
//     Charging Up -> Fierce Bash -> Vent Steam -> Whirlwind
//   - The Mode Shift power counts down by the HP the Guardian actually loses,
//     so damage its Block absorbs does not bring the shift closer. Every source
//     of HP loss counts, reflected damage (Thorns, Flame Barrier) included.
//   - Reaching 0 does not curl it up on the spot: it drops Mode Shift and
//     interrupts whatever it intended, making Defensive Mode its next move. The
//     20 Block and Sharp Hide 3 land when that turn is taken, not before — so
//     Sharp Hide cannot retaliate against the card that triggered the shift.
//   - It then cycles: Defensive Mode -> Roll Attack -> Twin Slam, after which
//     Twin Slam removes Sharp Hide and re-arms Mode Shift 10 higher.
//   - Threshold starts at 30 (A9: 35, A19: 40) and grows by 10 per shift.
func NewGuardian(rng *core.Rng) *Enemy {
	hp := uint(240) // fixed (A9: 250)

	const (
		modeShiftThreshold = 30 // A9: 35, A19: 40
		modeShiftGrowth    = 10
		sharpHideDamage    = 3 // A19: 4
	)

	offensive := true
	threshold := modeShiftThreshold
	defPos := 0
	offPos := 0

	g := &Enemy{
		Combatant: core.Combatant{
			Name:   "The Guardian",
			HP:     hp,
			MAX_HP: hp,
		},
		currentIdx: 0, // Charging Up
		actions: []EnemyAction{
			{
				Name:   "Charging Up",
				Intent: IntentDefend,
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
				Intent: IntentStrongDebuff,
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
				Name:   "Defensive Mode",
				Intent: IntentBuff,
				Effect: func(e *Enemy, _ *core.Role) {
					e.GainBlock(20)
					e.AddPower(core.PowerSharpHide, sharpHideDamage)
					e.OnPlayerCardPlayed = func(e *Enemy, target *core.Role, cardType core.CardType) {
						hide := e.PowerAmount(core.PowerSharpHide)
						if cardType == core.TypeAttack && target != nil && hide > 0 {
							fmt.Printf("  %v's Sharp Hide lashes out for %d damage.\n", e.Name, hide)
							target.TakeRawDamage(hide)
						}
					}
					fmt.Printf("  %v curls up: gains 20 Block and Sharp Hide %d.\n", e.Name, sharpHideDamage)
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
					e.RemovePower(core.PowerSharpHide)
					e.OnPlayerCardPlayed = nil
					// Re-arm Mode Shift at the grown threshold.
					e.AddPower(core.PowerModeShift, threshold)
					fmt.Printf("  %v breaks out of Defensive Mode! (Mode Shift %d)\n", e.Name, threshold)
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

	g.AddPower(core.PowerModeShift, threshold)

	// Mode Shift falls by the HP the Guardian actually loses, so damage its Block
	// absorbs does not count toward the shift.
	g.OnLoseHP = func(hpLost int) {
		if !offensive || hpLost <= 0 {
			return
		}
		if g.PowerAmount(core.PowerModeShift) > hpLost {
			g.AddPower(core.PowerModeShift, -hpLost)
			return
		}

		// Threshold met. Reaching 0 does not curl the Guardian up on the spot:
		// it interrupts whatever it was about to do and makes Defensive Mode its
		// next move, so the 20 Block and Sharp Hide only land when that turn
		// comes around.
		offensive = false
		threshold += modeShiftGrowth
		defPos = 0
		g.currentIdx = 4 // Defensive Mode
		g.RemovePower(core.PowerModeShift)
		fmt.Printf("  %v's plating locks up — it will shift into Defensive Mode!\n", g.Name)
	}

	return g
}
