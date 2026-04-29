package main

import (
	"fmt"
	"strings"

	"github.com/qtbytes/slay_the_spire/core"
)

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
	amount uint
}

func (a AddMaxHP) amountFor(player *core.Role) uint {
	if a.amount != 0 {
		return a.amount
	}
	if player == nil {
		return 0
	}
	switch player.Name {
	case "Ironclad":
		return 8
	case "Silent":
		return 6
	case "Defect", "Watcher":
		return 7
	default:
		return 0
	}
}

func (a AddMaxHP) String() string {
	if a.amount != 0 {
		return fmt.Sprintf("Max HP +%v.", a.amount)
	}
	return "Increase Max HP based on character."
}

func (a AddMaxHP) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	amount := a.amountFor(g.player)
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
	g.player.Relics = append(g.player.Relics, a.relic)
}

type NeowsBlessing struct{}

func (n NeowsBlessing) String() string {
	return "Gain Neow's Lament. Enemies in your next 3 combats have 1 HP."
}

func (n NeowsBlessing) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	g.player.Relics = append(g.player.Relics, core.NewNeowsLament())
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
	amount := h.value(g.player)
	g.player.HP = min(g.player.HP+amount, g.player.MAX_HP)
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
	game.player.Gold += g.amount
	fmt.Printf("  Gained %d gold. (Gold: %d)\n", g.amount, game.player.Gold)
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
		return fmt.Sprintf("Lose %d%% Max HP.", l.percent)
	}
	return fmt.Sprintf("Lose %d HP.", l.amount)
}

func (l LoseMaxHP) String() string {
	if l.percent > 0 {
		return fmt.Sprintf("Lose %d%% Max HP.", l.percent)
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
		Cost:       CostUnplayable,
		CostPlus:   CostUnplayable,
		Unplayable: true,
	}, core.ResolveCardEffect(a.name))
	g.player.AddCard(card)
}

type GainRandomRelic struct{}

func (r GainRandomRelic) String() string {
	return "Obtain a random relic."
}

func (r GainRandomRelic) Apply(g *Game) {
	if g == nil {
		return
	}
	relic, ok := g.randomShopRelic()
	if !ok {
		return
	}
	g.shopApplyRelic(relic)
	fmt.Printf("  You obtain %s.\n", relic.Name)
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
	g.player.Relics = append(g.player.Relics, relic)
	fmt.Printf("  You obtain %s.\n", relic.Name)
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
	return "Leave. Lose 5% of your Max HP."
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
	relic, ok := g.randomShopRelic()
	if !ok {
		return
	}
	g.shopApplyRelic(relic)
	fmt.Printf("  You obtain %s.\n", relic.Name)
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
	idx := g.chooseDeckCard("  Choose a card to remove:", false, false)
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
	idx := g.chooseDeckCard("  Choose a card to upgrade:", false, true)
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
	idx := g.chooseDeckCard("  Choose a card to transform:", false, false)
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

type Act1EventChoice struct {
	Label       string
	Description string
	Actions     []EventAction
}

func (c Act1EventChoice) String() string {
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

type Act1EventDef struct {
	Name    string
	Choices []Act1EventChoice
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
	game.player.Gold += amount
	fmt.Printf("  Gained %d gold. (Gold: %d)\n", amount, game.player.Gold)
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
	idx := g.chooseDeckCard("  Choose a card to duplicate:", false, false)
	if idx < 0 || idx >= len(g.player.Deck) {
		return
	}
	copyCard := g.player.Deck[idx].Clone()
	g.player.AddCard(copyCard)
	fmt.Printf("  Duplicated %s.\n", copyCard.Name)
}

func NewBigFishEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Big Fish",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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
	g.player.Relics = append(g.player.Relics, r.relic)
	fmt.Printf("  You obtain %s.\n", r.relic.Name)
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
	g.player.AddCard(core.NewCard(c.card, core.ResolveCardEffect(c.card.Name)))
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
		fmt.Printf("    %d. %s [%d] %s\n", i+1, card.Name, card.Cost, card.Desc)
	}
	choice := g.Read(uint8(len(rewards)))
	card := rewards[choice-1]
	g.player.AddCard(core.NewCard(card, core.ResolveCardEffect(card.Name)))
	fmt.Printf("  Added %s to your deck.\n", card.Name)
}

func NewGoldenShrineEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Golden Shrine",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewSsssserpentEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "The Ssssserpent",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewPurifierEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Purifier",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewTransmogrifierEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Transmogrifier",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewUpgradeShrineEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Upgrade Shrine",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewLivingWallEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Living Wall",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewClericEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "The Cleric",
		CanShow: minGold(35),
		Choices: []Act1EventChoice{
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

func NewOldBeggarEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Old Beggar",
		CanShow: minGold(75),
		Choices: []Act1EventChoice{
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

func NewShiningLightEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Shining Light",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
			{
				Label:       "Enter",
				Description: "Upgrade 2 random cards. Lose 20% of your Max HP.",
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

func NewWorldOfGoopEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "World of Goop",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewFaceTraderEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Face Trader",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
			{
				Label:       "Touch",
				Description: "Lose 10% of your Max HP. Gain 75 gold.",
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

func NewOminousForgeEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Ominous Forge",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewLabEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Lab",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
			{
				Label:       "Find Some Potions!",
				Description: "Obtain 3 random potions.",
				Actions:     []EventAction{GainRandomPotions{count: 3}},
			},
		},
	}
}

func NewWingStatueEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Wing Statue",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewPleadingVagrantEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Pleading Vagrant",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewGoldenIdolEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Golden Idol",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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
				Description: "Obtain Golden Idol. Lose 25% of your Max HP.",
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

func NewNestEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "The Nest",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewScrapOozeEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Scrap Ooze",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewMausoleumEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "The Mausoleum",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewJoustEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "The Joust",
		CanShow: minGold(50),
		Choices: []Act1EventChoice{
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

func NewDivineFountainEvent() Act1EventDef {
	return Act1EventDef{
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
		Choices: []Act1EventChoice{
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

func NewDuplicatorEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Duplicator",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func NewWindingHallsEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "Winding Halls",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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
				Actions:     []EventAction{LoseHP{percent: 5}},
			},
		},
	}
}

func NewWomanInBlueEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "The Woman in Blue",
		CanShow: minGold(50),
		Choices: []Act1EventChoice{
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
				Description: "Lose 5% of your Max HP.",
				Actions:     []EventAction{WomanInBlueLeave{}},
			},
		},
	}
}

func NewWeMeetAgainEvent() Act1EventDef {
	return Act1EventDef{
		Name:    "We Meet Again",
		CanShow: alwaysAvailable,
		Choices: []Act1EventChoice{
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

func EasyAct1Events() []Act1EventDef {
	return []Act1EventDef{
		NewBigFishEvent(),
		NewGoldenShrineEvent(),
		NewSsssserpentEvent(),
		NewPurifierEvent(),
		NewTransmogrifierEvent(),
		NewUpgradeShrineEvent(),
		NewLivingWallEvent(),
		NewClericEvent(),
		NewOldBeggarEvent(),
		NewShiningLightEvent(),
		NewWorldOfGoopEvent(),
		NewFaceTraderEvent(),
		NewOminousForgeEvent(),
		NewLabEvent(),
		NewWomanInBlueEvent(),
		NewWeMeetAgainEvent(),
		NewWingStatueEvent(),
		NewPleadingVagrantEvent(),
		NewGoldenIdolEvent(),
		NewNestEvent(),
		NewScrapOozeEvent(),
		NewMausoleumEvent(),
		NewJoustEvent(),
		NewDivineFountainEvent(),
		NewDuplicatorEvent(),
		NewWindingHallsEvent(),
	}
}
