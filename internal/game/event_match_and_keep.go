package game

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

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
			g.AddCardToDeck(core.NewCard(board[first], core.ResolveCardEffect(board[first].Name)))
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
