package core

import (
	"fmt"
	"strings"
)

// PowerID identifies a stackable power/status effect on a Role.
type PowerID string

const (
	PowerDemonForm     PowerID = "Demon Form"
	PowerMetallicize   PowerID = "Metallicize"
	PowerCombust       PowerID = "Combust"
	PowerBerserk       PowerID = "Berserk"
	PowerBrutality     PowerID = "Brutality"
	PowerDarkEmbrace   PowerID = "Dark Embrace"
	PowerFeelNoPain    PowerID = "Feel No Pain"
	PowerFireBreathing PowerID = "Fire Breathing"
	PowerEvolve        PowerID = "Evolve"
	PowerJuggernaut    PowerID = "Juggernaut"
	PowerRupture       PowerID = "Rupture"
	PowerRage          PowerID = "Rage"
	PowerThorns        PowerID = "Thorns"
	PowerFlameBarrier  PowerID = "Flame Barrier"
	PowerBuffer        PowerID = "Buffer"
	PowerDoubleTap     PowerID = "Double Tap"
	PowerDuplication   PowerID = "Duplication"
	PowerTheBomb       PowerID = "The Bomb"
	PowerGainStrength  PowerID = "Gain Strength"
	PowerLoseStrength  PowerID = "Lose Strength"
	PowerLoseDexterity PowerID = "Lose Dexterity"

	// Duration debuffs: stack counts that tick down over turns.
	PowerWeak       PowerID = "Weak"
	PowerVulnerable PowerID = "Vulnerable"
	PowerFrail      PowerID = "Frail"
	PowerEntangle   PowerID = "Entangle"

	// Ritual (enemy: gain Strength each end of turn) and Artifact (charge that
	// negates the next debuff) are counters read where they apply.
	PowerRitual   PowerID = "Ritual"
	PowerArtifact PowerID = "Artifact"

	// The Guardian's two powers, likewise counters read by the enemy that owns
	// them: Mode Shift is the damage still needed to force Defensive Mode, and
	// Sharp Hide is the damage it retaliates with when the player plays an Attack.
	PowerModeShift PowerID = "Mode Shift"
	PowerSharpHide PowerID = "Sharp Hide"

	// The City (Act 2) brings a batch of enemy defences and two player debuffs.
	PowerFlying       PowerID = "Flying"
	PowerPlatedArmor  PowerID = "Plated Armor"
	PowerMalleable    PowerID = "Malleable"
	PowerIntangible   PowerID = "Intangible"
	PowerConfused     PowerID = "Confused"
	PowerBarricade    PowerID = "Barricade"
	PowerPainfulStabs PowerID = "Painful Stabs"
	PowerHex          PowerID = "Hex"
	PowerPanache      PowerID = "Panache"

	// The Beyond (Act 3): three more player debuffs and the traits its residents
	// carry (see power_beyond.go).
	PowerConstricted   PowerID = "Constricted"
	PowerSlow          PowerID = "Slow"
	PowerDrawReduction PowerID = "Draw Reduction"
	PowerFading        PowerID = "Fading"
	PowerShifting      PowerID = "Shifting"
	PowerExplosive     PowerID = "Explosive"
	PowerRegenerate    PowerID = "Regenerate"
	// Regeneration is the player's fading version of Regenerate, from the Regen
	// Potion: it heals at the end of the turn and then drops by 1.
	PowerRegeneration PowerID = "Regeneration"
	PowerStrengthUp   PowerID = "Strength Up"
	PowerCuriosity    PowerID = "Curiosity"
	PowerLifeLink     PowerID = "Life Link"
	PowerUnawakened   PowerID = "Unawakened"
	PowerReactive     PowerID = "Reactive"
	PowerTimeWarp     PowerID = "Time Warp"

	// The Ending (Act 4): the two traits the Corrupt Heart is built on, and the
	// pair the Spire's guards fight you with (see power_ending.go).
	PowerInvincible  PowerID = "Invincible"
	PowerBeatOfDeath PowerID = "Beat of Death"
	PowerSurrounded  PowerID = "Surrounded"
	PowerBack        PowerID = "Back"
)

// debuffPowerIDs are the statuses a cleanse strips: everything working against
// the combatant carrying it. Who brought it on does not come into it — a Snecko
// Eye's Confusion and a Flex's debt are the owner's own doing and are debuffs
// all the same. Ritual and Artifact are not debuffs, and nor is a power the
// owner runs for its own benefit.
var debuffPowerIDs = map[PowerID]bool{
	PowerWeak:       true,
	PowerVulnerable: true,
	PowerFrail:      true,
	PowerEntangle:   true,
	PowerHex:        true,
	PowerConfused:   true,
	// The Beyond's three. Constricted and Draw Reduction are done to the player
	// and stripped by a cleanse like the rest; Slow is here because it is a
	// debuff wherever it sits, and where it sits is the Giant Head.
	PowerConstricted:   true,
	PowerSlow:          true,
	PowerDrawReduction: true,
	// The stat lent for a turn and owed back at the end of it — Flex, the Flex
	// Potion, the Speed Potion. The debt was always a debuff where it lands (an
	// Artifact charge answers it, see OweStatLoss); listing it here is the rest of
	// that: it reads on the debuff line rather than among the buffs, and a cleanse
	// tears the debt up, which leaves the stat lent for good. A third joins these
	// when the Defect brings a Focus to lend — see statLossPowerID.
	PowerLoseStrength:  true,
	PowerLoseDexterity: true,
}

