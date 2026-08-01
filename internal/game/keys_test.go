package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The door past the Beyond's boss is floor 51, and it is the run's last floor
// unless all three keys turn in it.
func TestSpireGate_StandsOnFloor51(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3
	g.keys = spireKeys{Ruby: true, Emerald: true, Sapphire: true}

	captureStdout(t, func() { g.runSpireGate() })

	if got := g.floor; got != 51 {
		t.Fatalf("expected the door on floor 51, got %d", got)
	}
}

// Three keys open it, and the run climbs on into the Ending.
func TestSpireGate_ThreeKeysOpenTheEnding(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3
	g.keys = spireKeys{Ruby: true, Emerald: true, Sapphire: true}

	var opened bool
	out := captureStdout(t, func() { opened = g.runSpireGate() })

	if !opened {
		t.Fatalf("expected three keys to open the way, got:\n%s", out)
	}
	if strings.Contains(out, "Victory?") {
		t.Fatalf("expected no Victory? screen with every key in hand, got:\n%s", out)
	}
}

// Anything less and the run stops there — won as far as it goes, which is what
// the question mark is for.
func TestSpireGate_WithoutEveryKeyTheRunEndsAtVictoryQuestionMark(t *testing.T) {
	for _, tc := range []struct {
		name string
		keys spireKeys
		says string
	}{
		{"none", spireKeys{}, "carrying none of them"},
		{"one", spireKeys{Ruby: true}, "carrying the Ruby"},
		{"two", spireKeys{Ruby: true, Sapphire: true}, "carrying the Ruby and the Sapphire"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newTestGame(t)
			g.act = 3
			g.keys = tc.keys

			var opened bool
			out := captureStdout(t, func() { opened = g.runSpireGate() })

			if opened {
				t.Fatalf("expected the door to stay shut, got:\n%s", out)
			}
			if !strings.Contains(out, "Victory?") {
				t.Fatalf("expected the Victory? screen, got:\n%s", out)
			}
			if !strings.Contains(out, tc.says) {
				t.Fatalf("expected the door to name what is missing (%q), got:\n%s", tc.says, out)
			}
		})
	}
}

// The three are shown as the stones they are named after — and the colour is
// only colour: strip it out and every line the door speaks reads exactly as it
// did, which is what a piped run and a monochrome terminal get.
func TestKeys_AreNamedInTheirOwnColour(t *testing.T) {
	keys := spireKeys{Ruby: true, Sapphire: true}
	plainList := keys.String()

	gate := func(t *testing.T) string {
		t.Helper()
		g, _ := newTestGame(t)
		g.act = 3
		g.keys = keys
		return captureStdout(t, func() { g.runSpireGate() })
	}
	plainGate := gate(t)

	core.EnableColor(true)
	defer core.EnableColor(false)

	if paintedList := keys.String(); paintedList == plainList {
		t.Fatal("expected the keys to be painted once colour is on")
	} else if got := stripANSI(paintedList); got != plainList {
		t.Fatalf("colour changed the list: %q -> %q", plainList, got)
	}

	paintedGate := gate(t)
	if paintedGate == plainGate {
		t.Fatal("expected the door to name the keys in colour")
	}
	if got := stripANSI(paintedGate); got != plainGate {
		t.Fatalf("colour changed more than the colour:\n--- plain ---\n%s\n--- painted, stripped ---\n%s", plainGate, got)
	}

	// Each key is its own colour, or the colour says nothing.
	if keyName("Ruby") == keyName("Emerald") || keyName("Emerald") == keyName("Sapphire") {
		t.Fatal("expected the three keys to be painted apart from each other")
	}
}

// The Ending opens on the floor after the door, so the two agree on where the
// run is: 51 is the door, 52 is the first room past it.
func TestSpireGate_TheEndingOpensOnTheFloorAfter(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3
	g.keys = spireKeys{Ruby: true, Emerald: true, Sapphire: true}

	captureStdout(t, func() { g.runSpireGate() })

	if got := actmap.FirstFloor(g.act + 1); got != int(g.floor)+1 {
		t.Fatalf("expected the Ending to open on floor %d, got %d", g.floor+1, got)
	}
}

// ── Showing them ──────────────────────────────────────────────────────────────

