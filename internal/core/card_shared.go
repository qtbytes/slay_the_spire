package core

import "strconv"

type CardType string

const (
	TypeAttack CardType = "Attack"
	TypeSkill  CardType = "Skill"
	TypePower  CardType = "Power"
	TypeStatus CardType = "Status"
	TypeCurse  CardType = "Curse"
)

type Rarity string

// The rarities the reference data uses. The first four are the tiers a card
// reward rolls between; the last two are what the data calls everything outside
// that roll — Special for the cards only an effect can hand you (the Colorless
// oddities, the three Curses that cannot be removed), Curse for the ten a run
// can be dealt. Both are named here because they are printed and sorted on, not
// because anything rolls them.
const (
	RarityBasic    Rarity = "Basic"
	RarityCommon   Rarity = "Common"
	RarityUncommon Rarity = "Uncommon"
	RarityRare     Rarity = "Rare"
	RaritySpecial  Rarity = "Special"
	RarityCurse    Rarity = "Curse"
)

// CardSelectionState covers UI-driven card selection and read-only pile access.
type CardSelectionState interface {
	ChooseHandCard(prompt string, allowSkip bool) int
	// ChooseCardFromSlice picks from an arbitrary list of cards, for effects
	// that offer a filtered subset of a pile (e.g. Armaments' upgrade targets).
	ChooseCardFromSlice(prompt string, cards []*Card, allowSkip bool) int
	ChooseDiscardCard(prompt string, allowSkip bool) int
	ChooseExhaustCard(prompt string, allowSkip bool) int
	ChooseDrawPileCard(prompt string, allowSkip bool) int
	ChooseCardsFromHand(prompt string, max int) []int

	CurrentHand() []*Card
	CurrentDiscard() []*Card
	CurrentExhaust() []*Card
	CurrentDrawPile() []*Card
}

// PileMutationState covers card movement between combat piles.
type PileMutationState interface {
	AddCardToHand(card *Card)
	AddCardToDiscard(card *Card)
	ShuffleCardIntoDraw(source string, card *Card)
	MoveDiscardToDraw()
	ShuffleDraw()

	ExhaustHandCard(idx int) *Card
	ExhaustRandomHandCard() *Card
	MoveDiscardToDrawTop(idx int) *Card
	MoveHandToDrawTop(idx int) *Card
	MoveHandToDrawBottom(idx int) *Card
	MoveExhaustToHand(idx int) *Card
	PlayTopDrawCardDirect(exhaust bool) bool
}

// CombatState covers combat resources and enemy orchestration.
type CombatState interface {
	DrawCards(n int)
	GainEnergy(n int)
	LoseHP(amount int)
	Heal(amount int)

	ForEachEnemy(func(*Combatant))
	RandomEnemy() *Combatant
	EnemyCount() int
	EnemyIntendsToAttack(target *Combatant) bool

	// XCostEnergy is the X of the card currently resolving — the energy it
	// spent, including Chemical X's bonus. The driver charges an X card before
	// its effect runs, so an effect must read X from here rather than from the
	// energy pool, which is already drained by then.
	XCostEnergy() int
}

// CombatBookkeepingState covers attack/self-damage bookkeeping used by card effects.
type CombatBookkeepingState interface {
	RecordLoseHPFromCard(amount int)
	RecordAttackResult(target *Combatant, hpBefore, hpAfter, blockBefore uint)
	LastAttackWasFatal() bool
	LastAttackUnblockedDamage() int
}

// RewardState covers reward-side mutations triggered by card effects.
type RewardState interface {
	GainGold(amount int)
}

// RandomCardSource covers random card generation helpers used by card effects.
type RandomCardSource interface {
	RandomAttackCard() *Card
	RandomColorlessCard() *Card
	RandomColorlessCards(n int) []*Card
	RandomColorlessCardsUpgraded(n int) []*Card
	RandomCardsByType(cardType CardType, n int) []*Card
	RandomIndex(n int) int
}

// GameState composes the smaller card-engine dependency clusters.
type GameState interface {
	CardSelectionState
	PileMutationState
	CombatState
	CombatBookkeepingState
	RewardState
	RandomCardSource
}