// IsDebuffPower reports whether a status counts as a debuff, which is what a
// cleanse (Orange Pellets, the Champ's Anger) removes.
func IsDebuffPower(id PowerID) bool { return debuffPowerIDs[id] }

// statusLinePowerIDs are rendered inline by Role.String() (the compact status
// line), so PowerSummaries omits them to avoid displaying them twice.
var statusLinePowerIDs = map[PowerID]bool{
	PowerWeak:       true,
	PowerVulnerable: true,
	PowerFrail:      true,
	PowerEntangle:   true,
	PowerRitual:     true,
	PowerArtifact:   true,
}

// PowerContext exposes the combat operations a power's hooks may need. The
// combat driver (*Game) satisfies it; keeping the surface minimal keeps powers
// decoupled from the rest of the game.
type PowerContext interface {
	LoseHP(amount int)
	// LoseHPFromCard is HP the player's own deck takes off — a Brutality or a
	// Combust, both of them a card that stayed on the table. Rupture counts it;
	// plain LoseHP is for a loss nothing of the player's caused.
	LoseHPFromCard(amount int)
	DrawCards(n int)
	GainEnergy(n int)
	DealRawDamageToAllEnemies(amount int)
	DealRawDamageToRandomEnemy(amount int)
	DealRawDamageToRole(target *Combatant, amount int)
	// ShuffleCardIntoDraw serves Hex, the Chosen's debuff, which answers every
	// non-Attack the player casts with a handful of Dazed.
	ShuffleCardIntoDraw(source string, card *Card)
	// EndPlayerTurn cuts the player's turn short after the card in flight has
	// resolved. Time Warp is what needs it.
	EndPlayerTurn()
	// Heal restores the player's HP through the driver, so a Magic Flower is
	// worth its extra half and Mark of the Bloom refuses it like every other
	// heal. The player's Regeneration is what needs it.
	Heal(amount int)
}

// Power is a stackable status effect attached to a Role. Concrete powers embed
// BasePower for no-op hook defaults and override only the hooks they use.
//
// Adding a new mechanic — a new class's power, a relic effect, an enemy buff —
// means adding one Power implementation and a case in newPower. No new Role
// fields and no new special-cases in the combat turn loop.
type Power interface {
	ID() PowerID
	Amount() int
	AddAmount(delta int)
	// Describe renders the power for the combat status line.
	Describe() string
	// OnStartOfTurn fires at the very start of the owner's turn.
	OnStartOfTurn(owner *Combatant, ctx PowerContext)
	// OnEndOfTurn fires at the end of the owner's turn.
	OnEndOfTurn(owner *Combatant, ctx PowerContext)
	// OnCardExhausted fires whenever the owner exhausts a card. Multiple powers
	// may respond to the same event — this is a broadcast, not a single slot.
	OnCardExhausted(owner *Combatant, ctx PowerContext)
	// OnCardDrawn fires whenever the owner draws a card.
	OnCardDrawn(owner *Combatant, ctx PowerContext, card *Card)
	// OnGainBlock fires whenever the owner gains Block. Dispatched from core, so
	// it uses the owner's stored PowerContext (see Role.SetPowerContext).
	OnGainBlock(owner *Combatant, ctx PowerContext, amount int)
	// OnCardPlayed fires whenever the owner plays a card, with its type.
	OnCardPlayed(owner *Combatant, ctx PowerContext, cardType CardType)
	// OnLoseHPFromCard fires when the owner loses HP as a result of a card.
	OnLoseHPFromCard(owner *Combatant, ctx PowerContext)
	// OnAttacked fires when the owner is targeted by an attack (before block),
	// with the attacking Role. Dispatched from core via the stored PowerContext.
	OnAttacked(owner *Combatant, ctx PowerContext, attacker *Combatant)
	// OnAttackResolved fires for the same attack as OnAttacked but after Block
	// has absorbed it and any HP has been lost. Use it for reactions that must
	// not shield the very hit that triggered them (Malleable); use OnAttacked
	// for reactions that read the incoming damage before Block eats it.
	OnAttackResolved(owner *Combatant, ctx PowerContext, attacker *Combatant)
}

// BasePower supplies amount storage and no-op hook defaults. Embed it in a
// concrete power and override only the hooks that matter.
type BasePower struct {
	PowerID PowerID
	Stacks  int
}

