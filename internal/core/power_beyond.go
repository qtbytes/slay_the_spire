package core

import "fmt"

// The Beyond (Act 3) brings its own batch of statuses. Three of them are new
// player debuffs — Constricted, Slow and Draw Reduction — and the rest are
// traits the act's residents carry: a countdown to their own death (Fading), a
// countdown to an explosion (Explosive), Strength that grows every turn, or a
// plain marker that names an ability the enemy itself drives.
//
// Markers earn their place as powers rather than as prose in InnateDesc for the
// same reason Painful Stabs did: they name and explain themselves on the
// enemy's status line, next to every other status the player is tracking.

// ── Player debuffs ────────────────────────────────────────────────────────────

// Constricted: at the end of the owner's turn, take Stacks damage. It is damage
// rather than HP loss, so Block that survived the turn soaks it — the same deal
// Burn offers. The Spire Growth's grip never loosens: unlike Weak or Vulnerable
// it does not count down, so it asks the same price every turn for the rest of
// the fight.
type constrictedPower struct{ BasePower }

func (p *constrictedPower) Describe() string {
	return fmt.Sprintf("Constricted %d (take %d damage at the end of your turn)", p.Stacks, p.Stacks)
}

func (p *constrictedPower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 || owner == nil {
		return
	}
	fmt.Printf("  Constricted deals %d damage.\n", p.Stacks)
	owner.TakeRawDamage(p.Stacks)
}

// slowDamagePercent is how much more damage one card played under Slow makes
// the owner take this turn.
const slowDamagePercent = 10

// Slow: every card the player plays this turn makes attacks land 10 % harder on
// whoever is Slowed, and the tally resets when the turn ends. The Giant Head
// opens by slowing itself, which is what makes its 500 HP answerable — a turn
// spent playing cheap cards is a turn that hits it for half again.
//
// The tally counts the player's cards wherever the power sits, because that is
// what the fight is about: the Head is what the cards are being thrown at.
//
// Stacks is a marker (Slow is on or off); the live number is the card tally, so
// the power keeps it separately rather than in the stack count.
type slowPower struct {
	BasePower
	played int
}

func (p *slowPower) Describe() string {
	return fmt.Sprintf("Slow (+%d%% damage taken this turn, +%d%% per card you play)",
		p.played*slowDamagePercent, slowDamagePercent)
}

func (p *slowPower) OnCardPlayed(*Combatant, PowerContext, CardType) { p.played++ }
func (p *slowPower) OnEndOfTurn(*Combatant, PowerContext)            { p.played = 0 }
func (p *slowPower) slowStacks() int                                 { return p.played }

// slowStacker is how CalcDamage reads the tally without knowing the concrete
// power type.
type slowStacker interface{ slowStacks() int }

// slowCardsPlayed returns how many cards the owner has played this turn while
// Slowed, or 0 when it is not Slowed at all.
func (r *Combatant) slowCardsPlayed() int {
	if p, ok := r.GetPower(PowerSlow).(slowStacker); ok {
		return p.slowStacks()
	}
	return 0
}

// Draw Reduction: draw one card fewer at the start of each turn. Stacks are
// turns, ticked like any other duration debuff — the Time Eater's Head Slam
// lands two of them.
type drawReductionPower struct{ durationDebuffPower }

func (p *drawReductionPower) Describe() string {
	return fmt.Sprintf("Draw Reduction %d (draw 1 less card for %d turn(s))", p.Stacks, p.Stacks)
}

// ── Enemy traits ──────────────────────────────────────────────────────────────

// Fading: the owner has this many turns left before it dies of its own accord.
// The Transient is unkillable in practice (999 HP); Fading is what ends it.
type fadingPower struct{ BasePower }

func (p *fadingPower) Describe() string {
	return fmt.Sprintf("Fading %d (dies in %d turn(s))", p.Stacks, p.Stacks)
}

func (p *fadingPower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 {
		return
	}
	p.Stacks--
	if p.Stacks > 0 {
		fmt.Printf("  %s fades. (%d turn(s) left)\n", owner.Name, p.Stacks)
		return
	}
	fmt.Printf("  %s fades away entirely.\n", owner.Name)
	owner.HP = 0
}

// Shifting: whenever the owner loses HP it loses that much Strength until its
// own turn ends, so wounding a Transient is also what blunts it. The owner
// wires the Strength swing (it has to restore it when its turn ends); this
// names the trait on its status line.
type shiftingPower struct{ BasePower }

func (p *shiftingPower) Describe() string {
	return "Shifting (loses Strength equal to the HP it loses, until its turn ends)"
}

// Explosive: the owner detonates when the countdown runs out. The Exploder
// drives the blast from its own action list — this is the visible fuse.
type explosivePower struct{ BasePower }