// The map shows all three keys and which are held. All three, because a run
// cannot see what it is missing from a list of what it has — and under the map,
// because the map is where the route to the burning elite is planned.
func TestPrintMapView_ShowsEveryKeyAndWhichAreHeld(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct(core.NewRng(9), 1)
	g.mapVisited = map[[2]int]bool{}
	g.mapNextCols = g.actMap.StartingCols()
	g.keys = spireKeys{Ruby: true, Sapphire: true}

	out := captureStdout(t, func() { g.printMapView() })

	if !strings.Contains(out, "Keys: ✓ Ruby │ ✗ Emerald │ ✓ Sapphire") {
		t.Fatalf("expected every key named with its mark, got:\n%s", out)
	}
	// Under the map, not instead of it.
	if !strings.Contains(out, "Boss:") {
		t.Fatalf("expected the map itself to still be drawn, got:\n%s", out)
	}
	if keys, boss := strings.Index(out, "Keys:"), strings.Index(out, "Boss:"); keys < boss {
		t.Fatalf("expected the keys under the map, got:\n%s", out)
	}
}

// A run carrying none says so three times over, which is how the door's price is
// learned before floor 51 asks for it.
func TestPrintKeyRow_NamesTheOnesNotYetFound(t *testing.T) {
	g, _ := newTestGame(t)

	out := captureStdout(t, func() { g.printKeyRow() })

	for _, want := range []string{"✗ Ruby", "✗ Emerald", "✗ Sapphire"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q on an empty ring, got:\n%s", want, out)
		}
	}
	if strings.Contains(out, "✓") {
		t.Fatalf("expected nothing ticked, got:\n%s", out)
	}
}

// The marks say which is which and the colour only agrees with them: strip it
// and the row reads exactly as it did.
func TestPrintKeyRow_ColourChangesNothingButTheColour(t *testing.T) {
	g, _ := newTestGame(t)
	g.keys = spireKeys{Emerald: true}

	plain := captureStdout(t, func() { g.printKeyRow() })

	core.EnableColor(true)
	defer core.EnableColor(false)
	painted := captureStdout(t, func() { g.printKeyRow() })

	if painted == plain {
		t.Fatal("expected the row to be painted once colour is on")
	}
	if got := stripANSI(painted); got != plain {
		t.Fatalf("colour changed the row: %q -> %q", plain, got)
	}
	// Held and missing are told apart by colour as well as by mark.
	if !strings.Contains(painted, "\x1b["+string(keyColor("Emerald"))+"m✓ Emerald") {
		t.Fatalf("expected the held key in its own colour, got %q", painted)
	}
	if !strings.Contains(painted, "\x1b["+string(core.UnavailableColor)+"m✗ Ruby") {
		t.Fatalf("expected the missing keys dimmed, got %q", painted)
	}
}

// ── Where the three come from ─────────────────────────────────────────────────

// The Ruby Key is recalled at a campfire, and the campfire is spent on it: no
// heal, no upgrade. That is the price of the first of the three.
func TestRubyKey_RecallSpendsTheRestSite(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.queuedInputs = []uint{3} // Rest, Smith, Recall

	out := captureStdout(t, func() { g.runRestSite() })

	if !g.keys.Ruby {
		t.Fatalf("expected Recall to hand over the Ruby Key, got:\n%s", out)
	}
	if got := g.player.HP; got != 20 {
		t.Fatalf("expected the recall to cost the rest, HP moved to %d", got)
	}
}

// And it is offered only while the run lacks it — a second campfire has nothing
// left to show.
func TestRubyKey_RecallIsGoneOnceTaken(t *testing.T) {
	g, _ := newTestGame(t)
	g.keys.Ruby = true
	g.queuedInputs = []uint{3} // Rest, Smith, Leave

	out := captureStdout(t, func() { g.runRestSite() })

	if strings.Contains(out, "Recall") {
		t.Fatalf("expected no second Ruby Key on offer, got:\n%s", out)
	}
	if !strings.Contains(out, "You leave the rest site.") {
		t.Fatalf("expected Leave back on row 3, got:\n%s", out)
	}
}

