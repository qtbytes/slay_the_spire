package game

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The event framework: what an event is, and the actions its choices are built
// from. The events themselves are grouped by act — event_exordium.go,
// event_city.go, event_beyond.go — with the shrines every act shares in
// event_shrines.go. The pools each act rolls against are at the bottom of this
// file.
//
// An action that only one event uses lives with that event; what is here is
// what more than one of them needs.

// minFloor gates an event to floors at or above n, counted within the act
// (1-15) rather than by the run's continuous floor number. The game states these
// gates per act — the Colosseum sits "above the guaranteed chest floor", meaning
// row 9 of whichever act it appears in — so they must not drift as g.floor grows
// across acts.
func minFloor(n uint8) EventPrereq {
	return func(g *Game) bool {
		return g != nil && g.actFloor() >= n
	}
}

// CardRewardSource is whatever a drafted card reward is rolled from — the
// player's own pool unless an event names another.
type CardRewardSource interface {
	GenCardReward(rng *core.Rng, n int, odds core.RarityOdds) []core.CardData
}

type EventAction interface {
	String() string
	Apply(g *Game)
}

type AddMaxHP struct {
	amount  uint
	percent uint
}

func (a AddMaxHP) value(player *core.Role) uint {
	if player == nil {
		return a.amount
	}
	if a.percent > 0 {
		return max(uint(1), player.MAX_HP*a.percent/100)
	}
	return a.amount
}

func (a AddMaxHP) String() string {
	if a.percent > 0 {
		return fmt.Sprintf("Gain %d%% Max HP.", a.percent)
	}
	return fmt.Sprintf("Gain %d Max HP.", a.amount)
}

func (a AddMaxHP) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	g.raiseMaxHP(int(a.value(g.player)))
	fmt.Printf("  %v\n", g.player)
}

// grantRelic hands over a relic the player has already agreed to and says what
// it turned out to be. This is the usual way an event pays a relic out: taking
// the choice was the decision — "Obtain Warped Tongs", "Obtain a random face
// relic" — and asking again underneath it is asking twice.
func (g *Game) grantRelic(relic core.Relic) {
	if g == nil || g.player == nil || relic.Name == "" {
		return
	}
	// No trailing period: the relic renders as "Name — Description", and the
	// description brings its own.
	fmt.Printf("  You obtain %v\n", relic)
	g.obtainRelic(relic)
}

// offerRelic is for the relic no choice promised: the one a Dead Adventurer's
// corpse happens to be holding, the one a Wheel of Change happens to stop on. A
// find is news, and news is worth a decision — a Mark of the Bloom that turns up
// unasked can be left where it lies. It returns whether the relic was taken.
//
// Only an explicit "leave" declines. A headless game answers no menu index at
// all (g.Read returns the quit key), and that reads as taking it, which keeps a
// scripted run collecting what the events offer.
func (g *Game) offerRelic(relic core.Relic) bool {
	if g == nil || g.player == nil || relic.Name == "" {
		return false
	}

	// No trailing period: the relic renders as "Name — Description", and the
	// description brings its own.
	fmt.Printf("  You find %v\n", relic)
	fmt.Println("    1. Take it")
	fmt.Println("    2. Leave it")
	if g.Read(2) == 2 {
		fmt.Printf("  You leave %s behind.\n", relic.Name)
		return false
	}

	// Name only — the offer above just showed the description.
	fmt.Printf("  You obtain %s.\n", relic.Name)
	g.obtainRelic(relic)
	return true
}

type AppendRelic struct {
	relic core.Relic
}

func (a AppendRelic) String() string {
	return fmt.Sprintf("Gain relic %s.", a.relic.Name)
}

func (a AppendRelic) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	g.grantRelic(a.relic)
}

// BossRelicSwap is Neow's gamble: your starter relic for a random Boss relic.
// It is the only way a Boss relic reaches the player early enough to shape the
// act, since the boss chest hands one over as the act ends.
type BossRelicSwap struct{}

func (BossRelicSwap) String() string {
	return "Replace your starter relic with a random Boss relic."
}

