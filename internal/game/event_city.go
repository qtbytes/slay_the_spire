package game

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The City's own events (data/act2.md). The shrines it shares with the Exordium
// live in event.go; these are the ones only Act 2 offers.

// isBasicStrikeOrDefend reports whether a card is one of the starting Strikes or
// Defends — what Ancient Writing sharpens or sweeps away.
func isBasicStrikeOrDefend(c *core.Card) bool {
	return c != nil && c.Rarity == core.RarityBasic && (c.Name == "Strike" || c.Name == "Defend")
}

// UpgradeBasicStrikesAndDefends upgrades every Strike and Defend in the deck.
type UpgradeBasicStrikesAndDefends struct{}

func (UpgradeBasicStrikesAndDefends) String() string {
	return "Upgrade all your Strikes and Defends."
}

func (UpgradeBasicStrikesAndDefends) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	upgraded := 0
	for _, c := range g.player.Deck {
		if !isBasicStrikeOrDefend(c) || c.Upgraded {
			continue
		}
		c.Upgrade()
		upgraded++
	}
	fmt.Printf("  The writing sharpens %d card(s).\n", upgraded)
}

// RemoveBasicStrikesAndDefends strips every Strike and Defend from the deck.
type RemoveBasicStrikesAndDefends struct{}

func (RemoveBasicStrikesAndDefends) String() string {
	return "Remove all your Strikes and Defends."
}

func (RemoveBasicStrikesAndDefends) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	kept := make([]*core.Card, 0, len(g.player.Deck))
	removed := 0
	for _, c := range g.player.Deck {
		if isBasicStrikeOrDefend(c) {
			removed++
			continue
		}
		kept = append(kept, c)
	}
	g.player.Deck = kept
	fmt.Printf("  The writing erases %d card(s) from your deck.\n", removed)
}

// TradeRelic swaps one relic for another — the Forgotten Altar's offer.
type TradeRelic struct {
	give string
	take core.Relic
}

func (t TradeRelic) String() string {
	return fmt.Sprintf("Lose %s. Obtain %s.", t.give, t.take.Name)
}

func (t TradeRelic) Apply(g *Game) {
	if g == nil || g.player == nil || !core.HasRelic(g.player.Relics, t.give) {
		return
	}
	g.player.Relics = core.RemoveRelic(g.player.Relics, t.give)
	fmt.Printf("  You place %s on the altar.\n", t.give)
	g.obtainRelic(t.take)
}

// hasRelicPrereq gates a choice on holding a particular relic.
func hasRelicPrereq(name string) EventPrereq {
	return func(g *Game) bool {
		return g != nil && g.player != nil && core.HasRelic(g.player.Relics, name)
	}
}

// bloodyIdol is the Forgotten Altar's reward, whichever way it is fed.
var bloodyIdol = core.Relic{Name: "Bloody Idol", Desc: "Whenever you gain Gold, heal 5 HP."}

// NewAncientWritingEvent — Back to Basics. Sharpen the basics, or be rid of them.
func NewAncientWritingEvent() EventDef {
	return EventDef{
		Name:    "Ancient Writing",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:   "Elegance",
				Actions: []EventAction{UpgradeBasicStrikesAndDefends{}},
			},
			{
				Label:   "Simplicity",
				Actions: []EventAction{RemoveBasicStrikesAndDefends{}},
			},
		},
	}
}

// NewForgottenAltarEvent — feed the altar an idol, your blood, or your respect.
func NewForgottenAltarEvent() EventDef {
	return EventDef{
		Name:    "Forgotten Altar",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Offer the Golden Idol",
				Description: "The altar drinks gold as happily as blood.",
				Prereq:      hasRelicPrereq("Golden Idol"),
				Actions:     []EventAction{TradeRelic{give: "Golden Idol", take: bloodyIdol}},
			},
			{
				Label:   "Sacrifice",
				Actions: []EventAction{LoseMaxHP{percent: 25}, GainSpecificRelic{relic: bloodyIdol}},
			},
			{
				Label:       "Desecrate",
				Description: "Smash the altar and take the consequences.",
				Actions:     []EventAction{AddCurse{name: "Decay"}},
			},
		},
	}
}

// NewLibraryEvent — read one of many books, or sleep among them.
func NewLibraryEvent() EventDef {
	return EventDef{
		Name:    "The Library",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:   "Read",
				Actions: []EventAction{DraftCardReward{count: 20, prompt: "  Choose a book to take with you:"}},
			},
			{
				Label:   "Sleep",
				Actions: []EventAction{Heal{percent: 33}},
			},
		},
	}
}
