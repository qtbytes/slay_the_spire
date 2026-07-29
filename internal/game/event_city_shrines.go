package game

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Shrines the City offers and the Exordium does not (data/act2.md). Match and
// Keep is listed by both acts, so it lives with the shared shrines instead.

// ─── Designer In-Spire ───────────────────────────────────────────────────────

// NewDesignerInSpireEvent — pay the designer to reshape the deck, or take a
// swing at them. Only shows with enough gold to afford the cheapest service.
//
// Each service does exactly one thing for a fixed price; the designer does not
// pick between two at random.
func NewDesignerInSpireEvent() EventDef {
	return EventDef{
		Name:    "Designer In-Spire",
		CanShow: minGold(75),
		Choices: []EventChoice{
			{
				Label:  "Adjustments",
				Prereq: minGold(40),
				Actions: []EventAction{
					LoseGold{amount: 40},
					UpgradeChosenDeckCard{},
				},
			},
			{
				Label:  "Clean Up",
				Prereq: minGold(60),
				Actions: []EventAction{
					LoseGold{amount: 60},
					RemoveChosenDeckCard{},
				},
			},
			{
				Label:  "Full Service",
				Prereq: minGold(90),
				Actions: []EventAction{
					LoseGold{amount: 90},
					RemoveChosenDeckCard{},
					UpgradeRandomDeckCards{count: 1},
				},
			},
			{
				Label:       "Punch",
				Description: "Take a swing at them.",
				Actions:     []EventAction{LoseHP{amount: 3}},
			},
		},
	}
}

// ─── Knowing Skull ───────────────────────────────────────────────────────────

// knowingSkullBargain runs the skull's whole conversation. Each answer costs HP
// and every answer given raises the price of the next by 1, so the event is a
// loop rather than a single choice — you keep asking until you leave or cannot
// afford to stay. Leaving always costs a flat 6.
type knowingSkullBargain struct{}

func (knowingSkullBargain) String() string {
	return "Trade HP for answers. Each answer costs 6 HP, rising by 1 every time; leaving costs 6."
}

func (knowingSkullBargain) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	cost := uint(6)
	for {
		fmt.Printf("  The skull grins. (Each answer costs %d HP; leaving costs 6.)\n", cost)
		fmt.Printf("    1. Success?      — Lose %d HP. Obtain a random colorless card.\n", cost)
		fmt.Printf("    2. A Pick Me Up? — Lose %d HP. Obtain a random potion.\n", cost)
		fmt.Printf("    3. Riches?       — Lose %d HP. Gain 90 gold.\n", cost)
		fmt.Println("    4. How do I leave? — Lose 6 HP. The skull falls silent.")

		choice := g.Read(4)
		if choice == 4 {
			LoseHP{amount: 6}.Apply(g)
			return
		}

		LoseHP{amount: cost}.Apply(g)
		if g.player.HP <= 0 {
			return
		}

		switch choice {
		case 1:
			GainRandomColorlessCard{}.Apply(g)
		case 2:
			GainRandomPotions{count: 1}.Apply(g)
		case 3:
			GainGold{amount: 90}.Apply(g)
		}

		// Every answer given makes the next one dearer.
		cost++
	}
}

// GainRandomColorlessCard adds one random uncommon colorless card — the
// skull's answer to "Success?".
type GainRandomColorlessCard struct{}

func (GainRandomColorlessCard) String() string {
	return "Obtain a random colorless card."
}

func (GainRandomColorlessCard) Apply(g *Game) {
	if g == nil || g.catalog == nil || g.rng == nil {
		return
	}
	pool := make([]core.CardData, 0, len(g.catalog.Colorless))
	for _, cd := range g.catalog.Colorless {
		if cd.Rarity == core.RarityUncommon {
			pool = append(pool, cd)
		}
	}
	if len(pool) == 0 {
		return
	}
	data := pool[g.rng.Intn(len(pool))]
	g.AddCardToDeck(core.NewCard(data, core.ResolveCardEffect(data.Name)))
	fmt.Printf("  Added %s to your deck.\n", data.Name)
}

// NewKnowingSkullEvent — only worth approaching with the HP to pay for answers.
func NewKnowingSkullEvent() EventDef {
	return EventDef{
		Name: "Knowing Skull",
		CanShow: func(g *Game) bool {
			return g != nil && g.player != nil && g.player.HP > 12
		},
		Choices: []EventChoice{
			{
				Label:   "Ask",
				Actions: []EventAction{knowingSkullBargain{}},
			},
		},
	}
}

// ─── N'Loth ──────────────────────────────────────────────────────────────────

var nlothsGift = core.Relic{
	Name: "N'loth's Gift",
	Desc: "Triple the chance of finding Rare cards from combat rewards.",
}

// nlothOffer picks two of your relics at random and lets you feed one to
// N'loth for the Gift. The pair is chosen when the offer is made, so you
// cannot shop the whole collection.
type nlothOffer struct{}

func (nlothOffer) String() string {
	return "N'loth eyes two of your relics; give one up for N'loth's Gift."
}

func (nlothOffer) Apply(g *Game) {
	if g == nil || g.player == nil || g.rng == nil || len(g.player.Relics) < 2 {
		return
	}

	// Two distinct relics, drawn at random.
	i := g.rng.Intn(len(g.player.Relics))
	j := g.rng.Intn(len(g.player.Relics) - 1)
	if j >= i {
		j++
	}
	first, second := g.player.Relics[i], g.player.Relics[j]

	fmt.Println("  N'loth gestures at two of your relics.")
	fmt.Printf("    1. Offer %s.\n", first.Name)
	fmt.Printf("    2. Offer %s.\n", second.Name)
	fmt.Println("    3. Leave — Nothing happens.")

	choice := g.Read(3)
	if choice == 3 {
		return
	}

	give := first
	if choice == 2 {
		give = second
	}
	LoseNamedRelic{name: give.Name}.Apply(g)
	GainSpecificRelic{relic: nlothsGift}.Apply(g)
}

// NewNlothEvent — needs two relics to have anything to bargain with.
func NewNlothEvent() EventDef {
	return EventDef{
		Name: "N'loth",
		CanShow: func(g *Game) bool {
			return g != nil && g.player != nil && len(g.player.Relics) >= 2
		},
		Choices: []EventChoice{
			{
				Label:   "Approach",
				Actions: []EventAction{nlothOffer{}},
			},
		},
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
