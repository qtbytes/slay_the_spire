package game

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

func TestPrintDeckView_CollapsesDuplicates(t *testing.T) {
	g, _ := newTestGame(t) // starting Ironclad deck: 5 Strike, 4 Defend, 1 Bash

	out := captureStdout(t, g.printDeckView)

	for _, want := range []string{
		"Deck — 10 cards",
		"sorted by gain order",
		"Strike",
		"×5",
		"Defend",
		"×4",
		"Bash",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("deck view %q missing %q", out, want)
		}
	}

	// A single-copy card carries no count marker on its line.
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "Bash") && strings.Contains(line, "×") {
			t.Fatalf("Bash (one copy) should have no count marker: %q", line)
		}
	}
}

// The starting deck is listed in the order it was dealt until something asks for
// another order.
func TestPrintDeckView_GainOrderKeepsTheDeckAsItStands(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Anger"))

	out := captureStdout(t, g.printDeckView)

	if got := deckRowOrder(out); !slices.Equal(got, []string{"Strike", "Defend", "Bash", "Anger"}) {
		t.Fatalf("expected the deck in the order it was picked up, got %v", got)
	}
}

func TestPrintDeckView_SortsByTypeUnderHeadersThatCountCopies(t *testing.T) {
	g, catalog := newTestGame(t)                                                   // 5 Strike, 4 Defend, 1 Bash
	g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Inflame")) // a Power
	g.player.Deck = append(g.player.Deck, core.MakeWound())                        // a Status
	g.deckSort = deckSortType

	out := captureStdout(t, g.printDeckView)

	// Headers count cards, not rows: the four Defends are one row and four cards.
	for _, want := range []string{"── Attack (6) ──", "── Skill (4) ──", "── Power (1) ──", "── Status (1) ──"} {
		if !strings.Contains(out, want) {
			t.Fatalf("deck view %q missing header %q", out, want)
		}
	}
	if !headersInOrder(out, "Attack", "Skill", "Power", "Status") {
		t.Fatalf("expected Attack, Skill, Power then Status, got:\n%s", out)
	}
	if got := deckRowOrder(out); !slices.Equal(got, []string{"Strike", "Bash", "Defend", "Inflame", "Wound"}) {
		t.Fatalf("expected each type's rows by cost then name, got %v", got)
	}
}

func TestPrintDeckView_SortsByRarityRichestFirst(t *testing.T) {
	g, catalog := newTestGame(t)
	for _, name := range []string{"Offering" /* Rare */, "Inflame" /* Uncommon */, "Anger" /* Common */} {
		g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, name))
	}
	g.deckSort = deckSortRarity

	out := captureStdout(t, g.printDeckView)

	if !headersInOrder(out, "Rare", "Uncommon", "Common", "Basic") {
		t.Fatalf("expected the richest rarity first, got:\n%s", out)
	}
	if !strings.Contains(out, "── Basic (10) ──") {
		t.Fatalf("expected the starting ten under Basic, got:\n%s", out)
	}
}

// A curve reads cheapest first, and the two costs that are not numbers — X, and
// the unplayable ones — sort past the numbers rather than under them.
func TestPrintDeckView_SortsByCostWithTheNonNumbersLast(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Whirlwind"), // X
		core.MakeParasite(),                       // unplayable
		mustIroncladCard(t, catalog, "Bash"),      // 2
		mustIroncladCard(t, catalog, "Strike"),    // 1
		mustIroncladCard(t, catalog, "Flex"),      // 0
	}
	g.deckSort = deckSortCost

	out := captureStdout(t, g.printDeckView)

	if got := deckRowOrder(out); !slices.Equal(got, []string{"Flex", "Strike", "Bash", "Whirlwind", "Parasite"}) {
		t.Fatalf("expected 0, 1, 2, X then unplayable, got %v", got)
	}
}

func TestPrintDeckView_SortsByName(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Clothesline"),
		mustIroncladCard(t, catalog, "Anger"),
		mustIroncladCard(t, catalog, "Bash"),
	}
	g.deckSort = deckSortName

	out := captureStdout(t, g.printDeckView)

	if got := deckRowOrder(out); !slices.Equal(got, []string{"Anger", "Bash", "Clothesline"}) {
		t.Fatalf("expected alphabetical order, got %v", got)
	}
}

// An upgraded copy is its own row: it is a different card to read, and the
// upgrade marker is part of the name it sorts under.
func TestPrintDeckView_UpgradedCopiesKeepTheirOwnRow(t *testing.T) {
	g, catalog := newTestGame(t)
	upgraded := mustIroncladCard(t, catalog, "Anger")
	upgraded.Upgrade()
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Anger"), upgraded}

	out := captureStdout(t, g.printDeckView)

	if got := deckRowOrder(out); !slices.Equal(got, []string{"Anger", "Anger+"}) {
		t.Fatalf("expected the upgraded copy on its own row, got %v", got)
	}
}

// Colour rule: painting the names changes nothing about the rows but their
// colour, and the columns are still measured on the plain text.
func TestPrintDeckView_PaintedRowsMatchThePlainOnes(t *testing.T) {
	g, catalog := newTestGame(t)
	for _, name := range []string{"Offering", "Inflame", "Anger"} {
		g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, name))
	}

	plain := captureStdout(t, g.printDeckView)

	core.EnableColor(true)
	defer core.EnableColor(false)
	painted := captureStdout(t, g.printDeckView)

	if !strings.Contains(painted, "\x1b[") {
		t.Fatal("expected the deck view to paint something with colour on")
	}
	if stripped := regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(painted, ""); stripped != plain {
		t.Fatalf("painted deck view differs from the plain one:\n%q\n%q", stripped, plain)
	}
}

// The open view answers the sort keys and closes on anything else.
func TestShowDeckView_SortKeysRedrawAndAnythingElseCloses(t *testing.T) {
	g, _ := newTestGame(t)
	g.testNoInput = false // so the queued keys are what answer
	g.queuedKeys = []byte{keyDeckSortType, keyDeckSortName, keyEsc}

	out := captureStdout(t, g.showDeckView)

	if got := strings.Count(out, "── Deck ──"); got != 3 {
		t.Fatalf("expected the view drawn once per key that re-sorted it, drawn %d times", got)
	}
	if !headersInOrder(out, "sorted by gain order", "sorted by type", "sorted by name") {
		t.Fatalf("expected each key to re-sort the view, got:\n%s", out)
	}
	if g.deckSort != deckSortName {
		t.Fatalf("expected the last sort to stick, got %v", g.deckSort)
	}
	if len(g.queuedKeys) != 0 {
		t.Fatal("expected Esc to close the view")
	}
}

// deckRowOrder is the card names of a rendered deck view, top to bottom.
func deckRowOrder(out string) []string {
	row := regexp.MustCompile(`^  \[[0-9XU]\] (\S+(?: \S+)*?)(?:\s+×\d+)?\s{2,}`)
	names := []string{}
	for _, line := range strings.Split(out, "\n") {
		if m := row.FindStringSubmatch(line); m != nil {
			names = append(names, m[1])
		}
	}
	return names
}

// headersInOrder reports whether each marker appears after the one before it.
func headersInOrder(out string, markers ...string) bool {
	at := 0
	for _, m := range markers {
		i := strings.Index(out[at:], m)
		if i < 0 {
			return false
		}
		at += i + len(m)
	}
	return true
}
