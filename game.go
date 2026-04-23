package main

import (
	"fmt"
	"os"

	"golang.org/x/term"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

// the floor you meet boss
const FIRST_STAGE = 15
const SECOND_STAGE = 30
const THIRD_STAGE = 45
const FINAL_STAGE = 50

const keyEndTurn = 'e'
const keyQuit = 'q'

type Game struct {
	// you have climbed to which floor
	floor uint8
	// you can choose from 4 roles
	role *core.Role
	foes []*en.Enemy
	// whether successfully meet the first boss (start event depends on it)
	successd bool
	// seeded rng shared across all game systems (card rewards, enemies, events, etc.)
	rng *core.Rng

	// per-combat card state
	drawPile    []*core.Card
	hand        []*core.Card
	discardPile []*core.Card
	exhaustPile []*core.Card
	energy      int
	maxEnergy   int
}

// ReadKey puts stdin into raw mode, reads exactly one byte, restores the terminal,
// and returns the byte. Uppercase letters are normalised to lowercase.
func (g *Game) ReadKey() byte {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "term.MakeRaw: %v\n", err)
		os.Exit(1)
	}
	defer term.Restore(fd, old)

	b := make([]byte, 1)
	if _, err := os.Stdin.Read(b); err != nil {
		fmt.Fprintf(os.Stderr, "stdin read: %v\n", err)
		os.Exit(1)
	}
	// normalise uppercase → lowercase so callers only check one case
	if b[0] >= 'A' && b[0] <= 'Z' {
		b[0] += 'a' - 'A'
	}
	return b[0]
}

// Read waits for a single keypress that is a digit in ['1'..'limit']
// and returns its numeric value. Any other key produces an inline prompt.
func (g *Game) Read(limit uint8) uint {
	for {
		key := g.ReadKey()
		if key >= '1' && key <= '0'+limit {
			return uint(key - '0')
		}
		fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
	}
}

// initCombat copies the deck into a freshly shuffled draw pile and
// resets all per-fight card state. Call once at the start of each combat.
func (g *Game) initCombat() {
	g.drawPile = make([]*core.Card, len(g.role.Deck))
	copy(g.drawPile, g.role.Deck)
	core.Shuffle(g.rng, g.drawPile)
	g.hand = nil
	g.discardPile = nil
	g.exhaustPile = nil
}

// drawCards draws up to n cards from the draw pile into the hand.
// When the draw pile is empty it reshuffles the discard pile into it first.
func (g *Game) drawCards(n int) {
	for range n {
		if len(g.drawPile) == 0 {
			if len(g.discardPile) == 0 {
				return // truly out of cards
			}
			g.drawPile = g.discardPile
			g.discardPile = nil
			core.Shuffle(g.rng, g.drawPile)
			fmt.Println("(Reshuffled discard pile into draw pile.)")
		}
		top := len(g.drawPile) - 1
		g.hand = append(g.hand, g.drawPile[top])
		g.drawPile = g.drawPile[:top]
	}
}

// printCombatState renders the enemies (with intents), then the hand.
// Cards that cost more than the current energy are marked with '!'.
func (g *Game) printCombatState() {
	fmt.Printf("\n═══ %v │ Energy %d/%d │ Draw %d │ Discard %d ═══\n",
		g.role, g.energy, g.maxEnergy, len(g.drawPile), len(g.discardPile))

	fmt.Println()
	for i, e := range g.foes {
		fmt.Printf("  Enemy %d: %v — %v\n", i+1, e, e.Intent(g.role))
	}

	fmt.Println()
	for i, c := range g.hand {
		name, cost, desc := c.Name, c.Cost, c.Desc
		if c.Upgraded {
			name += "+"
			cost = c.CostPlus
			desc = c.DescPlus
		}
		affordable := " "
		if cost > g.energy {
			affordable = "!"
		}
		fmt.Printf("  %s%d. [%d] %-20s %s\n", affordable, i+1, cost, name, desc)
	}

	fmt.Printf("\n  [1-%d] play card   [E] end turn\n", len(g.hand))
}

// chooseTarget asks the player to pick one of the living enemies and
// returns a pointer to its embedded Role. Skipped when only one enemy remains.
func (g *Game) chooseTarget() *core.Role {
	if len(g.foes) == 1 {
		return &g.foes[0].Role
	}
	fmt.Println("  Choose target:")
	for i, e := range g.foes {
		fmt.Printf("    %d. %v\n", i+1, e)
	}
	n := g.Read(uint8(len(g.foes)))
	return &g.foes[n-1].Role
}