func (b *BasePower) ID() PowerID                                           { return b.PowerID }
func (b *BasePower) Amount() int                                           { return b.Stacks }
func (b *BasePower) AddAmount(delta int)                                   { b.Stacks += delta }
func (b *BasePower) Describe() string                                      { return fmt.Sprintf("%s %d", b.PowerID, b.Stacks) }
func (b *BasePower) OnStartOfTurn(*Combatant, PowerContext)                {}
func (b *BasePower) OnEndOfTurn(*Combatant, PowerContext)                  {}
func (b *BasePower) OnCardExhausted(*Combatant, PowerContext)              {}
func (b *BasePower) OnCardDrawn(*Combatant, PowerContext, *Card)           {}
func (b *BasePower) OnGainBlock(*Combatant, PowerContext, int)             {}
func (b *BasePower) OnCardPlayed(*Combatant, PowerContext, CardType)       {}
func (b *BasePower) OnLoseHPFromCard(*Combatant, PowerContext)             {}
func (b *BasePower) OnAttacked(*Combatant, PowerContext, *Combatant)       {}
func (b *BasePower) OnAttackResolved(*Combatant, PowerContext, *Combatant) {}

// durationDebuff is a status that counts down over turns. The two tick modes
// preserve the game's asymmetric timing: a player-owned debuff ticks at the
// START of the player's turn with "arming" so it is not spent on the turn it
// lands (the old Prev*Count gate), while an enemy-owned debuff ticks plainly at
// the END of the enemy's turn, after the enemy has acted.
type durationDebuff interface {
	Power
	tickArmed()          // player: start-of-turn, armed decrement
	tickPlain()          // enemy: end-of-turn, plain decrement
	setArmed(armed bool) // whether the next start-of-turn tick counts
}

// durationDebuffPower is the shared implementation for Weak, Vulnerable, Frail,
// and Entangle. It carries no combat hooks — damage/block calculation and the
// entangle check read its Amount directly — only the countdown behavior.
type durationDebuffPower struct {
	BasePower
	armed bool
}

func (p *durationDebuffPower) tickArmed() {
	if p.armed && p.Stacks > 0 {
		p.Stacks--
	}
	p.armed = p.Stacks > 0
}

// setArmed records whether the debuff has already had the turn it landed on,
// which decides whether the next start-of-turn tick spends a stack. Every
// application re-decides it, including one that stacks onto an existing debuff:
// fresh stacks from an enemy must not be spent before they bite, and stacks the
// owner inflicts on itself mid-turn have already had the turn.
func (p *durationDebuffPower) setArmed(armed bool) {
	p.armed = armed && p.Stacks > 0
}

func (p *durationDebuffPower) tickPlain() {
	if p.Stacks > 0 {
		p.Stacks--
	}
}

// entanglePower is a duration debuff that renders as "Entangled" (no count) and
// does not stack — applying it sets the count to 1 (see Role.ApplyBuff).
type entanglePower struct{ durationDebuffPower }

func (p *entanglePower) Describe() string { return "Entangled" }

// ── Concrete powers ───────────────────────────────────────────────────────────

// Demon Form: at the start of each turn, gain Strength equal to the stack count.
type demonFormPower struct{ BasePower }

func (p *demonFormPower) OnStartOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 {
		return
	}
	owner.ApplyBuff(owner, BuffStrength, p.Stacks)
	// Announced like Metallicize and Combust: a power that changes the board
	// every turn has to say so, or the Strength on the header appears from
	// nowhere.
	fmt.Printf("  Demon Form grants %d Strength. (Str %d)\n", p.Stacks, owner.Strength)
}

// Regeneration: the player heals this much at the end of each turn, and the
// amount then fades by 1 — the Regen Potion's dwindling gift.
//
// The enemies' Regenerate (power_beyond.go) heals the same way but never fades,
// which is why the two are separate powers rather than one with a flag: they are
// different rules that happen to share a name in the game's text. The heal is the
// driver's, so a Magic Flower and a Mark of the Bloom both get their say.
type regenerationPower struct{ BasePower }

func (p *regenerationPower) Describe() string {
	return fmt.Sprintf("Regeneration %d (heals %d at end of turn, then fades by 1)", p.Stacks, p.Stacks)
}

func (p *regenerationPower) OnEndOfTurn(_ *Combatant, ctx PowerContext) {
	if p.Stacks <= 0 || ctx == nil {
		return
	}
	fmt.Printf("  Regeneration heals %d HP.\n", p.Stacks)
	ctx.Heal(p.Stacks)
	// Spent down to nothing, the power is pruned by the end-of-turn tick.
	p.Stacks--
}

// Ritual: at the end of each of the owner's turns, gain Strength equal to the
// stack count. Demon Form's effect, one step later in the turn — the Strength
// lands at the end of the turn rather than the start, so it is there for the
// turn after.
//
// skipFirst is the only place the two sides of the table differ: a Cultist's
// Incantation withholds the first payout, so the turn it is cast on passes
// without Strength and the player is given a turn to answer it. A Cultist Potion
// bought that turn back, and pays out at the end of the turn it is drunk on.
type ritualPower struct {
	BasePower
	skipFirst bool
}

