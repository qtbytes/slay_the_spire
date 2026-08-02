package game

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The shrines every act's pool draws from (data/events.md). They are not tied
// to a floor or a boss: the same Purifier stands in the Exordium and the
// Beyond. Shrines a single act introduces live with that act instead —
// event_city.go for the City's, event_beyond.go for the Secret Portal.

type GainRandomFaceRelic struct{}

func (r GainRandomFaceRelic) String() string {
	return "Obtain a random face relic."
}

func (r GainRandomFaceRelic) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	g.grantRelic(g.randomFaceRelic())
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
	if idx < 0 || idx >= len(g.player.Potions) {
		return
	}
	given := g.player.Potions[idx]
	if g.RemovePotionAt(idx) {
		fmt.Printf("  You give away the %s.\n", given.Name)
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
	g.grantRelic(relic)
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

// meetingCardOffer is what the stranger will take. The event names two of the
// three conditions itself — "the chosen card will not be Basic or a Curse" —
// and the third is the deck's own: a bottled card is held in it by the bottle,
// and an unremovable one says so on its face.
func meetingCardOffer(c *core.Card) bool {
	if c == nil || c.Rarity == core.RarityBasic || c.Type == core.TypeCurse {
		return false
	}
	return !c.Unremovable && !c.Bottled
}

// RemoveChosenMeetingCard is the card half of We Meet Again's price: a card the
// player picks, not one the game picks for them. It used to take a card at
// random, which is a different bargain — the whole of the choice was whether to
// pay in cards at all, and what it cost was up to the dice.
type RemoveChosenMeetingCard struct{}

func (r RemoveChosenMeetingCard) String() string {
	return "Lose a chosen card from your deck."
}

func (r RemoveChosenMeetingCard) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	idx := g.chooseDeckCardWhere("  Choose a card to give away:", "", meetingCardOffer, false)
	if idx < 0 {
		return
	}
	g.removeDeckCardAt(idx)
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
				Prereq:      hasUpgradeableCard,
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

// LabPotionShelf is the Lab's find: the potions are laid out as a reward screen
// rather than poured into the belt. Each is taken or left, and a belt with no
// room is a reason to leave one on the shelf rather than a prompt to throw
// something away to make room for it.
//
// They are rolled ignoring the rarity tiers, which global_statistics.md names
// the Lab as one of the exceptions for.
type LabPotionShelf struct{ count int }

func (p LabPotionShelf) String() string {
	return fmt.Sprintf("Obtain %d random potions.", p.count)
}

func (p LabPotionShelf) Apply(g *Game) {
	if g == nil || p.count <= 0 {
		return
	}
	offers := make([]core.Potion, 0, p.count)
	for range p.count {
		potion := g.rollUniformPotion()
		if potion.Name == "" {
			break
		}
		offers = append(offers, potion)
	}
	g.presentPotionRewards("  The Lab's shelves hold:", offers)
}

func NewLabEvent() EventDef {
	return EventDef{
		Name:    "Lab",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Find Some Potions!",
				Description: "Obtain 3 random potions. Any of them can be left behind.",
				Actions:     []EventAction{LabPotionShelf{count: 3}},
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
				Description: "Lose a chosen card. Obtain a random relic.",
				Actions: []EventAction{
					RemoveChosenMeetingCard{},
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
		fmt.Println("  The flames roar.")
		g.grantRelic(core.Relic{Name: "Spirit Poop", Desc: "It's smelly and gross."})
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

// wheelOfChangeGold is what the wheel's riches are worth in the act it is spun
// in: 100 in the Exordium, 200 in the City, 300 in the Beyond. The same wheel is
// in every act's pool, and the prize keeps pace with the act.
func wheelOfChangeGold(g *Game) int {
	act := 1
	if g != nil && g.act > 0 {
		act = int(g.act)
	}
	return 100 * min(act, 3)
}

// wheelOfChangeSpin applies one random outcome of the wheel.
type wheelOfChangeSpin struct{}

func (wheelOfChangeSpin) String() string { return "Spin the wheel for a random outcome." }

func (wheelOfChangeSpin) Apply(g *Game) {
	if g == nil || g.rng == nil {
		return
	}
	switch g.rng.Intn(6) {
	case 0:
		fmt.Println("  The wheel lands on riches!")
		GainGold{amount: wheelOfChangeGold(g)}.Apply(g)
	case 1:
		fmt.Println("  The wheel lands on treasure!")
		FindRandomRelic{}.Apply(g)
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

// noteExchange is the whole of A Note For Yourself: the card the note is holding
// goes into your deck, and the card you leave in its place is what the note will
// be holding the next time anyone finds it — this run or a run long after it,
// because the note outlives a run (see profile.go). A save that has never met it
// finds Iron Wave.
//
// The exchange used to be a fixed pair of actions, "obtain Iron Wave, remove a
// card": the note gave the same card to every run and kept nothing, which is the
// half of it the event is named for.
type noteExchange struct{}

func (noteExchange) String() string {
	return "Take the card the note is holding, and leave one of yours in its place."
}

// describe names the card, since which card is being offered is the whole of the
// decision. It is the run's own note, so the line cannot be written until there
// is a run to ask — see EventChoice.Describe.
func (noteExchange) describe(g *Game) string {
	return fmt.Sprintf("Obtain %s, then leave a card from your deck with the note.", g.storedNoteCard())
}

// grantedCards shows what the note is holding under the choice, the way every
// other card-granting choice shows what it would add.
func (noteExchange) grantedCards(g *Game) []core.CardData {
	if g == nil || g.catalog == nil {
		return nil
	}
	data, ok := g.catalog.FindCardData(g.storedNoteCard())
	if !ok {
		return nil
	}
	return []core.CardData{data}
}

func (noteExchange) Apply(g *Game) {
	if g == nil || g.player == nil || g.catalog == nil {
		return
	}

	// Taken first, and it counts as a card entering the deck like any other — an
	// egg hatches over it, the Ceramic Fish pays for it.
	if data, ok := g.catalog.FindCardData(g.storedNoteCard()); ok {
		card := core.NewCard(data, core.ResolveCardEffect(data.Name))
		g.addCardToDeck(card, fmt.Sprintf("  Added %s to your deck.", cardMenuName(card)))
	}

	idx := g.chooseDeckCard("  Choose a card to leave with the note:", "", removableDeckCards)
	if idx < 0 || idx >= len(g.player.Deck) {
		// Nothing that may be left behind: the note keeps what it had.
		return
	}
	// The name is what the note holds — an upgrade is not left with it, the card
	// is.
	left := g.player.Deck[idx].Name
	g.removeDeckCardAt(idx)
	g.storeNoteCard(left)
	fmt.Printf("  The note will be holding %s.\n", left)
}

// NewNoteForYourselfEvent (shrine): take the card the note is holding, and leave
// one of yours in its place for the next run to find.
func NewNoteForYourselfEvent() EventDef {
	return EventDef{
		Name:    "A Note For Yourself",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:    "Take and Give",
				Describe: noteExchange{}.describe,
				Actions:  []EventAction{noteExchange{}},
			},
			{
				Label:       "Ignore",
				Description: "Nothing happens.",
			},
		},
	}
}

// Match and Keep is a shrine both acts list (data/act1.md and data/act2.md): a
// memory game over six face-down pairs. You get five attempts; every pair you
// turn up goes into your deck, curse included.

// matchAndKeepAttempts is how many pairs you may try to turn over.
const matchAndKeepAttempts = 5

// matchAndKeepPairs is how many distinct cards are hidden, each as two cards.
const matchAndKeepPairs = 6

// matchAndKeepDeal picks the six cards played for. The spread is fixed by the
// game: the class's signature attack, one card of each rarity, a colorless, and
// a curse to punish a greedy memory.
func (g *Game) matchAndKeepDeal() []core.CardData {
	pool := g.player.Pool
	deal := make([]core.CardData, 0, matchAndKeepPairs)
	seen := map[string]bool{}

	// Each source contributes one card the board does not already hold, so the
	// six pairs are six different cards.
	add := func(candidates []core.CardData) {
		distinct := make([]core.CardData, 0, len(candidates))
		for _, cd := range candidates {
			if !seen[cd.Name] {
				distinct = append(distinct, cd)
			}
		}
		if len(distinct) == 0 {
			return
		}
		cd := core.Pick(g.rng, distinct)
		seen[cd.Name] = true
		deal = append(deal, cd)
	}

	if pool != nil {
		add(pool.Common)
		add(pool.Uncommon)
		add(pool.Rare)
	}
	add(cardsOfRarity(g.catalog.Colorless, core.RarityUncommon))
	add(g.catalog.Curses)
	// One more common rounds the board out to six pairs.
	if pool != nil {
		add(pool.Common)
	}

	return deal
}

// cardsOfRarity filters a catalog group down to one rarity.
func cardsOfRarity(pool []core.CardData, rarity core.Rarity) []core.CardData {
	out := make([]core.CardData, 0, len(pool))
	for _, cd := range pool {
		if cd.Rarity == rarity {
			out = append(out, cd)
		}
	}
	return out
}

// matchAndKeepGame deals the board and runs the five attempts.
type matchAndKeepGame struct{}

func (matchAndKeepGame) String() string {
	return fmt.Sprintf("Play the matching game — %d attempts, and you keep every pair you find.", matchAndKeepAttempts)
}

func (matchAndKeepGame) Apply(g *Game) {
	if g == nil || g.player == nil || g.rng == nil || g.catalog == nil {
		return
	}

	deal := g.matchAndKeepDeal()
	if len(deal) == 0 {
		return
	}

	// Two of each, shuffled into the board.
	board := make([]core.CardData, 0, len(deal)*2)
	for _, cd := range deal {
		board = append(board, cd, cd)
	}
	core.Shuffle(g.rng, board)

	taken := make([]bool, len(board))
	remaining := len(board)

	for attempt := 1; attempt <= matchAndKeepAttempts && remaining > 0; attempt++ {
		fmt.Printf("\n  Attempt %d of %d — %d cards still face down.\n", attempt, matchAndKeepAttempts, remaining)
		printMatchBoard(board, taken)

		first := g.pickFaceDownCard(taken, "  Turn over the first card:")
		if first < 0 {
			return
		}
		fmt.Printf("  You turn over %s.\n", board[first].Name)

		// The second pick must be a different card that is still face down.
		taken[first] = true
		second := g.pickFaceDownCard(taken, "  Turn over the second card:")
		taken[first] = false
		if second < 0 {
			return
		}
		fmt.Printf("  You turn over %s.\n", board[second].Name)

		if board[first].Name != board[second].Name {
			fmt.Println("  No match. They turn back over.")
			continue
		}

		fmt.Printf("  A match! Both copies of %s are yours.\n", board[first].Name)
		taken[first], taken[second] = true, true
		remaining -= 2
		for range 2 {
			// The match above already named them.
			g.addCardToDeck(core.NewCard(board[first], core.ResolveCardEffect(board[first].Name)), "")
		}
	}

	fmt.Println("\n  The remaining cards are swept away.")
}

// pickFaceDownCard prompts for one still-hidden position, listed by number.
// It returns -1 if there is nothing left to pick.
func (g *Game) pickFaceDownCard(taken []bool, prompt string) int {
	options := make([]int, 0, len(taken))
	for i, gone := range taken {
		if !gone {
			options = append(options, i)
		}
	}
	if len(options) == 0 {
		return -1
	}

	fmt.Println(prompt)
	for n, idx := range options {
		fmt.Printf("    %d. Card %d\n", n+1, idx+1)
	}
	return options[g.Read(uint8(len(options)))-1]
}

// printMatchBoard shows which positions are still in play.
func printMatchBoard(board []core.CardData, taken []bool) {
	var row string
	for i := range board {
		if taken[i] {
			row += "  ·"
			continue
		}
		row += fmt.Sprintf(" %2d", i+1)
	}
	fmt.Printf("  Board:%s\n", row)
}

// NewMatchAndKeepEvent (shrine, both acts).
func NewMatchAndKeepEvent() EventDef {
	return EventDef{
		Name:    "Match and Keep!",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:   "Play",
				Actions: []EventAction{matchAndKeepGame{}},
			},
		},
	}
}
