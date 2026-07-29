package game

import (
	"fmt"
	"strings"
	"time"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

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

type CardRewardSource interface {
	GenCardReward(rng *core.Rng, n int) []core.CardData
}

type EventAction interface {
	String() string
	Apply(g *Game)
}

type Event struct {
	Actions []EventAction
}

func (e Event) Apply(g *Game) {
	fmt.Println("Trying to apply event", e)
	for _, action := range e.Actions {
		if action != nil {
			action.Apply(g)
		}
	}
}

func (e Event) String() string {
	var desc []string
	for _, action := range e.Actions {
		if action != nil {
			desc = append(desc, action.String())
		}
	}
	return strings.Join(desc, ", ")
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
	return fmt.Sprintf("Gain %d HP.", a.amount)
}

func (a AddMaxHP) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	amount := a.value(g.player)
	g.player.MAX_HP += amount
	g.player.HP = min(g.player.HP+amount, g.player.MAX_HP)
	fmt.Println(g.player)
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
	g.obtainRelic(a.relic)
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
	offers := g.randomBossRelics(1)
	if len(offers) == 0 {
		return
	}
	starter := g.player.Relics[0]
	g.player.Relics = core.RemoveRelic(g.player.Relics, starter.Name)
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
}

func (h Heal) value(player *core.Role) uint {
	if player == nil {
		return h.amount
	}
	if h.percent > 0 {
		return max(uint(1), player.MAX_HP*h.percent/100)
	}
	return h.amount
}