func (p *ritualPower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 || owner == nil {
		return
	}
	if p.skipFirst {
		p.skipFirst = false
		return
	}
	owner.ApplyBuff(owner, BuffStrength, p.Stacks)
	fmt.Printf("  %v gains %d Strength from Ritual. (Strength: %d)\n",
		owner.Name, p.Stacks, owner.Strength)
}

// Metallicize: at the end of each turn, gain Block equal to the stack count.
//
// Raw, like every other Block a power hands out: Dexterity and Frail are the
// card's business (see GainBlock), and Metallicize is not a card being played —
// its 4 is 4 whatever the player's Dexterity is.
type metallicizePower struct{ BasePower }

func (p *metallicizePower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	fmt.Printf("  Metallicize grants %d Block.\n", p.Stacks)
	owner.GainRawBlock(uint(p.Stacks))
}

// Berserk: at the start of each turn, gain Energy equal to the stack count.
type berserkPower struct{ BasePower }

func (p *berserkPower) OnStartOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 {
		return
	}
	owner.Energy += p.Stacks
	fmt.Printf("  Berserk grants %d Energy. (%d/%d)\n", p.Stacks, owner.Energy, owner.MaxEnergy)
}

// Brutality: at the start of each turn, lose 1 HP and draw 1 card per stack.
type brutalityPower struct{ BasePower }

func (p *brutalityPower) Describe() string { return "Brutality" }
func (p *brutalityPower) OnStartOfTurn(_ *Combatant, ctx PowerContext) {
	ctx.LoseHPFromCard(p.Stacks)
	ctx.DrawCards(p.Stacks)
}

// Combust: at the end of each turn, lose 1 HP and deal Stacks damage to all
// enemies. Stacking multiple Combusts sums the damage (Stacks), fixing the old
// overwrite behavior.
type combustPower struct{ BasePower }

func (p *combustPower) OnEndOfTurn(_ *Combatant, ctx PowerContext) {
	ctx.LoseHPFromCard(1)
	fmt.Printf("  Combust deals %d damage to all enemies.\n", p.Stacks)
	ctx.DealRawDamageToAllEnemies(p.Stacks)
}

// Dark Embrace: whenever a card is exhausted, draw Stacks card(s).
type darkEmbracePower struct{ BasePower }

func (p *darkEmbracePower) OnCardExhausted(_ *Combatant, ctx PowerContext) {
	ctx.DrawCards(p.Stacks)
	fmt.Printf("  Dark Embrace draws %d card(s).\n", p.Stacks)
}

// Feel No Pain: whenever a card is exhausted, gain Stacks Block.
type feelNoPainPower struct{ BasePower }

func (p *feelNoPainPower) OnCardExhausted(owner *Combatant, _ PowerContext) {
	fmt.Printf("  Feel No Pain grants %d Block.\n", p.Stacks)
	owner.GainRawBlock(uint(p.Stacks))
}

// Fire Breathing: whenever a Status or Curse is drawn, deal Stacks damage to all enemies.
type fireBreathingPower struct{ BasePower }

func (p *fireBreathingPower) OnCardDrawn(_ *Combatant, ctx PowerContext, card *Card) {
	if card == nil || (card.Type != TypeStatus && card.Type != TypeCurse) {
		return
	}
	fmt.Printf("  Fire Breathing deals %d damage to all enemies.\n", p.Stacks)
	ctx.DealRawDamageToAllEnemies(p.Stacks)
}

// Evolve: whenever a Status card is drawn, draw Stacks card(s).
type evolvePower struct{ BasePower }

func (p *evolvePower) OnCardDrawn(_ *Combatant, ctx PowerContext, card *Card) {
	if card == nil || card.Type != TypeStatus {
		return
	}
	ctx.DrawCards(p.Stacks)
	fmt.Printf("  Evolve draws %d card(s).\n", p.Stacks)
}

// Juggernaut: whenever the owner gains Block, deal Stacks damage to a random
// enemy. Fired from core via the owner's stored PowerContext.
type juggernautPower struct{ BasePower }

func (p *juggernautPower) OnGainBlock(_ *Combatant, ctx PowerContext, _ int) {
	if ctx == nil {
		return
	}
	fmt.Printf("  Juggernaut deals %d damage.\n", p.Stacks)
	ctx.DealRawDamageToRandomEnemy(p.Stacks)
}

// Rupture: whenever the owner loses HP from a card, gain Stacks Strength.
type rupturePower struct{ BasePower }

func (p *rupturePower) OnLoseHPFromCard(owner *Combatant, _ PowerContext) {
	owner.ApplyBuff(owner, BuffStrength, p.Stacks)
	fmt.Printf("  Rupture grants %d Strength.\n", p.Stacks)
}

// Rage: whenever the owner plays an Attack, gain Stacks Block. Turn-scoped — it
// zeroes itself at end of turn and is pruned (see Role.TickPowersEndOfTurn).
type ragePower struct{ BasePower }

func (p *ragePower) OnCardPlayed(owner *Combatant, _ PowerContext, cardType CardType) {
	if cardType == TypeAttack {
		owner.GainRawBlock(uint(p.Stacks))
	}
}
func (p *ragePower) OnEndOfTurn(_ *Combatant, _ PowerContext) { p.Stacks = 0 }

