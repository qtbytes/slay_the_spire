package core

import (
	"fmt"
	"strings"
)

// BuffType identifies a status effect that can be applied to a Role.
type BuffType string

const (
	BuffVulnerable BuffType = "Vulnerable"
	BuffWeak       BuffType = "Weak"
	BuffFrail      BuffType = "Frail"
	BuffRitual     BuffType = "Ritual"
	BuffStrength   BuffType = "Strength"
	BuffDexterity  BuffType = "Dexterity"
	BuffEntangle   BuffType = "Entangle"
	BuffArtifact   BuffType = "Artifact"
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

	// TempStrengthLoss, HPDamageTakenThisCombat and NoBlockFromCardsTurns are
	// read or written by the shared combat methods, so they live here even
	// though only the player uses them today.
	TempStrengthLoss        int // Strength to lose at end of turn (e.g. Flex)
	HPDamageTakenThisCombat int // Blood for Blood
	NoBlockFromCardsTurns   int // Cannot gain Block from cards for N turns

	// Combat hooks fired by the shared methods. Nil unless installed; both the
	// player and enemies set some of these (e.g. curl-up on OnLoseHP).
	OnAttacked             func(damage int) // Called when attacked, before block/HP resolution
	OnGoldStolen           func(amount int) // Called when an enemy steals gold from this combatant
	OnGainBlock            func(amount uint)
	OnLoseHP               func(amount int)
	OnDebuffApplied        func(source, target *Combatant, buff BuffType, stacks int)
	OnAttackSequenceLoseHP func(amount int)        // Called once after an attack sequence finishes dealing HP damage
	OnBrokeBlock           func(target *Combatant) // Fired on the attacker when it breaks the target's Block (e.g. Hand Drill)

	attackSequenceDepth     int
	attackSequenceHPLossAcc int

	// Powers holds stackable status effects with lifecycle hooks. New mechanics
	// live here as Power implementations instead of as dedicated fields.
	Powers []Power
	// powerCtx lets hooks fired from within core (e.g. OnGainBlock in
	// GainRawBlock) reach combat operations. Set once per combat by the driver.
	powerCtx PowerContext
}

// Role is the player: a Combatant plus the deck, piles, relics, energy economy,
// and the Ironclad card-effect bookkeeping that only the player needs.
type Role struct {
	Combatant

	Relics         []Relic
	Potions        []Potion
	Gold           int
	ToolboxPending bool
	ShopRemoveCost int
	Pool           *CardPool
	Deck           []*Card

	DrawPile    []*Card
	Hand        []*Card
	DiscardPile []*Card
	ExhaustPile []*Card

	CannotDrawThisTurn     bool // Battle Trance
	ArmamentsAllThisCombat bool // Armaments+
	DoubleTapCharges       int  // Next N Attacks are played twice
	Barricade              bool // Block is not removed at start of turn
	Corruption             bool // Skills cost 0 and exhaust when played
	// Migrated to Powers: Demon Form, Metallicize, Combust, Berserk, Brutality,
	// Dark Embrace, Feel No Pain, Fire Breathing, Evolve, Juggernaut, Rupture,
	// Rage, Thorns, Flame Barrier.

	MagnetismCount     int  // Start of turn add this many random Colorless cards to hand
	PanacheDamage      int  // Every 5 cards played, deal this much damage to all enemies
	PanacheCardsPlayed int  // Cards played since last Panache trigger
	SadisticNature     int  // Deal this much damage when applying a debuff
	MayhemActive       bool // Start of turn play the top card of your draw pile
	TheBombTurns       int  // Countdown until The Bomb triggers
	TheBombDamage      int  // Damage dealt by The Bomb

	CombatTurnCount int  // Current player turn number within this combat
	ArtOfWarReady   bool // Gain 1 extra Energy next turn if no Attacks were played this turn

	CombatStartBlock      int // Start each combat with this much Block
	CombatStartStrength   int // Start each combat with this much Strength
	CombatStartDexterity  int // Start each combat with this much Dexterity
	CombatStartVulnerable int // Apply this much Vulnerable to all enemies at combat start
	CombatStartHeal       int // Heal this much HP at combat start
	CombatStartThorns     int // Start each combat with this much Thorns
	CombatStartEnergy     int // Gain this much extra Energy on the first turn of combat

	PlayedAttackThisTurn bool
	PlayedSkillThisTurn  bool
	PlayedPowerThisTurn  bool

	LastAttackFatal           bool
	LastAttackUnblockedDamage int
	LastPlayedCard            *Card
	LastCardExhausted         *Card

	OnCardExhausted func()        // Called when the player exhausts a card
	OnCardDrawn     func(c *Card) // Called when the player draws a card

	// relicBehaviors holds the reactive behavior instance for each owned relic
	// that has one, keyed by relic name. Instances persist for the run so their
	// counters survive across the many hook fires; they are reconciled with the
	// Relics slice by syncRelicBehaviors.
	relicBehaviors map[string]RelicBehavior
}

