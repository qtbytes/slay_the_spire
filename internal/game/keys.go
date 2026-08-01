package game

import (
	"fmt"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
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

// The three are named after stones, so they are shown as the stones they are
// named after. The name still says which key it is — the colour is only what
// makes three keys tell themselves apart at a glance on a busy screen.
const (
	rubyColor     = core.ColorRed
	emeraldColor  = core.ColorGreen
	sapphireColor = core.ColorBrightBlue
)

// keyColor is a key's own colour, for painting a name or a whole row of one.
func keyColor(name string) core.Color {
	switch name {
	case "Ruby":
		return rubyColor
	case "Emerald":
		return emeraldColor
	case "Sapphire":
		return sapphireColor
	}
	return core.ColorNone
}

// keyName is a key's name in its own colour, for the lines that mention one.
func keyName(name string) string { return core.Paint(keyColor(name), name) }

// printKeyRow shows all three keys and which of them the run is carrying.
//
// All three, not only the ones held: a run cannot see what it is missing from a
// list of what it has, and the door on floor 51 asks for the set. It is printed
// under the map because the map is where the route is planned and the keys are
// what a route is planned around — the K on it is one of them, and the rest site
// and the chest that hold the other two are on it as well.
//
// The tick and the cross say which is which; the colour only agrees with them.
func (g *Game) printKeyRow() {
	cells := make([]string, 0, 3)
	for _, key := range []struct {
		name string
		held bool
	}{
		{"Ruby", g.keys.Ruby},
		{"Emerald", g.keys.Emerald},
		{"Sapphire", g.keys.Sapphire},
	} {
		if key.held {
			cells = append(cells, core.Paint(keyColor(key.name), "✓ "+key.name))
			continue
		}
		cells = append(cells, core.Paint(core.UnavailableColor, "✗ "+key.name))
	}
	fmt.Printf("  Keys: %s\n", strings.Join(cells, " │ "))
}

// printMapView is the act map as the player is shown it: the grid, its legend,
// and the keys the run is carrying underneath. Every place that draws the map
// goes through here, so the two are never shown apart.
func (g *Game) printMapView() {
	if g == nil || g.actMap == nil {
		return
	}
	g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)
	g.printKeyRow()
}

// names lists the keys the run carries, painted, in the order the door names
// them.
func (k spireKeys) names() []string {
	names := make([]string, 0, 3)
	for _, key := range []struct {
		have bool
		name string
	}{{k.Ruby, "Ruby"}, {k.Emerald, "Emerald"}, {k.Sapphire, "Sapphire"}} {
		if key.have {
			names = append(names, keyName(key.name))
		}
	}
	return names
}

// held is the same list, as a sentence refers to them: "the Ruby".
func (k spireKeys) held() []string {
	names := k.names()
	for i, name := range names {
		names[i] = "the " + name
	}
	return names
}

// String is the keys as the run would list them: "Ruby, Sapphire", or nothing
// at all while the run has none.
func (k spireKeys) String() string { return strings.Join(k.names(), ", ") }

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
		fmt.Printf("  The %s, the %s and the %s turn together, and the way opens.\n",
			keyName("Ruby"), keyName("Emerald"), keyName("Sapphire"))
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

// ── The burning elite ─────────────────────────────────────────────────────────

// The elite that guards the Emerald Key does not guard it for nothing. As the
// fight opens the Spire hands the encounter one of four gifts, rolled here and
// landing on every enemy in it — a burning trio of Sentries burns together.
//
// Each figure scales with the act, so the Beyond's burning elite is a harder
// proposition than the Exordium's, which is the point: the key is worth what it
// costs to take.
const (
	burningEliteStrength    = iota // act+1 Strength
	burningEliteMaxHP              // a quarter more HP
	burningEliteMetallicize        // act*2+2 Metallicize
	burningEliteRegenerate         // act*2+1 Regenerate
	burningEliteBuffs              // how many there are to roll between
)

// applyBurningEliteBuff arms the fight if the room the player walked into is the
// burning one. Rolled as the fight opens, like the encounter itself, and before
// a Preserved Insect takes its quarter off — the Insect answers whatever the
// elite turned out to be, rather than deciding what it was.
func (g *Game) applyBurningEliteBuff() {
	if g == nil || g.currentRoomNode == nil || !g.currentRoomNode.Burning || len(g.foes) == 0 {
		return
	}
	fmt.Printf("  This one is burning: it carries the %s Key.\n", keyName("Emerald"))
	g.giveBurningEliteBuff(g.rng.Intn(burningEliteBuffs))
}

// giveBurningEliteBuff hands the encounter one named gift. Split from the roll so
// each of the four can be asked for directly.
func (g *Game) giveBurningEliteBuff(buff int) {
	act := max(g.act, 1)
	switch buff {
	case burningEliteStrength:
		strength := act + 1
		for _, foe := range g.foes {
			foe.ApplyBuff(&foe.Combatant, core.BuffStrength, strength)
		}
		fmt.Printf("  The fire has made it stronger. (Strength +%d)\n", strength)
	case burningEliteMaxHP:
		for _, foe := range g.foes {
			extra := foe.MAX_HP / 4
			foe.MAX_HP += extra
			foe.HP += extra
		}
		fmt.Println("  The fire has made it larger. (Max HP +25%)")
	case burningEliteMetallicize:
		block := act*2 + 2
		for _, foe := range g.foes {
			foe.AddPower(core.PowerMetallicize, block)
		}
		fmt.Printf("  The fire has plated it. (Metallicize %d)\n", block)
	case burningEliteRegenerate:
		regen := act*2 + 1
		for _, foe := range g.foes {
			foe.AddPower(core.PowerRegenerate, regen)
		}
		fmt.Printf("  The fire knits it back together. (Regenerate %d)\n", regen)
	}
}
