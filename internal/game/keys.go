package game

import (
	"fmt"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
)

// The three keys and the door they open.
//
// The Spire's climb ends at the Beyond's boss. What lies past it is not another
// act but a locked way, and the Ruby, the Emerald and the Sapphire are what
// open it: hold all three and the run goes on into the Ending, hold fewer and it
// stops there, won as far as a run can be won without them.
//
// The keys are run state rather than relics: nothing in combat reads them, they
// cannot be lost, sold or swapped, and the only thing that ever asks after them
// is the door on floor 51.

// spireKeys is which of the three the run has found. The zero value — no keys —
// is what a save written before they existed comes back as, which is correct:
// no such run was ever offered one.
type spireKeys struct {
	Ruby     bool
	Emerald  bool
	Sapphire bool
}

// all reports whether the run holds every key the door asks for.
func (k spireKeys) all() bool { return k.Ruby && k.Emerald && k.Sapphire }

// held names the keys the run carries, in the order the door names them.
func (k spireKeys) held() []string {
	names := make([]string, 0, 3)
	for _, key := range []struct {
		have bool
		name string
	}{{k.Ruby, "Ruby"}, {k.Emerald, "Emerald"}, {k.Sapphire, "Sapphire"}} {
		if key.have {
			names = append(names, "the "+key.name)
		}
	}
	return names
}

// String is the keys as the run would list them: "Ruby, Sapphire", or nothing
// at all while the run has none.
func (k spireKeys) String() string {
	names := make([]string, 0, 3)
	for _, held := range k.held() {
		names = append(names, strings.TrimPrefix(held, "the "))
	}
	return strings.Join(names, ", ")
}

// joinWords lists names as a sentence would: "the Ruby and the Sapphire".
func joinWords(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	default:
		return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
	}
}

// runSpireGate is floor 51: the room past the Beyond's boss, where the way on is
// barred by something the climb has no name for. It returns whether the run
// continues — true opens the Ending on floor 52, false ends the run at the
// Victory? screen, whose question mark is the whole point. The Spire has been
// climbed and its keeper put down; what is behind the door is another matter.
//
// Nothing is decided here, so nothing is checkpointed: the gate asks no
// question, it only reports what the run has already earned.
func (g *Game) runSpireGate() bool {
	g.floor = uint8(actmap.FirstFloor(g.act) + actmap.ActFloors + 1)
	fmt.Printf("\n  ── Floor %d ──\n", g.floor)
	fmt.Println("  The path past the boss ends at a door, and something you have no name for is waiting at it.")

	if g.keys.all() {
		fmt.Println("  The Ruby, the Emerald and the Sapphire turn together, and the way opens.")
		return true
	}

	if held := g.keys.held(); len(held) == 0 {
		fmt.Println("  It asks for three keys. You are carrying none of them.")
	} else {
		fmt.Printf("  It asks for three keys. You are carrying %s, and no more.\n", joinWords(held))
	}
	fmt.Println("\n  Victory?")
	fmt.Printf("  You climbed the Spire and put down what waited at the top, on floor %d, and the door is still shut.\n", g.floor)
	return false
}