// CardEffect is game-aware so cards can manipulate piles, energy, hooks, and combat state.
type CardEffect func(g GameState, r *Role, target *Combatant, card *Card)

type HandSelectionAndPileMutationState interface {
	CardSelectionState
	PileMutationState
}

type CombatAndBookkeepingState interface {
	CombatState
	CombatBookkeepingState
}

type PileMutationAndRandomCardSource interface {
	PileMutationState
	RandomCardSource
}

func upgradedValue(card *Card, base, plus int) int {
	if card != nil && card.IsUpgraded() {
		return plus
	}
	return base
}

func drawCardsIfPresent(g CombatState, n int) {
	if g == nil || n <= 0 {
		return
	}
	g.DrawCards(n)
}

func gainEnergyIfPresent(g CombatState, n int) {
	if g == nil || n <= 0 {
		return
	}
	g.GainEnergy(n)
}

func loseHPAndRecordIfPresent(g CombatAndBookkeepingState, amount int) {
	if g == nil || amount <= 0 {
		return
	}
	g.LoseHP(amount)
	g.RecordLoseHPFromCard(amount)
}

func dealDamageToAllEnemies(g CombatState, r *Role, dmg int) {
	if g == nil || r == nil || dmg <= 0 {
		return
	}
	g.ForEachEnemy(func(e *Combatant) {
		r.DealDamage(e, uint(dmg))
	})
}

func applyBuffToAllEnemies(g CombatState, r *Role, buff BuffType, stacks int) {
	if g == nil || r == nil || stacks == 0 {
		return
	}
	g.ForEachEnemy(func(e *Combatant) {
		r.ApplyBuff(e, buff, stacks)
	})
}

func dealDamageAndApplyBuffToAllEnemies(g CombatState, r *Role, dmg int, buff BuffType, stacks int) {
	if g == nil || r == nil {
		return
	}
	g.ForEachEnemy(func(e *Combatant) {
		if dmg > 0 {
			r.DealDamage(e, uint(dmg))
		}
		if stacks != 0 {
			r.ApplyBuff(e, buff, stacks)
		}
	})
}

func chooseSingleHandCard(g CardSelectionState, prompt string, allowSkip bool) (*Card, int, bool) {
	if g == nil || len(g.CurrentHand()) == 0 {
		return nil, -1, false
	}
	idx := g.ChooseHandCard(prompt, allowSkip)
	hand := g.CurrentHand()
	if idx < 0 || idx >= len(hand) || hand[idx] == nil {
		return nil, idx, false
	}
	return hand[idx], idx, true
}

func chooseSingleDiscardCard(g CardSelectionState, prompt string, allowSkip bool) (*Card, int, bool) {
	if g == nil || len(g.CurrentDiscard()) == 0 {
		return nil, -1, false
	}
	idx := g.ChooseDiscardCard(prompt, allowSkip)
	discard := g.CurrentDiscard()
	if idx < 0 || idx >= len(discard) || discard[idx] == nil {
		return nil, idx, false
	}
	return discard[idx], idx, true
}

func chooseSingleExhaustCard(g CardSelectionState, prompt string, allowSkip bool) (*Card, int, bool) {
	if g == nil || len(g.CurrentExhaust()) == 0 {
		return nil, -1, false
	}
	idx := g.ChooseExhaustCard(prompt, allowSkip)
	exhaust := g.CurrentExhaust()
	if idx < 0 || idx >= len(exhaust) || exhaust[idx] == nil {
		return nil, idx, false
	}
	return exhaust[idx], idx, true
}

func moveChosenHandCardToDrawTop(g HandSelectionAndPileMutationState, prompt string, allowSkip bool) bool {
	_, idx, ok := chooseSingleHandCard(g, prompt, allowSkip)
	if !ok {
		return false
	}
	g.MoveHandToDrawTop(idx)
	return true
}

