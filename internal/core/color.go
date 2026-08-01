package core

import "strings"

// Colour, for the screens where a glyph carries more meaning than a glyph can:
// the map's grid of single letters, and the three keys named after stones.
//
// Two rules hold everywhere it is used.
//
// It is never the only channel. Every colour sits on top of something already
// readable — the map's letters stay letters, the keys stay named — so a run
// piped to a file, read on a monochrome terminal, or played by someone who
// cannot tell red from green loses nothing but the colour.
//
// It is added last, after any width is measured. Painting a string makes it
// longer without making it wider, so anything that pads by len() or "%-*s" must
// see the plain text: pad first, paint what goes in the slot. The map counts its
// three-column cells before painting the glyph inside one, which is why
// MapNode.Icon stays plain and paintedIcon is a separate thing.

// Color is an ANSI SGR parameter — the 16 basic colours and nothing beyond
// them, so the palette renders the same over ssh, in tmux, and in the terminals
// that never learned 256.
type Color string

const (
	ColorNone          Color = ""
	ColorRed           Color = "31"
	ColorGreen         Color = "32"
	ColorYellow        Color = "33"
	ColorBlue          Color = "34"
	ColorMagenta       Color = "35"
	ColorCyan          Color = "36"
	ColorBrightRed     Color = "91"
	ColorBrightGreen   Color = "92"
	ColorBrightYellow  Color = "93"
	ColorBrightBlue    Color = "94"
	ColorBrightMagenta Color = "95"
	ColorBrightCyan    Color = "96"
)

// colorEnabled is off until something asks for colour. Only the game's entry
// point does, and only for a real terminal, so every other caller — a test
// capturing stdout through a pipe, a run piped into a file — gets plain text
// without having to know this exists.
var colorEnabled bool

// EnableColor turns colour on or off for everything that renders.
func EnableColor(on bool) { colorEnabled = on }

// ColorEnabled reports whether painted text will actually be painted.
func ColorEnabled() bool { return colorEnabled }

// Paint wraps s in a colour, or hands it back untouched when colour is off or
// there is nothing to paint.
func Paint(c Color, s string) string {
	if !colorEnabled || c == ColorNone || s == "" {
		return s
	}
	return "\x1b[" + string(c) + "m" + s + "\x1b[0m"
}

// PadTo lays painted text into a column, the way "%-*s" would lay the plain text
// into it. The width is measured against plain because that is what will be
// seen: painting adds bytes that take up no columns, and "%-*s" counts the bytes
// it is handed. Every padded column that shows a painted name goes through here.
func PadTo(painted, plain string, width int) string {
	if pad := width - len(plain); pad > 0 {
		return painted + strings.Repeat(" ", pad)
	}
	return painted
}

// ── Rarity ────────────────────────────────────────────────────────────────────
//
// Blue for uncommon and gold for rare, the two the eye is looking for on a
// reward screen or a shelf. Common and Basic are left unpainted for the reason
// the map leaves Monster rooms alone: they are most of what a deck, a shelf and
// a relic list are made of, and a colour nearly everything wears says nothing.
//
// Rarity is shown where rarities are being compared — the menus, the shelf, the
// inventory. The prose that follows a choice already named the thing.

// Color is the rarity's colour, for painting a card's name.
func (r Rarity) Color() Color {
	switch r {
	case RarityUncommon:
		return ColorBrightBlue
	case RarityRare:
		return ColorBrightYellow
	}
	return ColorNone
}

// Color is the potion tier's colour. The three tiers are the card rarities'
// three, and they are shown side by side on the merchant's shelf, so they are
// the same three colours.
func (r PotionRarity) Color() Color {
	switch r {
	case PotionUncommon:
		return ColorBrightBlue
	case PotionRare:
		return ColorBrightYellow
	}
	return ColorNone
}

// ── Card type ─────────────────────────────────────────────────────────────────

// Color is what a card does, in the colours the rest of the fight already uses
// for those things: an Attack is the red damage is, a Skill the cyan Block is —
// Defend being the Skill every hand holds — and a Power the green a buff is,
// since a Power is a buff that lasts the fight.
//
// Statuses and Curses are the one family, cards working against you rather than
// for you, in the magenta an enemy's debuff intent wears. The Curse is the
// brighter of the two because it is the one that stays in the deck.
//
// This is what a hand is painted by, where the only question is what each card
// can do this turn. A shelf and a deck list are painted by rarity instead — that
// is what is being read there.
func (t CardType) Color() Color {
	switch t {
	case TypeAttack:
		return ColorRed
	case TypeSkill:
		return ColorBrightCyan
	case TypePower:
		return ColorGreen
	case TypeStatus:
		return ColorMagenta
	case TypeCurse:
		return ColorBrightMagenta
	}
	return ColorNone
}

// ── Vitals ────────────────────────────────────────────────────────────────────

// What a fight is read off: Block in the shield's own colour, and a buff green
// against a debuff red wherever either is listed — the status line, the powers
// under it, and both sides of the fight.
const (
	BlockColor  = ColorBrightCyan
	BuffColor   = ColorGreen
	DebuffColor = ColorRed
)

// HPColor paints HP only once it is worth painting: plain while a body is
// holding up, yellow from half down, red from a quarter.
//
// Both sides of the fight follow the one rule. The colour says "this one is
// nearly out", which is the same fact whoever is carrying it — whether that is
// bad news or the reason to swing again is for the reader to know.
func HPColor(hp, max uint) Color {
	switch {
	case max == 0:
		return ColorNone
	case hp*4 <= max:
		return ColorRed
	case hp*2 <= max:
		return ColorYellow
	}
	return ColorNone
}

// StatColor paints a stat modifier by which way it points: Strength up is a
// buff, Strength down is a debuff, and the number carries its own sign.
func StatColor(amount int) Color {
	if amount < 0 {
		return DebuffColor
	}
	return BuffColor
}
