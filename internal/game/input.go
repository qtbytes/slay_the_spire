package game

import (
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

const keyEndTurn = 'e'
const keyQuit = 'q'
const keyMap = 'm'
const keyDeck = 'd'
const keyDrawPile = 'p'
const keyDiscardPile = 'i'
const keyExhaustPile = 'x'
const keyPotion = 'v'

// keyRelics is 'l' ("list") rather than the obvious 'r', which quick-restart
// already owns at every prompt.
const keyRelics = 'l'
const keyRestart = 'r'
const keyEsc = 27

// Backspace arrives as either byte depending on the terminal; both clear a
// half-typed choice, as Esc does.
const keyBackspace = 8
const keyDelete = 127

// restartSignal is panicked by quickRestart and recovered at the top-level run
// driver (see runWithRestart), which then reloads the last checkpoint. Panic is
// used deliberately: a quick restart must unwind an arbitrarily deep call stack
// (mid-combat, mid-reward, inside a nested event) and the in-memory game is
// discarded wholesale in favour of the on-disk save, so partial state left
// behind by the unwind is irrelevant.
type restartSignal struct{}

// quickRestart abandons the current in-memory run and reloads the last
// checkpoint. It is bound to 'r' at every prompt: a restart during combat
// re-fights from the room start, while a restart during the reward screen
// re-opens the rewards (the reward phase has its own checkpoint), so a misplayed
// card or a misclicked reward can be taken back. It is a no-op before the first
// checkpoint exists and in headless test games.
func (g *Game) quickRestart() {
	if g == nil || g.testNoInput {
		return
	}
	if !HasSave() {
		fmt.Println("  Nothing to restart to yet.")
		return
	}
	panic(restartSignal{})
}

// ReadKey puts stdin into raw mode, reads exactly one byte, restores the terminal,
// and returns the byte. Uppercase letters are normalised to lowercase.
func (g *Game) ReadKey() byte {
	if g != nil && len(g.queuedKeys) > 0 {
		b := g.queuedKeys[0]
		g.queuedKeys = g.queuedKeys[1:]
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		return b
	}
	if g != nil && g.testNoInput {
		return keyQuit
	}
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

// readLine reads one line from r and returns it without the trailing newline,
// or "" at end of input. It is the only typed-text input in the game — every
// other prompt is a single keypress — and exists for the seed.
//
// Bytes are read one at a time rather than through a bufio.Reader on purpose:
// a buffered reader would happily pull the keypresses that follow the newline
// out of stdin, where the raw single-byte ReadKey below can no longer see them.
// The terminal is in cooked mode here (ReadKey restores it after each raw read),
// so echo and backspace are the terminal's job, not ours.
func readLine(r io.Reader) string {
	var line []byte
	b := make([]byte, 1)
	for {
		n, err := r.Read(b)
		if n > 0 {
			if b[0] == '\n' {
				break
			}
			line = append(line, b[0])
		}
		if err != nil {
			break
		}
	}
	return strings.TrimSuffix(string(line), "\r")
}

// quitAndSave exits the game, preserving the last autosave so the run can be
// resumed on the next launch. The autosave is always written at the room
// boundary immediately preceding the current prompt, so no new write is needed
// here — resuming re-enters that room. Mirrors Slay the Spire's quit-to-resume.
func (g *Game) quitAndSave() {
	if HasSave() {
		fmt.Println("\nSaving. Your run will resume from the current room next time.")
	} else {
		fmt.Println("\nQuitting.")
	}
	os.Exit(0)
}

// handleGlobalKey processes non-numeric shortcut keys that should work while
// waiting for menu input. It returns true if the key was handled.
func (g *Game) handleGlobalKey(key byte) bool {
	switch {
	case key == keyRestart:
		g.quickRestart()
		return true
	case key == keyMap && g.actMap != nil:
		g.showOverlay("Map", func() {
			g.printMapView()
		})
		return true
	case key == keyDeck:
		g.showDeckView()
		return true
	case key == keyDrawPile:
		g.showOverlay("Draw Pile", func() {
			g.printPileView("Draw Pile", g.player.DrawPile, core.HasRelic(g.player.Relics, "Frozen Eye"))
		})
		return true
	case key == keyDiscardPile:
		g.showOverlay("Discard Pile", func() {
			g.printPileView("Discard Pile", g.player.DiscardPile, true)
		})
		return true
	case key == keyExhaustPile:
		g.showOverlay("Exhaust Pile", func() {
			g.printPileView("Exhaust Pile", g.player.ExhaustPile, true)
		})
		return true
	case key == keyRelics && g.player != nil:
		g.showOverlay("Relics", g.printRelicView)
		return true
	case key == keyPotion && !g.inCombat:
		// In combat the turn loop handles potions itself (full menu); this path
		// serves every prompt outside a fight — the map, the shop, the reward
		// screen — where only out-of-combat potions apply.
		g.useOutOfCombatPotion()
		return true
	default:
		return false
	}
}

// Read waits for a numeric choice in [1..limit] and returns its value.
// For menus with 10+ options, input is unambiguous:
//   - choices that cannot start a valid multi-digit option are accepted immediately
//   - otherwise, press Enter to confirm the current number, or continue typing digits
//   - a digit still waiting to be extended is echoed back, and Esc clears it
//
// Global keys are handled inline while waiting:
//   - 'm' shows the act map (if available)
//   - 'd' shows the deck
//   - 'p' shows the draw pile
//   - 'i' shows the discard pile
//   - 'x' shows the exhaust pile
//   - 'q' sets player HP to 0 (quit signal) and returns 1
func (g *Game) Read(limit uint8) uint { return g.read(limit, false) }

// ReadCancellable is Read with Esc wired to the prompt's own way out: it returns
// 0, which the caller reads as "chose nothing".
//
// Only for prompts that already have that row. Esc is a shortcut to a choice
// that is on the screen, never a way out of one that is not — an Armaments has
// to upgrade something, and pressing Esc at it must go on asking.
func (g *Game) ReadCancellable(limit uint8) uint { return g.read(limit, true) }

// ReadCardSlot reads one row of a card menu of ten rows or fewer: '1'–'9', and
// '0' for the tenth — the numbering the combat hand uses, so a card is one
// keypress wherever it is offered. Nothing here waits for a second digit: ten
// rows are ten keys, and a leading '1' can no longer be the start of "10".
//
// Returns the 1-based row, or 0 when a cancellable prompt is escaped. A longer
// menu is not its business and goes to Read, two-digit wait and all.
func (g *Game) ReadCardSlot(rows int, cancellable bool) uint {
	if rows <= 0 || rows > 10 {
		return g.read(uint8(rows), cancellable)
	}
	if len(g.queuedInputs) > 0 {
		choice := g.queuedInputs[0]
		g.queuedInputs = g.queuedInputs[1:]
		if choice >= 1 && choice <= uint(rows) {
			return choice
		}
		fmt.Fprintf(os.Stderr, "(queued choice %d out of range 1–%d)\n", choice, rows)
		return 1
	}
	if g.testNoInput {
		return keyQuit
	}

	for {
		key := g.ReadKey()
		switch {
		case g.handleGlobalKey(key):
			continue
		case key == keyQuit:
			g.quitAndSave()
		case cancellable && key == keyEsc:
			return 0
		case key >= '0' && key <= '9':
			slot := uint(key - '0')
			if slot == 0 {
				slot = 10
			}
			if slot <= uint(rows) {
				return slot
			}
		}
		fmt.Fprintln(os.Stderr, "(press "+cardSlotKeyHint(rows)+")")
	}
}

// cardSlotKeyHint names the keys a card menu answers to, for the nudge after a
// key it does not.
func cardSlotKeyHint(rows int) string {
	switch {
	case rows == 1:
		return "1"
	case rows < 10:
		return fmt.Sprintf("1–%d", rows)
	default:
		return "1–9 or 0"
	}
}

func (g *Game) read(limit uint8, cancellable bool) uint {
	if len(g.queuedInputs) > 0 {
		choice := g.queuedInputs[0]
		g.queuedInputs = g.queuedInputs[1:]
		if choice >= 1 && choice <= uint(limit) {
			return choice
		}
		fmt.Fprintf(os.Stderr, "(queued choice %d out of range 1–%d)\n", choice, limit)
		return 1
	}

	if g.testNoInput {
		return keyQuit
	}

	maxTens := uint(limit) / 10
	canExtend := func(choice uint) bool {
		return choice >= 1 && choice <= maxTens
	}

	for {
		key := g.ReadKey()
		switch {
		case g.handleGlobalKey(key):
			continue
		case key == keyQuit:
			g.quitAndSave()
		case cancellable && key == keyEsc:
			return 0
		case key < '0' || key > '9':
			fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
			continue
		}

		choice := uint(key - '0')
		if choice == 0 || choice > uint(limit) {
			fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
			continue
		}

		if limit < 10 || !canExtend(choice) {
			return choice
		}

		if v, ok := g.resolveMultiDigit(choice, limit); ok {
			return v
		}
		// Invalid extension: fall through so the outer loop re-reads the choice.
	}
}

// readSingleDigit waits for one digit in [1..limit] and returns it, never
// waiting for a second.
//
// It exists for menus opened from inside another prompt — the potion list,
// reached with 'v'. Those must consume exactly one keypress: the prompt they
// interrupt may itself be mid-way through a two-digit choice (the shop runs to
// well past ten rows), and a shared multi-digit read would let the potion's
// digit be swallowed into the shop's pending number.
//
// limit must be 9 or less, which every such menu is.
func (g *Game) readSingleDigit(limit uint8) uint { return g.readDigit(limit, false) }

// readSingleDigitCancellable is readSingleDigit with Esc wired to the prompt's
// own way out, returning 0. Same rule as ReadCancellable: only for a prompt that
// has that row already.
func (g *Game) readSingleDigitCancellable(limit uint8) uint { return g.readDigit(limit, true) }

func (g *Game) readDigit(limit uint8, cancellable bool) uint {
	if len(g.queuedInputs) > 0 {
		choice := g.queuedInputs[0]
		g.queuedInputs = g.queuedInputs[1:]
		if choice >= 1 && choice <= uint(limit) {
			return choice
		}
		fmt.Fprintf(os.Stderr, "(queued choice %d out of range 1–%d)\n", choice, limit)
		return 1
	}

	if g.testNoInput {
		return keyQuit
	}

	for {
		key := g.ReadKey()
		switch {
		case g.handleGlobalKey(key):
			continue
		case key == keyQuit:
			g.quitAndSave()
		case cancellable && key == keyEsc:
			return 0
		case key < '0' || key > '9':
			fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
			continue
		}

		if choice := uint(key - '0'); choice >= 1 && choice <= uint(limit) {
			return choice
		}
		fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
	}
}

// pendingDigitPrompt is the line a half-typed choice waits behind. Raw mode
// echoes nothing, so at a twelve-option menu a '1' used to produce no output
// whatsoever — indistinguishable from a keypress the game had missed, and the
// natural answer to that is to press it again, which quietly chooses option 11.
// The digit is shown back, along with every way out of the wait.
func pendingDigitPrompt(choice uint, limit uint8) string {
	low := choice * 10
	high := low + 9
	if high > uint(limit) {
		high = uint(limit)
	}
	span := fmt.Sprintf("%d–%d", low, high)
	if low == high {
		span = fmt.Sprintf("%d", low)
	}
	return fmt.Sprintf("  Typed %d_ — Enter chooses %d, a second digit chooses %s, Esc clears.",
		choice, choice, span)
}

// resolveMultiDigit completes a possibly two-digit choice that begins with the
// tens digit `choice`, given `limit` options. Enter (or an overlay key) confirms
// the current single-digit choice; another digit extends it; Esc or Backspace
// abandons it. It returns (value, true) on a confirmed selection, or (0, false)
// when the choice is cleared or the typed extension is out of range, so the
// caller can re-prompt from the first digit. It is shared by Read and the combat
// hand selector so both wait identically.
//
// The pending digit is re-announced on every pass, so it survives an overlay
// (the map, the deck) opened mid-choice and answers a stray key with the state
// the prompt is actually in.
func (g *Game) resolveMultiDigit(choice uint, limit uint8) (uint, bool) {
	for {
		fmt.Println(pendingDigitPrompt(choice, limit))
		next := g.ReadKey()
		switch {
		case g.handleGlobalKey(next):
			continue
		case next == keyQuit:
			g.quitAndSave()
			return 0, false
		case next == '\r' || next == '\n':
			return choice, true
		case next == keyEsc || next == keyBackspace || next == keyDelete:
			fmt.Printf("  Cleared. Press 1–%d.\n", limit)
			return 0, false
		case next >= '0' && next <= '9':
			candidate := choice*10 + uint(next-'0')
			if candidate >= 1 && candidate <= uint(limit) {
				return candidate, true
			}
			fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
			return 0, false
		}
	}
}

// readHandSelection resolves which hand card a digit key selects: '1'–'9' are
// the first nine and '0' is the tenth, the way the digits sit on the keyboard.
// The hand cannot hold more than maxHandSize, which is what lets one key reach
// every card — a full hand used to need '1' then '0' for its last one, with the
// wait that a leading '1' might still become "10". Returns the 0-based hand
// index, or ok=false to re-prompt.
func (g *Game) readHandSelection(digit byte) (int, bool) {
	slot := int(digit - '0')
	if slot == 0 {
		slot = maxHandSize
	}
	if slot < 1 || slot > len(g.player.Hand) {
		fmt.Println("  No card at that position.")
		return 0, false
	}
	return slot - 1, true
}