// The Sapphire Key lies in a chest beside the relic, and taking it costs the
// relic — but not the gold, which was already in hand.
func TestSapphireKey_CostsTheChestRelicAndNotTheGold(t *testing.T) {
	g, _ := newTestGame(t)
	beforeRelics := len(g.player.Relics)
	beforeGold := g.player.Gold
	g.queuedInputs = []uint{1, 2} // open the chest, take the key over the relic

	out := captureStdout(t, func() { g.runTreasure() })

	if !g.keys.Sapphire {
		t.Fatalf("expected the chest to give up the Sapphire Key, got:\n%s", out)
	}
	if got := len(g.player.Relics); got != beforeRelics {
		t.Fatalf("expected the key to cost the relic, relics went %d -> %d", beforeRelics, got)
	}
	if g.player.Gold < beforeGold {
		t.Fatalf("expected the chest's gold to stay: %d -> %d", beforeGold, g.player.Gold)
	}
	// The relic is offered the way every other menu offers one: its name and
	// what it does. A trade cannot be weighed against a name on its own.
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "1. Take ") && !strings.Contains(line, " — ") {
			t.Fatalf("expected the relic's description beside its name, got %q", line)
		}
	}
}

// Only the bottom-most relic in a chest is linked to the key. A chest the
// Matryoshka split open holds two, and the second is no part of the trade: the
// key costs one relic, not the chest.
func TestSapphireKey_CostsOneRelicOfAChestTheDollDoubled(t *testing.T) {
	g, _ := newTestGame(t)
	giveCombatRelic(t, g, "Matryoshka")
	held := len(g.player.Relics)
	// Open the chest, take the key over the bottom-most relic, then take what the
	// doll left; the spare inputs answer any pickup prompt the relic brings.
	g.queuedInputs = []uint{1, 2, 1, 1, 1}

	out := captureStdout(t, func() { g.runTreasure() })

	if !strings.Contains(out, "Matryoshka splits open") {
		t.Fatalf("expected the doll to open with the chest, got:\n%s", out)
	}
	if !g.keys.Sapphire {
		t.Fatalf("expected the chest to give up the Sapphire Key, got:\n%s", out)
	}
	if got := len(g.player.Relics); got != held+1 {
		t.Fatalf("expected the key to cost one relic of the two, relics went %d -> %d:\n%s", held, got, out)
	}
	if cur, _, _ := g.player.RelicCounter("Matryoshka"); cur != 1 {
		t.Fatalf("expected the chest to spend one of the doll's two charges, %d left", cur)
	}
}

// Choosing the relic over the key is the decision, and it is only asked once.
// The chest used to ask again underneath the trade — "The chest holds: 1. Toxic
// Egg  2. Leave" — so every chest opened before the key was found cost two
// answers to the same question.
func TestSapphireKey_TakingTheRelicOverTheKeyGrantsItOutright(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Relics)
	// Open the chest and take the relic; the spare answers a pickup prompt.
	g.queuedInputs = []uint{1, 1, 1}

	out := captureStdout(t, func() { g.runTreasure() })

	if g.keys.Sapphire {
		t.Fatalf("expected the key to stay where it lay, got:\n%s", out)
	}
	if got := len(g.player.Relics); got != before+1 {
		t.Fatalf("expected the chosen relic in hand, relics went %d -> %d:\n%s", before, got, out)
	}
	if strings.Contains(out, "The chest holds") {
		t.Fatalf("expected no second prompt for a relic already chosen, got:\n%s", out)
	}
}

// The Emerald Key comes off the burning elite, handed over with the rest of its
// rewards — which is also what a quick restart into the reward screen re-enters,
// so the key survives it.
func TestEmeraldKey_ComesOffTheBurningElite(t *testing.T) {
	g, _ := newTestGame(t)
	g.lastCombatWasElite = true
	g.currentRoomNode = &actmap.MapNode{Type: actmap.RoomElite, Burning: true}

	out := captureStdout(t, func() { g.grantCombatRewards() })

	if !g.keys.Emerald {
		t.Fatalf("expected the burning elite to leave the Emerald Key, got:\n%s", out)
	}
}

// An elite that is not the burning one leaves nothing but its usual drops.
func TestEmeraldKey_OnlyTheBurningEliteCarriesIt(t *testing.T) {
	g, _ := newTestGame(t)
	g.lastCombatWasElite = true
	g.currentRoomNode = &actmap.MapNode{Type: actmap.RoomElite}

	captureStdout(t, func() { g.grantCombatRewards() })

	if g.keys.Emerald {
		t.Fatal("expected a plain elite to carry no key")
	}
}

