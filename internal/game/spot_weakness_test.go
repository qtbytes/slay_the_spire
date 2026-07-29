package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// TestSpotWeakness_TargetedPlayGrantsStrength plays Spot Weakness the real way —
// through playCard, which must route the chosen enemy to this Skill — against an
// attacking enemy, and confirms it grants Strength. Before the fix, non-attack
// cards got a nil target and Spot Weakness never fired.
func TestSpotWeakness_TargetedPlayGrantsStrength(t *testing.T) {
	g, catalog := newTestGame(t)
	spot := mustIroncladCard(t, catalog, "Spot Weakness")
	if !spot.Targeted {
		t.Fatal("Spot Weakness should be flagged Targeted so playCard aims it")
	}
	jaw := en.NewJawWorm(core.NewRng(1)) // opens with Chomp (an Attack)
	g.foes = []*en.Enemy{jaw}
	g.player.Hand = []*core.Card{spot}
	g.player.Energy = 3

	g.playCard(0)

	if g.player.Strength != 3 {
		t.Fatalf("expected 3 Strength from Spot Weakness vs an attacker, got %d", g.player.Strength)
	}
}

// A rest-of-combat upgrade (Armaments) must drive the effect's numbers, not just
// the card's displayed name: a Spot Weakness shown as "Spot Weakness+" has to
// grant the upgraded 4 Strength.
func TestSpotWeakness_CombatUpgradeGrantsUpgradedStrength(t *testing.T) {
	g, catalog := newTestGame(t)
	spot := mustIroncladCard(t, catalog, "Spot Weakness")
	spot.UpgradeForCombat()
	jaw := en.NewJawWorm(core.NewRng(1)) // opens with Chomp (an Attack)
	g.foes = []*en.Enemy{jaw}
	g.player.Hand = []*core.Card{spot}
	g.player.Energy = 3

	g.playCard(0)

	if g.player.Strength != 4 {
		t.Fatalf("expected 4 Strength from a combat-upgraded Spot Weakness, got %d", g.player.Strength)
	}
}

// TestSpotWeakness_RecognizesMultiHitAttack guards the reported bug: an enemy
// whose intent renders as a multi-hit attack (e.g. Hexaghost's Tackle "5 * 2")
// must still count as intending to attack. The old detector matched the intent
// string's "dmg" suffix, which multi-hit renders ("… * N") never have.
func TestSpotWeakness_RecognizesMultiHitAttack(t *testing.T) {
	g, _ := newTestGame(t)
	hexa := en.NewHexaghost(core.NewRng(7))
	g.foes = []*en.Enemy{hexa}

	for i := 0; i < 40; i++ {
		if strings.Contains(hexa.Intent(g.player), " * ") { // multi-hit render
			if !g.EnemyIntendsToAttack(&hexa.Combatant) {
				t.Fatalf("multi-hit intent %q should be recognised as an attack", hexa.Intent(g.player))
			}
			return
		}
		hexa.TakeTurn(g.player, g.rng)
		g.player.HP = g.player.MAX_HP // keep the target alive across boss turns
	}
	t.Fatal("Hexaghost never presented a multi-hit intent within the turn budget")
}

func TestSpotWeakness_LogsSuccessAndFailure(t *testing.T) {
	t.Run("success against attacking enemy", func(t *testing.T) {
		g, catalog := newTestGame(t)
		spot := mustIroncladCard(t, catalog, "Spot Weakness")
		jaw := en.NewJawWorm(core.NewRng(1))
		jaw.TakeTurn(g.player, g.rng)
		g.foes = []*en.Enemy{jaw}

		out := captureStdout(t, func() {
			spot.Effect(g, g.player, &jaw.Combatant, spot)
		})

		if !strings.Contains(out, "Spot Weakness grants 3 Strength. (3)") {
			t.Fatalf("expected successful Spot Weakness log, got %q", out)
		}
		if got := g.player.Strength; got != 3 {
			t.Fatalf("expected Spot Weakness to grant 3 Strength, got %d", got)
		}
	})

	t.Run("failure against non-attacking enemy", func(t *testing.T) {
		g, catalog := newTestGame(t)
		spot := mustIroncladCard(t, catalog, "Spot Weakness")
		// Cultist opens with Incantation (a Buff), so it does not intend to attack.
		cultist := en.NewCultist(core.NewRng(1))
		g.foes = []*en.Enemy{cultist}
		g.player.Hand = []*core.Card{spot}
		g.player.Energy = 3

		out := captureStdout(t, func() {
			g.playCard(0)
		})

		if !strings.Contains(out, "Spot Weakness finds no attacking target.") {
			t.Fatalf("expected failed Spot Weakness log, got %q", out)
		}
		if got := g.player.Strength; got != 0 {
			t.Fatalf("expected failed Spot Weakness not to grant Strength, got %d", got)
		}
	})
}