func moveChosenDiscardCardToDrawTop(g interface {
	CardSelectionState
	PileMutationState
	CombatState
}, prompt string, allowSkip bool) bool {
	if g == nil || len(g.CurrentDiscard()) == 0 || g.EnemyCount() == 0 {
		return false
	}
	if len(g.CurrentDiscard()) == 1 {
		g.MoveDiscardToDrawTop(0)
		return true
	}
	_, idx, ok := chooseSingleDiscardCard(g, prompt, allowSkip)
	if !ok {
		return false
	}
	g.MoveDiscardToDrawTop(idx)
	return true
}

func exhaustChosenHandCard(g HandSelectionAndPileMutationState, prompt string, allowSkip bool) bool {
	_, idx, ok := chooseSingleHandCard(g, prompt, allowSkip)
	if !ok {
		return false
	}
	g.ExhaustHandCard(idx)
	return true
}

// exhaustRequiredHandCard exhausts one card for a card that says "Exhaust 1
// card" — an instruction, not an offer. There is no Skip, and a hand holding a
// single card exhausts it rather than asking a question with one answer. An
// empty hand exhausts nothing; the rest of the card still resolves.
func exhaustRequiredHandCard(g HandSelectionAndPileMutationState, prompt string) bool {
	if g == nil || len(g.CurrentHand()) == 0 {
		return false
	}
	if len(g.CurrentHand()) == 1 {
		g.ExhaustHandCard(0)
		return true
	}
	return exhaustChosenHandCard(g, prompt, false)
}

func moveChosenExhaustCardToHand(g HandSelectionAndPileMutationState, prompt string, allowSkip bool) bool {
	_, idx, ok := chooseSingleExhaustCard(g, prompt, allowSkip)
	if !ok {
		return false
	}
	g.MoveExhaustToHand(idx)
	return true
}

func addRandomCardsToHandAtTempCost(g PileMutationState, cards []*Card, tempCost *int) {
	if g == nil {
		return
	}
	for _, c := range cards {
		if c == nil {
			continue
		}
		if tempCost != nil {
			c.SetTempCost(*tempCost)
		}
		g.AddCardToHand(c)
	}
}

func shuffleRandomCardsIntoDrawAtCombatCost(g PileMutationState, cards []*Card, combatCost *int) {
	if g == nil {
		return
	}
	for _, c := range cards {
		if c == nil {
			continue
		}
		if combatCost != nil {
			c.SetCombatCost(*combatCost)
		}
		g.ShuffleCardIntoDraw("", c)
	}
}

func recordAttackResultAndCheckFatal(g CombatBookkeepingState, target *Combatant, hpBefore, hpAfter, blockBefore uint) bool {
	if g == nil {
		return false
	}
	g.RecordAttackResult(target, hpBefore, hpAfter, blockBefore)
	return g.LastAttackWasFatal()
}

type CardData struct {
	Name     string
	Type     CardType
	Rarity   Rarity
	Desc     string
	DescPlus string
	// DescUpgrade is the combined "Deal 8 (10) damage." form, for upgrade
	// prompts. Empty when the upgrade rewrites the text instead of changing
	// numbers, in which case a prompt has to show both descriptions.
	DescUpgrade string
	Cost        int
	CostPlus    int

	Upgraded      bool
	CombatUpgrade bool
	AOE           bool
	Random        bool
	Exhaust       bool
	// ExhaustPlus is the upgraded card's Exhaust, which is not always the base
	// one: Limit Break, Discovery, Secret Technique, Secret Weapon and Thinking
	// Ahead all shed Exhaust when upgraded. Read it through ExhaustsOnPlay.
	ExhaustPlus bool
	Ethereal    bool
	// Innate means the card opens the combat in hand. InnatePlus is the upgraded
	// card's, which is not always the base one: Brutality is only innate once it
	// is upgraded. Read them through IsInnate.
	Innate     bool
	InnatePlus bool
	Unplayable bool
	// Targeted marks a non-attack card that must be played on a chosen enemy
	// (e.g. Spot Weakness). Attacks are already targeted via their type; this
	// flag lets Skills/Powers request a target too.
	Targeted bool
	// Unremovable marks a card that no removal — shop, event or shrine — may
	// take out of the deck: Ascender's Bane, Curse of the Bell, and the
	// Necronomicurse that comes with the Necronomicon.
	Unremovable bool
}