func (BossRelicSwap) Apply(g *Game) {
	if g == nil || g.player == nil || len(g.player.Relics) == 0 {
		return
	}
	starter := g.player.Relics[0]
	g.player.Relics = core.RemoveRelic(g.player.Relics, starter.Name)

	// Drawn after the starter has been handed over, which is what stops the swap
	// from trading a relic for its own upgrade: Black Blood may only be offered
	// while Burning Blood is held (relicHeldGates), and by now it is not. Drawn
	// first, Neow would take the Ironclad's Burning Blood and hand back the same
	// relic worth twice as much — the one trade the game does not allow.
	offers := g.randomBossRelics(1)
	if len(offers) == 0 {
		// Nothing left to trade for: the starter goes back where it was rather
		// than being taken for nothing.
		g.player.Relics = append([]core.Relic{starter}, g.player.Relics...)
		return
	}

	fmt.Printf("  Neow takes %s.\n", starter.Name)
	fmt.Printf("  You obtain %v.\n", offers[0])
	g.obtainRelic(offers[0])
}

type NeowsBlessing struct{}

func (n NeowsBlessing) String() string {
	return "Gain Neow's Lament. Enemies in your next 3 combats have 1 HP."
}

func (n NeowsBlessing) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	g.obtainRelic(core.NewNeowsLament())
}

type Heal struct {
	amount  uint
	percent uint
	frac    hpFraction
}

func (h Heal) value(player *core.Role) uint {
	if player == nil {
		return h.amount
	}
	if !h.frac.zero() {
		return h.frac.of(player.MAX_HP)
	}
	if h.percent > 0 {
		return max(uint(1), player.MAX_HP*h.percent/100)
	}
	return h.amount
}

func (h Heal) String() string {
	if !h.frac.zero() {
		return fmt.Sprintf("Heal %v of your Max HP.", h.frac)
	}
	if h.percent > 0 {
		return fmt.Sprintf("Heal %d%% Max HP.", h.percent)
	}
	return fmt.Sprintf("Heal %d HP.", h.amount)
}

func (h Heal) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	g.restoreHP(int(h.value(g.player)))
	fmt.Printf("  %v\n", g.player)
}

type GainGold struct {
	amount int
}

func (g GainGold) String() string {
	return fmt.Sprintf("Gain %d gold.", g.amount)
}

func (g GainGold) Apply(game *Game) {
	if game == nil || game.player == nil {
		return
	}
	game.GainGold(g.amount)
}

type LoseGold struct {
	amount int
}

func (l LoseGold) String() string {
	return fmt.Sprintf("Lose %d gold.", l.amount)
}

func (l LoseGold) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	g.player.Gold = max(0, g.player.Gold-l.amount)
	fmt.Printf("  Lost %d gold. (Gold: %d)\n", l.amount, g.player.Gold)
}

// hpFraction is a share of Max HP that the game states as a ratio rather than as
// a whole percent: a third of it (the Big Fish's banana), an eighth (the Moai
// Head's price, the madness in the Winding Halls). Whole percents cannot say
// either of those — 12 % of 80 is 9 where an eighth is 10, and 33 % of 90 is 29
// where a third is 30 — so the actions that need them take the ratio itself.
type hpFraction struct{ num, den uint }

func (f hpFraction) zero() bool { return f.num == 0 || f.den == 0 }

func (f hpFraction) of(total uint) uint {
	if f.zero() {
		return 0
	}
	return max(uint(1), total*f.num/f.den)
}

func (f hpFraction) String() string { return fmt.Sprintf("%d/%d", f.num, f.den) }

type LoseHP struct {
	amount  uint
	percent uint
	frac    hpFraction
}

type LoseMaxHP struct {
	amount  uint
	percent uint
	frac    hpFraction
}

func (l LoseHP) value(player *core.Role) uint {
	if player == nil {
		return l.amount
	}
	if !l.frac.zero() {
		return l.frac.of(player.MAX_HP)
	}
	if l.percent > 0 {
		return max(uint(1), player.MAX_HP*l.percent/100)
	}
	return l.amount
}

func (l LoseMaxHP) value(player *core.Role) uint {
	if player == nil {
		return l.amount
	}
	if !l.frac.zero() {
		return l.frac.of(player.MAX_HP)
	}
	if l.percent > 0 {
		return max(uint(1), player.MAX_HP*l.percent/100)
	}
	return l.amount
}

