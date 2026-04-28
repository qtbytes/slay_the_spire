package main

import (
	"fmt"
	"os"

	"golang.org/x/term"

	"github.com/qtbytes/slay_the_spire/core"
)

const keyEndTurn = 'e'
const keyQuit = 'q'
const keyMap = 'm'
const keyDeck = 'd'
const keyDrawPile = 'p'
const keyDiscardPile = 'i'
const keyExhaustPile = 'x'
const keyEsc = 27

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

// handleGlobalKey processes non-numeric shortcut keys that should work while
// waiting for menu input. It returns true if the key was handled.
func (g *Game) handleGlobalKey(key byte) bool {
	switch {
	case key == keyMap && g.actMap != nil:
		g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)
		return true
	case key == keyDeck:
		g.printDeckView()
		return true
	case key == keyDrawPile:
		g.printPileView("Draw Pile", g.player.DrawPile, core.HasRelic(g.player.Relics, "Frozen Eye"))
		return true
	case key == keyDiscardPile:
		g.printPileView("Discard Pile", g.player.DiscardPile, true)
		return true
	case key == keyExhaustPile:
		g.printPileView("Exhaust Pile", g.player.ExhaustPile, true)
		return true
	default:
		return false
	}
}

// Read waits for a numeric choice in [1..limit] and returns its value.
// Supports multi-digit input for menus with more than 9 options.
// For menus with 10+ options, single-digit valid choices (1-9) are accepted
// immediately; entering a second digit is only needed for 10+.
// Global keys are handled inline while waiting:
//   - 'm' shows the act map (if available)
//   - 'd' shows the deck
//   - 'p' shows the draw pile
//   - 'i' shows the discard pile
//   - 'x' shows the exhaust pile
//   - 'q' sets player HP to 0 (quit signal) and returns 1
func (g *Game) Read(limit uint8) uint {
	if len(g.queuedInputs) > 0 {
		choice := g.queuedInputs[0]
		g.queuedInputs = g.queuedInputs[1:]
		if choice >= 1 && choice <= uint(limit) {
			return choice
		}
		fmt.Fprintf(os.Stderr, "(queued choice %d out of range 1–%d)\n", choice, limit)
		return 1
	}

	for {
		key := g.ReadKey()
		switch {
		case g.handleGlobalKey(key):
			continue
		case key == keyQuit:
			g.player.HP = 0
			return 1 // sentinel; callers must check g.player.HP
		case key < '0' || key > '9':
			fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
			continue
		}

		choice := uint(key - '0')
		if choice == 0 {
			fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
			continue
		}

		if choice <= uint(limit) && (limit < 10 || choice < 10) {
			return choice
		}

		if limit >= 10 {
			for {
				next := g.ReadKey()
				switch {
				case g.handleGlobalKey(next):
					continue
				case next == keyQuit:
					g.player.HP = 0
					return 1
				case next >= '0' && next <= '9':
					candidate := choice*10 + uint(next-'0')
					if candidate <= uint(limit) {
						return candidate
					}
					return choice
				default:
					return choice
				}
			}
		}

		fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
	}
}
