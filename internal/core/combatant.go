package core

import (
	"fmt"
	"strings"
)

// Combatant is the shared combat surface of any fighter — the player or an
// enemy. It owns health, the stat modifiers, Block, the status/power system,
// and the combat math (DealDamage, ApplyBuff, GainBlock, …). Both Role (the
// player) and enemies.Enemy embed it, so an enemy no longer carries the
// player-only state (piles, relics, deck, energy bookkeeping, card fields).
type Combatant struct {
	ID     uint
	Name   string
	HP     uint
	MAX_HP uint

	Strength  int // Increases damage dealt by Attacks.
	Dexterity int // Increases block given by cards.
	Focus     int

	Block uint

	Energy    int
	MaxEnergy int

	// HPLossesThisCombat and NoBlockFromCardsTurns are read or written by
	// the shared combat methods, so they live here even though only the player
	// uses them today.
	//
	// TurnActive marks the owner's own turn, between the start-of-turn tick and
	// end-of-turn processing. Self-inflicted duration debuffs applied while it is
	// set have already had this turn (see ApplyBuff).
	TurnActive bool
	// HPLossesThisCombat counts how many times HP has come off this combat, not
	// how much: Blood for Blood asks 1 less Energy "for each time you lose HP",
	// so a 30-damage hit and a 1-HP Offering are worth the same one. Every hit
	// of a multi-hit attack that reaches HP is its own time.
	HPLossesThisCombat    int
	NoBlockFromCardsTurns int // Cannot gain Block from cards for N turns

	// Relics is what this combatant carries. Only the player ever holds any, but
	// it lives here rather than on Role because the shared combat math has to ask
	// a *Combatant* what it is carrying: the rule a relic bends belongs to the
	// side being hit, not to whoever is swinging. See HasRelic.
	Relics []Relic

	// CardInFlight is the card whose effect is resolving and CardDamageDoubled
	// marks that card's damage as doubled, both set by the driver around the play
	// and cleared after it. They are what lets CalcDamage price a hit by the card
	// that threw it: Strike Dummy and Akabeko add to it, Pen Nib doubles it.
	CardInFlight      *Card
	CardDamageDoubled bool

	// AkabekoReady marks the combat's first Attack as still unspent, and
	// RedSkullActive whether the Skull's Strength is currently applied.
	AkabekoReady   bool
	RedSkullActive bool

	// Combat hooks fired by the shared methods. Nil unless installed; both the
	// player and enemies set some of these (e.g. curl-up on OnLoseHP).
	OnAttacked   func(damage int) // Called when attacked, before block/HP resolution
	OnGoldStolen func(amount int) // Called when an enemy steals gold from this combatant
	OnGainBlock  func(amount uint)
	OnLoseHP     func(amount int)
	// OnCardBlockGained fires for Block a card granted, once per gain and with
	// the Dexterity already in it — the driver announces the player's on it. It
	// fires just before the Block lands, so total is what the owner is about to
	// stand behind rather than what they hold now. Only the player has one: an
	// enemy's Block speaks through the move that raised it.
	OnCardBlockGained func(amount, total int)
	// OnLoseHPFromAttack fires only when an attack is what took the HP off, so
	// triggers that react to being *attacked* (Mad Gremlin's Angry) ignore
	// potion, power, and reflected damage, which reach OnLoseHP alone. Unlike
	// OnLoseHP it fires per hit rather than once per attack, so a multi-hit
	// card triggers it once for each hit that lands.
	OnLoseHPFromAttack     func(amount int)
	OnDebuffApplied        func(source, target *Combatant, buff BuffType, stacks int)
	OnAttackSequenceLoseHP func(amount int)        // Called once after an attack sequence finishes dealing HP damage
	OnBrokeBlock           func(target *Combatant) // Fired on the attacker when it breaks the target's Block (e.g. Hand Drill)
	// SurviveLethal is a last chance the driver supplies from outside core: the
	// Fairy in a Bottle on the player's belt, which core cannot see. Called by
	// SurviveLethalDamage once HP has already reached zero; true means the owner is
	// back on their feet.
	SurviveLethal func() bool

	attackSequenceDepth     int
	attackSequenceHPLossAcc int

	// Powers holds stackable status effects with lifecycle hooks. New mechanics
	// live here as Power implementations instead of as dedicated fields.
	Powers []Power
	// powerCtx lets hooks fired from within core (e.g. OnGainBlock in
	// GainRawBlock) reach combat operations. Set once per combat by the driver.
	powerCtx PowerContext
}

// SetPowerContext stores the combat context used by core-fired power hooks.
func (r *Combatant) SetPowerContext(ctx PowerContext) { r.powerCtx = ctx }

// AddPower applies amount stacks of a power, stacking with any existing
// instance of the same ID.
func (r *Combatant) AddPower(id PowerID, amount int) {
	if p := r.GetPower(id); p != nil {
		p.AddAmount(amount)
		return
	}
	r.Powers = append(r.Powers, newPower(id, amount))
}

// GetPower returns the active power with the given ID, or nil.
func (r *Combatant) GetPower(id PowerID) Power {
	for _, p := range r.Powers {
		if p.ID() == id {
			return p
		}
	}
	return nil
}

// PowerAmount returns the stack count of a power, or 0 if absent.
func (r *Combatant) PowerAmount(id PowerID) int {
	if p := r.GetPower(id); p != nil {
		return p.Amount()
	}
	return 0
}

// HasPower reports whether the role currently has the given power.
func (r *Combatant) HasPower(id PowerID) bool { return r.GetPower(id) != nil }