// reflectThorns deals amount raw damage back to an attacker, shared by the
// Thorns and Flame Barrier powers.
func reflectThorns(ctx PowerContext, attacker *Combatant, amount int, id PowerID) {
	if ctx == nil || attacker == nil || amount <= 0 {
		return
	}
	// Announce before dealing, so the "deals N damage" line reads above the
	// "loses N HP" line it causes, like every other attack in the log.
	fmt.Printf("  %s deals %d damage back to %s.\n", id, amount, attacker.Name)
	ctx.DealRawDamageToRole(attacker, amount)
}

// Thorns: whenever the owner is attacked, deal Stacks damage back. Permanent.
type thornsPower struct{ BasePower }

func (p *thornsPower) OnAttacked(_ *Combatant, ctx PowerContext, attacker *Combatant) {
	reflectThorns(ctx, attacker, p.Stacks, p.PowerID)
}

// Flame Barrier: like Thorns, but turn-scoped. It expires at the START of the
// owner's next turn (zero-in-OnStartOfTurn + prune) so it still reflects during
// the enemy turn that follows the turn it was played.
type flameBarrierPower struct{ BasePower }

func (p *flameBarrierPower) OnAttacked(_ *Combatant, ctx PowerContext, attacker *Combatant) {
	reflectThorns(ctx, attacker, p.Stacks, p.PowerID)
}
func (p *flameBarrierPower) OnStartOfTurn(_ *Combatant, _ PowerContext) { p.Stacks = 0 }

// Buffer: prevents the next Stacks times the owner would lose HP. It sits
// behind Block — only HP loss that Block did not absorb spends a charge — and
// covers every source (attacks, reflected damage, card and status HP costs),
// which is why the spend lives in ConsumeBuffer, called at each HP-loss site.
// It renders with BasePower's plain "Buffer N" on the status line.
type bufferPower struct{ BasePower }

// Double Tap: the next Stacks Attacks are played twice — but only this turn.
// Charges left over when the turn ends are lost (zero-in-OnEndOfTurn + prune),
// so an Attack held back for next turn is one the doubling never sees. The
// spend lives in the driver, which is what replays the card.
type doubleTapPower struct{ BasePower }

func (p *doubleTapPower) Describe() string {
	if p.Stacks == 1 {
		return "Double Tap (this turn, your next Attack is played twice)"
	}
	return fmt.Sprintf("Double Tap %d (this turn, your next %d Attacks are played twice)", p.Stacks, p.Stacks)
}

func (p *doubleTapPower) OnEndOfTurn(_ *Combatant, _ PowerContext) { p.Stacks = 0 }

// Duplication: the Duplication Potion's Double Tap. The same charge on the same
// terms — spent by the driver that replays the card, lost when the turn ends —
// but it takes any card, not only an Attack.
type duplicationPower struct{ BasePower }

func (p *duplicationPower) Describe() string {
	if p.Stacks == 1 {
		return "Duplication (this turn, your next card is played twice)"
	}
	return fmt.Sprintf("Duplication %d (this turn, your next %d cards are played twice)", p.Stacks, p.Stacks)
}

func (p *duplicationPower) OnEndOfTurn(_ *Combatant, _ PowerContext) { p.Stacks = 0 }

// theBombFuse is one lit copy of The Bomb: the damage waiting at the end of it,
// and the turns still to go.
type theBombFuse struct {
	turns  int
	damage int
}

// The Bomb: at the end of three turns, damage to every enemy. The countdown
// starts the turn the card is played, so the third end of turn is the one that
// goes off.
//
// A Bomb lit while another is already burning is a second fuse, not a stack on
// the first: it neither resets that one nor swells it. The exception is two lit
// on the same turn, which have the same three turns to burn and so go off
// together as one blast (see arm). That is the game's own rule — a fuse is
// identified by the turns it has left — and it keeps the buff line to one entry
// where the two would otherwise repeat each other.
//
// Hence a list of fuses rather than a stack count, and hence arming through
// Combatant.ArmTheBomb rather than AddPower. Stacks is how many fuses are still
// lit, so the power prunes itself once the last one has gone off.
//
// The damage is raw: Strength, Weak and Vulnerable have no say in it, and the
// only thing standing between it and an enemy's HP is that enemy's Block.
type theBombPower struct {
	BasePower
	fuses []theBombFuse
}

// arm lights a fuse, or adds to the one already burning on the same countdown —
// two Bombs played on the same turn are one blast for the sum of their damage,
// which is one blast an enemy's Block gets to answer rather than two.
func (p *theBombPower) arm(turns, damage int) {
	for i := range p.fuses {
		if p.fuses[i].turns == turns {
			p.fuses[i].damage += damage
			return
		}
	}
	p.fuses = append(p.fuses, theBombFuse{turns: turns, damage: damage})
}

