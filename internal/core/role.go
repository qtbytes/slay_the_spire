package core

import "fmt"

// BuffType identifies a status effect that can be applied to a combatant.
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
	// BuffHex is the Chosen's debuff. It routes through ApplyBuff like any other
	// debuff so Artifact can absorb it; unlike Weak/Vulnerable/Frail it does not
	// count down, so it has no durationDebuffID.
	BuffHex BuffType = "Hex"
	// BuffConfused randomises card costs for the rest of the combat. Snecko
	// inflicts it and Snecko Eye self-applies it, which is why it only counts as
	// a debuff — and so only meets Artifact — when it comes from someone else.
	BuffConfused BuffType = "Confused"
	// The Beyond's debuffs. Constricted and Slow last the fight; Draw Reduction
	// counts down, so it alone has a durationDebuffID.
	BuffConstricted   BuffType = "Constricted"
	BuffSlow          BuffType = "Slow"
	BuffDrawReduction BuffType = "Draw Reduction"
)

// Role is the player: a Combatant plus the deck, piles, energy economy, and the
// Ironclad card-effect bookkeeping that only the player needs. The relics
// themselves live on the embedded Combatant (r.Relics still reaches them), so
// the shared combat math can ask a target what it is carrying.
type Role struct {
	Combatant

	Potions             []Potion
	Gold                int
	ToolboxPending      bool
	GamblingChipPending bool
	ShopRemoveCost      int
	Pool                *CardPool
	Deck                []*Card

	DrawPile    []*Card
	Hand        []*Card
	DiscardPile []*Card
	ExhaustPile []*Card

	CannotDrawThisTurn     bool // Battle Trance
	ArmamentsAllThisCombat bool // Armaments+
	// NecronomiconReady is set at the start of each turn while the Necronomicon
	// is held and spent by the first Attack of the turn costing 2 or more.
	NecronomiconReady bool
	Barricade         bool // Block is not removed at start of turn
	Corruption        bool // Skills cost 0 and exhaust when played
	// Migrated to Powers: Demon Form, Metallicize, Combust, Berserk, Brutality,
	// Dark Embrace, Feel No Pain, Fire Breathing, Evolve, Juggernaut, Rupture,
	// Rage, Thorns, Flame Barrier, Double Tap.

	MagnetismCount     int  // Start of turn add this many random Colorless cards to hand
	PanacheDamage      int  // Every 5 cards played, deal this much damage to all enemies
	PanacheCardsPlayed int  // Cards played since last Panache trigger
	SadisticNature     int  // Deal this much damage when applying a debuff
	MayhemActive       bool // Start of turn play the top card of your draw pile
	TheBombTurns       int  // Countdown until The Bomb triggers
	TheBombDamage      int  // Damage dealt by The Bomb

	CombatTurnCount int  // Current player turn number within this combat
	ArtOfWarReady   bool // Gain 1 extra Energy next turn if no Attacks were played this turn
	// DuplicationCharges is how many of the next cards played this turn are played
	// twice — the Duplication Potion. Unlike Double Tap it takes any card type,
	// and like it the charge dies with the turn.
	DuplicationCharges int

	// Boss-relic combat state. Confusion is PowerConfused, not a field here.
	CardsPlayedThisTurn int // Velvet Choker counts against its 6-card ceiling

	CombatStartBlock      int // Start each combat with this much Block
	CombatStartStrength   int // Start each combat with this much Strength
	CombatStartDexterity  int // Start each combat with this much Dexterity
	CombatStartVulnerable int // Apply this much Vulnerable to all enemies at combat start
	CombatStartHeal       int // Heal this much HP at combat start
	CombatStartThorns     int // Start each combat with this much Thorns
	CombatStartEnergy     int // Gain this much extra Energy on the first turn of combat

	// ExtraDrawNextTurn and NextTurnBlock are queued for the next hand and spent
	// by it: Bag of Preparation and Pocketwatch fill the first, Self-Forming Clay
	// the second.
	ExtraDrawNextTurn int
	NextTurnBlock     int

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

// RelicCounter reports the accumulation progress of a counter relic held by
// name, e.g. Shuriken at 2 of 3 Attacks. ok is false for relics with no
// behavior or no counter.
func (r *Role) RelicCounter(name string) (cur, threshold int, ok bool) {
	r.syncRelicBehaviors()
	if c, is := r.relicBehaviors[name].(CounterRelic); is {
		cur, threshold = c.Counter()
		return cur, threshold, true
	}
	return 0, 0, false
}

// SpendRelicCharge consumes one use of a charge relic (Omamori, Matryoshka,
// Wing Boots) and reports whether there was one left to spend. A relic that is
// not held, or holds no counter, spends nothing — the caller's effect simply
// does not happen.
func (r *Role) SpendRelicCharge(name string) bool {
	r.syncRelicBehaviors()
	c, is := r.relicBehaviors[name].(PersistentCounterRelic)
	if !is {
		return false
	}
	cur, _ := c.Counter()
	if cur <= 0 {
		return false
	}
	c.SetCounter(cur - 1)
	return true
}

// RaiseRelicCounter adds one to a relic's counter and reports what it reached
// and what it is climbing towards, or false if the relic is not held or is
// already at its threshold. Girya's lifts are the one counter the player raises
// directly.
func (r *Role) RaiseRelicCounter(name string) (cur, threshold int, ok bool) {
	r.syncRelicBehaviors()
	c, is := r.relicBehaviors[name].(PersistentCounterRelic)
	if !is {
		return 0, 0, false
	}
	cur, threshold = c.Counter()
	if cur >= threshold {
		return cur, threshold, false
	}
	c.SetCounter(cur + 1)
	return cur + 1, threshold, true
}

// PersistentRelicCounters returns the progress of every owned relic whose
// counter spans combats, keyed by relic name, so a save can capture it. Relics
// with combat-scoped counters are omitted — restoring those would be wrong.
func (r *Role) PersistentRelicCounters() map[string]int {
	r.syncRelicBehaviors()
	out := map[string]int{}
	for name, b := range r.relicBehaviors {
		if c, is := b.(PersistentCounterRelic); is {
			cur, _ := c.Counter()
			out[name] = cur
		}
	}
	return out
}

// RestorePersistentRelicCounters reapplies counters captured by
// PersistentRelicCounters. It must be called after Relics is populated, since
// behaviors only exist for owned relics. Names that are not owned, or whose
// counter is not persistent, are ignored — an old save simply restores nothing.
func (r *Role) RestorePersistentRelicCounters(counters map[string]int) {
	r.syncRelicBehaviors()
	for name, cur := range counters {
		if c, is := r.relicBehaviors[name].(PersistentCounterRelic); is {
			c.SetCounter(cur)
		}
	}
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
		fmt.Printf("  %2d. [%s] %-20s %s\n", i+1, FormatCost(cost), name, desc)
	}
}