// TickPowersStartOfTurn fires every power's start-of-turn hook, then prunes
// powers that have dropped to zero stacks. Powers that expire at the start of
// the owner's next turn (e.g. Flame Barrier) zero themselves here, so they
// remain active through the preceding enemy turn.
func (r *Combatant) TickPowersStartOfTurn(ctx PowerContext) {
	for _, p := range r.Powers {
		p.OnStartOfTurn(r, ctx)
	}
	r.pruneZeroPowers()
}

// TickPowersEndOfTurn fires every power's end-of-turn hook, then prunes powers
// that have dropped to zero stacks (turn-scoped powers zero themselves here, and
// so does a Regeneration that has faded out).
func (r *Combatant) TickPowersEndOfTurn(ctx PowerContext) {
	for _, p := range r.Powers {
		p.OnEndOfTurn(r, ctx)
	}
	r.pruneZeroPowers()
}

// TickDebuffDurationsPlayer counts down the owner's duration debuffs at the
// start of the player's turn, using the armed decrement so a debuff is not
// spent on the turn it lands. Replaces the old Prev*Count gate.
func (r *Combatant) TickDebuffDurationsPlayer() {
	for _, p := range r.Powers {
		if d, ok := p.(durationDebuff); ok {
			d.tickArmed()
		}
	}
	r.pruneZeroPowers()
}

// TickDebuffDurationsEnemy counts down the owner's duration debuffs at the end
// of the enemy's turn, after it has acted (plain decrement, no arming).
func (r *Combatant) TickDebuffDurationsEnemy() {
	for _, p := range r.Powers {
		if d, ok := p.(durationDebuff); ok {
			d.tickPlain()
		}
	}
	r.pruneZeroPowers()
}

// adjustPowerStacks changes a stacking counter power by delta and reports
// whether its amount increased (a real debuff application, for OnDebuffApplied).
// A non-positive resulting count removes the power, matching the old max(0, …).
func (r *Combatant) adjustPowerStacks(id PowerID, delta int) bool {
	if delta == 0 {
		return false
	}
	before := r.PowerAmount(id)
	r.AddPower(id, delta)
	if r.PowerAmount(id) <= 0 {
		r.RemovePower(id)
	}
	return r.PowerAmount(id) > before
}

// ApplyRitual grants Ritual, which is Strength at the end of every one of the
// owner's turns. skipFirst withholds the first payout, so the turn it lands on
// passes without Strength.
//
// Only the first application decides that: Ritual already ticking keeps ticking,
// so a second Incantation adds its stacks without buying another turn of grace.
func (r *Combatant) ApplyRitual(stacks int, skipFirst bool) {
	if stacks == 0 {
		return
	}
	fresh := !r.HasPower(PowerRitual)
	r.adjustPowerStacks(PowerRitual, stacks)
	if !fresh {
		return
	}
	if p, ok := r.GetPower(PowerRitual).(*ritualPower); ok {
		p.skipFirst = skipFirst
	}
}

// ArmTheBomb lights one of The Bomb's fuses: damage to every enemy, turns from
// now, counted down at the end of each of the owner's turns.
//
// A copy played while another Bomb is already burning is a fuse of its own
// rather than a stack on that one, unless the two were lit on the same turn (see
// theBombPower). That is why arming a Bomb goes through here and not AddPower:
// the stack count follows the fuses, not the other way round.
func (r *Combatant) ArmTheBomb(turns, damage int) {
	if turns <= 0 || damage <= 0 {
		return
	}
	r.AddPower(PowerTheBomb, 1)
	if p, ok := r.GetPower(PowerTheBomb).(*theBombPower); ok {
		p.arm(turns, damage)
		p.Stacks = len(p.fuses)
	}
}

// ResetStatuses strips everything that has been done to a combatant — every
// power but the ones named, the Block it was holding, and the Strength,
// Dexterity and Focus it had been lent or docked. What is left is the body and
// the traits it was born with.
//
// It is what a revival is: a Darkling's Reincarnate brings back the Darkling,
// not the Vulnerable that felled it. The keep list is for the traits that raised
// it — the Life Link itself.
//
// It reports whether anything was actually cleared, so the effect can say so
// only when there was something to say.
func (r *Combatant) ResetStatuses(keep ...PowerID) bool {
	kept := r.Powers[:0]
	for _, p := range r.Powers {
		for _, id := range keep {
			if p.ID() == id {
				kept = append(kept, p)
				break
			}
		}
	}
	cleared := len(kept) != len(r.Powers) ||
		r.Block != 0 || r.Strength != 0 || r.Dexterity != 0 || r.Focus != 0
	r.Powers = kept
	r.Block = 0
	r.Strength = 0
	r.Dexterity = 0
	r.Focus = 0
	return cleared
}

// ClearDebuffs removes every debuff: the four that count down, the two that last
// the fight (Hex, Confusion), and whatever a debuff has docked off the stats.
// Used by Orange Pellets, the Champ's Anger and the Awakened One's Rebirth, all
// of which are stated as removing all debuffs rather than only the ones with a
// timer.
//
// Strength, Dexterity and Focus are fields here rather than powers, so a Disarm
// left its −4 sitting on a boss that had just shrugged off "every debuff". Only
// the negative side goes: what is working for the owner is not a debuff, so the
// Strength a Curiosity earned survives the Rebirth that sheds the Disarm.
func (r *Combatant) ClearDebuffs() {
	kept := r.Powers[:0]
	for _, p := range r.Powers {
		if IsDebuffPower(p.ID()) {
			continue
		}
		kept = append(kept, p)
	}
	r.Powers = kept
	r.Strength = max(0, r.Strength)
	r.Dexterity = max(0, r.Dexterity)
	r.Focus = max(0, r.Focus)
}