func (l LoseHP) String() string {
	if !l.frac.zero() {
		return fmt.Sprintf("Take %v of your Max HP as damage.", l.frac)
	}
	if l.percent > 0 {
		// Sized by Max HP but taken out of current HP: "Lose 20% Max HP" read as
		// the Max HP reduction it is not.
		return fmt.Sprintf("Take %d%% of your Max HP as damage.", l.percent)
	}
	return fmt.Sprintf("Lose %d HP.", l.amount)
}

func (l LoseMaxHP) String() string {
	if !l.frac.zero() {
		return fmt.Sprintf("Lose %v of your Max HP.", l.frac)
	}
	if l.percent > 0 {
		return fmt.Sprintf("Lose %d%% of your Max HP.", l.percent)
	}
	return fmt.Sprintf("Lose %d Max HP.", l.amount)
}

func (l LoseHP) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	amount := l.value(g.player)
	g.player.HP = uint(max(0, int(g.player.HP)-int(amount)))
	fmt.Printf("  %v\n", g.player)
}

func (l LoseMaxHP) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	beforeMaxHP := g.player.MAX_HP
	beforeHP := g.player.HP
	amount := l.value(g.player)
	g.player.MAX_HP = uint(max(1, int(g.player.MAX_HP)-int(amount)))
	if g.player.HP > g.player.MAX_HP {
		g.player.HP = g.player.MAX_HP
	}
	lostMaxHP := beforeMaxHP - g.player.MAX_HP
	lostHP := beforeHP - g.player.HP
	fmt.Printf("  You lose %d Max HP", lostMaxHP)
	if lostHP > 0 {
		fmt.Printf(" and %d current HP", lostHP)
	}
	fmt.Printf(". (%d/%d)\n", g.player.HP, g.player.MAX_HP)
}

type AddCurse struct {
	name string
}

func (a AddCurse) String() string {
	return fmt.Sprintf("Become Cursed: %s.", a.name)
}

func (a AddCurse) Apply(g *Game) {
	if g == nil || g.player == nil || a.name == "" {
		return
	}
	card := core.NewCard(g.curseCardData(a.name), core.ResolveCardEffect(a.name))
	g.addCardToDeck(card, fmt.Sprintf("  Added curse card: %s", cardNameAndDesc(card.CardData)))
}

func (a AddCurse) grantedCards(g *Game) []core.CardData {
	if a.name == "" {
		return nil
	}
	return []core.CardData{g.curseCardData(a.name)}
}

// curseCardData is the catalog's entry for a curse — the one thing that carries
// its description, and with it the Ethereal and Innate flags the loader reads
// out of that text. Events used to build curses from the name alone, so a Pain
// sat in hand as a bare line with nothing to say what it costs you, and a Clumsy
// arrived without its Ethereal. The nameless unplayable card stays as the
// fallback for a game running without a catalog.
func (g *Game) curseCardData(name string) core.CardData {
	if g != nil && g.catalog != nil {
		if data, ok := g.catalog.FindCardData(name); ok {
			return data
		}
	}
	return core.CardData{
		Name:       name,
		Type:       core.TypeCurse,
		Cost:       core.CostUnplayable,
		CostPlus:   core.CostUnplayable,
		Unplayable: true,
	}
}

type GainRandomRelic struct{}

func (r GainRandomRelic) String() string {
	return "Obtain a random relic."
}

func (r GainRandomRelic) Apply(g *Game) {
	if g == nil {
		return
	}
	relic, ok := g.randomCombatRelic()
	if !ok {
		return
	}
	g.grantRelic(relic)
}

// GainRandomRelicOfTier is the relic drop that names its shelf rather than
// rolling for one: the Mausoleum's rare and uncommon, Neow's common and rare.
type GainRandomRelicOfTier struct{ tier string }

func (r GainRandomRelicOfTier) String() string {
	return fmt.Sprintf("Obtain a random %s relic.", r.tier)
}

func (r GainRandomRelicOfTier) Apply(g *Game) {
	if g == nil {
		return
	}
	var pool string
	switch r.tier {
	case "rare":
		pool = relicPoolRare
	case "uncommon":
		pool = relicPoolUncommon
	default:
		pool = relicPoolCommon
	}
	relic, ok := g.drawRelic(pool, nil)
	if !ok {
		return
	}
	g.grantRelic(relic)
}