// GenCardReward rolls n distinct cards from this role's card pool.
// Pass the run's Rng so results are seed-deterministic.
func (r *Role) GenCardReward(rng *Rng, n int) []CardData {
	return r.Pool.RollCardsRareWeighted(rng, n, r.rareRewardWeight())
}

// GenRewardFromPool rolls n distinct cards from a pool that is not the role's
// own — the colorless pool a Sensory Stone, a Toolbox or a shop shelf draws
// from. It uses the same reward odds as the class pool, so N'loth's Gift widens
// the rare slice of a colorless reward too.
func (r *Role) GenRewardFromPool(rng *Rng, pool *CardPool, n int) []CardData {
	if pool == nil {
		return nil
	}
	// RollCardsRareWeighted re-rolls until it has n distinct cards, so asking a
	// small pool for more than it holds would never return.
	n = min(n, len(pool.Common)+len(pool.Uncommon)+len(pool.Rare))
	if n <= 0 {
		return nil
	}
	return pool.RollCardsRareWeighted(rng, n, r.rareRewardWeight())
}

// rareRewardWeight is the rare slice of the reward rarity table. N'loth's Gift
// triples it. It is a passive read at the moment a reward is rolled rather than
// a RelicBehavior, like the other reward-shaping relics.
func (r *Role) rareRewardWeight() int {
	if HasRelic(r.Relics, "N'loth's Gift") {
		return weightRare * 3
	}
	return weightRare
}

// GenBossCardReward rolls n distinct Rare cards — an act boss's card reward.
func (r *Role) GenBossCardReward(rng *Rng, n int) []CardData {
	return r.Pool.RollRareCards(rng, n)
}

// String renders the player status line: the shared combatant render plus the
// player-only "No Draw" marker.
func (r Role) String() string { return r.withDrawLock(r.Combatant.String()) }

// Vitals is the player's line without the statuses, for the combat panel that
// prints those as its own buff and debuff lists. See Combatant.Vitals.
func (r Role) Vitals() string { return r.withDrawLock(r.Combatant.Vitals()) }

// withDrawLock appends the one thing the player has and no enemy does: a turn
// that cannot draw. It belongs on both renders, so neither loses the warning.
func (r Role) withDrawLock(line string) string {
	if r.CannotDrawThisTurn {
		return line + " │ No Draw"
	}
	return line
}