// ConsumeBuffer spends one Buffer charge to cancel an HP loss of amount, and
// reports whether it did. Call it at every point HP is about to be subtracted,
// after Block has absorbed what it can: Buffer covers what Block does not.
// Nothing downstream of a prevented loss should run — no HP change, no
// damage-taken tally, no OnLoseHP hooks.
func (r *Combatant) ConsumeBuffer(amount int) bool {
	if amount <= 0 || r.PowerAmount(PowerBuffer) <= 0 {
		return false
	}
	r.adjustPowerStacks(PowerBuffer, -1)
	fmt.Printf("  Buffer prevents %d HP loss for %v.\n", amount, r.Name)
	return true
}

// SpendPowerCharge spends one stack of a charge-counting power (Double Tap) and
// reports whether there was one to spend. The power leaves once its last charge
// is gone, so it never lingers on the status line at zero.
func (r *Combatant) SpendPowerCharge(id PowerID) bool {
	if r.PowerAmount(id) <= 0 {
		return false
	}
	r.adjustPowerStacks(id, -1)
	return true
}

// absorbWithArtifact spends one Artifact charge to cancel the debuff named by
// label, and reports whether it did. What was absorbed is spelled out because a
// charge spent is a decision the player has to be able to follow — and because
// "absorbs the Strength" on a card that grants Strength reads as the opposite of
// what happened.
func (r *Combatant) absorbWithArtifact(label string) bool {
	if r.PowerAmount(PowerArtifact) <= 0 {
		return false
	}
	r.adjustPowerStacks(PowerArtifact, -1)
	fmt.Printf("  %v's Artifact absorbs the %s. (Artifact %d)\n", r.Name, label, r.PowerAmount(PowerArtifact))
	return true
}

// debuffLabel names a debuff for the absorb line. Weak and its kin are named
// outright; a stat change is named as the loss it is, with its size, since
// "Strength" alone does not say which way it was going.
func debuffLabel(buff BuffType, stacks int) string {
	switch buff {
	case BuffStrength, BuffDexterity:
		return fmt.Sprintf("loss of %d %s", -stacks, buff)
	}
	return string(buff)
}

// OweStatLoss banks a stat loss the owner will pay when its own turn ends: the
// Strength Flex lends, the Dexterity a Speed Potion lends. It reports whether
// the debt was banked.
//
// Running up the debt is itself a debuff landing on the owner, so an Artifact
// charge answers it on the spot and nothing is owed at all. A debt that does get
// banked asks the same question again when it comes due, so an Artifact gained
// in between still pays it off — which is why a single charge held while both a
// Flex and a Speed Potion are in play goes to whichever of them was drunk under
// its cover, and the other is paid in full at end of turn.
func (r *Combatant) OweStatLoss(buff BuffType, amount int) bool {
	id, ok := statLossPowerID(buff)
	if !ok || amount <= 0 {
		return false
	}
	if r.absorbWithArtifact(fmt.Sprintf("end-of-turn loss of %d %s", amount, buff)) {
		return false
	}
	r.AddPower(id, amount)
	return true
}

// RemovePower drops the power with the given ID, if present.
func (r *Combatant) RemovePower(id PowerID) {
	kept := r.Powers[:0]
	for _, p := range r.Powers {
		if p.ID() != id {
			kept = append(kept, p)
		}
	}
	r.Powers = kept
}

// pruneZeroPowers drops any power with a non-positive stack count.
func (r *Combatant) pruneZeroPowers() {
	kept := r.Powers[:0]
	for _, p := range r.Powers {
		if p.Amount() > 0 {
			kept = append(kept, p)
		}
	}
	r.Powers = kept
}

// TriggerCardPlayed broadcasts a card-played event to every power.
func (r *Combatant) TriggerCardPlayed(ctx PowerContext, cardType CardType) {
	for _, p := range r.Powers {
		p.OnCardPlayed(r, ctx, cardType)
	}
}

// TriggerLoseHPFromCard broadcasts a card-caused HP loss to every power.
func (r *Combatant) TriggerLoseHPFromCard(ctx PowerContext) {
	for _, p := range r.Powers {
		p.OnLoseHPFromCard(r, ctx)
	}
}

// TriggerAttacked broadcasts an incoming attack (from attacker) to every power,
// using the stored PowerContext (this event originates inside core).
func (r *Combatant) TriggerAttacked(attacker *Combatant) {
	for _, p := range r.Powers {
		p.OnAttacked(r, r.powerCtx, attacker)
	}
}

// TriggerAttackResolved broadcasts the same attack as TriggerAttacked, once
// Block and HP loss have been applied.
func (r *Combatant) TriggerAttackResolved(attacker *Combatant) {
	for _, p := range r.Powers {
		p.OnAttackResolved(r, r.powerCtx, attacker)
	}
}

// TriggerCardExhausted broadcasts a card-exhaust event to every power.
func (r *Combatant) TriggerCardExhausted(ctx PowerContext) {
	for _, p := range r.Powers {
		p.OnCardExhausted(r, ctx)
	}
}

// TriggerCardDrawn broadcasts a card-drawn event to every power.
func (r *Combatant) TriggerCardDrawn(ctx PowerContext, card *Card) {
	for _, p := range r.Powers {
		p.OnCardDrawn(r, ctx, card)
	}
}

// TriggerGainBlock broadcasts a Block-gained event to every power, using the
// stored PowerContext (this event originates inside core).
func (r *Combatant) TriggerGainBlock(amount int) {
	for _, p := range r.Powers {
		p.OnGainBlock(r, r.powerCtx, amount)
	}
}

// PowerSummaries returns each power's display string, for the combat status line.
func (r *Combatant) PowerSummaries() []string {
	out := make([]string, 0, len(r.Powers))
	for _, p := range r.Powers {
		if statusLinePowerIDs[p.ID()] {
			continue // rendered inline by Role.String()
		}
		out = append(out, p.Describe())
	}
	return out
}