type Card struct {
	CardData
	Effect CardEffect

	TempCost      *int
	CostForCombat *int
	Misc          int
	CombatMisc    int

	// Bottled marks the one card a Bottled Flame, Lightning or Tornado chose: it
	// opens every combat in hand. The mark is on the card rather than on the
	// relic, so removing or transforming the card empties the bottle, and Clone
	// carries it into the draw pile with the copy.
	Bottled bool

	// costRandomized marks a CostForCombat that came from Confusion rather than
	// from a card effect, so an upgrade knows which it may undo. It is a plain
	// value, so Clone carries it with the copy.
	costRandomized bool

	// costDiscount is what a running "costs 1 less Energy for each …" takes off
	// the card for the rest of the combat — Blood for Blood, one per HP loss.
	//
	// It is held apart from CostForCombat rather than written into it because it
	// is a discount on whatever the card costs, not a price of its own. Derived
	// from the printed cost it would overwrite every other pricing: a Blood for
	// Blood the Snecko rolled at 0 went back up to 3 the moment its owner bled,
	// the roll having been replaced by "printed 4, less one loss".
	costDiscount int
}

func NewCard(data CardData, effect CardEffect) *Card {
	return &Card{CardData: data, Effect: effect}
}

func (c *Card) Clone() *Card {
	cp := *c
	if c.TempCost != nil {
		v := *c.TempCost
		cp.TempCost = &v
	}
	if c.CostForCombat != nil {
		v := *c.CostForCombat
		cp.CostForCombat = &v
	}
	return &cp
}

// Cost sentinels stored in CardData.Cost for the two non-numeric costs. They
// are negative so they can never be mistaken for an affordable price, and every
// place that prints or spends a cost has to translate them first — see
// FormatCost, and the cost handling in the driver's card-play path.
const (
	CostX          = -1 // X-cost cards (e.g. Whirlwind): spend the whole pool
	CostUnplayable = -2 // Status and Curse cards
)

// FormatCost renders a card cost for display. The sentinels must never reach
// the screen as "-1" or "-2".
func FormatCost(cost int) string {
	switch cost {
	case CostX:
		return "X"
	case CostUnplayable:
		return "U"
	}
	return strconv.Itoa(cost)
}

// hasSentinelCost reports whether the card's printed cost is X or Unplayable
// rather than a number. Such a cost is a rule, not a price, so cost overrides
// must leave it alone.
func (c *Card) hasSentinelCost() bool {
	return c.Cost == CostX || c.Cost == CostUnplayable
}

// EffectiveCost is what the card asks right now: the narrowest price set on it
// — this turn's, then this combat's, then the printed one — less whatever
// running discount it has earned, and never below zero.
func (c *Card) EffectiveCost() int {
	cost := c.printedCost()
	switch {
	case c.TempCost != nil:
		cost = *c.TempCost
	case c.CostForCombat != nil:
		cost = *c.CostForCombat
	}
	// A sentinel is a rule rather than a price: X stays X and Unplayable stays
	// Unplayable, with nothing knocked off either.
	if cost < 0 {
		return cost
	}
	return max(0, cost-c.costDiscount)
}

// ExhaustsOnPlay reports whether playing this card exhausts it, reading the
// upgraded flag for an upgraded card — including a rest-of-combat upgrade, so an
// Armaments-upgraded Limit Break survives the same way a permanently upgraded
// one does.
func (c *Card) ExhaustsOnPlay() bool {
	if c.IsUpgraded() {
		return c.ExhaustPlus
	}
	return c.Exhaust
}

// IsInnate reports whether this card opens the combat in hand, reading the
// upgraded flag for an upgraded card the way ExhaustsOnPlay does — a Brutality+
// is innate where the printed Brutality is not.
func (c *Card) IsInnate() bool {
	if c == nil {
		return false
	}
	if c.IsUpgraded() {
		return c.InnatePlus
	}
	return c.Innate
}

// ForceExhaust makes the card exhaust however it is upgraded, for effects that
// impose it from outside (Havoc plays the top card and burns it).
func (c *Card) ForceExhaust() {
	c.Exhaust = true
	c.ExhaustPlus = true
}