func (p *theBombPower) Describe() string {
	parts := make([]string, 0, len(p.fuses))
	for _, f := range p.fuses {
		when := fmt.Sprintf("in %d turns", f.turns)
		if f.turns <= 1 {
			when = "at the end of this turn"
		}
		parts = append(parts, fmt.Sprintf("%d to all %s", f.damage, when))
	}
	return fmt.Sprintf("The Bomb (%s)", strings.Join(parts, ", "))
}

func (p *theBombPower) OnEndOfTurn(_ *Combatant, ctx PowerContext) {
	lit := p.fuses[:0]
	for _, f := range p.fuses {
		f.turns--
		if f.turns > 0 {
			lit = append(lit, f)
			continue
		}
		// Announced before it lands, so the line that says what The Bomb does
		// reads above the HP it takes off, like every other attack in the log.
		fmt.Printf("  The Bomb deals %d damage to all enemies.\n", f.damage)
		ctx.DealRawDamageToAllEnemies(f.damage)
	}
	p.fuses = lit
	p.Stacks = len(p.fuses)
}

// Gain Strength: at the end of the owner's turn it takes Stacks Strength back
// and leaves. It is the second half of a Strength loss that was only ever meant
// to cover one turn (Dark Shackles): the loss lands when the card is played, and
// this hands it back once the turn it was bought has been paid for.
type gainStrengthPower struct{ BasePower }

func (p *gainStrengthPower) Describe() string {
	return fmt.Sprintf("Gain Strength %d (its Strength returns at the end of its turn)", p.Stacks)
}

func (p *gainStrengthPower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 || owner == nil {
		return
	}
	owner.ApplyBuff(owner, BuffStrength, p.Stacks)
	fmt.Printf("  %v's Strength returns. (Strength %d)\n", owner.Name, owner.Strength)
	p.Stacks = 0
}

// statLossPowerID maps a stat to the power that owes it back at end of turn.
// Only Strength and Dexterity are lent this way; a Focus lent by the Defect
// would be the third. Whatever is added here belongs in debuffPowerIDs too — a
// debt is a debuff, whichever stat it is owed in.
func statLossPowerID(buff BuffType) (PowerID, bool) {
	switch buff {
	case BuffStrength:
		return PowerLoseStrength, true
	case BuffDexterity:
		return PowerLoseDexterity, true
	}
	return "", false
}

// statValue reads the stat a lent-stat power works on, for its log line.
func (r *Combatant) statValue(buff BuffType) int {
	if buff == BuffDexterity {
		return r.Dexterity
	}
	return r.Strength
}

// Lose Strength / Lose Dexterity: at the end of the owner's turn the debt comes
// due and the stat goes back down — the other half of a stat that was only ever
// lent for the turn (Flex, the Flex Potion, the Speed Potion). The loss lands as
// a debuff on the owner, so an Artifact charge can answer it and leave the stat
// where it is. See Combatant.OweStatLoss, which is how the debt is run up.
type loseStatPower struct {
	BasePower
	buff BuffType
}

func (p *loseStatPower) Describe() string {
	return fmt.Sprintf("%s %d (owed at the end of your turn)", p.PowerID, p.Stacks)
}

func (p *loseStatPower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 || owner == nil {
		return
	}
	// The debt is settled either way: an Artifact charge that absorbs it pays it
	// off, rather than deferring the loss to the turn after.
	if owner.ApplyBuff(owner, p.buff, -p.Stacks) {
		fmt.Printf("  %v loses %d %s. (%s %d)\n", owner.Name, p.Stacks, p.buff, p.buff, owner.statValue(p.buff))
	}
	p.Stacks = 0
}

// Mode Shift: Stacks is the damage the Guardian must still receive before it
// curls into Defensive Mode. The Guardian owns the countdown (it decrements
// this from its OnAttacked hook, pre-Block, and removes the power when it
// shifts); the power owns the count and how it reads on the status line.
type modeShiftPower struct{ BasePower }

func (p *modeShiftPower) Describe() string {
	return fmt.Sprintf("Mode Shift %d (damage until Defensive Mode)", p.Stacks)
}

// Sharp Hide: Stacks is the damage dealt back whenever the player plays an
// Attack. The owning enemy fires it from its OnPlayerCardPlayed hook, which is
// where player card plays reach the enemy side.
type sharpHidePower struct{ BasePower }

func (p *sharpHidePower) Describe() string {
	return fmt.Sprintf("Sharp Hide %d (damages you when you play an Attack)", p.Stacks)
}

// ── The City's powers ─────────────────────────────────────────────────────────

// Flying: attack damage against the owner is halved (see CalcDamage), and every
// attack that reaches it spends a stack. An owner that runs out is grounded —
// Byrd's Stunned → Headbutt → Go Airborne sequence — while one that still has
// stacks left at the end of its turn climbs back to where it started.
type flyingPower struct {
	BasePower
	full int
}

func (p *flyingPower) Describe() string {
	return fmt.Sprintf("Flying %d (halves attack damage)", p.Stacks)
}

func (p *flyingPower) OnAttacked(_ *Combatant, _ PowerContext, _ *Combatant) {
	if p.Stacks > 0 {
		p.Stacks--
	}
}