// syncRelicBehaviors reconciles the behavior map with the owned relics:
// it instantiates a behavior for any newly owned relic that has one, and drops
// behaviors for relics no longer held. Existing instances are preserved so
// their counters persist.
func (r *Role) syncRelicBehaviors() {
	if r.relicBehaviors == nil {
		r.relicBehaviors = map[string]RelicBehavior{}
	}
	owned := make(map[string]bool, len(r.Relics))
	for _, relic := range r.Relics {
		owned[relic.Name] = true
		if _, ok := r.relicBehaviors[relic.Name]; !ok {
			if b := newRelicBehavior(relic.Name); b != nil {
				r.relicBehaviors[relic.Name] = b
			}
		}
	}
	for name := range r.relicBehaviors {
		if !owned[name] {
			delete(r.relicBehaviors, name)
		}
	}
}

// RelicBehaviors returns the behaviors of owned relics in relic order, after
// reconciling with the current relic list. Order matches the Relics slice so
// hooks fire in a stable, deterministic sequence.
func (r *Role) RelicBehaviors() []RelicBehavior {
	r.syncRelicBehaviors()
	out := make([]RelicBehavior, 0, len(r.Relics))
	for _, relic := range r.Relics {
		if b := r.relicBehaviors[relic.Name]; b != nil {
			out = append(out, b)
		}
	}
	return out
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
// that have dropped to zero stacks (turn-scoped powers zero themselves here).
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
		r.removePower(id)
	}
	return r.PowerAmount(id) > before
}

// ClearDurationDebuffs removes all duration debuffs (Weak, Vulnerable, Frail,
// Entangle), e.g. for the Orange Pellets relic.
func (r *Combatant) ClearDurationDebuffs() {
	kept := r.Powers[:0]
	for _, p := range r.Powers {
		if _, ok := p.(durationDebuff); ok {
			continue
		}
		kept = append(kept, p)
	}
	r.Powers = kept
}