// IsUpgraded reports whether the card should use its upgraded numbers, name, and
// description — either a permanent upgrade or a temporary rest-of-combat one
// (Armaments). Effect values, cost, and display all key off this so they stay
// consistent; using only Upgraded would show a "+" card but deal base values.
func (c *Card) IsUpgraded() bool {
	return c.Upgraded || c.CombatUpgrade
}

func (c *Card) TotalMisc() int {
	return c.Misc + c.CombatMisc
}

func (c *Card) AddPermanentMisc(amount int) {
	c.Misc += amount
}

func (c *Card) AddCombatMisc(amount int) {
	c.CombatMisc += amount
}

func (c *Card) ClearCombatMisc() {
	c.CombatMisc = 0
}

// SetTempCost prices the card for this turn ("costs 0 this turn"). A card whose
// cost is X or Unplayable keeps it: pricing an X card at 0 would make it spend
// nothing and therefore do nothing, and pricing a Status would make it look
// playable.
func (c *Card) SetTempCost(cost int) {
	if c.hasSentinelCost() {
		return
	}
	c.TempCost = &cost
}

// SetCombatCost prices the card for the rest of the combat, with the same
// sentinel guard as SetTempCost.
func (c *Card) SetCombatCost(cost int) {
	if c.hasSentinelCost() {
		return
	}
	c.CostForCombat = &cost
	c.costRandomized = false
}

// DiscountCostForCombat takes n Energy off whatever the card costs for the rest
// of the combat, never below zero. n is the running total rather than a step, so
// the caller can hand it the count again after every loss and get the same
// answer however many times it asks — Blood for Blood, which is 1 cheaper for
// each time its owner has lost HP this combat.
//
// What it discounts is the card's current price, whoever set it: a Snecko roll,
// a Madness, the printed cost when nothing else spoke. A card already at 0 stays
// at 0 — the loss is not owed back to it.
func (c *Card) DiscountCostForCombat(n int) {
	if c.hasSentinelCost() {
		return
	}
	c.costDiscount = max(0, n)
}

// RandomizeCostForCombat prices the card at random for the rest of the combat,
// which is what Confusion does on every draw.
//
// It is kept apart from SetCombatCost because an upgrade moves a Confusion roll
// with it (see repriceRandomizedCost) but must leave alone a cost a card
// deliberately set — Madness pricing something at 0, Blood for Blood growing
// cheaper as you bleed.
func (c *Card) RandomizeCostForCombat(cost int) {
	if c.hasSentinelCost() {
		return
	}
	c.CostForCombat = &cost
	c.costRandomized = true
}

// repriceRandomizedCost carries a Confusion roll across an upgrade. The roll is
// an offset from what the card was printed at, and it stays that far from
// whatever the card is printed at now: a Bludgeon rolled at 1 stays 1, since
// upgrading it does not change what it costs, and a Corruption rolled at 2 —
// one under its printed 3 — becomes 1 when the upgrade drops that 3 to 2.
//
// A roll of 0 is left where it is. A card the Snecko made free stays free
// through any upgrade, which is the one exception the wiki spells out.
//
// The old rule here was to throw the roll away and fall back to the printed
// cost, which turned a Bludgeon rolled at 1 into a Bludgeon+ at 3 — an upgrade
// that took a card away.
func (c *Card) repriceRandomizedCost(oldPrinted, newPrinted int) {
	if !c.costRandomized || c.CostForCombat == nil {
		return
	}
	rolled := *c.CostForCombat
	if rolled == 0 || oldPrinted == newPrinted {
		return
	}
	next := max(0, newPrinted+(rolled-oldPrinted))
	c.CostForCombat = &next
}

// printedCost is what the card asks before anything prices it differently: the
// upgraded figure once it is upgraded, the plain one until then.
func (c *Card) printedCost() int {
	if c.IsUpgraded() {
		return c.CostPlus
	}
	return c.Cost
}

func (c *Card) ClearTempCost() {
	c.TempCost = nil
}

func (c *Card) Upgrade() {
	before := c.printedCost()
	c.Upgraded = true
	c.repriceRandomizedCost(before, c.printedCost())
}

