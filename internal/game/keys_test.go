package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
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
