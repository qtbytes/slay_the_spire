package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// withPotion gives the player a potion that is usable on the map.
func withPotion(g *Game) {
	g.player.Potions = []core.Potion{{Name: "Fruit Juice", Desc: "Raise your Max HP by 5."}}
}

// The path prompt lists rooms and nothing else. 'v' still works, it is just not
// advertised — the same as [M] map and [D] deck.
func TestChooseNextRoom_DoesNotAdvertiseThePotionKey(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct1(core.NewRng(1))
	withPotion(g)
	if !g.hasOutOfCombatPotion() {
		t.Fatal("precondition: the potion should be usable on the map")
	}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.chooseNextRoom(0, g.actMap.StartingCols()) })

	if strings.Contains(out, "use a potion") {
		t.Fatalf("expected no potion hint in the path prompt, got:\n%s", out)
	}
	if !strings.Contains(out, "Choose your path to Floor 1:") {
		t.Fatalf("expected the path prompt itself, got:\n%s", out)
	}
}

// Same for the step into the boss.
func TestChooseBossRoom_DoesNotAdvertiseThePotionKey(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct1(core.NewRng(1))
	withPotion(g)
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.chooseBossRoom() })

	if strings.Contains(out, "use a potion") {
		t.Fatalf("expected no potion hint at the boss prompt, got:\n%s", out)
	}
}

// The key still opens the potion menu from a map prompt.
func TestPotionKey_StillWorksOutOfCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.inCombat = false
	withPotion(g)
	g.queuedInputs = []uint{2} // Cancel

	var handled bool
	out := captureStdout(t, func() { handled = g.handleGlobalKey(keyPotion) })

	if !handled {
		t.Fatal("expected 'v' to remain a global shortcut out of combat")
	}
	if !strings.Contains(out, "Use a potion:") {
		t.Fatalf("expected the potion menu to open, got:\n%s", out)
	}
}

// readSingleDigit takes exactly one keypress, whatever the surrounding prompt
// is doing — a menu reached mid-way through a two-digit choice must not leave a
// digit behind for that choice to swallow.
func TestReadSingleDigit_ConsumesExactlyOneDigit(t *testing.T) {
	g, _ := newTestGame(t)
	g.testNoInput = false
	// Two keys queued: the menu must take the first and leave the second.
	g.queuedKeys = []byte{'2', '7'}

	if got := g.readSingleDigit(4); got != 2 {
		t.Fatalf("expected the first digit, got %d", got)
	}
	if len(g.queuedKeys) != 1 || g.queuedKeys[0] != '7' {
		t.Fatalf("expected the second key to be left untouched, got %q", g.queuedKeys)
	}
}

// The contrast that matters: given the same two keys, Read on a big menu takes
// both as one two-digit choice, while readSingleDigit takes only the first.
// That is exactly why the potion menu cannot share Read — the shop's prompt is
// big enough to extend, and would eat the potion's digit.
func TestReadSingleDigit_TakesOneKeyWhereReadWouldTakeTwo(t *testing.T) {
	big, _ := newTestGame(t)
	big.testNoInput = false
	big.queuedKeys = []byte{'1', '2'}
	if got := big.Read(12); got != 12 {
		t.Fatalf("expected Read on a 12-option menu to build 12 from both keys, got %d", got)
	}
	if len(big.queuedKeys) != 0 {
		t.Fatalf("expected Read to consume both keys, %q left", big.queuedKeys)
	}

	small, _ := newTestGame(t)
	small.testNoInput = false
	small.queuedKeys = []byte{'1', '2'}
	if got := small.readSingleDigit(9); got != 1 {
		t.Fatalf("expected readSingleDigit to take only the first key, got %d", got)
	}
	if len(small.queuedKeys) != 1 || small.queuedKeys[0] != '2' {
		t.Fatalf("expected the second key to survive for the outer prompt, got %q", small.queuedKeys)
	}
}