func (c *Card) UpgradeForCombat() {
	if c.Name == searingBlowName {
		// Searing Blow's upgrade is a number on the card rather than a flag, so
		// this one is a number too — added to the combat half of Misc, which the
		// next fight clears along with every other rest-of-combat mark. The card
		// goes back to the level the deck knows it at when the fight is over.
		c.AddCombatMisc(SearingBlowLevel(c) + searingBlowFirstStep)
		return
	}
	before := c.printedCost()
	c.CombatUpgrade = true
	c.repriceRandomizedCost(before, c.printedCost())
}

// CanUpgradeForCombat reports whether a rest-of-combat upgrade would do
// anything to this card: Statuses and Curses cannot be upgraded, and an
// already-upgraded card has nothing left to gain. Shared by every in-combat
// upgrade source (Armaments, Blessing of the Forge, Warped Tongs) so they all
// offer the same targets.
//
// Searing Blow is the exception its own text names — "can be Upgraded any
// number of times" — and it is one for these sources too, not only for the
// smith at a rest site. An Armaments+ used to upgrade the whole hand around it
// and leave it exactly as it was.
func CanUpgradeForCombat(c *Card) bool {
	if c == nil || c.Type == TypeStatus || c.Type == TypeCurse {
		return false
	}
	return !c.IsUpgraded() || c.Name == searingBlowName
}

func (c *Card) ClearCombatUpgrade() {
	c.CombatUpgrade = false
}

// UpgradeBurns upgrades all Burn cards in the provided pile.
func UpgradeBurns(pile []*Card) {
	for _, c := range pile {
		if c != nil && c.Name == "Burn" {
			c.Upgrade()
		}
	}
}

func FindCard(cards []CardData, name string) (CardData, bool) {
	for _, c := range cards {
		if c.Name == name {
			return c, true
		}
	}
	return CardData{}, false
}

func MakeRitualDagger() *Card {
	return &Card{
		CardData: CardData{
			Name:     "Ritual Dagger",
			Type:     TypeAttack,
			Rarity:   RarityRare,
			Cost:     1,
			CostPlus: 1,
			Desc:     "Deal 15 damage. If Fatal, permanently increase this card's damage by 3. Exhaust.",
			DescPlus: "Deal 15 damage. If Fatal, permanently increase this card's damage by 5. Exhaust.",
			Exhaust:  true,
		},
		Effect: ResolveCardEffect("Ritual Dagger"),
	}
}

func MakeAttackEffect(base, plus int) CardEffect {
	return func(g GameState, r *Role, target *Combatant, card *Card) {
		r.DealDamage(target, uint(upgradedValue(card, base, plus)))
	}
}

func MakeBlockEffect(base, plus int) CardEffect {
	return func(g GameState, r *Role, _ *Combatant, card *Card) {
		r.GainBlock(uint(upgradedValue(card, base, plus)))
	}
}

func removeDrawPileCard(g GameState, idx int) *Card {
	if g == nil {
		return nil
	}
	draw := g.CurrentDrawPile()
	if idx < 0 || idx >= len(draw) {
		return nil
	}
	card := draw[idx]
	copy(draw[idx:], draw[idx+1:])
	draw[len(draw)-1] = nil
	draw = draw[:len(draw)-1]
	switch state := g.(type) {
	case interface{ SetDrawPile([]*Card) }:
		state.SetDrawPile(draw)
	}
	return card
}