// FindRandomRelic is a relic nobody promised: what a corpse happened to be
// holding, where a wheel happened to stop. Offered rather than handed over,
// because the player agreed to search or to spin, not to carry this.
type FindRandomRelic struct{}

func (FindRandomRelic) String() string {
	return "Find a random relic, to take or to leave."
}

func (FindRandomRelic) Apply(g *Game) {
	if g == nil {
		return
	}
	relic, ok := g.randomCombatRelic()
	if !ok {
		return
	}
	g.offerRelic(relic)
}

type GainRandomPotions struct {
	count int
}

func (p GainRandomPotions) String() string {
	return fmt.Sprintf("Obtain %d random potions.", p.count)
}

func (p GainRandomPotions) Apply(g *Game) {
	if g == nil || p.count <= 0 {
		return
	}
	for range p.count {
		potion := g.rollUniformPotion()
		if potion.Name == "" {
			return
		}
		if !g.AddPotion(potion) {
			return
		}
	}
}

type BuyPotionChoices struct {
	cost  int
	count int
}

func (b BuyPotionChoices) String() string {
	return fmt.Sprintf("Lose %d gold. Choose %d random potions.", b.cost, b.count)
}

func (b BuyPotionChoices) Apply(g *Game) {
	if g == nil || b.count <= 0 {
		return
	}
	if g.player.Gold < b.cost {
		fmt.Printf("  You need %d gold.\n", b.cost)
		return
	}
	g.player.Gold -= b.cost
	fmt.Printf("  Lost %d gold. (Gold: %d)\n", b.cost, g.player.Gold)

	offers := g.randomPotionOffers(3)
	if len(offers) == 0 {
		return
	}

	remaining := append([]core.Potion(nil), offers...)
	for i := 0; i < b.count && len(remaining) > 0; i++ {
		idx := g.choosePotionOffer("  Choose a potion:", remaining, false)
		if idx < 0 || idx >= len(remaining) {
			return
		}
		g.AddPotion(remaining[idx])
		remaining = append(remaining[:idx], remaining[idx+1:]...)
	}
}

// RemoveChosenDeckCard removes count cards of the player's choosing, one prompt
// each; a zero count is the single removal every event but Neow's bargain asks
// for.
type RemoveChosenDeckCard struct{ count int }

func (r RemoveChosenDeckCard) times() int { return max(1, r.count) }

func (r RemoveChosenDeckCard) String() string {
	if n := r.times(); n > 1 {
		return fmt.Sprintf("Remove %d cards from your deck.", n)
	}
	return "Remove a card from your deck."
}

func (r RemoveChosenDeckCard) Apply(g *Game) {
	if g == nil {
		return
	}
	for range r.times() {
		idx := g.chooseDeckCard("  Choose a card to remove:", "", removableDeckCards)
		if idx < 0 {
			return
		}
		g.removeDeckCardAt(idx)
	}
}

type UpgradeChosenDeckCard struct{}

func (u UpgradeChosenDeckCard) String() string {
	return "Upgrade a card in your deck."
}

func (u UpgradeChosenDeckCard) Apply(g *Game) {
	if g == nil {
		return
	}
	idx := g.chooseDeckCard("  Choose a card to upgrade:", "", upgradeableDeckCards)
	if idx >= 0 {
		g.UpgradeDeckCard(idx)
	}
}

// TransformChosenDeckCard transforms count cards of the player's choosing, one
// prompt each — the same shape as RemoveChosenDeckCard, and a zero count is
// likewise the single transform.
type TransformChosenDeckCard struct{ count int }

func (t TransformChosenDeckCard) times() int { return max(1, t.count) }

func (t TransformChosenDeckCard) String() string {
	if n := t.times(); n > 1 {
		return fmt.Sprintf("Transform %d cards in your deck.", n)
	}
	return "Transform a card in your deck."
}