func (p *explosivePower) Describe() string {
	return fmt.Sprintf("Explosive %d (explodes in %d turn(s))", p.Stacks, p.Stacks)
}

func (p *explosivePower) OnEndOfTurn(_ *Combatant, _ PowerContext) {
	if p.Stacks > 0 {
		p.Stacks--
	}
}

// Regenerate: the owner heals this much at the end of each of its turns. The
// enemy form does not count down, unlike the player's Regeneration potion.
type regeneratePower struct{ BasePower }

func (p *regeneratePower) Describe() string {
	return fmt.Sprintf("Regenerate %d (heals %d at the end of its turn)", p.Stacks, p.Stacks)
}

func (p *regeneratePower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 || owner.HP == 0 || owner.HP >= owner.MAX_HP {
		return
	}
	// Regeneration is healing, so Mark of the Bloom refuses it like the rest.
	// No enemy carries relics; this is here for the day a Regen Potion does.
	if owner.RefusesHealing() {
		fmt.Printf("  Mark of the Bloom refuses %s's regeneration.\n", owner.Name)
		return
	}
	healed := min(uint(p.Stacks), owner.MAX_HP-owner.HP)
	owner.HP += healed
	fmt.Printf("  %s regenerates %d HP. (%d/%d)\n", owner.Name, healed, owner.HP, owner.MAX_HP)
}

// Strength Up: the owner gains this much Strength at the end of every one of
// its turns, including its first. Ritual, the other Strength-per-turn trait,
// deliberately skips the turn it is gained; this one does not.
type strengthUpPower struct{ BasePower }

func (p *strengthUpPower) Describe() string {
	return fmt.Sprintf("Strength Up %d (gains %d Strength each turn)", p.Stacks, p.Stacks)
}

func (p *strengthUpPower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 {
		return
	}
	owner.ApplyBuff(owner, BuffStrength, p.Stacks)
	fmt.Printf("  %s grows stronger. (Strength %d)\n", owner.Name, owner.Strength)
}

// Curiosity: the owner gains this much Strength whenever the player plays a
// Power card. The Awakened One fires it from its OnPlayerCardPlayed hook, which
// is where player card plays reach the enemy side.
type curiosityPower struct{ BasePower }

func (p *curiosityPower) Describe() string {
	return fmt.Sprintf("Curiosity %d (gains %d Strength when you play a Power)", p.Stacks, p.Stacks)
}

// Life Link: while another of its kin still stands, the owner does not die —
// it lies half-dead and climbs back up. The Darklings own the revival; this
// says why the one you just felled is still on the board.
type lifeLinkPower struct{ BasePower }

func (p *lifeLinkPower) Describe() string {
	return "Life Link (revives while another Darkling lives)"
}

// Unawakened: the Awakened One's first form. Felling it only ends the first
// half of the fight.
type unawakenedPower struct{ BasePower }

func (p *unawakenedPower) Describe() string { return "Unawakened (it will rise again)" }

// Reactive: the owner rethinks its move the moment an attack lands, so the
// intent you planned around is not the one that resolves.
type reactivePower struct{ BasePower }

func (p *reactivePower) Describe() string {
	return "Reactive (changes its intent when it takes attack damage)"
}

// timeWarpCardLimit is how many cards the player may play in one turn before
// Time Warp cuts the turn short.
const timeWarpCardLimit = 12

// timeWarpStrength is the Strength the owner gains each time it does.
const timeWarpStrength = 2

// Time Warp: the twelfth card the player plays in a turn ends that turn on the
// spot and hands the Time Eater 2 Strength. The counter runs across turns, not
// within them — twelve cards is twelve cards, however they are spread.
type timeWarpPower struct {
	BasePower
	played int
}

func (p *timeWarpPower) Describe() string {
	return fmt.Sprintf("Time Warp %d/%d (the %dth card you play ends your turn; it gains %d Strength)",
		p.played, timeWarpCardLimit, timeWarpCardLimit, timeWarpStrength)
}

// TickTimeWarp counts one played card against the owner's Time Warp and reports
// whether that card was the one that trips it, resetting the count when it
// does. The owning enemy calls it from its player-card-played hook.
func (r *Combatant) TickTimeWarp() bool {
	p, ok := r.GetPower(PowerTimeWarp).(*timeWarpPower)
	if !ok {
		return false
	}
	p.played++
	if p.played < timeWarpCardLimit {
		return false
	}
	p.played = 0
	return true
}

// PowerCtx returns the combat context stored for this combatant, so a trait the
// owner drives itself (Time Warp ending the player's turn) can still reach the
// driver. Nil until the driver installs one for the combat.
func (r *Combatant) PowerCtx() PowerContext { return r.powerCtx }
