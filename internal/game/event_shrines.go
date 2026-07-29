package game

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The shrines every act's pool draws from (data/events.md). They are not tied
// to a floor or a boss: the same Purifier stands in the Exordium and the
// Beyond. Shrines a single act introduces live with that act instead —
// event_city_shrines.go for the City's, event_beyond.go for the Secret Portal.
//
// Match and Keep! is a shrine too, kept in event_match_and_keep.go for the
// board it has to run.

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