func (t TransformChosenDeckCard) Apply(g *Game) {
	if g == nil {
		return
	}
	// All of them at one prompt, off the deck as it stands now — the same shape
	// as the Astrolabe's three. See pickDeckCardsToTransform for why they are
	// held as cards.
	prompt := "  Choose a card to transform:"
	if n := t.times(); n > 1 {
		prompt = fmt.Sprintf("  Choose %d cards to transform:", n)
	}
	for _, card := range g.pickDeckCardsToTransform(prompt, t.times()) {
		if idx := slices.Index(g.player.Deck, card); idx >= 0 {
			g.transformDeckCard(idx)
		}
	}
}

type UpgradeRandomDeckCards struct {
	count int
}

func (u UpgradeRandomDeckCards) String() string {
	return fmt.Sprintf("Upgrade %d random cards in your deck.", u.count)
}

func (u UpgradeRandomDeckCards) Apply(g *Game) {
	if g == nil || g.player == nil || u.count <= 0 {
		return
	}

	upgradeable := make([]int, 0, len(g.player.Deck))
	for i, c := range g.player.Deck {
		if !c.Upgraded {
			upgradeable = append(upgradeable, i)
		}
	}

	for i := 0; i < u.count && len(upgradeable) > 0; i++ {
		pick := g.rng.Intn(len(upgradeable))
		idx := upgradeable[pick]
		g.UpgradeDeckCard(idx)
		upgradeable = append(upgradeable[:pick], upgradeable[pick+1:]...)
	}
}

type LoseRandomGold struct {
	min int
	max int
}

func (l LoseRandomGold) String() string {
	return fmt.Sprintf("Lose random gold (%d-%d).", l.min, l.max)
}

func (l LoseRandomGold) Apply(g *Game) {
	if g == nil || g.player == nil || l.max < l.min {
		return
	}
	amount := l.min
	if l.max > l.min {
		amount += g.rng.Intn(l.max - l.min + 1)
	}
	amount = min(amount, g.player.Gold)
	g.player.Gold -= amount
	fmt.Printf("  Lost %d gold. (Gold: %d)\n", amount, g.player.Gold)
}

type EventChoice struct {
	Label       string
	Description string
	// Describe is Description for a choice whose line cannot be written until
	// there is a run to ask — A Note For Yourself, which names the card it is
	// holding. It wins over Description when set; see Game.eventChoiceLine.
	Describe func(*Game) string
	Actions  []EventAction
	// Prereq gates the choice on the run's state — the Forgotten Altar only
	// offers to take the Golden Idol from someone carrying one. Nil means the
	// choice is always offered.
	Prereq EventPrereq
}

func (c EventChoice) String() string {
	parts := make([]string, 0, 1+len(c.Actions))
	if c.Description != "" {
		parts = append(parts, c.Description)
	}
	for _, action := range c.Actions {
		if action != nil {
			parts = append(parts, action.String())
		}
	}
	return strings.Join(parts, " ")
}

type EventPrereq func(*Game) bool

type EventDef struct {
	Name    string
	Choices []EventChoice
	CanShow EventPrereq
}

func alwaysAvailable(*Game) bool {
	return true
}

func minGold(required int) EventPrereq {
	return func(g *Game) bool {
		return g != nil && g.player != nil && g.player.Gold >= required
	}
}

// hasUpgradeableCard gates the choices that upgrade a card of your choosing —
// the Living Wall's [Grow], the Ominous Forge's [Forge]. Both are locked in the
// game when the deck holds nothing left to upgrade, rather than being offered
// and then doing nothing.
func hasUpgradeableCard(g *Game) bool {
	if g == nil || g.player == nil {
		return false
	}
	for _, c := range g.player.Deck {
		if canUpgrade(c) {
			return true
		}
	}
	return false
}

// hasPrintedAttack gates the Wing Statue's [Destroy]: it takes a real weapon to
// break the statue, meaning an Attack whose printed damage is at least n in a
// single hit. Printed is the whole of the rule — a Twin Strike's 5×2 does not
// qualify, and neither does a Perfected Strike that would hit for 16 in a fight.
func hasPrintedAttack(n int) EventPrereq {
	return func(g *Game) bool {
		if g == nil || g.player == nil {
			return false
		}
		for _, c := range g.player.Deck {
			if c == nil || c.Type != core.TypeAttack {
				continue
			}
			if dmg, ok := core.PrintedAttackDamage(c); ok && dmg >= n {
				return true
			}
		}
		return false
	}
}

