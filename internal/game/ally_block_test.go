package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// centurionAndMystic sets up the pair with their Allies wired, as the encounter
// spawner does.
func centurionAndMystic(t *testing.T, g *Game) (*en.Enemy, *en.Enemy) {
	t.Helper()
	centurion := en.NewCenturion(g.rng)
	mystic := en.NewMystic(g.rng)
	g.foes = []*en.Enemy{centurion, mystic}
	for _, f := range g.foes {
		f.Allies = &g.foes
	}
	return centurion, mystic
}

// Protect shields the Mystic for 15, and the Mystic's own turn — later in the
// same phase — must not throw that shield away. The Mystic gains no Block of
// its own, so any Block it holds afterwards came from the Centurion.
func TestCenturionProtect_ShieldSurvivesTheMysticsTurn(t *testing.T) {
	const shieldAmount = 15

	shielded := 0
	for seed := uint64(0); seed < 40 && shielded < 5; seed++ {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.player.HP, g.player.MAX_HP = 5000, 5000
		centurion, mystic := centurionAndMystic(t, g)

		for range 6 {
			out := captureStdout(t, func() { g.runEnemyTurns() })
			centurion.HP, mystic.HP = centurion.MAX_HP, mystic.MAX_HP

			if !strings.Contains(out, "raises its shield over Mystic") {
				continue
			}
			shielded++
			if mystic.Block < shieldAmount {
				t.Fatalf("seed %d: the Centurion shielded the Mystic for %d, but it ended the phase on %d Block",
					seed, shieldAmount, mystic.Block)
			}
		}
	}

	if shielded == 0 {
		t.Fatal("the Centurion never used Protect across 40 seeds — the test proved nothing")
	}
}

// Last round's Block is still shed, or enemies would hoard it forever.
func TestEnemyTurns_ShedsLastRoundsBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	foe := en.NewCultist(g.rng)
	g.foes = []*en.Enemy{foe}
	foe.Block = 12

	captureStdout(t, func() { g.runEnemyTurns() })

	if foe.Block != 0 {
		t.Fatalf("expected last round's Block to be shed, got %d", foe.Block)
	}
}

// Barricade keeps its Block through the shed.
func TestEnemyTurns_BarricadeKeepsItsBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	foe := en.NewCultist(g.rng)
	foe.AddPower(core.PowerBarricade, 1)
	g.foes = []*en.Enemy{foe}
	foe.Block = 12

	captureStdout(t, func() { g.runEnemyTurns() })

	if foe.Block != 12 {
		t.Fatalf("expected Barricade to keep its 12 Block, got %d", foe.Block)
	}
}
