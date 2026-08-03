package enemies

import (
	"fmt"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// IntentType describes the category of an enemy's next action,
// shown to the player before their turn so they can plan.
type IntentType string

const (
	IntentAttack IntentType = "Attack"
	IntentBuff   IntentType = "Buff"
	IntentDebuff IntentType = "Debuff"
	// IntentStrongDebuff is the game's second debuff intent, for the handful of
	// moves that do not merely stack Weak on you: the Collector's Mega Debuff,
	// the Writhing Mass's Implant, a Snecko's Perplexing Glare, Lagavulin's
	// Siphon Soul. The game draws them with their own icon because they are the
	// ones worth spending a turn or a potion to avoid, and the line has to make
	// the same distinction.
	IntentStrongDebuff IntentType = "Strong Debuff"
	// IntentDefend is Block and nothing else — a Shield Gremlin's Protect, a
	// Looter's Smoke Bomb. Distinct from IntentBuffDefend, which also hands the
	// enemy something that outlasts the Block.
	IntentDefend       IntentType = "Defend"
	IntentAttackDefend IntentType = "Attack/Defend"
	// IntentAttackDebuff is damage plus something that sticks to you — Weak,
	// Frail, Vulnerable, or a status card shoved into a pile. Distinct from
	// IntentAttackDefend, which promises Block the enemy actually gains.
	IntentAttackDebuff IntentType = "Attack/Debuff"
	// IntentAttackBuff is damage plus something the enemy takes for itself — the
	// Shelled Parasite drinking the wound back as HP. Distinct from
	// IntentAttackDefend, whose gain is Block, and from IntentAttackDebuff, whose
	// second half lands on the player.
	IntentAttackBuff IntentType = "Attack/Buff"
	IntentBuffDefend IntentType = "Buff/Defend"
	// IntentDebuffDefend is Block plus something that sticks to you — the Time
	// Eater's Ripple. The mirror of IntentBuffDefend, whose buff is the enemy's
	// own.
	IntentDebuffDefend IntentType = "Debuff/Defend"
	IntentUnknown      IntentType = "Unknown"
	// IntentStun is a turn the enemy loses outright — Lagavulin woken early by
	// damage. It is its own intent so the player can see the free turn coming.
	IntentStun IntentType = "Stunned"
	// IntentSleep is a turn spent asleep: the same free turn as a stun, but one
	// the enemy is taking rather than one it was dealt. Lagavulin's, until
	// something wakes it.
	IntentSleep IntentType = "Asleep"
	// IntentEscape is the turn a thief spends leaving with your gold — the
	// Looter's and the Mugger's last one.
	IntentEscape IntentType = "Escape"
)

// silentIntents are the intents whose action name already says everything: a
// "Stunned (Stunned)" or an "Asleep (Asleep)" says it twice.
var silentIntents = map[IntentType]bool{
	IntentStun:  true,
	IntentSleep: true,
}

// EnemyAction is a single action an enemy can execute.
// If Damage is non-nil it is called during Intent() to preview the
// final damage value (after Weak/Vulnerable) without applying it.
type EnemyAction struct {
	Name   string
	Intent IntentType
	Effect func(e *Enemy, target *core.Role)
	// Damage returns the expected per-hit damage this action will deal to target,
	// accounting for the enemy's current Strength/Weak and target's Vulnerable.
	// Leave nil for non-damaging actions.
	Damage func(e *Enemy, target *core.Role) int
	// Hits is the number of times Damage is applied for multi-hit attacks.
	// Zero means a single hit.
	Hits int
}

// Enemy is a Role with a list of possible actions and a pluggable selectNext
// function that decides which action comes next after each turn.
//
// This supports both fixed sequences (Cultist: Incantation → Dark Strike forever)
// and weighted random patterns (Jaw Worm: 45/30/25 weighted roll each turn).
type Enemy struct {
	core.Combatant
	actions    []EnemyAction
	currentIdx int
	selectNext func(rng *core.Rng, currentIdx int) int

	// Allies points to the game's live foes slice. Set by the game for
	// multi-enemy encounters so enemies can reference or buff each other.
	// Nil for single-enemy fights.
	Allies *[]*Enemy

	// PostTurn is called at the end of TakeTurn, once the action has resolved.
	// Use it for persistent per-turn effects (e.g. Metallicize).
	PostTurn func(e *Enemy)

	// InnateDesc describes a passive ability shown alongside the enemy in combat.
	InnateDesc string

	// Refresh runs before the intent is read and before the turn is taken, so an
	// enemy whose next move depends on live state can re-point itself — a Byrd
	// knocked out of the air, a Shelled Parasite whose armour has just cracked, a
	// Spire Growth that will not Constrict an already-Constricted player. It is
	// handed the player because some of that live state is on the player's side.
	Refresh func(e *Enemy, target *core.Role)

	// OnCombatStart is called once, as the fight opens, for an innate trait that
	// has to land before the first turn is taken rather than at construction: one
	// that touches the player (the Spire Guardians' Surrounded), or one that has
	// something to say as it lands (the Giant Head's Slow). A trait an enemy
	// simply has belongs in its constructor instead.
	OnCombatStart func(e *Enemy, player *core.Role)

	// OnDeath is called when the enemy dies; use it for death-trigger effects.
	OnDeath func(e *Enemy, player *core.Role)

	// Undying reports whether the enemy stays on the field at 0 HP instead of
	// being removed — the Darklings' Life Link, the Awakened One's first form.
	// It is asked once the enemy's HP reaches 0, before anything announces a
	// kill, so a half-dead enemy is never reported slain. Whatever brings it
	// back is the enemy's own business (see its Refresh).
	Undying func(e *Enemy) bool

	// OnPlayerCardPlayed is called each time the player plays a card, with the
	// player as target so reactive damage (e.g. Guardian's Sharp Hide) can land.
	OnPlayerCardPlayed func(e *Enemy, target *core.Role, cardType core.CardType)

	// SplitHP is the HP threshold at which the enemy splits into smaller enemies.
	// Zero means no split mechanic.
	SplitHP uint

	// OnSplit is called when the enemy spends its turn splitting.
	// It returns the replacement enemies to insert in place of this one.
	OnSplit func(e *Enemy, rng *core.Rng) []*Enemy

	// SplitPending marks an enemy whose HP has fallen to SplitHP but which has
	// not split yet. Splitting costs a turn rather than happening on the spot:
	// the hit that crosses the threshold only flips the intent to Split, and the
	// player gets a turn against the parent before the children appear.
	SplitPending bool

	// GoldStolen tracks how much gold this enemy has stolen during the current combat.
	GoldStolen int

	// StolenCard is a card this enemy is holding out of the player's deck for as
	// long as it lives — the Bronze Orb's Stasis. It is on the enemy rather than
	// in the move's closure so the roster can name it: which orb is holding what
	// is the whole of the decision about which orb to break, and the line that
	// announced the theft has scrolled away by the turn the decision is made.
	StolenCard *core.Card

	// Minion marks an enemy that was called into the fight rather than being part
	// of the encounter — a Torch Head, a Bronze Orb, a rallied gremlin, a
	// Reptomancer's Dagger. Once every enemy that was not summoned is dead the
	// minions have nothing left to fight for and flee, and a minion's death is
	// not Fatal (Feed, Ritual Dagger). Summon sets it, which is how every minion
	// in the game arrives. https://slay-the-spire.fandom.com/wiki/Minion
	Minion bool

	// summons holds enemies conjured during the current turn (Gremlin Leader's
	// Rally, the Collector's Spawn, the Automaton's orbs). Actions cannot touch
	// the driver's foe list, so they queue newcomers here and the driver collects
	// them once the turn is over (see TakeSummons).
	summons []*Enemy
}

// Summon queues an enemy to join the fight at the end of this turn. Anything
// that arrives this way is a minion: the four summoners in the game are exactly
// the four that field minions, and the gremlins and Daggers that start their
// encounters are not summoned and so are not minions.
func (e *Enemy) Summon(newcomers ...*Enemy) {
	for _, n := range newcomers {
		if n != nil {
			n.Minion = true
			e.summons = append(e.summons, n)
		}
	}
}

// forEachTeamMember applies fn to every living member of the encounter, which
// is what "Team" means on a move that buffs or shields the whole side — Donu's
// Circle of Power, the Spire Shield's Fortify. An enemy fighting alone (no
// Allies wired) is its own team.
func forEachTeamMember(e *Enemy, fn func(*Enemy)) {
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

// TakeSummons hands the queued summons to the driver and clears the queue.
func (e *Enemy) TakeSummons() []*Enemy {
	if len(e.summons) == 0 {
		return nil
	}
	out := e.summons
	e.summons = nil
	return out
}

// QueueSplit flags the enemy to spend its next turn splitting, if its HP has
// fallen to the threshold and it has not been flagged already. It reports
// whether this call is what flagged it, so the driver announces it exactly once.
func (e *Enemy) QueueSplit() bool {
	if e.SplitPending || e.OnSplit == nil || e.SplitHP == 0 || e.HP == 0 || e.HP > e.SplitHP {
		return false
	}
	e.SplitPending = true
	return true
}

// WillSplit reports whether the enemy's next turn is spent splitting.
func (e *Enemy) WillSplit() bool { return e.SplitPending && e.OnSplit != nil }

// IntendsToAttack reports whether the enemy's current action deals attack
// damage this turn (Attack, Attack/Defend or Attack/Buff intent). Used by cards
// such as Spot Weakness. A turn spent splitting intends nothing. This reads the
// declared intent type rather than parsing the display string, so multi-hit
// attacks are recognised.
func (e *Enemy) IntendsToAttack() bool {
	if e.WillSplit() || e.currentIdx < 0 || e.currentIdx >= len(e.actions) {
		return false
	}
	switch e.actions[e.currentIdx].Intent {
	case IntentAttack, IntentAttackDefend, IntentAttackBuff:
		return true
	default:
		return false
	}
}

// intentColors paints an intent by what it promises. Red is what is coming at
// you; cyan is the Block the enemy is about to stand behind, the colour Block
// wears everywhere else; green is what it is doing for itself.
//
// A debuff is magenta rather than the red debuffs wear on a status line, because
// on this line red already means damage — and "it is about to hit me" against
// "it is about to do something to me that is not damage" is the distinction the
// intent exists to draw. Unknown and Stunned promise nothing and are left plain.
var intentColors = map[string]core.Color{
	"Attack": core.DamageColor,
	"Defend": core.BlockColor,
	"Buff":   core.BuffColor,
	"Debuff": core.ColorBrightMagenta,
	// A strong debuff wears the same magenta: the word is what tells the two
	// apart, so the distinction survives a terminal with no colour in it.
	"Strong Debuff": core.ColorBrightMagenta,
	// Leaving is something the enemy does for itself, like a buff.
	"Escape": core.BuffColor,
}

// paintIntent renders the intent tag with each half of a composite in its own
// colour, so "Attack/Defend" is visibly the two things it says it is.
func paintIntent(intent IntentType) string {
	halves := strings.Split(string(intent), "/")
	for i, half := range halves {
		halves[i] = core.Paint(intentColors[half], half)
	}
	return strings.Join(halves, "/")
}

// Intent returns a short description of what the enemy will do this turn.
// target is the player role, used to compute displayed damage (Vulnerable etc.).
//
// The action's name is plain and what it promises is painted, the same way the
// vitals line leaves its labels alone and paints the readings.
func (e *Enemy) Intent(target *core.Role) string {
	// A queued split replaces whatever the enemy had lined up: it telegraphs the
	// children a turn ahead instead of dropping them on the player unannounced.
	if e.WillSplit() {
		return "Split"
	}
	if e.Refresh != nil {
		e.Refresh(e, target)
	}

	a := e.actions[e.currentIdx]
	// A stun says everything on its own; "Stunned (Stunned)" says it twice.
	if silentIntents[a.Intent] {
		return a.Name
	}
	base := fmt.Sprintf("%v (%s)", a.Name, paintIntent(a.Intent))
	if e.SplitHP > 0 && (e.Name == "Slime Boss" || e.Name == "Spike Slime (L)" || e.Name == "Acid Slime (L)") {
		base = fmt.Sprintf("%s [Split at %d HP]", base, e.SplitHP)
	}
	if a.Damage != nil {
		// The figure is the reading the line exists for, and it is damage
		// whichever intent carries it.
		dmg := a.Damage(e, target)
		if a.Hits > 1 {
			return fmt.Sprintf("%v — %s", base, core.Paint(intentColors["Attack"], fmt.Sprintf("%d * %d", dmg, a.Hits)))
		}
		return fmt.Sprintf("%v — %s", base, core.Paint(intentColors["Attack"], fmt.Sprintf("%d dmg", dmg)))
	}
	return base
}

// TakeTurn executes the current action against target, then calls selectNext to
// queue the next action. An enemy about to split never gets here: the driver
// spends that turn on the split itself (see resolveSplit).
//
// End-of-turn traits are not this method's business: Ritual and the rest are
// powers, fired by the driver's TickPowersEndOfTurn once the turn is over.
func (e *Enemy) TakeTurn(target *core.Role, rng *core.Rng) {
	if e.Refresh != nil {
		e.Refresh(e, target)
	}

	a := e.actions[e.currentIdx]

	fmt.Printf("  %v uses %v!\n", e.Name, a.Name)
	a.Effect(e, target)

	e.currentIdx = e.selectNext(rng, e.currentIdx)

	if e.PostTurn != nil {
		e.PostTurn(e)
	}
}

// painfulStab lands one of the owner's hits and pays out Painful Stabs with it:
// a Wound into the player's discard pile, but only for damage that got past
// their Block. A stab the player blocked leaves nothing behind, which is what
// makes Block worth standing behind against a flurry — the deck stays clean.
//
// The test is HP actually coming off (HPLossesThisCombat counts one per hit that
// reaches HP), so a hit a Buffer ate leaves no Wound either, and a life-saving
// relic healing the player back up does not disguise the hit that felled them.
//
// The Wound is announced by the hit that caused it, under the HP it cost, so a
// flurry reads as the run of stabs it was rather than as a total handed down
// afterwards.
func painfulStab(e *Enemy, target *core.Role, damage int) {
	lossesBefore := target.HPLossesThisCombat
	e.DealDamage(&target.Combatant, uint(damage))
	if !e.HasPower(core.PowerPainfulStabs) || target.HPLossesThisCombat == lossesBefore {
		return
	}
	target.DiscardPile = append(target.DiscardPile, core.MakeWound())
	fmt.Println("  Painful Stabs adds a Wound to your discard.")
}