// minRunTime gates an event on the run clock — the Secret Portal's condition,
// and the only one in the game that asks how long you have been playing rather
// than what you are carrying.
func minRunTime(d time.Duration) EventPrereq {
	return func(g *Game) bool {
		return g != nil && g.runElapsed() >= d
	}
}

type GainRandomGold struct {
	min int
	max int
}

func (g GainRandomGold) String() string {
	return fmt.Sprintf("Gain random gold (%d-%d).", g.min, g.max)
}

func (g GainRandomGold) Apply(game *Game) {
	if game == nil || game.player == nil || g.max < g.min {
		return
	}
	amount := g.min
	if g.max > g.min {
		amount += game.rng.Intn(g.max - g.min + 1)
	}
	game.GainGold(amount)
}

type GainSpecificRelic struct {
	relic core.Relic
}

func (r GainSpecificRelic) String() string {
	return fmt.Sprintf("Obtain %s.", r.relic.Name)
}

func (r GainSpecificRelic) Apply(g *Game) {
	if g == nil || g.player == nil || r.relic.Name == "" {
		return
	}
	g.grantRelic(r.relic)
}

type GainSpecificCard struct {
	card core.CardData
}

func (c GainSpecificCard) String() string {
	return fmt.Sprintf("Obtain %s.", c.card.Name)
}

func (c GainSpecificCard) Apply(g *Game) {
	if g == nil || g.player == nil || c.card.Name == "" {
		return
	}
	// Some events hand over a Curse this way, and Omamori may eat it. The name is
	// read off the card afterwards, so an egg's upgrade shows in the line.
	card := core.NewCard(c.card, core.ResolveCardEffect(c.card.Name))
	g.addCardToDeck(card, fmt.Sprintf("  Added to your deck: %s", cardNameAndDesc(card.CardData)))
}

func (c GainSpecificCard) grantedCards(*Game) []core.CardData {
	if c.card.Name == "" {
		return nil
	}
	return []core.CardData{c.card}
}

type DraftCardReward struct {
	count  int
	source CardRewardSource
	prompt string
}

func (d DraftCardReward) String() string {
	return fmt.Sprintf("Choose 1 of %d cards to add to your deck.", d.count)
}

func (d DraftCardReward) Apply(g *Game) {
	if g == nil || g.player == nil || g.rng == nil || d.count <= 0 {
		return
	}

	source := d.source
	if source == nil {
		source = g.player
	}
	prompt := d.prompt
	if prompt == "" {
		prompt = "  Choose a card to add to your deck:"
	}
	g.draftFromOffers(prompt, g.noteCardReward(source.GenCardReward(g.rng, d.count, g.cardRewardOdds(false))))
}

// draftFromOffers is the tail every "choose one of these cards" prompt shares:
// the rows, the read, and the card going into the deck. What differs between
// them is only which cards were rolled and what the prompt calls them — an
// event's draft, Neow's rarity-named bucket.
func (g *Game) draftFromOffers(prompt string, rewards []core.CardData) {
	if g == nil || g.player == nil || len(rewards) == 0 {
		return
	}
	// An egg hatches over a draft as it does over a combat reward: the row shows
	// the upgraded card the choice will actually hand over.
	rewards = g.eggUpgradedOffers(rewards)

	fmt.Println(prompt)
	for i, card := range rewards {
		fmt.Printf("    %d. %s [%s] %s\n", i+1,
			cardOfferName(card), core.FormatCost(cardOfferCost(card)), cardOfferDesc(card))
	}
	choice := int(g.Read(uint8(len(rewards))))
	if choice < 1 || choice > len(rewards) {
		// A headless read answers no row; take the first so a scripted run still
		// leaves with a card.
		choice = 1
	}
	card := rewards[choice-1]
	g.addCardToDeck(core.NewCard(card, core.ResolveCardEffect(card.Name)),
		fmt.Sprintf("  Added %s to your deck.", cardOfferName(card)))
}

// ── Combat events ─────────────────────────────────────────────────────────────