// removePower drops the power with the given ID, if present.
func (r *Combatant) removePower(id PowerID) {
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

// AddCard appends a card to the role's deck.
func (r *Role) AddCard(c *Card) {
	r.Deck = append(r.Deck, c)
}

// RemoveCard removes the first card in the deck whose name matches.
// Returns true if a card was removed, false if no match was found.
func (r *Role) RemoveCard(name string) bool {
	for i, c := range r.Deck {
		if c.Name == name {
			r.Deck = append(r.Deck[:i], r.Deck[i+1:]...)
			return true
		}
	}
	return false
}

// PrintDeck prints every card in the deck with its index, cost, and description.
func (r *Role) PrintDeck() {
	fmt.Printf("=== %v's Deck (%d cards) ===\n", r.Name, len(r.Deck))
	for i, c := range r.Deck {
		name := c.Name
		cost := c.Cost
		desc := c.Desc
		if c.Upgraded {
			name += "+"
			cost = c.CostPlus
			desc = c.DescPlus
		}
		fmt.Printf("  %2d. [%d] %-20s %s\n", i+1, cost, name, desc)
	}
}

// GenCardReward rolls n distinct cards from this role's card pool.
// Pass the run's Rng so results are seed-deterministic.
func (r *Role) GenCardReward(rng *Rng, n int) []CardData {
	return r.Pool.RollCards(rng, n)
}

// String returns a compact status line: Name HP: x/max, then any non-zero
// stats separated by " │ " so it composes cleanly into the combat header.
// This is the shared combatant render, used for enemies and by Role.String.
func (r Combatant) String() string {
	parts := []string{fmt.Sprintf("%s HP: %d/%d", r.Name, r.HP, r.MAX_HP)}
	if r.Block > 0 {
		parts = append(parts, fmt.Sprintf("Block %d", r.Block))

	}
	if r.Strength != 0 {
		parts = append(parts, fmt.Sprintf("Str %d", r.Strength))
	}
	if r.Dexterity != 0 {
		parts = append(parts, fmt.Sprintf("Dex %d", r.Dexterity))
	}
	if r.Focus != 0 {
		parts = append(parts, fmt.Sprintf("Focus %d", r.Focus))
	}
	if v := r.PowerAmount(PowerVulnerable); v > 0 {
		parts = append(parts, fmt.Sprintf("Vulnerable %d", v))
	}
	if w := r.PowerAmount(PowerWeak); w > 0 {
		parts = append(parts, fmt.Sprintf("Weak %d", w))
	}
	if f := r.PowerAmount(PowerFrail); f > 0 {
		parts = append(parts, fmt.Sprintf("Frail %d", f))
	}
	if rit := r.PowerAmount(PowerRitual); rit > 0 {
		parts = append(parts, fmt.Sprintf("Ritual %d", rit))
	}
	if r.PowerAmount(PowerEntangle) > 0 {
		parts = append(parts, "Entangled")
	}
	if art := r.PowerAmount(PowerArtifact); art > 0 {
		parts = append(parts, fmt.Sprintf("Artifact %d", art))
	}
	return strings.Join(parts, " │ ")
}

// String renders the player status line: the shared combatant render plus the
// player-only "No Draw" marker.
func (r Role) String() string {
	s := r.Combatant.String()
	if r.CannotDrawThisTurn {
		s += " │ No Draw"
	}
	return s
}

// CalcDamage computes the final damage r would deal to target for the given
// base damage value, applying Strength, Weak (attacker), and Vulnerable (target).
// It does NOT modify any state; use it for intent display or inside DealDemage.
func (r *Combatant) CalcDamage(target *Combatant, baseDmg int) int {
	d := max(0, baseDmg+r.Strength)
	// Weak: attacker deals 25% less damage (floor)
	if r.PowerAmount(PowerWeak) > 0 {
		d = int(float64(d) * 0.75)
	}
	// Vulnerable: target takes 50% more damage (floor)
	if target.PowerAmount(PowerVulnerable) > 0 {
		d = int(float64(d) * 1.5)
	}
	return d
}

// DealDamage applies damage from r to target, accounting for Weak (attacker),
// Vulnerable (target), and Block absorption.
func (r *Combatant) DealDamage(target *Combatant, dmg uint) {
	d := r.CalcDamage(target, int(dmg))
	fmt.Printf("  %v deals %d damage.\n", r.Name, d)
	if d > 0 {
		if target.OnAttacked != nil {
			target.OnAttacked(d)
		}
		target.TriggerAttacked(r)
	}
	blockBefore := target.Block
	absorbed := min(target.Block, uint(d))
	target.Block -= absorbed
	if blockBefore > 0 && target.Block == 0 && target.HP > 0 && r.OnBrokeBlock != nil {
		r.OnBrokeBlock(target)
	}
	hpLost := 0
	if remaining := uint(d) - absorbed; remaining > 0 {
		hpLost = int(remaining)
		target.HP = uint(max(0, int(target.HP)-hpLost))
		target.HPDamageTakenThisCombat += hpLost
		fmt.Printf("  %v loses %d HP. (%d/%d)\n", target.Name, hpLost, target.HP, target.MAX_HP)
		if target.attackSequenceDepth > 0 {
			target.attackSequenceHPLossAcc += hpLost
		} else if target.OnLoseHP != nil {
			target.OnLoseHP(hpLost)
		}
	}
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

func (r *Combatant) GainBlock(block uint) {
	if r.NoBlockFromCardsTurns > 0 {
		return
	}
	b := int(block) + r.Dexterity
	if b <= 0 {
		return
	}
	block = uint(b)
	if r.PowerAmount(PowerFrail) > 0 {
		block = uint(float64(block) * 0.75)
	}
	r.GainRawBlock(block)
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
		// this, enemies whose triggers use OnLoseHP (Guardian mode-shift, Mad
		// Gremlin's Angry, Lagavulin's wake) never react to player attacks,
		// since every player attack runs inside an attack sequence.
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
func (r *Combatant) ApplyBuff(target *Combatant, buff BuffType, stacks int) {
	if target == nil {
		return
	}
	if stacks > 0 && target.PowerAmount(PowerArtifact) > 0 {
		switch buff {
		case BuffVulnerable, BuffWeak, BuffFrail, BuffEntangle:
			target.adjustPowerStacks(PowerArtifact, -1) // consume one charge
			return
		}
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
		target.adjustPowerStacks(PowerRitual, stacks)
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
	}

	if appliedDebuff && r != nil && r.OnDebuffApplied != nil {
		r.OnDebuffApplied(r, target, buff, stacks)
	}
}