func (h Heal) String() string {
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
	fmt.Println(g.player)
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

type LoseHP struct {
	amount  uint
	percent uint
}

type LoseMaxHP struct {
	amount  uint
	percent uint
}

func (l LoseHP) value(player *core.Role) uint {
	if player == nil {
		return l.amount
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
	if l.percent > 0 {
		return max(uint(1), player.MAX_HP*l.percent/100)
	}
	return l.amount
}

func (l LoseHP) String() string {
	if l.percent > 0 {
		// Sized by Max HP but taken out of current HP: "Lose 20% Max HP" read as
		// the Max HP reduction it is not.
		return fmt.Sprintf("Take %d%% of your Max HP as damage.", l.percent)
	}
	return fmt.Sprintf("Lose %d HP.", l.amount)
}

func (l LoseMaxHP) String() string {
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
	fmt.Println(g.player)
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
	card := core.NewCard(core.CardData{
		Name:       a.name,
		Type:       core.TypeCurse,
		Cost:       core.CostUnplayable,
		CostPlus:   core.CostUnplayable,
		Unplayable: true,
	}, core.ResolveCardEffect(a.name))
	g.AddCardToDeck(card)
	fmt.Printf("  Added curse card: %s.\n", card.Name)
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
	g.obtainRelic(relic)
	fmt.Printf("  You obtain %v.\n", relic)
}

type GainRandomFaceRelic struct{}

func (r GainRandomFaceRelic) String() string {
	return "Obtain a random face relic."
}

func (r GainRandomFaceRelic) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	relic := g.randomFaceRelic()
	g.obtainRelic(relic)
	fmt.Printf("  You obtain %v.\n", relic)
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
		potion := g.randomPotion()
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

type ScrapOozeSearch struct {
	startChancePercent int
	startDamage        int
	chanceStep         int
	damageStep         int
}

func (s ScrapOozeSearch) String() string {
	return "Repeatedly lose HP for increasing relic odds until you stop or find a relic."
}

func (s ScrapOozeSearch) Apply(g *Game) {
	if g == nil || g.player == nil || g.rng == nil {
		return
	}

	chance := s.startChancePercent
	damage := s.startDamage
	if chance <= 0 {
		chance = 25
	}
	if damage <= 0 {
		damage = 3
	}
	chanceStep := s.chanceStep
	if chanceStep <= 0 {
		chanceStep = 10
	}
	damageStep := s.damageStep
	if damageStep <= 0 {
		damageStep = 1
	}

	for {
		fmt.Printf("  Reach inside? %d%% chance for a relic. Take %d HP damage.\n", chance, damage)
		fmt.Println("    1. Reach Inside")
		fmt.Println("    2. Leave")
		choice := g.Read(2)
		if choice == 2 {
			fmt.Println("  You leave the Scrap Ooze alone.")
			return
		}

		LoseHP{amount: uint(damage)}.Apply(g)
		if g.player.HP == 0 {
			return
		}

		if g.rng.Intn(100) < chance {
			GainRandomRelic{}.Apply(g)
			return
		}

		chance += chanceStep
		damage += damageStep
	}
}

type WomanInBlueLeave struct{}

func (w WomanInBlueLeave) String() string {
	return "Leave. Take 5% of your Max HP as damage."
}

func (w WomanInBlueLeave) Apply(g *Game) {
	LoseHP{percent: 5}.Apply(g)
}

type RemoveChosenPotion struct{}

func (r RemoveChosenPotion) String() string {
	return "Lose a chosen potion."
}

func (r RemoveChosenPotion) Apply(g *Game) {
	if g == nil {
		return
	}
	idx := g.choosePotionFromInventory("  Choose a potion to give away:", false)
	if idx >= 0 {
		g.RemovePotionAt(idx)
	}
}

type GainRandomRelicFromMeeting struct{}

func (r GainRandomRelicFromMeeting) String() string {
	return "Obtain a random relic."
}

func (r GainRandomRelicFromMeeting) Apply(g *Game) {
	if g == nil {
		return
	}
	relic, ok := g.randomCombatRelic()
	if !ok {
		return
	}
	g.obtainRelic(relic)
	fmt.Printf("  You obtain %v.\n", relic)
}

type LoseRandomMeetingGold struct{}

func (l LoseRandomMeetingGold) String() string {
	return "Lose random gold between 50 and min(150, your Gold)."
}

func (l LoseRandomMeetingGold) Apply(g *Game) {
	if g == nil || g.player == nil || g.player.Gold < 50 {
		return
	}
	maxLoss := min(150, g.player.Gold)
	amount := 50
	if maxLoss > 50 {
		amount += g.rng.Intn(maxLoss - 50 + 1)
	}
	g.player.Gold -= amount
	fmt.Printf("  Lost %d gold. (Gold: %d)\n", amount, g.player.Gold)
}

type RemoveRandomMeetingCard struct{}

func (r RemoveRandomMeetingCard) String() string {
	return "Remove a random non-Basic, non-Curse card from your deck."
}

func (r RemoveRandomMeetingCard) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	candidates := make([]int, 0, len(g.player.Deck))
	for i, c := range g.player.Deck {
		if c.Rarity == core.RarityBasic || c.Type == core.TypeCurse {
			continue
		}
		candidates = append(candidates, i)
	}
	if len(candidates) == 0 {
		return
	}
	idx := candidates[g.rng.Intn(len(candidates))]
	g.removeDeckCardAt(idx)
}

type RemoveChosenDeckCard struct{}

func (r RemoveChosenDeckCard) String() string {
	return "Remove a card from your deck."
}

func (r RemoveChosenDeckCard) Apply(g *Game) {
	if g == nil {
		return
	}
	idx := g.chooseDeckCard("  Choose a card to remove:", "", removableDeckCards)
	if idx >= 0 {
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

type TransformChosenDeckCard struct{}

func (t TransformChosenDeckCard) String() string {
	return "Transform a card in your deck."
}

func (t TransformChosenDeckCard) Apply(g *Game) {
	if g == nil {
		return
	}
	idx := g.chooseDeckCard("  Choose a card to transform:", "", removableDeckCards)
	if idx >= 0 {
		g.transformDeckCard(idx)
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
	Actions     []EventAction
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

type ConditionalCurse struct {
	chancePercent int
	curseName     string
}

func (c ConditionalCurse) String() string {
	return fmt.Sprintf("%d%% chance to become Cursed: %s.", c.chancePercent, c.curseName)
}

func (c ConditionalCurse) Apply(g *Game) {
	if g == nil || g.rng == nil || c.curseName == "" || c.chancePercent <= 0 {
		return
	}
	if g.rng.Intn(100) < c.chancePercent {
		AddCurse{name: c.curseName}.Apply(g)
	}
}

type ConditionalGold struct {
	chancePercent int
	amount        int
}

func (c ConditionalGold) String() string {
	return fmt.Sprintf("%d%% chance to gain %d gold.", c.chancePercent, c.amount)
}

func (c ConditionalGold) Apply(g *Game) {
	if g == nil || g.rng == nil || c.amount <= 0 || c.chancePercent <= 0 {
		return
	}
	if g.rng.Intn(100) < c.chancePercent {
		GainGold{amount: c.amount}.Apply(g)
	}
}

type RemoveAllCurses struct{}

func (r RemoveAllCurses) String() string {
	return "Remove all Curses from your deck."
}

func (r RemoveAllCurses) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	next := g.player.Deck[:0]
	removed := 0
	for _, c := range g.player.Deck {
		if c.Type == core.TypeCurse {
			removed++
			continue
		}
		next = append(next, c)
	}
	g.player.Deck = next
	if removed > 0 {
		fmt.Printf("  Removed %d curse card(s) from your deck.\n", removed)
	}
}

type DuplicateChosenDeckCard struct{}

func (d DuplicateChosenDeckCard) String() string {
	return "Duplicate a card in your deck."
}

func (d DuplicateChosenDeckCard) Apply(g *Game) {
	if g == nil || g.player == nil || len(g.player.Deck) == 0 {
		return
	}
	idx := g.chooseDeckCard("  Choose a card to duplicate:", "", anyDeckCard)
	if idx < 0 || idx >= len(g.player.Deck) {
		return
	}
	copyCard := g.player.Deck[idx].Clone()
	g.AddCardToDeck(copyCard)
	fmt.Printf("  Duplicated %s.\n", copyCard.Name)
}

func NewBigFishEvent() EventDef {
	return EventDef{
		Name:    "Big Fish",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Banana",
				Description: "Heal 1/3 of your Max HP.",
				Actions:     []EventAction{Heal{percent: 33}},
			},
			{
				Label:       "Donut",
				Description: "Gain 5 Max HP.",
				Actions:     []EventAction{AddMaxHP{amount: 5}},
			},
			{
				Label:       "Box",
				Description: "Become Cursed: Regret. Obtain a random relic.",
				Actions: []EventAction{
					AddCurse{name: "Regret"},
					GainRandomRelic{},
				},
			},
		},
	}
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
	g.obtainRelic(r.relic)
	fmt.Printf("  You obtain %v.\n", r.relic)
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
	g.AddCardToDeck(core.NewCard(c.card, core.ResolveCardEffect(c.card.Name)))
	fmt.Printf("  Added %s to your deck.\n", c.card.Name)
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
	rewards := source.GenCardReward(g.rng, d.count)
	if len(rewards) == 0 {
		return
	}

	prompt := d.prompt
	if prompt == "" {
		prompt = "  Choose a card to add to your deck:"
	}
	fmt.Println(prompt)
	for i, card := range rewards {
		fmt.Printf("    %d. %s [%s] %s\n", i+1, card.Name, core.FormatCost(card.Cost), card.Desc)
	}
	choice := g.Read(uint8(len(rewards)))
	card := rewards[choice-1]
	g.AddCardToDeck(core.NewCard(card, core.ResolveCardEffect(card.Name)))
	fmt.Printf("  Added %s to your deck.\n", card.Name)
}

func NewGoldenShrineEvent() EventDef {
	return EventDef{
		Name:    "Golden Shrine",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Pray",
				Description: "Gain 100 gold.",
				Actions:     []EventAction{GainGold{amount: 100}},
			},
			{
				Label:       "Desecrate",
				Description: "Gain 275 gold. Become Cursed: Regret.",
				Actions: []EventAction{
					GainGold{amount: 275},
					AddCurse{name: "Regret"},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewSsssserpentEvent() EventDef {
	return EventDef{
		Name:    "The Ssssserpent",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Agree",
				Description: "Gain 175 gold. Become Cursed: Doubt.",
				Actions: []EventAction{
					GainGold{amount: 175},
					AddCurse{name: "Doubt"},
				},
			},
			{
				Label:       "Disagree",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewPurifierEvent() EventDef {
	return EventDef{
		Name:    "Purifier",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Pray",
				Description: "Remove a card from your deck.",
				Actions:     []EventAction{RemoveChosenDeckCard{}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewTransmogrifierEvent() EventDef {
	return EventDef{
		Name:    "Transmogrifier",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Pray",
				Description: "Transform a card in your deck.",
				Actions:     []EventAction{TransformChosenDeckCard{}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewUpgradeShrineEvent() EventDef {
	return EventDef{
		Name:    "Upgrade Shrine",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Pray",
				Description: "Upgrade a card in your deck.",
				Actions:     []EventAction{UpgradeChosenDeckCard{}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewLivingWallEvent() EventDef {
	return EventDef{
		Name:    "Living Wall",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Forget",
				Description: "Remove a card from your deck.",
				Actions:     []EventAction{RemoveChosenDeckCard{}},
			},
			{
				Label:       "Change",
				Description: "Transform a card in your deck.",
				Actions:     []EventAction{TransformChosenDeckCard{}},
			},
			{
				Label:       "Grow",
				Description: "Upgrade a card in your deck.",
				Actions:     []EventAction{UpgradeChosenDeckCard{}},
			},
		},
	}
}

func NewClericEvent() EventDef {
	return EventDef{
		Name:    "The Cleric",
		CanShow: minGold(35),
		Choices: []EventChoice{
			{
				Label:       "Heal",
				Description: "Pay 35 gold. Heal 25% of your Max HP.",
				Actions: []EventAction{
					LoseGold{amount: 35},
					Heal{percent: 25},
				},
			},
			{
				Label:       "Purify",
				Description: "Pay 50 gold. Remove a card from your deck.",
				Actions: []EventAction{
					LoseGold{amount: 50},
					RemoveChosenDeckCard{},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewOldBeggarEvent() EventDef {
	return EventDef{
		Name:    "Old Beggar",
		CanShow: minGold(75),
		Choices: []EventChoice{
			{
				Label:       "Offer Gold",
				Description: "Pay 75 gold. Remove a card from your deck.",
				Actions: []EventAction{
					LoseGold{amount: 75},
					RemoveChosenDeckCard{},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewShiningLightEvent() EventDef {
	return EventDef{
		Name:    "Shining Light",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Enter",
				Description: "Upgrade 2 random cards. Take 20% of your Max HP as damage.",
				Actions: []EventAction{
					UpgradeRandomDeckCards{count: 2},
					LoseHP{percent: 20},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewWorldOfGoopEvent() EventDef {
	return EventDef{
		Name:    "World of Goop",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Gather Gold",
				Description: "Gain 75 gold. Lose 11 HP.",
				Actions: []EventAction{
					GainGold{amount: 75},
					LoseHP{amount: 11},
				},
			},
			{
				Label:       "Leave It",
				Description: "Lose random gold.",
				Actions:     []EventAction{LoseRandomGold{min: 20, max: 50}},
			},
		},
	}
}

func NewFaceTraderEvent() EventDef {
	return EventDef{
		Name:    "Face Trader",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Touch",
				Description: "Take 10% of your Max HP as damage. Gain 75 gold.",
				Actions: []EventAction{
					LoseHP{percent: 10},
					GainGold{amount: 75},
				},
			},
			{
				Label:       "Trade",
				Description: "Obtain a random face relic.",
				Actions: []EventAction{
					GainRandomFaceRelic{},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewOminousForgeEvent() EventDef {
	return EventDef{
		Name:    "Ominous Forge",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Forge",
				Description: "Upgrade a card in your deck.",
				Actions:     []EventAction{UpgradeChosenDeckCard{}},
			},
			{
				Label:       "Rummage",
				Description: "Become Cursed: Pain. Obtain Warped Tongs.",
				Actions: []EventAction{
					AddCurse{name: "Pain"},
					AppendRelic{relic: core.Relic{
						Name: "Warped Tongs",
						Desc: "At the start of your turn, Upgrade a random card in your hand for the rest of combat.",
					}},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewLabEvent() EventDef {
	return EventDef{
		Name:    "Lab",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Find Some Potions!",
				Description: "Obtain 3 random potions.",
				Actions:     []EventAction{GainRandomPotions{count: 3}},
			},
		},
	}
}

func NewWingStatueEvent() EventDef {
	return EventDef{
		Name:    "Wing Statue",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Pray",
				Description: "Remove a card from your deck. Lose 7 HP.",
				Actions: []EventAction{
					RemoveChosenDeckCard{},
					LoseHP{amount: 7},
				},
			},
			{
				Label:       "Destroy",
				Description: "Gain random gold between 50 and 80.",
				Actions:     []EventAction{GainRandomGold{min: 50, max: 80}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewPleadingVagrantEvent() EventDef {
	return EventDef{
		Name:    "Pleading Vagrant",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Offer Gold",
				Description: "Lose 85 gold. Obtain a random relic.",
				Actions: []EventAction{
					LoseGold{amount: 85},
					GainRandomRelic{},
				},
			},
			{
				Label:       "Rob",
				Description: "Obtain a random relic. Become Cursed: Shame.",
				Actions: []EventAction{
					GainRandomRelic{},
					AddCurse{name: "Shame"},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewGoldenIdolEvent() EventDef {
	return EventDef{
		Name:    "Golden Idol",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Outrun",
				Description: "Obtain Golden Idol. Become Cursed: Injury.",
				Actions: []EventAction{
					GainSpecificRelic{relic: core.Relic{
						Name: "Golden Idol",
						Desc: "Enemies drop 25% more Gold.",
					}},
					AddCurse{name: "Injury"},
				},
			},
			{
				Label:       "Smash",
				Description: "Obtain Golden Idol. Take 25% of your Max HP as damage.",
				Actions: []EventAction{
					GainSpecificRelic{relic: core.Relic{
						Name: "Golden Idol",
						Desc: "Enemies drop 25% more Gold.",
					}},
					LoseHP{percent: 25},
				},
			},
			{
				Label:       "Hide",
				Description: "Obtain Golden Idol. Lose 8% of your Max HP.",
				Actions: []EventAction{
					GainSpecificRelic{relic: core.Relic{
						Name: "Golden Idol",
						Desc: "Enemies drop 25% more Gold.",
					}},
					LoseMaxHP{percent: 8},
				},
			},
		},
	}
}

func NewNestEvent() EventDef {
	return EventDef{
		Name:    "The Nest",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Smash and Grab",
				Description: "Gain 99 gold.",
				Actions:     []EventAction{GainGold{amount: 99}},
			},
			{
				Label:       "Stay in Line",
				Description: "Lose 6 HP. Obtain Ritual Dagger.",
				Actions: []EventAction{
					LoseHP{amount: 6},
					GainSpecificCard{card: core.CardData{
						Name:     "Ritual Dagger",
						Type:     core.TypeAttack,
						Rarity:   core.RarityRare,
						Cost:     1,
						CostPlus: 1,
						Desc:     "Deal 15 damage. If Fatal, permanently increase this card's damage by 3. Exhaust.",
						DescPlus: "Deal 15 damage. If Fatal, permanently increase this card's damage by 5. Exhaust.",
						Exhaust:  true,
					}},
				},
			},
		},
	}
}

func NewScrapOozeEvent() EventDef {
	return EventDef{
		Name:    "Scrap Ooze",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Reach Inside",
				Description: "Repeatedly lose HP for increasing relic odds until you stop or find a relic.",
				Actions: []EventAction{
					ScrapOozeSearch{
						startChancePercent: 25,
						startDamage:        3,
						chanceStep:         10,
						damageStep:         1,
					},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewMausoleumEvent() EventDef {
	return EventDef{
		Name:    "The Mausoleum",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Open Coffin",
				Description: "50% chance to become Cursed: Writhe. Obtain a random relic.",
				Actions: []EventAction{
					ConditionalCurse{
						chancePercent: 50,
						curseName:     "Writhe",
					},
					GainRandomRelic{},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewJoustEvent() EventDef {
	return EventDef{
		Name:    "The Joust",
		CanShow: minGold(50),
		Choices: []EventChoice{
			{
				Label:       "Bet on Murderer",
				Description: "Lose 50 gold. 70% chance to gain 100 gold.",
				Actions: []EventAction{
					LoseGold{amount: 50},
					ConditionalGold{
						chancePercent: 70,
						amount:        100,
					},
				},
			},
			{
				Label:       "Bet on Owner",
				Description: "Lose 50 gold. 30% chance to gain 250 gold.",
				Actions: []EventAction{
					LoseGold{amount: 50},
					ConditionalGold{
						chancePercent: 30,
						amount:        250,
					},
				},
			},
		},
	}
}

func NewDivineFountainEvent() EventDef {
	return EventDef{
		Name: "The Divine Fountain",
		CanShow: func(g *Game) bool {
			if g == nil || g.player == nil {
				return false
			}
			for _, c := range g.player.Deck {
				if c.Type == core.TypeCurse {
					return true
				}
			}
			return false
		},
		Choices: []EventChoice{
			{
				Label:       "Drink",
				Description: "Remove all Curses from your deck.",
				Actions:     []EventAction{RemoveAllCurses{}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewDuplicatorEvent() EventDef {
	return EventDef{
		Name:    "Duplicator",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Pray",
				Description: "Duplicate a card in your deck.",
				Actions:     []EventAction{DuplicateChosenDeckCard{}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewWindingHallsEvent() EventDef {
	return EventDef{
		Name:    "Winding Halls",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Embrace Madness",
				Description: "Obtain 2 copies of Madness. Take 12.5% of your Max HP as damage.",
				Actions: []EventAction{
					GainSpecificCard{card: core.CardData{
						Name:     "Madness",
						Type:     core.TypeSkill,
						Rarity:   core.RarityUncommon,
						Cost:     1,
						CostPlus: 0,
						Desc:     "A random card in your hand costs 0 for the rest of combat. Exhaust.",
						DescPlus: "A random card in your hand costs 0 for the rest of combat. Exhaust.",
						Exhaust:  true,
					}},
					GainSpecificCard{card: core.CardData{
						Name:     "Madness",
						Type:     core.TypeSkill,
						Rarity:   core.RarityUncommon,
						Cost:     1,
						CostPlus: 0,
						Desc:     "A random card in your hand costs 0 for the rest of combat. Exhaust.",
						DescPlus: "A random card in your hand costs 0 for the rest of combat. Exhaust.",
						Exhaust:  true,
					}},
					LoseHP{percent: 12},
				},
			},
			{
				Label:       "Focus",
				Description: "Heal 25% of your Max HP. Become Cursed: Writhe.",
				Actions: []EventAction{
					Heal{percent: 25},
					AddCurse{name: "Writhe"},
				},
			},
			{
				Label:       "Retrace Your Steps",
				Description: "Lose 5% of your Max HP.",
				Actions:     []EventAction{LoseMaxHP{percent: 5}},
			},
		},
	}
}

func NewWomanInBlueEvent() EventDef {
	return EventDef{
		Name:    "The Woman in Blue",
		CanShow: minGold(50),
		Choices: []EventChoice{
			{
				Label:       "Buy 1 Potion",
				Description: "Lose 20 gold. Choose 1 random potion.",
				Actions:     []EventAction{BuyPotionChoices{cost: 20, count: 1}},
			},
			{
				Label:       "Buy 2 Potions",
				Description: "Lose 30 gold. Choose 2 random potions.",
				Actions:     []EventAction{BuyPotionChoices{cost: 30, count: 2}},
			},
			{
				Label:       "Buy 3 Potions",
				Description: "Lose 40 gold. Choose 3 random potions.",
				Actions:     []EventAction{BuyPotionChoices{cost: 40, count: 3}},
			},
			{
				Label:       "Leave",
				Description: "Take 5% of your Max HP as damage.",
				Actions:     []EventAction{WomanInBlueLeave{}},
			},
		},
	}
}

func NewWeMeetAgainEvent() EventDef {
	return EventDef{
		Name:    "We Meet Again",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Give Potion",
				Description: "Lose a chosen potion. Obtain a random relic.",
				Actions: []EventAction{
					RemoveChosenPotion{},
					GainRandomRelicFromMeeting{},
				},
			},
			{
				Label:       "Give Gold",
				Description: "Lose random gold. Obtain a random relic.",
				Actions: []EventAction{
					LoseRandomMeetingGold{},
					GainRandomRelicFromMeeting{},
				},
			},
			{
				Label:       "Give Card",
				Description: "Remove a random non-Basic, non-Curse card. Obtain a random relic.",
				Actions: []EventAction{
					RemoveRandomMeetingCard{},
					GainRandomRelicFromMeeting{},
				},
			},
			{
				Label:       "Attack",
				Description: "Nothing happens.",
			},
		},
	}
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

// NewMushroomsEvent (floor 7+): stomp the mushrooms for a fight, or eat them.
func NewMushroomsEvent() EventDef {
	return EventDef{
		Name:    "Mushrooms",
		CanShow: minFloor(7),
		Choices: []EventChoice{
			{
				Label:       "Stomp",
				Description: "Enter combat with 3 Fungi Beasts.",
				Actions: []EventAction{EnterEventCombat{
					label: "Fight 3 Fungi Beasts.",
					spawn: func(g *Game) []*en.Enemy {
						return []*en.Enemy{en.NewFungiBeast(g.rng), en.NewFungiBeast(g.rng), en.NewFungiBeast(g.rng)}
					},
				}},
			},
			{
				Label:       "Eat",
				Description: "Heal 25% of your Max HP.",
				Actions:     []EventAction{Heal{percent: 25}},
			},
		},
	}
}

// deadAdventurerSearch runs the escalating search-or-flee loop: each search has
// a growing chance the lurking elite ambushes you. A successful search grants a
// random remaining reward (30 gold / nothing / a relic); an ambush ends the
// search with NO loot for that attempt — the killer strikes before you can grab
// anything — and drops you straight into the fight. You may leave once you have
// searched at least once, and three successful searches picks the body clean.
type deadAdventurerSearch struct{}

func (deadAdventurerSearch) String() string {
	return "Search the body — escalating risk of an ambush."
}

func (deadAdventurerSearch) Apply(g *Game) {
	if g == nil || g.rng == nil {
		return
	}
	type encounter struct {
		desc    string
		chances []int
		spawn   func(*Game) []*en.Enemy
	}
	encounters := []encounter{
		{"Giant Claws mark the corpse.", []int{35, 60, 85}, func(g *Game) []*en.Enemy { return []*en.Enemy{en.NewLagavulin(g.rng)} }},
		{"Scorch marks surround the corpse.", []int{25, 50, 75}, func(g *Game) []*en.Enemy { return en.NewThreeSentries(g.rng) }},
		{"A horned beast's tracks lead away.", []int{25, 50, 75}, func(g *Game) []*en.Enemy { return []*en.Enemy{en.NewGremlinNob(g.rng)} }},
	}
	enc := encounters[g.rng.Intn(len(encounters))]
	fmt.Printf("  %s\n", enc.desc)

	rewards := []string{"gold", "nothing", "relic"}
	next := 0 // index into rewards, granted in a shuffled order
	core.Shuffle(g.rng, rewards)

	grantReward := func() {
		if next >= len(rewards) {
			return
		}
		switch rewards[next] {
		case "gold":
			GainGold{amount: 30}.Apply(g)
		case "relic":
			GainRandomRelic{}.Apply(g)
		default:
			fmt.Println("  You find nothing of use.")
		}
		next++
	}

	for search := 0; search < 3; search++ {
		if search > 0 {
			fmt.Println("\n  1. Keep searching  2. Leave")
			if g.Read(2) == 2 {
				return
			}
		}
		if g.rng.Intn(100) < enc.chances[search] {
			// Ambushed: the killer strikes before you grab anything, so this
			// search yields no loot. Rewards already taken from earlier searches
			// are kept; you go straight into the fight.
			fmt.Println("  The adventurer's killer ambushes you!")
			g.runEventCombat(enc.spawn(g), true)
			return
		}
		grantReward()
	}
	fmt.Println("  You have picked the body clean.")
}

// NewDeadAdventurerEvent (floor 7+).
func NewDeadAdventurerEvent() EventDef {
	return EventDef{
		Name:    "Dead Adventurer",
		CanShow: minFloor(7),
		Choices: []EventChoice{
			{
				Label:       "Search",
				Description: "Search the corpse, risking an ambush by its killer for its loot.",
				Actions:     []EventAction{deadAdventurerSearch{}},
			},
			{
				Label:       "Leave",
				Description: "Move on without disturbing the body.",
			},
		},
	}
}

// ── Shrine events ─────────────────────────────────────────────────────────────

// bonfireOffer removes a chosen card and grants a reward scaled to its rarity.
type bonfireOffer struct{}

func (bonfireOffer) String() string {
	return "Offer a card to the flames for a reward based on its rarity."
}

func (bonfireOffer) Apply(g *Game) {
	if g == nil || g.player == nil || len(g.player.Deck) == 0 {
		return
	}
	idx := g.chooseDeckCard("  Offer a card to the bonfire:", "Skip", removableDeckCards)
	if idx < 0 || idx >= len(g.player.Deck) {
		return
	}
	card := g.player.Deck[idx]
	rarity, ctype := card.Rarity, card.Type
	g.removeDeckCardAt(idx)

	switch {
	case ctype == core.TypeCurse:
		g.obtainRelic(core.Relic{Name: "Spirit Poop", Desc: "It's smelly and gross."})
		fmt.Println("  The flames roar. You obtain Spirit Poop.")
	case rarity == core.RarityBasic:
		fmt.Println("  The flames flicker weakly. Nothing happens.")
	case rarity == core.RarityCommon || ctype == core.TypeStatus:
		Heal{amount: 5}.Apply(g)
	case rarity == core.RarityUncommon:
		Heal{percent: 100}.Apply(g)
	case rarity == core.RarityRare:
		AddMaxHP{amount: 10}.Apply(g)
		Heal{percent: 100}.Apply(g)
	}
}

// NewBonfireSpiritsEvent (shrine).
func NewBonfireSpiritsEvent() EventDef {
	return EventDef{
		Name:    "Bonfire Spirits",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Offer",
				Description: "Remove a card; the reward scales with its rarity (Basic: nothing, Common/Status: heal 5, Uncommon: heal fully, Rare: +10 Max HP and heal, Curse: a relic).",
				Actions:     []EventAction{bonfireOffer{}},
			},
			{
				Label:       "Leave",
				Description: "Leave the spirits undisturbed.",
			},
		},
	}
}

// wheelOfChangeSpin applies one random outcome of the wheel (X = 100 in Act 1).
type wheelOfChangeSpin struct{}

func (wheelOfChangeSpin) String() string { return "Spin the wheel for a random outcome." }

func (wheelOfChangeSpin) Apply(g *Game) {
	if g == nil || g.rng == nil {
		return
	}
	switch g.rng.Intn(6) {
	case 0:
		fmt.Println("  The wheel lands on riches!")
		GainGold{amount: 100}.Apply(g)
	case 1:
		fmt.Println("  The wheel lands on treasure!")
		GainRandomRelic{}.Apply(g)
	case 2:
		fmt.Println("  The wheel lands on renewal!")
		Heal{percent: 100}.Apply(g)
	case 3:
		fmt.Println("  The wheel lands on rot!")
		AddCurse{name: "Decay"}.Apply(g)
	case 4:
		fmt.Println("  The wheel lands on release!")
		RemoveChosenDeckCard{}.Apply(g)
	default:
		fmt.Println("  The wheel lands on ruin!")
		LoseHP{percent: 10}.Apply(g)
	}
}

// NewWheelOfChangeEvent (shrine).
func NewWheelOfChangeEvent() EventDef {
	return EventDef{
		Name:    "Wheel of Change",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Spin the wheel!",
				Description: "Gold, a relic, healing, a curse, a card removal, or damage — one at random.",
				Actions:     []EventAction{wheelOfChangeSpin{}},
			},
		},
	}
}

// GainCardByName adds a named card from the Ironclad pool to the deck.
type GainCardByName struct{ name string }

func (c GainCardByName) String() string { return fmt.Sprintf("Obtain %s.", c.name) }

func (c GainCardByName) Apply(g *Game) {
	if g == nil || g.catalog == nil {
		return
	}
	data, ok := core.FindCard(g.catalog.Ironclad, c.name)
	if !ok {
		return
	}
	g.AddCardToDeck(core.NewCard(data, core.ResolveCardEffect(data.Name)))
	fmt.Printf("  Added %s to your deck.\n", data.Name)
}

// NewNoteForYourselfEvent (shrine): take a stored card in exchange for removing
// one of yours. The stored card is Iron Wave for the Ironclad.
func NewNoteForYourselfEvent() EventDef {
	return EventDef{
		Name:    "A Note For Yourself",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Take and Give",
				Description: "Obtain Iron Wave, then remove a card from your deck.",
				Actions:     []EventAction{GainCardByName{name: "Iron Wave"}, RemoveChosenDeckCard{}},
			},
			{
				Label:       "Ignore",
				Description: "Nothing happens.",
			},
		},
	}
}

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