// BuffSummaries and DebuffSummaries are every live status the combatant carries,
// split by whose side it is on and rendered by the power itself. Between them
// they cover the whole power list — the six String() renders inline included,
// which is why a caller printing these two lists prints Vitals rather than the
// full line. The split is the same one a cleanse reads (IsDebuffPower), so a
// status cannot be a debuff for Orange Pellets and a buff on screen.
func (r *Combatant) BuffSummaries() []string { return r.statusSummaries(false) }

func (r *Combatant) DebuffSummaries() []string { return r.statusSummaries(true) }

func (r *Combatant) statusSummaries(debuffs bool) []string {
	out := make([]string, 0, len(r.Powers))
	for _, p := range r.Powers {
		if IsDebuffPower(p.ID()) == debuffs {
			out = append(out, p.Describe())
		}
	}
	return out
}

// Vitals is String without the statuses: the name, HP, Block and the stat
// modifiers. The combat panel renders the player this way because it lists the
// statuses itself, as separate buff and debuff lines; every other screen wants
// the whole line and calls String.
func (r Combatant) Vitals() string {
	// The name and the labels stay plain; what is painted is the reading — the
	// HP that is running out, the Block that is standing, the stat that has been
	// bent one way or the other. Nothing measures this line, so it is painted
	// where it is built.
	hp := Paint(HPColor(r.HP, r.MAX_HP), fmt.Sprintf("%d/%d", r.HP, r.MAX_HP))
	parts := []string{fmt.Sprintf("%s HP: %s", r.Name, hp)}
	if r.Block > 0 {
		parts = append(parts, Paint(BlockColor, fmt.Sprintf("Block %d", r.Block)))

	}
	if r.Strength != 0 {
		parts = append(parts, Paint(StatColor(r.Strength), fmt.Sprintf("Str %d", r.Strength)))
	}
	if r.Dexterity != 0 {
		parts = append(parts, Paint(StatColor(r.Dexterity), fmt.Sprintf("Dex %d", r.Dexterity)))
	}
	if r.Focus != 0 {
		parts = append(parts, Paint(StatColor(r.Focus), fmt.Sprintf("Focus %d", r.Focus)))
	}
	return strings.Join(parts, " │ ")
}

// String returns a compact status line: Name HP: x/max, then any non-zero
// stats separated by " │ " so it composes cleanly into the combat header.
// This is the shared combatant render, used for enemies and by Role.String.
func (r Combatant) String() string {
	// The statuses that ride on the vitals line are painted by which way they
	// cut, not by what they are called: red for what is being done to this
	// combatant, green for what it is carrying in its favour.
	parts := []string{r.Vitals()}
	if v := r.PowerAmount(PowerVulnerable); v > 0 {
		parts = append(parts, Paint(DebuffColor, fmt.Sprintf("Vulnerable %d", v)))
	}
	if w := r.PowerAmount(PowerWeak); w > 0 {
		parts = append(parts, Paint(DebuffColor, fmt.Sprintf("Weak %d", w)))
	}
	if f := r.PowerAmount(PowerFrail); f > 0 {
		parts = append(parts, Paint(DebuffColor, fmt.Sprintf("Frail %d", f)))
	}
	if rit := r.PowerAmount(PowerRitual); rit > 0 {
		parts = append(parts, Paint(BuffColor, fmt.Sprintf("Ritual %d", rit)))
	}
	if r.PowerAmount(PowerEntangle) > 0 {
		parts = append(parts, Paint(DebuffColor, "Entangled"))
	}
	if art := r.PowerAmount(PowerArtifact); art > 0 {
		parts = append(parts, Paint(BuffColor, fmt.Sprintf("Artifact %d", art)))
	}
	return strings.Join(parts, " │ ")
}

// CalcDamage computes the final damage r would deal to target for the given
// base damage value, applying Strength, Weak (attacker), and Vulnerable (target).
// It does NOT modify any state; use it for intent display or inside DealDemage.
func (r *Combatant) CalcDamage(target *Combatant, baseDmg int) int {
	d := max(0, baseDmg+r.Strength+r.CardAttackBonus(r.CardInFlight))
	// Weak: attacker deals 25% less damage (floor)
	if r.PowerAmount(PowerWeak) > 0 {
		d = int(float64(d) * 0.75)
	}
	// Back: the attacker is standing at a Surrounded target's back, where its
	// hits land half again as hard. Both halves of the rule are asked for — the
	// one behind you, and the fact that you have a behind at all — because
	// either alone means nothing. Attacker-side, like Weak, and so before the
	// target's own Vulnerable.
	if r.PowerAmount(PowerBack) > 0 && target.PowerAmount(PowerSurrounded) > 0 {
		d = int(float64(d) * (1 + float64(BackAttackPercent)/100))
	}
	// Vulnerable: target takes 50% more damage (floor), or whatever either side
	// has bent that to — Odd Mushroom softens it, Paper Phrog sharpens it.
	if target.PowerAmount(PowerVulnerable) > 0 {
		d = int(float64(d) * (1 + float64(target.vulnerablePercent(r))/100))
	}
	// Slow: the target takes 10% more per card it has played this turn, so the
	// same attack hits a busy turn far harder than a quiet one.
	if n := target.slowCardsPlayed(); n > 0 {
		d = int(float64(d) * (1 + float64(n*slowDamagePercent)/100))
	}
	// Flying: an airborne target takes half (floor). Applied last so the intent
	// preview and the hit agree on the halved figure.
	if target.PowerAmount(PowerFlying) > 0 {
		d = int(float64(d) * 0.5)
	}
	// Pen Nib's tenth Attack, doubled after everything that shaped the hit and
	// before the Intangible cap, which answers whatever finally arrives.
	if r.CardDamageDoubled {
		d *= 2
	}
	// Last, like Flying, so the intent preview and the hit agree on the figure.
	return target.ReduceForIntangible(d)
}