func chooseDrawPileCardByType(g GameState, prompt string, allowSkip bool, want CardType) *Card {
	if g == nil || len(g.CurrentDrawPile()) == 0 {
		return nil
	}
	candidates := make([]*Card, 0, len(g.CurrentDrawPile()))
	indexes := make([]int, 0, len(g.CurrentDrawPile()))
	for i := range g.CurrentDrawPile() {
		c := g.CurrentDrawPile()[i]
		if c != nil && c.Type == want {
			candidates = append(candidates, c)
			indexes = append(indexes, i)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	choice := -1
	switch state := g.(type) {
	case interface {
		ChooseCardFromSlice(string, []*Card, bool) int
	}:
		choice = state.ChooseCardFromSlice(prompt, candidates, allowSkip)
	default:
		choice = g.ChooseDrawPileCard(prompt, allowSkip)
		for i, idx := range indexes {
			if idx == choice {
				choice = i
				break
			}
		}
	}
	if choice < 0 || choice >= len(indexes) {
		return nil
	}
	return removeDrawPileCard(g, indexes[choice])
}

func MakeNoOpEffect() CardEffect {
	return func(g GameState, r *Role, target *Combatant, card *Card) {}
}

// cardEffects is the single registry mapping a card name to its effect. Each
// card source (the basics, Ironclad, Colorless, statuses, curses, and future
// classes) populates it from an init() in its own file via RegisterCardEffects,
// so a card is a self-contained entry and adding a class means adding a file —
// no giant switch, no ordering fall-through.
var cardEffects = map[string]CardEffect{}

// RegisterCardEffects merges a name→effect map into the registry. It panics on a
// duplicate name so a collision (e.g. two files claiming the same card) is
// caught at startup rather than silently shadowed.
func RegisterCardEffects(m map[string]CardEffect) {
	for name, effect := range m {
		if _, dup := cardEffects[name]; dup {
			panic("duplicate card effect registered: " + name)
		}
		cardEffects[name] = effect
	}
}

// BlockCard is a card whose whole play is Block, in the two numbers that say so:
// what it grants, and what it grants upgraded.
type BlockCard struct{ Base, Upgraded int }

// RegisterBlockCards registers those cards. One pair of numbers becomes both the
// effect and the hand preview, so such a card cannot be added with a tag that
// disagrees with what it gains — or, as Impervious was, with no tag at all.
//
// A card that does something besides granting Block registers its effect the
// ordinary way and its preview in card_block_preview.go; there is no pair of
// numbers to share, only a closure with the Block somewhere inside it.
func RegisterBlockCards(m map[string]BlockCard) {
	effects := make(map[string]CardEffect, len(m))
	previews := make(map[string]blockPreviewFunc, len(m))
	for name, c := range m {
		effects[name] = MakeBlockEffect(c.Base, c.Upgraded)
		previews[name] = blk(c.Base, c.Upgraded)
	}
	RegisterCardEffects(effects)
	RegisterBlockPreviews(previews)
}

// registerNoOpCards registers cards whose play does nothing (statuses, curses):
// their real behavior, if any, lives elsewhere (e.g. Burn's end-of-turn damage).
func registerNoOpCards(names ...string) {
	m := make(map[string]CardEffect, len(names))
	for _, name := range names {
		m[name] = MakeNoOpEffect()
	}
	RegisterCardEffects(m)
}

// ── Exhaust effects ──────────────────────────────────────────────────────────
//
// A handful of cards react to being exhausted rather than to being played.
// They get their own name-keyed registry alongside the play effects, so adding
// one is a single entry and not an edit to the exhaust path.

// CardExhaustEffect runs as a card reaches the exhaust pile.
type CardExhaustEffect func(g GameState, r *Role, card *Card)

var cardExhaustEffects = map[string]CardExhaustEffect{}

// RegisterCardExhaustEffects wires names to exhaust reactions, panicking on a
// duplicate just as RegisterCardEffects does.
func RegisterCardExhaustEffects(m map[string]CardExhaustEffect) {
	for name, effect := range m {
		if _, dup := cardExhaustEffects[name]; dup {
			panic("duplicate card exhaust effect registered: " + name)
		}
		cardExhaustEffects[name] = effect
	}
}

// ResolveCardExhaustEffect returns a card's exhaust reaction, or nil — which is
// the case for all but a few cards, so callers must check.
func ResolveCardExhaustEffect(name string) CardExhaustEffect {
	return cardExhaustEffects[name]
}

func resolveCardEffectByName(name string) CardEffect {
	return cardEffects[name] // nil if the name is not registered
}

func ResolveCardEffect(name string) CardEffect {
	if effect := resolveCardEffectByName(name); effect != nil {
		return effect
	}
	return MakeNoOpEffect()
}