// playCard plays the card at handIdx: deducts energy, resolves targeting,
// runs the card effect, then moves the card to the discard or exhaust pile.
func (g *Game) playCard(handIdx int) {
	card := g.hand[handIdx]
	// remove from hand
	g.hand = append(g.hand[:handIdx], g.hand[handIdx+1:]...)

	cost := card.Cost
	if card.Upgraded {
		cost = card.CostPlus
	}
	g.energy -= cost

	if card.Type == core.TypeAttack {
		if !card.AOE && !card.Random {
			target := g.chooseTarget()
			card.Effect(g.role, target, card.Upgraded)
		} else if card.AOE {
			for _, enemy := range g.foes {
				card.Effect(g.role, &enemy.Role, card.Upgraded)
			}
		} else {
			target := g.rng.Intn(len(g.foes))
			card.Effect(g.role, &g.foes[target].Role, card.Upgraded)
		}
	} else {
		card.Effect(g.role, nil, card.Upgraded)
	}

	fmt.Printf("  Played %v.\n", card.Name)

	if card.Exhaust {
		g.exhaustPile = append(g.exhaustPile, card)
		fmt.Printf("  (%v exhausted.)\n", card.Name)
	} else {
		g.discardPile = append(g.discardPile, card)
	}
}

// endPlayerTurn discards the remaining hand (Ethereal cards are exhausted instead)
// and decrements all status-effect durations by one.
func (g *Game) endPlayerTurn() {
	for _, c := range g.hand {
		if c.Ethereal {
			g.exhaustPile = append(g.exhaustPile, c)
		} else {
			g.discardPile = append(g.discardPile, c)
		}
	}
	g.hand = nil

	// tick status durations
	if g.role.WeakCount > 0 {
		g.role.WeakCount--
	}
	if g.role.VulnerableCount > 0 {
		g.role.VulnerableCount--
	}
	if g.role.FrailCount > 0 {
		g.role.FrailCount--
	}
}

// HandleUserTurn runs the player's full turn:
//  1. Reset block and refill energy.
//  2. Draw up to 5 cards.
//  3. Loop: render state, wait for a keypress, play a card or end the turn.
//  4. On end-turn: discard hand, tick statuses.
func (g *Game) HandleUserTurn() {
	g.role.Block = 0 // player block does not persist between rounds
	g.energy = g.maxEnergy
	g.drawCards(5)

	for {
		g.printCombatState()

		key := g.ReadKey()
		switch {

		case key == keyEndTurn:
			g.endPlayerTurn()
			return
		case key == keyQuit:
			g.role.HP = 0
			return
		case key >= '1' && key <= '9':
			idx := int(key - '1')
			if idx >= len(g.hand) {
				fmt.Println("  No card at that position.")
				continue
			}
			card := g.hand[idx]
			cost := card.Cost
			if card.Upgraded {
				cost = card.CostPlus
			}
			if cost > g.energy {
				fmt.Printf("  Need %d energy, have %d.\n", cost, g.energy)
				continue
			}
			g.playCard(idx)
		}
	}
}

func (g *Game) select_role() {
	fmt.Println("Select a role:\n  1. Ironclad  2. Silent  3. Defect  4. Watcher")
	roleID := g.Read(4)
	g.role.New(roleID)
	fmt.Printf("You selected %v\n", g.role)
}

// https://slay-the-spire.fandom.com/wiki/Neow
func (g *Game) start_event() {
	fmt.Println("Select a start option:")
	var startEvent []Event
	if !g.successd {
		startEvent = append(startEvent, Event{Buff: AddMaxHP{id: g.role.ID}})
		startEvent = append(startEvent, Event{Buff: NeowsBlessing{}})
	}
	for i, event := range startEvent {
		fmt.Printf("  %d. %v\n", i+1, event)
	}
	option := g.Read(uint8(len(startEvent))) - 1
	startEvent[option].Apply(g.role)
}

func (g *Game) End() bool {
	return g.role.HP <= 0 || len(g.foes) == 0
}

func (g *Game) climb() {
	cultist := en.NewCultist(g.rng)
	g.foes = []*en.Enemy{cultist}
	g.initCombat()

	for !g.End() {
		// Player turn
		g.HandleUserTurn()
		if g.End() {
			break
		}

		// Enemy turn: remove the dead first, then let survivors act
		var alive []*en.Enemy
		for _, e := range g.foes {
			if e.HP > 0 {
				alive = append(alive, e)
			}
		}
		g.foes = alive

		for _, e := range g.foes {
			e.TakeTurn(g.role, g.rng)
		}
	}

	if g.role.HP <= 0 {
		fmt.Println("You died.")
	} else {
		fmt.Println("All enemies defeated!")
	}
}