// HasRelic reports whether this combatant carries the named relic. Always false
// for enemies, which carry none.
//
// This is how a relic that bends a rule of the combat math states its case:
// asked at the moment the rule is applied, never mirrored into a Power or into a
// field some hook has to remember to set. Odd Mushroom below is the pattern;
// Ginger and Turnip refusing Weak and Frail in ApplyBuff will be the same shape.
func (r *Combatant) HasRelic(name string) bool { return HasRelic(r.Relics, name) }

// The extra damage a Vulnerable target takes: half again as much, a quarter more
// for whoever carries an Odd Mushroom, three quarters more when a Paper Phrog is
// on the other side of the swing.
const (
	DefaultVulnerablePercent     = 50
	OddMushroomVulnerablePercent = 25
	PaperPhrogVulnerablePercent  = 75
)

// vulnerablePercent is the extra damage r takes while Vulnerable from a hit by
// attacker, in percent. The two relics that bend it cannot both apply: the Phrog
// belongs to whoever is swinging and the Mushroom to whoever is being hit, and
// only the player carries relics, so at most one side of any swing has either.
func (r *Combatant) vulnerablePercent(attacker *Combatant) int {
	if r.HasRelic("Odd Mushroom") {
		return OddMushroomVulnerablePercent
	}
	if attacker != nil && attacker.HasRelic("Paper Phrog") {
		return PaperPhrogVulnerablePercent
	}
	return DefaultVulnerablePercent
}

// theBootMinimum is the unblocked attack damage The Boot brings a feeble hit up
// to. It is Torii's mirror image, on the other side of the swing.
const theBootMinimum = 5

// raiseForTheBoot brings a hit of 4 or less up to 5 for an attacker carrying The
// Boot. Like Torii it is measured on what got past Block, and it applies to
// attacks alone.
func (r *Combatant) raiseForTheBoot(remaining int) int {
	if remaining <= 0 || remaining >= theBootMinimum || !r.HasRelic("The Boot") {
		return remaining
	}
	fmt.Printf("  The Boot stomps the hit up to %d.\n", theBootMinimum)
	return theBootMinimum
}

// ReduceForTungstenRod takes 1 off any HP loss for a combatant carrying a
// Tungsten Rod. Every path that costs HP calls it, so it answers a card's
// self-damage and reflected damage as readily as an attack — and it lands after
// Torii, so the two together shrug a small hit off entirely.
func (r *Combatant) ReduceForTungstenRod(loss int) int {
	if loss <= 0 || !r.HasRelic("Tungsten Rod") {
		return loss
	}
	fmt.Println("  Tungsten Rod shrugs off 1 damage.")
	return loss - 1
}

// refusesDebuff reports whether a relic r carries turns this debuff away
// outright: Ginger for Weakened, Turnip for Frail. Unlike an Artifact charge
// nothing is spent — the refusal holds for the whole run.
func (r *Combatant) refusesDebuff(buff BuffType, stacks int) bool {
	if stacks <= 0 {
		return false
	}
	switch buff {
	case BuffWeak:
		return r.HasRelic("Ginger")
	case BuffFrail:
		return r.HasRelic("Turnip")
	}
	return false
}

// What the two flat card-damage relics are worth.
const (
	strikeDummyBonus = 3
	akabekoBonus     = 8
)

// CardAttackBonus is the flat damage a relic adds to every hit of card: Strike
// Dummy to anything with "Strike" in its name, Akabeko to the first Attack of
// the combat. It reads the card rather than a queued number, so the hand's
// preview and the hit itself cannot disagree — the preview asks about a card it
// has not played, the hit asks about the card in flight.
//
// Both apply per hit, so a card that strikes twice collects them twice, the way
// the flat bonus rides a card's damage value in the original.
func (r *Combatant) CardAttackBonus(card *Card) int {
	if card == nil || card.Type != TypeAttack {
		return 0
	}
	bonus := 0
	if r.HasRelic("Strike Dummy") && strings.Contains(card.Name, "Strike") {
		bonus += strikeDummyBonus
	}
	if r.AkabekoReady && r.HasRelic("Akabeko") {
		bonus += akabekoBonus
	}
	return bonus
}

// toriiThreshold is the largest unblocked attack a Torii will shrug off.
const toriiThreshold = 5

// reduceForTorii cuts a small unblocked attack down to 1 for a combatant
// carrying a Torii. It sits in the attack path alone, which is what the relic
// says: HP lost to a card or to reflected damage is not attack damage and is
// left as it is.
func (r *Combatant) reduceForTorii(remaining int) int {
	if remaining <= 0 || remaining > toriiThreshold || !r.HasRelic("Torii") {
		return remaining
	}
	fmt.Printf("  Torii reduces the blow to 1.\n")
	return 1
}

// lizardTailRevivePercent is the share of Max HP a Lizard Tail leaves its owner
// standing on.
const lizardTailRevivePercent = 50

// RefusesHealing reports whether a relic the combatant carries turns healing
// away outright. Mark of the Bloom is the only one, and it turns away every
// heal in the run — including the ones that come with a Max HP gain, which is
// the Max HP's companion rather than the Max HP itself.
func (r *Combatant) RefusesHealing() bool { return r.HasRelic("Mark of the Bloom") }

// MagicFlowerBonusPercent is what the Magic Flower adds to a heal in combat.
const MagicFlowerBonusPercent = 50

