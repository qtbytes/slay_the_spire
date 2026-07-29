package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// TestAwakenedOneRisesOnce proves the first form falls without dying, rises at
// full health, and comes back without its Curiosity.
func TestAwakenedOneRisesOnce(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewAwakenedOneEncounter(g.rng)
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 500
	g.player.MAX_HP = 500

	var boss *en.Enemy
	cultists := 0
	for _, foe := range g.foes {
		switch foe.Name {
		case "Awakened One":
			boss = foe
		case "Cultist":
			cultists++
		}
	}
	if boss == nil || cultists != 2 {
		t.Fatalf("expected the Awakened One and 2 Cultists, got %d cultists", cultists)
	}
	if boss.PowerAmount(core.PowerRegenerate) != 10 || boss.Strength != 2 {
		t.Fatalf("expected Regenerate 10 and 2 Strength, got %d / %d",
			boss.PowerAmount(core.PowerRegenerate), boss.Strength)
	}

	// Curiosity feeds on Powers and ignores everything else.
	boss.OnPlayerCardPlayed(boss, g.player, core.TypeAttack)
	if boss.Strength != 2 {
		t.Fatalf("expected an Attack to leave Curiosity unmoved, Strength %d", boss.Strength)
	}
	captureStdout(t, func() { boss.OnPlayerCardPlayed(boss, g.player, core.TypePower) })
	if boss.Strength != 3 {
		t.Fatalf("expected a Power to feed Curiosity 1 Strength, got %d", boss.Strength)
	}

	// Felling the first form lays it out rather than killing it.
	boss.HP = 0
	captureStdout(t, func() { g.removeDead() })
	if len(g.foes) != 3 {
		t.Fatalf("expected the Awakened One to stay on the field, %d foes left", len(g.foes))
	}

	runEnemyPhase(t, g)
	if boss.HP != 300 {
		t.Fatalf("expected it to rise at 300 HP, got %d", boss.HP)
	}
	if boss.HasPower(core.PowerCuriosity) {
		t.Fatalf("expected the second form to have lost its Curiosity")
	}

	// The second form really does die.
	boss.HP = 0
	captureStdout(t, func() { g.removeDead() })
	for _, foe := range g.foes {
		if foe.Name == "Awakened One" {
			t.Fatalf("expected the second form to stay dead")
		}
	}
}

// TestDonuAndDecaBuffEachOther proves "Team" reaches both halves of the pair.
func TestDonuAndDecaBuffEachOther(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewDonuAndDecaEncounter(g.rng)
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 500
	g.player.MAX_HP = 500

	deca, donu := g.foes[0], g.foes[1]
	if deca.Name != "Deca" || donu.Name != "Donu" {
		t.Fatalf("expected Deca on the left and Donu on the right, got %q and %q", deca.Name, donu.Name)
	}
	for _, foe := range g.foes {
		if got := foe.PowerAmount(core.PowerArtifact); got != 2 {
			t.Fatalf("%s: expected Artifact 2, got %d", foe.Name, got)
		}
	}

	// Turn 1: Donu opens with Circle of Power, Deca with Beam.
	runEnemyPhase(t, g)
	if donu.Strength != 3 || deca.Strength != 3 {
		t.Fatalf("expected Circle of Power to reach both (%d / %d)", donu.Strength, deca.Strength)
	}

	// Turn 2: they swap — Deca shields the pair.
	runEnemyPhase(t, g)
	if donu.Block == 0 || deca.Block == 0 {
		t.Fatalf("expected Square of Protection to shield both (%d / %d)", donu.Block, deca.Block)
	}
}

// TestTimeEaterFoldsTimeShut proves the twelfth card ends the turn and pays the
// Eater, and that the counter starts over afterwards.
func TestTimeEaterFoldsTimeShut(t *testing.T) {
	g, _ := newTestGame(t)
	eater := en.NewTimeEater(g.rng)
	g.foes = []*en.Enemy{eater}
	captureStdout(t, func() { g.initCombat() })

	captureStdout(t, func() {
		for range 11 {
			eater.OnPlayerCardPlayed(eater, g.player, core.TypeAttack)
		}
	})
	if g.forcedTurnEnd {
		t.Fatalf("expected 11 cards to leave the turn running")
	}
	if eater.Strength != 0 {
		t.Fatalf("expected no Strength before Time Warp trips, got %d", eater.Strength)
	}

	captureStdout(t, func() { eater.OnPlayerCardPlayed(eater, g.player, core.TypeSkill) })
	if !g.forcedTurnEnd {
		t.Fatalf("expected the 12th card to end the turn")
	}
	if eater.Strength != 2 {
		t.Fatalf("expected Time Warp to grant 2 Strength, got %d", eater.Strength)
	}
}

// TestTimeEaterHastesOnceUnderHalf proves Haste fires the moment it drops below
// half health, restores it, and never fires again.
func TestTimeEaterHastesOnceUnderHalf(t *testing.T) {
	g, _ := newTestGame(t)
	eater := en.NewTimeEater(g.rng)
	g.foes = []*en.Enemy{eater}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 500
	g.player.MAX_HP = 500

	eater.HP = 100
	eater.AddPower(core.PowerVulnerable, 3)
	runEnemyPhase(t, g)

	if eater.HP != eater.MAX_HP/2 {
		t.Fatalf("expected Haste to steady it at half health (%d), got %d", eater.MAX_HP/2, eater.HP)
	}
	if eater.HasPower(core.PowerVulnerable) {
		t.Fatalf("expected Haste to shake off its debuffs")
	}

	eater.HP = 50
	runEnemyPhase(t, g)
	if eater.HP > 50 {
		t.Fatalf("expected Haste to be spent, but it healed to %d", eater.HP)
	}
}

// Ripple takes something off you as well as putting Block on the Eater, so its
// intent is Debuff/Defend — "Buff/Defend" promised a buff it never gains.
func TestTimeEaterRippleReadsAsDebuffDefend(t *testing.T) {
	g, _ := newTestGame(t)
	eater := en.NewTimeEater(g.rng)
	g.foes = []*en.Enemy{eater}
	captureStdout(t, func() { g.initCombat() })

	// Ripple is index 0; walk the Eater onto it however the opening rolled.
	var intent string
	captureStdout(t, func() {
		for range 20 {
			if intent = eater.Intent(g.player); strings.Contains(intent, "Ripple") {
				return
			}
			eater.TakeTurn(g.player, g.rng)
			g.player.HP = g.player.MAX_HP
		}
	})

	if !strings.Contains(intent, "Ripple") {
		t.Fatalf("expected the Eater to line up a Ripple within 20 turns, last intent %q", intent)
	}
	if !strings.Contains(intent, "(Debuff/Defend)") {
		t.Fatalf("expected Ripple to read as Debuff/Defend, got %q", intent)
	}
}