func (p *flyingPower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks > 0 && p.Stacks < p.full {
		p.Stacks = p.full
		fmt.Printf("  %s is still airborne. (Flying %d)\n", owner.Name, p.Stacks)
	}
}

// Plated Armor: the owner plates itself with this much Block at the end of each
// of its turns. Only damage that gets through to HP dents the armour — a hit the
// Block soaks leaves it intact (see Combatant.tickPlatedArmor).
type platedArmorPower struct{ BasePower }

func (p *platedArmorPower) Describe() string {
	return fmt.Sprintf("Plated Armor %d (blocks, and only HP damage dents it)", p.Stacks)
}

func (p *platedArmorPower) OnEndOfTurn(owner *Combatant, _ PowerContext) {
	if p.Stacks <= 0 {
		return
	}
	fmt.Printf("  Plated Armor grants %s %d Block.\n", owner.Name, p.Stacks)
	owner.GainRawBlock(uint(p.Stacks))
}

// panacheCardsPerBlast is how many cards a turn Panache waits for.
const panacheCardsPerBlast = 5

// Panache: every fifth card played in a turn detonates for its damage. The tally
// belongs to the power, so it starts when Panache is played rather than counting
// the cards that came before it, and it resets with each turn. The card that
// lands Panache is not one of its five — the count stands at five to go the
// moment it resolves — and the driver gives that for free: the card-played
// broadcast fires before the card's own effect, so the power never sees the card
// that created it. A second Panache does count, like any other card played.
type panachePower struct {
	BasePower
	played int
}

func (p *panachePower) Describe() string {
	return fmt.Sprintf("Panache %d (%d/%d cards; the fifth deals %d to all)",
		p.Stacks, p.played, panacheCardsPerBlast, p.Stacks)
}

func (p *panachePower) OnStartOfTurn(_ *Combatant, _ PowerContext) { p.played = 0 }

func (p *panachePower) OnCardPlayed(_ *Combatant, ctx PowerContext, _ CardType) {
	if ctx == nil || p.Stacks <= 0 {
		return
	}
	p.played++
	if p.played < panacheCardsPerBlast {
		return
	}
	p.played = 0
	fmt.Printf("  Panache deals %d damage to all enemies.\n", p.Stacks)
	ctx.DealRawDamageToAllEnemies(p.Stacks)
}

// Confused: every card is priced at random as it is drawn, for the rest of the
// combat. Snecko's Perplexing Glare inflicts it and Snecko Eye brings it on
// yourself; either way it lasts the fight, so it carries no stack count and the
// draw code simply reads whether it is present.
type confusedPower struct{ BasePower }

func (p *confusedPower) Describe() string {
	return "Confused (card costs are randomized)"
}

// Intangible: while it lasts, every source of damage or HP loss against the
// owner is cut to 1 — attacks, reflected damage, and the self-inflicted losses
// from cards and statuses alike. Stacks are turns, ticked like any other
// duration effect: the player's armed decrement, the enemy's plain one.
//
// The cut happens before Block, matching the real game: 1 damage into any Block
// at all is 0, so an Intangible turn behind a Defend takes nothing.
type intangiblePower struct{ durationDebuffPower }

func (p *intangiblePower) Describe() string {
	return fmt.Sprintf("Intangible %d (damage taken reduced to 1)", p.Stacks)
}

// Malleable: every attack that lands hardens the owner for Stacks Block and
// makes the next one harden it by one more. It springs back to the value it
// started at when the owner's turn comes round.
//
// The hardening resolves AFTER the hit that caused it, so that hit lands in
// full and only the following one meets the new Block. Triggering pre-Block
// would let Malleable absorb its own trigger, which both blunts every attack by
// 3 and hides the ramp: an 8-damage hit would read as 5.
type malleablePower struct {
	BasePower
	base int
}

func (p *malleablePower) Describe() string {
	return fmt.Sprintf("Malleable %d (hardens as it is hit)", p.Stacks)
}

func (p *malleablePower) OnAttackResolved(owner *Combatant, _ PowerContext, _ *Combatant) {
	if p.Stacks <= 0 {
		return
	}
	fmt.Printf("  Malleable grants %s %d Block.\n", owner.Name, p.Stacks)
	owner.GainRawBlock(uint(p.Stacks))
	p.Stacks++
}

func (p *malleablePower) OnStartOfTurn(_ *Combatant, _ PowerContext) {
	if p.base > 0 {
		p.Stacks = p.base
	}
}

// Barricade: the owner's Block is never cleared between turns. A marker power —
// the turn loops read it rather than it hooking anything.
type barricadePower struct{ BasePower }

func (p *barricadePower) Describe() string { return "Barricade (Block is never lost)" }

// Painful Stabs: every hit the owner lands that gets past the player's Block
// puts a Wound in their discard pile — a hit Block ate entirely leaves nothing.
// The Book of Stabbing fires it from its attacks; the power exists so the trait
// names and explains itself on the enemy's line.
type painfulStabsPower struct{ BasePower }