// ScaleCombatHealing adjusts a heal for what the combatant carries: the Magic
// Flower makes one half again as effective, rounded up — 5 heals 8, not 7.
//
// It lives here rather than in the driver's restoreHP because the Lizard Tail
// heals from inside core, and the two must agree on the Flower's arithmetic.
// Whether a heal counts as "during combat" is the driver's business; every
// caller in core is by definition mid-fight.
func (r *Combatant) ScaleCombatHealing(amount int) int {
	if amount <= 0 || !r.HasRelic("Magic Flower") {
		return amount
	}
	scaled := amount * (100 + MagicFlowerBonusPercent)
	return (scaled + 99) / 100 // rounded up
}

// SurviveLethalDamage gives a combatant its ways out of the death it has just
// taken: a Fairy in a Bottle emptying itself, or a Lizard Tail snapping off to
// leave it on half its Max HP. Every path that can drop HP to zero calls this, so
// no source of damage bypasses them.
//
// The tail is spent by being removed, the way Maw Bank leaves when it stops
// paying — and it is healing, so Mark of the Bloom refuses it, exactly as that
// relic refuses every heal routed through the driver's restoreHP.
func (r *Combatant) SurviveLethalDamage() {
	if r.HP > 0 {
		return
	}
	// The driver gets first refusal, because the save it holds is one core cannot
	// see: a Fairy in a Bottle on the potion belt. The Fairy goes before the tail
	// — it is the cheaper of the two, and spending it leaves the tail for next
	// time.
	if r.SurviveLethal != nil && r.SurviveLethal() {
		return
	}
	if !r.HasRelic("Lizard Tail") {
		return
	}
	if r.RefusesHealing() {
		fmt.Println("  Mark of the Bloom refuses the Lizard Tail's healing.")
		return
	}
	r.Relics = RemoveRelic(r.Relics, "Lizard Tail")
	// The tail heals, so a Magic Flower makes it worth 75% of Max HP rather than
	// 50%. Healing from zero, so the amount and the level it leaves you on are
	// the same number.
	revive := r.ScaleCombatHealing(int(r.MAX_HP) * lizardTailRevivePercent / 100)
	r.HP = min(r.MAX_HP, uint(max(1, revive)))
	fmt.Printf("  The Lizard Tail snaps off — %v stands back up at %d/%d HP.\n", r.Name, r.HP, r.MAX_HP)
}

// ReduceForIntangible caps incoming damage at 1 while the owner is Intangible.
// Every path that can cost this combatant HP routes through it, so no damage
// source can slip past the cap.
func (r *Combatant) ReduceForIntangible(dmg int) int {
	if dmg > 1 && r.PowerAmount(PowerIntangible) > 0 {
		return 1
	}
	return dmg
}

// GainIntangible grants turns of Intangible, marking it as having already had
// the turn it lands on. Incense Burner fires at the start of the player's turn,
// after the duration tick has already run; an unarmed stack would then survive
// a turn too long. Armed, it covers this turn and the enemy phase that follows,
// then expires at the next tick — which is what "gain 1 Intangible" means.
func (r *Combatant) GainIntangible(turns int) {
	if turns <= 0 {
		return
	}
	r.AddPower(PowerIntangible, turns)
	if d, ok := r.GetPower(PowerIntangible).(durationDebuff); ok {
		d.setArmed(true)
	}
}

// tickPlatedArmor spends a stack of Plated Armor. Only damage that reaches HP
// dents it, so this is called from the HP-loss branch of DealDamage rather than
// from the attacked hook.
func (r *Combatant) tickPlatedArmor() {
	p := r.GetPower(PowerPlatedArmor)
	if p == nil || p.Amount() <= 0 {
		return
	}
	p.AddAmount(-1)
	fmt.Printf("  %v's Plated Armor falls to %d.\n", r.Name, p.Amount())
}

// DealDamage applies damage from r to target, accounting for Weak (attacker),
// Vulnerable (target), and Block absorption.
func (r *Combatant) DealDamage(target *Combatant, dmg uint) {
	if target == nil {
		return
	}
	// Nothing swings at a body already on the floor. A multi-hit attack that
	// kills partway through stops there instead of reading out the rest of its
	// hits against a target that is down — twelve Blood Shots landing on a player
	// who died on the second, and the same for the player's own multi-hit cards.
	//
	// Whatever gets back up does so within the hit that felled it (a Fairy in a
	// Bottle, a Lizard Tail, a Buffer that ate the blow), so it is above zero
	// again by the time the next hit arrives and is struck like anything else.
	if target.HP == 0 {
		return
	}
	d := r.CalcDamage(target, int(dmg))
	fmt.Printf("  %v deals %d damage.\n", r.Name, d)
	// After the swing is announced, so the Invincible line reads as the answer
	// to it rather than as a correction issued before it.
	d = target.CapForInvincible(d)
	if d > 0 {
		if target.OnAttacked != nil {
			target.OnAttacked(d)
		}
		target.TriggerAttacked(r)
	}
	blockBefore := target.Block
	// What got past Block, then the three relics that argue about it: The Boot
	// props a feeble hit up, Torii cuts a small one down, and the Tungsten Rod
	// takes its 1 off whatever is left.
	remaining := r.raiseForTheBoot(target.AbsorbWithBlock(d))
	remaining = target.ReduceForTungstenRod(target.reduceForTorii(remaining))
	if blockBefore > 0 && target.Block == 0 && target.HP > 0 && r.OnBrokeBlock != nil {
		r.OnBrokeBlock(target)
	}
	hpLost := 0
	if remaining > 0 && !target.ConsumeBuffer(remaining) {
		hpLost = remaining
		target.HP = uint(max(0, int(target.HP)-hpLost))
		target.HPLossesThisCombat++
		fmt.Printf("  %v loses %d HP. (%d/%d)\n", target.Name, hpLost, target.HP, target.MAX_HP)
		target.SurviveLethalDamage()
		target.tickPlatedArmor()
		// OnLoseHPFromAttack fires per hit, so a multi-hit card angers a Mad
		// Gremlin once for every hit that lands.
		if target.OnLoseHPFromAttack != nil {
			target.OnLoseHPFromAttack(hpLost)
		}
		if target.attackSequenceDepth > 0 {
			// Deferred to EndAttackSequence, which fires it once with the total.
			target.attackSequenceHPLossAcc += hpLost
		} else if target.OnLoseHP != nil {
			target.OnLoseHP(hpLost)
		}
	}
	// Last, so a power reacting here (Malleable) cannot shield the hit that
	// triggered it — only the next one. Fires on any attack that connected,
	// including one Block fully absorbed.
	if d > 0 {
		target.TriggerAttackResolved(r)
	}
}

