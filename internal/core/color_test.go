package core

import (
	"regexp"
	"strings"
	"testing"
)

// ansiPattern matches what Paint wraps text in, for the tests that check colour
// changed nothing but the colour.
var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

// Colour is off unless something turns it on, so nothing that captures output
// has to know it exists.
func TestPaint_IsANoOpUntilColourIsEnabled(t *testing.T) {
	if ColorEnabled() {
		t.Fatal("expected colour to be off by default")
	}
	if got := Paint(ColorRed, "Ruby"); got != "Ruby" {
		t.Fatalf("expected plain text while colour is off, got %q", got)
	}

	EnableColor(true)
	defer EnableColor(false)

	got := Paint(ColorRed, "Ruby")
	if got == "Ruby" {
		t.Fatal("expected the text to be painted once colour is on")
	}
	// Whatever the escapes are, the text has to survive them intact: every
	// screen that looks for a word by name is looking through them.
	if !strings.Contains(got, "Ruby") {
		t.Fatalf("expected the text to survive painting, got %q", got)
	}
	if !strings.HasSuffix(got, "\x1b[0m") {
		t.Fatalf("expected the colour to be closed again, got %q", got)
	}
}

// Five types, five colours: a hand that paints two of them the same is not
// saying what each card is.
func TestCardTypeColor_TellsEveryTypeApart(t *testing.T) {
	seen := map[Color]CardType{}
	for _, ct := range []CardType{TypeAttack, TypeSkill, TypePower, TypeStatus, TypeCurse} {
		color := ct.Color()
		if color == ColorNone {
			t.Errorf("%s has no colour of its own", ct)
			continue
		}
		if other, dup := seen[color]; dup {
			t.Errorf("%s and %s are painted the same", other, ct)
			continue
		}
		seen[color] = ct
	}
}

// HP is painted only once it is worth painting: plain while a body is holding
// up, yellow from half down, red from a quarter — and the same reading whoever
// is carrying it.
func TestHPColor_PaintsFromHalfDown(t *testing.T) {
	for _, tc := range []struct {
		hp, max uint
		want    Color
	}{
		{80, 80, ColorNone},
		{41, 80, ColorNone},
		{40, 80, ColorYellow}, // half
		{21, 80, ColorYellow},
		{20, 80, ColorRed}, // a quarter
		{1, 80, ColorRed},
		{0, 80, ColorRed},
		{0, 0, ColorNone}, // nothing to read
	} {
		if got := HPColor(tc.hp, tc.max); got != tc.want {
			t.Errorf("HPColor(%d, %d) = %q, want %q", tc.hp, tc.max, got, tc.want)
		}
	}
}

// The vitals line paints the readings and leaves the labels alone, so the line
// still reads as itself with the colour stripped back out.
func TestVitals_PaintsTheReadingAndNotTheLabels(t *testing.T) {
	c := Combatant{Name: "Ironclad", HP: 12, MAX_HP: 80, Block: 9, Strength: 2, Dexterity: -1}
	plain := c.Vitals()

	EnableColor(true)
	defer EnableColor(false)
	painted := c.Vitals()

	if painted == plain {
		t.Fatal("expected the vitals to be painted once colour is on")
	}
	if got := ansiPattern.ReplaceAllString(painted, ""); got != plain {
		t.Fatalf("colour changed the line: %q -> %q", plain, got)
	}
	// The name and its label are not a reading and are not painted.
	if !strings.HasPrefix(painted, "Ironclad HP: \x1b[") {
		t.Fatalf("expected the name and label plain and the HP painted, got %q", painted)
	}
	// A stat bent downwards reads as a debuff, upwards as a buff.
	if !strings.Contains(painted, "\x1b["+string(BuffColor)+"mStr 2") {
		t.Fatalf("expected Strength painted as a buff, got %q", painted)
	}
	if !strings.Contains(painted, "\x1b["+string(DebuffColor)+"mDex -1") {
		t.Fatalf("expected negative Dexterity painted as a debuff, got %q", painted)
	}
}

// Nothing to paint, or no colour to paint it: both hand the string straight
// back, so a caller never has to check before asking.
func TestPaint_LeavesNothingToPaintAlone(t *testing.T) {
	EnableColor(true)
	defer EnableColor(false)

	if got := Paint(ColorNone, "plain"); got != "plain" {
		t.Fatalf("expected no colour to leave the text alone, got %q", got)
	}
	if got := Paint(ColorRed, ""); got != "" {
		t.Fatalf("expected an empty string to stay empty, got %q", got)
	}
}
