package game

import "fmt"

// Alternate-screen control sequences. Entering switches the terminal to a
// secondary buffer (as pagers like less do); leaving restores the primary buffer
// — including its scrollback — exactly as it was.
const (
	altScreenEnter = "\x1b[?1049h\x1b[H" // enable alt buffer + home the cursor
	altScreenLeave = "\x1b[?1049l"       // disable alt buffer, restoring the prior screen
)

// showOverlay renders a transient view (the deck, a pile, the map) on the
// terminal's alternate screen buffer, waits for a keypress, then switches back.
// Because the terminal restores the previous screen verbatim, a shortcut view no
// longer buries the active prompt or leaves a dump in the scrollback — the player
// returns to exactly where they were.
//
// For headless test games it renders the body inline (no escape codes, no key
// wait), so tests that call the underlying view functions are unaffected.
func (g *Game) showOverlay(title string, body func()) {
	if g == nil || g.testNoInput {
		body()
		return
	}
	fmt.Print(altScreenEnter)
	// Always return to the primary screen, even if the wait unwinds (e.g. the
	// player presses 'r' to quick-restart while the overlay is open).
	defer fmt.Print(altScreenLeave)

	if title != "" {
		fmt.Printf("  ── %s ──\n\n", title)
	}
	body()
	fmt.Print("\n  ── press any key to return ──")
	g.ReadKey()
}
