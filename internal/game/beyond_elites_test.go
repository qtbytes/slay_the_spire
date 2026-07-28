package game

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// TestGiantHeadSlowsYouFromTheFirstTurn proves the innate lands as combat opens
// rather than on the Head's first turn, and that it makes cards expensive: a
// Count into a busy turn hits far harder than into a quiet one.
func TestGiantHeadSlowsYouFromTheFirstTurn(t *testing.T) {
	g, _ := newTestGame(t)
	head := en.NewGiantHead(g.rng)
	g.foes = []*en.Enemy{head}
	captureStdout(t, func() { g.initCombat() })

	if !g.player.HasPower(core.PowerSlow) {
		t.Fatalf("expected the Giant Head to Slow the player as combat opens")
	}
	if got := head.CalcDamage(&g.player.Combatant, 13); got != 13 {
		t.Fatalf("expected an unspent turn to leave Count at 13, got %d", got)
	}
	for range 5 {
		g.player.TriggerCardPlayed(g, core.TypeSkill)
	}
	if got := head.CalcDamage(&g.player.Combatant, 13); got != 19 {
		t.Fatalf("expected 5 cards to raise Count to 19, got %d", got)
	}
}

// TestGiantHeadItIsTimeRamps proves the countdown turns into an escalating
// finisher that tops out.
func TestGiantHeadItIsTimeRamps(t *testing.T) {
	g, _ := newTestGame(t)
	head := en.NewGiantHead(g.rng)
	g.foes = []*en.Enemy{head}
	captureStdout(t, func() { g.initCombat() })
	g.player.RemovePower(core.PowerSlow) // isolate the ramp from Slow
	g.player.HP = 1000
	g.player.MAX_HP = 1000

	damage := func() int {
		before := g.player.HP
		runEnemyPhase(t, g)
		return int(before - g.player.HP)
	}

	// Four turns of Count/Glare, then It Is Time forever.
	for range 4 {
		damage()
	}
	first := damage()
	second := damage()
	if first != 30 {
		t.Fatalf("expected It Is Time to open at 30, got %d", first)
	}
	if second != 35 {
		t.Fatalf("expected It Is Time to climb by 5, got %d", second)
	}

	// It stops climbing at 30 above the base.
	last := 0
	for range 10 {
		last = damage()
	}
	if last != 60 {
		t.Fatalf("expected It Is Time to cap at 60, got %d", last)
	}
}

// TestNemesisPhasesInAndOut proves the Intangible alternates rather than
// sticking or vanishing within the same phase.
func TestNemesisPhasesInAndOut(t *testing.T) {
	g, _ := newTestGame(t)
	nemesis := en.NewNemesis(g.rng)
	g.foes = []*en.Enemy{nemesis}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 500

	runEnemyPhase(t, g)
	if nemesis.PowerAmount(core.PowerIntangible) == 0 {
		t.Fatalf("expected the Nemesis to be Intangible for the player's turn")
	}
	captureStdout(t, func() { g.dealRawDamageToEnemy(&nemesis.Combatant, 40) })
	if got := nemesis.MAX_HP - nemesis.HP; got != 1 {
		t.Fatalf("expected Intangible to cut 40 damage to 1, took %d", got)
	}

	runEnemyPhase(t, g)
	if nemesis.PowerAmount(core.PowerIntangible) != 0 {
		t.Fatalf("expected the Nemesis to be solid again on the following turn")
	}
}

// TestReptomancerKeepsFourDaggers proves it summons up to a full nest and then
// switches to attacking instead of conjuring into a full board.
func TestReptomancerKeepsFourDaggers(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewReptomancerEncounter(g.rng)
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 800
	g.player.MAX_HP = 800

	var rep *en.Enemy
	for _, foe := range g.foes {
		if foe.Name == "Reptomancer" {
			rep = foe
		}
	}
	if rep == nil {
		t.Fatal("expected the encounter to include a Reptomancer")
	}
	if daggers := countDaggers(g); daggers != 2 {
		t.Fatalf("expected the encounter to open with 2 Daggers, got %d", daggers)
	}

	for range 20 {
		if g.player.HP < 200 {
			g.player.HP = 800
		}
		runEnemyPhase(t, g)
		if got := countDaggers(g); got > 4 {
			t.Fatalf("expected at most 4 Daggers in play, got %d", got)
		}
	}
}

func countDaggers(g *Game) int {
	n := 0
	for _, foe := range g.foes {
		if foe.Name == "Dagger" && foe.HP > 0 {
			n++
		}
	}
	return n
}

// TestDaggerStabsThenShatters proves the two-move life of a Dagger: a Wound,
// then a 25-damage detonation that kills it.
func TestDaggerStabsThenShatters(t *testing.T) {
	g, _ := newTestGame(t)
	dagger := en.NewDagger(g.rng)
	g.foes = []*en.Enemy{dagger}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 80

	discardBefore := len(g.player.DiscardPile)
	runEnemyPhase(t, g)
	if got := len(g.player.DiscardPile) - discardBefore; got != 1 {
		t.Fatalf("expected the Stab to leave 1 Wound, got %d cards", got)
	}

	hpBefore := g.player.HP
	runEnemyPhase(t, g)
	if got := int(hpBefore - g.player.HP); got != 25 {
		t.Fatalf("expected the detonation to deal 25, got %d", got)
	}
	if len(g.foes) != 0 {
		t.Fatalf("expected the Dagger to shatter itself, %d foes left", len(g.foes))
	}
}