func (p *painfulStabsPower) Describe() string {
	return "Painful Stabs (each unblocked hit adds a Wound to your discard)"
}

// Hex: every non-Attack card the owner plays shuffles one Dazed per stack into
// their draw pile. The Chosen's signature debuff, and the reason to lead with
// Attacks. The Chosen applies a single stack, so one non-Attack costs one Dazed.
type hexPower struct{ BasePower }

func (p *hexPower) Describe() string {
	return fmt.Sprintf("Hex %d (each non-Attack shuffles %d Dazed into your draw pile)", p.Stacks, p.Stacks)
}

func (p *hexPower) OnCardPlayed(_ *Combatant, ctx PowerContext, cardType CardType) {
	if ctx == nil || p.Stacks <= 0 || cardType == TypeAttack {
		return
	}
	// Each Dazed announces itself as the Hex's doing, so there is no summary line
	// on top of the ones the cards arrive on.
	for range p.Stacks {
		ctx.ShuffleCardIntoDraw("Hex", MakeDazed())
	}
}

// newPower constructs a fresh power of the given ID seeded with amount stacks.
func newPower(id PowerID, amount int) Power {
	base := BasePower{PowerID: id, Stacks: amount}
	switch id {
	case PowerDemonForm:
		return &demonFormPower{base}
	case PowerMetallicize:
		return &metallicizePower{base}
	case PowerRitual:
		// Unarmed by default; ApplyRitual arms an enemy's Incantation.
		return &ritualPower{BasePower: base}
	case PowerBerserk:
		return &berserkPower{base}
	case PowerBrutality:
		return &brutalityPower{base}
	case PowerCombust:
		return &combustPower{base}
	case PowerDarkEmbrace:
		return &darkEmbracePower{base}
	case PowerFeelNoPain:
		return &feelNoPainPower{base}
	case PowerFireBreathing:
		return &fireBreathingPower{base}
	case PowerEvolve:
		return &evolvePower{base}
	case PowerJuggernaut:
		return &juggernautPower{base}
	case PowerRupture:
		return &rupturePower{base}
	case PowerRage:
		return &ragePower{base}
	case PowerThorns:
		return &thornsPower{base}
	case PowerFlameBarrier:
		return &flameBarrierPower{base}
	case PowerBuffer:
		return &bufferPower{base}
	case PowerDoubleTap:
		return &doubleTapPower{base}
	case PowerDuplication:
		return &duplicationPower{base}
	case PowerTheBomb:
		return &theBombPower{BasePower: base}
	case PowerGainStrength:
		return &gainStrengthPower{base}
	case PowerLoseStrength:
		return &loseStatPower{BasePower: base, buff: BuffStrength}
	case PowerLoseDexterity:
		return &loseStatPower{BasePower: base, buff: BuffDexterity}
	case PowerModeShift:
		return &modeShiftPower{base}
	case PowerSharpHide:
		return &sharpHidePower{base}
	case PowerFlying:
		return &flyingPower{BasePower: base, full: amount}
	case PowerPlatedArmor:
		return &platedArmorPower{base}
	case PowerMalleable:
		return &malleablePower{BasePower: base, base: amount}
	case PowerBarricade:
		return &barricadePower{base}
	case PowerPainfulStabs:
		return &painfulStabsPower{base}
	case PowerHex:
		return &hexPower{base}
	case PowerPanache:
		return &panachePower{BasePower: base}
	case PowerIntangible:
		return &intangiblePower{durationDebuffPower{BasePower: base}}
	case PowerConfused:
		return &confusedPower{base}
	case PowerConstricted:
		return &constrictedPower{base}
	case PowerSlow:
		return &slowPower{BasePower: base}
	case PowerDrawReduction:
		return &drawReductionPower{durationDebuffPower{BasePower: base}}
	case PowerFading:
		return &fadingPower{base}
	case PowerShifting:
		return &shiftingPower{base}
	case PowerExplosive:
		return &explosivePower{base}
	case PowerRegenerate:
		return &regeneratePower{base}
	case PowerRegeneration:
		return &regenerationPower{base}
	case PowerStrengthUp:
		return &strengthUpPower{base}
	case PowerCuriosity:
		return &curiosityPower{base}
	case PowerLifeLink:
		return &lifeLinkPower{base}
	case PowerUnawakened:
		return &unawakenedPower{base}
	case PowerReactive:
		return &reactivePower{base}
	case PowerTimeWarp:
		return &timeWarpPower{BasePower: base}
	case PowerInvincible:
		return &invinciblePower{BasePower: base, remaining: amount}
	case PowerSurrounded:
		return &surroundedPower{base}
	case PowerBack:
		return &backAttackPower{base}
	case PowerBeatOfDeath:
		return &beatOfDeathPower{base}
	case PowerWeak, PowerVulnerable, PowerFrail:
		return &durationDebuffPower{BasePower: base}
	case PowerEntangle:
		return &entanglePower{durationDebuffPower{BasePower: base}}
	default:
		return &base
	}
}