// TakeRawDamage applies unmitigated damage (no Strength/Weak/Vulnerable) that is
// still absorbed by Block, then fires OnLoseHP for any HP actually lost. Used
// for thorns-like reflected damage (Thorns, Flame Barrier, Guardian Sharp Hide).
func (r *Combatant) TakeRawDamage(amount int) {
	if amount <= 0 {
		return
	}
	amount = r.CapForInvincible(r.ReduceForIntangible(amount))
	if remaining := r.ReduceForTungstenRod(r.AbsorbWithBlock(amount)); remaining > 0 && !r.ConsumeBuffer(remaining) {
		r.HP = uint(max(0, int(r.HP)-remaining))
		r.HPLossesThisCombat++
		fmt.Printf("  %v loses %d HP. (%d/%d)\n", r.Name, remaining, r.HP, r.MAX_HP)
		r.SurviveLethalDamage()
		if r.OnLoseHP != nil {
			r.OnLoseHP(remaining)
		}
	}
}

// AbsorbWithBlock spends Block to soak up to amount damage and returns what is
// left for HP. The absorption is logged: without it a blocked hit reads as
// "deals 8 damage" followed by nothing, and the player cannot tell whether the
// Block worked or the hit missed some other way.
func (r *Combatant) AbsorbWithBlock(amount int) int {
	if amount <= 0 {
		return 0
	}
	absorbed := min(r.Block, uint(amount))
	if absorbed == 0 {
		return amount
	}
	r.Block -= absorbed
	fmt.Printf("  %v's Block absorbs %d damage. (Block %d)\n", r.Name, absorbed, r.Block)
	return amount - int(absorbed)
}

func (r *Combatant) GainRawBlock(block uint) {
	if block == 0 {
		return
	}
	r.Block += block
	if r.OnGainBlock != nil {
		r.OnGainBlock(block)
	}
	r.TriggerGainBlock(int(block))
}

// CalcBlock returns the Block that gaining `base` from a card would actually
// add after Dexterity, Frail, and the no-block-from-cards lock — the number
// GainBlock applies and the hand UI previews, so the two always agree.
func (r *Combatant) CalcBlock(base int) int {
	if r.NoBlockFromCardsTurns > 0 {
		return 0
	}
	b := base + r.Dexterity
	if b <= 0 {
		return 0
	}
	if r.PowerAmount(PowerFrail) > 0 {
		b = int(float64(b) * 0.75)
	}
	return b
}

// GainBlock is Block a card grants, and only a card: Dexterity, Frail and the
// no-block-from-cards lock all apply to it. Everything else that hands out Block
// — a power (Metallicize, Feel No Pain, Rage), a relic, a potion, an enemy's own
// move — calls GainRawBlock and gets exactly the number it names.
func (r *Combatant) GainBlock(block uint) {
	b := r.CalcBlock(int(block))
	if b <= 0 {
		return
	}
	// Announced per gain rather than totalled once the card has finished, so a
	// card that grants Block in instalments (Second Wind, one per card it burns)
	// reads as the instalments it paid — and announced before the Block lands,
	// so whatever answers the gain (Juggernaut) reads under the line that caused
	// it rather than above it. The total is passed in for that reason: the Block
	// it names has not been added yet.
	if r.OnCardBlockGained != nil {
		r.OnCardBlockGained(b, int(r.Block)+b)
	}
	r.GainRawBlock(uint(b))
}

func (r *Combatant) BeginAttackSequence() {
	r.attackSequenceDepth++
}

func (r *Combatant) EndAttackSequence() {
	if r.attackSequenceDepth <= 0 {
		return
	}
	r.attackSequenceDepth--
	if r.attackSequenceDepth > 0 {
		return
	}
	if r.attackSequenceHPLossAcc > 0 {
		// Fire the general HP-loss hook once with the sequence total. Without
		// this, enemies whose triggers use OnLoseHP (Guardian mode-shift,
		// Lagavulin's wake) never react to player attacks, since every player
		// attack runs inside an attack sequence.
		if r.OnLoseHP != nil {
			r.OnLoseHP(r.attackSequenceHPLossAcc)
		}
		// OnAttackSequenceLoseHP fires once per sequence (e.g. Louse Curl Up),
		// independent of OnLoseHP so multi-hit attacks trigger it exactly once.
		if r.OnAttackSequenceLoseHP != nil {
			r.OnAttackSequenceLoseHP(r.attackSequenceHPLossAcc)
		}
	}
	r.attackSequenceHPLossAcc = 0
}