// ── The burning elite ─────────────────────────────────────────────────────────

// The elite guarding the key is worth what it costs to take: one of four gifts,
// scaled to the act, landing on every enemy in the encounter.
func TestBurningElite_EachBuffScalesWithTheActAndReachesEveryFoe(t *testing.T) {
	for _, tc := range []struct {
		name  string
		buff  int
		check func(t *testing.T, act int, foe *en.Enemy)
	}{
		{"strength", burningEliteStrength, func(t *testing.T, act int, foe *en.Enemy) {
			if got := foe.Strength; got != act+1 {
				t.Fatalf("act %d: expected %d Strength, got %d", act, act+1, got)
			}
		}},
		{"max hp", burningEliteMaxHP, func(t *testing.T, act int, foe *en.Enemy) {
			// 40 HP dummies, a quarter more.
			if foe.MAX_HP != 50 || foe.HP != 50 {
				t.Fatalf("act %d: expected 50/50 HP, got %d/%d", act, foe.HP, foe.MAX_HP)
			}
		}},
		{"metallicize", burningEliteMetallicize, func(t *testing.T, act int, foe *en.Enemy) {
			if got := foe.PowerAmount(core.PowerMetallicize); got != act*2+2 {
				t.Fatalf("act %d: expected Metallicize %d, got %d", act, act*2+2, got)
			}
		}},
		{"regenerate", burningEliteRegenerate, func(t *testing.T, act int, foe *en.Enemy) {
			if got := foe.PowerAmount(core.PowerRegenerate); got != act*2+1 {
				t.Fatalf("act %d: expected Regenerate %d, got %d", act, act*2+1, got)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for act := 1; act <= 3; act++ {
				g, _ := newTestGame(t)
				g.act = act
				g.foes = []*en.Enemy{newDummyEnemy(40), newDummyEnemy(40)}

				captureStdout(t, func() { g.giveBurningEliteBuff(tc.buff) })

				for _, foe := range g.foes {
					tc.check(t, act, foe)
				}
			}
		})
	}
}

// Only the burning room arms its fight; every other elite is an elite.
func TestBurningElite_OnlyTheMarkedRoomIsArmed(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 2
	g.foes = []*en.Enemy{newDummyEnemy(40)}
	g.currentRoomNode = &actmap.MapNode{Type: actmap.RoomElite}

	out := captureStdout(t, func() { g.applyBurningEliteBuff() })

	if strings.Contains(out, "burning") {
		t.Fatalf("expected a plain elite to be left alone, got:\n%s", out)
	}
	foe := g.foes[0]
	if foe.Strength != 0 || foe.MAX_HP != 40 ||
		foe.HasPower(core.PowerMetallicize) || foe.HasPower(core.PowerRegenerate) {
		t.Fatalf("expected an untouched elite, got %v", foe)
	}
}

// And the marked one announces itself, so the fight that is about to be harder
// says why before it starts.
func TestBurningElite_SaysWhatItIsCarrying(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 1
	g.foes = []*en.Enemy{newDummyEnemy(40)}
	g.currentRoomNode = &actmap.MapNode{Type: actmap.RoomElite, Burning: true}

	out := captureStdout(t, func() { g.applyBurningEliteBuff() })

	if !strings.Contains(out, "Emerald Key") {
		t.Fatalf("expected the burning elite to name what it guards, got:\n%s", out)
	}
}

// An elite burns only while there is a key to guard: the acts after the Emerald
// is taken lay out ordinary ones.
func TestBurningElite_NoneOnceTheEmeraldIsTaken(t *testing.T) {
	m := actmap.GenerateAct(core.NewRng(5), 2)
	if !m.HasBurningElite() {
		t.Fatal("precondition: the act should generate one")
	}

	m.ClearBurningElite()

	if m.HasBurningElite() {
		t.Fatal("expected the fire to be out")
	}
	// The room is still there, and still an elite.
	found := false
	for _, row := range m.Nodes {
		for _, n := range row {
			if n != nil && n.Type == actmap.RoomElite {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("expected the act to keep its elites")
	}
}