// EnterEventCombat is an event choice that spawns a fight. Rewards on victory
// are granted by the normal combat flow.
type EnterEventCombat struct {
	label string
	elite bool
	spawn func(*Game) []*en.Enemy
}

func (e EnterEventCombat) String() string { return e.label }

func (e EnterEventCombat) Apply(g *Game) {
	if g == nil || e.spawn == nil {
		return
	}
	g.runEventCombat(e.spawn(g), e.elite)
}

// The event pools: which events a ? room may roll in each act (data/act1.md,
// act2.md, act3.md). The events themselves live in the per-act files.

// sharedShrineEvents are the shrines both acts draw from — the ones act1.md and
// act2.md list under "Shrine Events" in each act.
func sharedShrineEvents() []EventDef {
	return []EventDef{
		NewBonfireSpiritsEvent(),
		NewDivineFountainEvent(),
		NewFaceTraderEvent(),
		NewGoldenShrineEvent(),
		NewLabEvent(),
		NewMatchAndKeepEvent(),
		NewNoteForYourselfEvent(),
		NewOminousForgeEvent(),
		NewPurifierEvent(),
		NewTransmogrifierEvent(),
		NewUpgradeShrineEvent(),
		NewWeMeetAgainEvent(),
		NewWheelOfChangeEvent(),
		NewWomanInBlueEvent(),
	}
}

// Act1Events is the Exordium's event pool (data/act1.md).
func Act1Events() []EventDef {
	return append([]EventDef{
		NewBigFishEvent(),
		NewClericEvent(),
		NewDeadAdventurerEvent(),
		NewGoldenIdolEvent(),
		NewLivingWallEvent(),
		NewMushroomsEvent(),
		NewScrapOozeEvent(),
		NewShiningLightEvent(),
		NewSsssserpentEvent(),
		NewWingStatueEvent(),
		NewWorldOfGoopEvent(),
	}, sharedShrineEvents()...)
}

// Act2Events is the City's event pool (data/act2.md). The City keeps every
// shared shrine and adds two of its own, on top of its regular events.
func Act2Events() []EventDef {
	return append([]EventDef{
		// Regular events.
		NewAncientWritingEvent(),
		NewAugmenterEvent(),
		NewColosseumEvent(),
		NewCouncilOfGhostsEvent(),
		NewCursedTomeEvent(),
		NewForgottenAltarEvent(),
		NewLibraryEvent(),
		NewMaskedBanditsEvent(),
		NewMausoleumEvent(),
		NewNestEvent(),
		NewOldBeggarEvent(),
		NewPleadingVagrantEvent(),
		NewVampiresEvent(),
		// Shrines the City has and the Exordium does not.
		NewDesignerInSpireEvent(),
		NewJoustEvent(),
		NewKnowingSkullEvent(),
		NewNlothEvent(),
		NewDuplicatorEvent(),
	}, sharedShrineEvents()...)
}

// withoutEvent returns the pool with one event dropped, by name.
func withoutEvent(defs []EventDef, name string) []EventDef {
	out := make([]EventDef, 0, len(defs))
	for _, def := range defs {
		if def.Name != name {
			out = append(out, def)
		}
	}
	return out
}

// Act3Events is The Beyond's event pool (act3.md). It borrows Designer In-Spire
// and the Duplicator from the City and adds the Secret Portal of its own. Of
// the shared shrines it keeps all but the Face Trader, which act3.md does not
// list this deep.
func Act3Events() []EventDef {
	return append([]EventDef{
		// Regular events.
		NewFallingEvent(),
		NewMindBloomEvent(),
		NewMoaiHeadEvent(),
		NewMysteriousSphereEvent(),
		NewSensoryStoneEvent(),
		NewTombOfLordRedMaskEvent(),
		NewWindingHallsEvent(),
		// Shrines the Exordium does not have.
		NewDesignerInSpireEvent(),
		NewDuplicatorEvent(),
		NewSecretPortalEvent(),
	}, withoutEvent(sharedShrineEvents(), "Face Trader")...)
}

// EventsForAct returns the pool a ? room draws from in the given act.
func EventsForAct(act int) []EventDef {
	switch {
	case act >= 3:
		return Act3Events()
	case act == 2:
		return Act2Events()
	default:
		return Act1Events()
	}
}