// ApplyBuff applies stacks of the given buff from source to target.
// stacks may be negative to reduce a buff (clamped at 0 for unsigned fields).
// It reports whether the buff landed — false means Artifact absorbed it, which
// callers with side effects tied to the application (Dark Shackles' end-of-turn
// Strength restore) must respect.
func (r *Combatant) ApplyBuff(target *Combatant, buff BuffType, stacks int) bool {
	if target == nil {
		return false
	}
	if target.refusesDebuff(buff, stacks) {
		fmt.Printf("  %v cannot become %s.\n", target.Name, debuffLabel(buff, stacks))
		return false
	}
	if r.isDebuffApplication(target, buff, stacks) && target.absorbWithArtifact(debuffLabel(buff, stacks)) {
		return false
	}

	appliedDebuff := false
	switch buff {
	case BuffVulnerable:
		appliedDebuff = target.adjustPowerStacks(PowerVulnerable, stacks)
	case BuffWeak:
		appliedDebuff = target.adjustPowerStacks(PowerWeak, stacks)
	case BuffFrail:
		appliedDebuff = target.adjustPowerStacks(PowerFrail, stacks)
	case BuffRitual:
		// Everything that applies Ritual through ApplyBuff is an enemy's
		// Incantation, which gives up its first payout. The Cultist Potion calls
		// ApplyRitual directly to keep that turn.
		target.ApplyRitual(stacks, true)
	case BuffStrength:
		before := target.Strength
		target.Strength += stacks
		appliedDebuff = stacks < 0 && target.Strength < before
	case BuffDexterity:
		before := target.Dexterity
		target.Dexterity += stacks
		appliedDebuff = stacks < 0 && target.Dexterity < before
	case BuffEntangle:
		// Entangle does not stack: applying it sets the count to 1.
		if stacks > 0 {
			before := target.PowerAmount(PowerEntangle)
			if before == 0 {
				target.AddPower(PowerEntangle, 1)
			}
			appliedDebuff = target.PowerAmount(PowerEntangle) > before
		}
	case BuffArtifact:
		target.adjustPowerStacks(PowerArtifact, stacks)
	case BuffHex:
		appliedDebuff = target.adjustPowerStacks(PowerHex, stacks)
	case BuffConstricted:
		appliedDebuff = target.adjustPowerStacks(PowerConstricted, stacks)
	case BuffDrawReduction:
		appliedDebuff = target.adjustPowerStacks(PowerDrawReduction, stacks)
	case BuffSlow:
		// Slow does not stack: the tally of cards played is what grows, not the
		// status itself.
		if stacks > 0 && !target.HasPower(PowerSlow) {
			target.AddPower(PowerSlow, 1)
			appliedDebuff = r != target
		}
	case BuffConfused:
		// Confusion does not stack: it is on or off for the combat.
		if stacks > 0 && !target.HasPower(PowerConfused) {
			target.AddPower(PowerConfused, 1)
			appliedDebuff = r != target
		}
	}

	// Decide whether this debuff has already had the turn it landed on, which is
	// what the owner's start-of-turn tick reads. One you inflict on yourself
	// mid-turn (Berserk's Vulnerable) has: it is live for the enemy phase that
	// follows and must not also survive the turn after. One an enemy lands on
	// you has not, nor has one a relic applies before the first turn — spending
	// those at the next tick would waste them before they ever bite.
	//
	// Every application re-decides it, so stacking more on works out the same as
	// the first application did.
	if appliedDebuff {
		if d, ok := target.GetPower(durationDebuffID(buff)).(durationDebuff); ok {
			d.setArmed(r == target && target.TurnActive)
		}
	}

	// Champion Belt rides every Vulnerable you land on someone else. Only the
	// Vulnerable triggers it, so the Weak it adds cannot come back around.
	if buff == BuffVulnerable && appliedDebuff && r != nil && r != target && r.HasRelic("Champion Belt") {
		fmt.Println("  Champion Belt adds 1 Weak.")
		r.ApplyBuff(target, BuffWeak, 1)
	}

	if appliedDebuff && r != nil && r.OnDebuffApplied != nil {
		r.OnDebuffApplied(r, target, buff, stacks)
	}
	return true
}

// durationDebuffID maps a buff to the duration-debuff power it drives, or "" for
// buffs that do not count down.
func durationDebuffID(buff BuffType) PowerID {
	switch buff {
	case BuffVulnerable:
		return PowerVulnerable
	case BuffWeak:
		return PowerWeak
	case BuffFrail:
		return PowerFrail
	case BuffEntangle:
		return PowerEntangle
	case BuffDrawReduction:
		return PowerDrawReduction
	}
	return ""
}

// isDebuffApplication reports whether applying stacks of buff to target counts
// as a debuff — what an Artifact charge absorbs.
//
// The duration debuffs always do. Strength and Dexterity are buffs that go
// negative, so only a reduction counts, and only one coming from someone else:
// a combatant reducing its own Strength is undoing its own temporary buff (Flex
// expiring at end of turn), which Artifact must not eat.
func (r *Combatant) isDebuffApplication(target *Combatant, buff BuffType, stacks int) bool {
	switch buff {
	case BuffVulnerable, BuffWeak, BuffFrail, BuffEntangle, BuffHex,
		BuffConstricted, BuffDrawReduction:
		return stacks > 0
	case BuffSlow:
		// The Giant Head slows itself, and its own Artifact must not eat that —
		// the same rule Snecko Eye's Confusion follows below.
		return stacks > 0 && r != target
	case BuffStrength, BuffDexterity:
		// Who inflicted it does not matter: a Strength loss is a Strength loss,
		// and Artifact answers the one Flex owes as readily as the one Disarm
		// lands.
		return stacks < 0
	case BuffConfused:
		// Snecko Eye confuses its own owner, and your Artifact must not eat
		// that: only a Confusion an enemy inflicts is a debuff to absorb.
		return stacks > 0 && r != target
	}
	return false
}
