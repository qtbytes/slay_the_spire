package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// sneckoEye is the boss relic that confuses its own owner every combat.
var sneckoEye = core.Relic{
	Name: "Snecko Eye",
	Desc: "At the start of your turn, draw 2 additional cards. Start each combat Confused.",
}

// A Confusion an enemy inflicts is a debuff, so Artifact absorbs it.
func TestConfused_ArtifactAbsorbsTheSneckosGlare(t *testing.T) {
	g, _ := newTestGame(t)
	snecko := en.NewSnecko(core.NewRng(1))
	g.foes = []*en.Enemy{snecko}
	g.player.AddPower(core.PowerArtifact, 1)

	out := captureStdout(t, func() {
		snecko.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
	})

	if g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected Artifact to absorb the Snecko's Confusion")
	}
	if g.player.HasPower(core.PowerArtifact) {
		t.Fatal("expected the Artifact charge to be spent")
	}
	if !strings.Contains(out, "Artifact absorbs") {
		t.Fatalf("expected the absorption to be announced, got:\n%s", out)
	}

	// With no charge left it lands.
	snecko.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
	if !g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected Confusion to apply once Artifact is gone")
	}
}

// The Snecko's own action must respect a refusal and not announce a glare that
// never landed.
func TestConfused_SneckoGlareActionRespectsArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	snecko := en.NewSnecko(core.NewRng(1))
	g.foes = []*en.Enemy{snecko}
	g.player.AddPower(core.PowerArtifact, 1)

	// The Snecko opens with Perplexing Glare.
	out := captureStdout(t, func() { snecko.TakeTurn(g.player, g.rng) })

	if g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected the glare to be absorbed")
	}
	if strings.Contains(out, "stares you down") {
		t.Fatalf("expected no glare announcement when Artifact absorbed it, got:\n%s", out)
	}
}

// Snecko Eye confuses its own owner, and your own Artifact must not eat that.
func TestConfused_ArtifactDoesNotAbsorbSneckoEye(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, sneckoEye)
	g.player.AddPower(core.PowerArtifact, 1)

	captureStdout(t, func() {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
	})

	if !g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected Snecko Eye's own Confusion to apply")
	}
	if !g.player.HasPower(core.PowerArtifact) {
		t.Fatal("expected the Artifact charge to survive a self-applied Confusion")
	}
}

// Confusion randomises card costs as they are drawn.
func TestConfused_RandomisesDrawnCardCosts(t *testing.T) {
	deckOfStrikes := func(t *testing.T, g *Game, catalog *cards.Catalog) {
		t.Helper()
		cd, ok := catalog.FindCardData("Strike")
		if !ok {
			t.Fatal("catalog has no Strike")
		}
		g.player.Deck = nil
		for range 12 {
			g.player.Deck = append(g.player.Deck, core.NewCard(cd, core.ResolveCardEffect(cd.Name)))
		}
	}

	// Unconfused, every Strike still costs 1.
	g, catalog := newTestGame(t)
	deckOfStrikes(t, g, catalog)
	captureStdout(t, func() {
		g.initCombat()
		g.drawCards(10)
	})
	for _, c := range g.player.Hand {
		if c.EffectiveCost() != 1 {
			t.Fatalf("expected an unconfused Strike to cost 1, got %d", c.EffectiveCost())
		}
	}

	// Confused, the costs vary.
	g, catalog = newTestGame(t)
	deckOfStrikes(t, g, catalog)
	costs := map[int]bool{}
	captureStdout(t, func() {
		g.initCombat()
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
		g.drawCards(10)
	})
	for _, c := range g.player.Hand {
		costs[c.EffectiveCost()] = true
	}
	if len(costs) < 2 {
		t.Fatalf("expected Confusion to vary the costs of 10 identical Strikes, saw only %v", costs)
	}
}

// Confusion is on or off, never stacked.
func TestConfused_DoesNotStack(t *testing.T) {
	g, _ := newTestGame(t)

	captureStdout(t, func() {
		for range 4 {
			g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
		}
	})

	if got := g.player.PowerAmount(core.PowerConfused); got != 1 {
		t.Fatalf("expected Confusion to sit at 1, got %d", got)
	}
}

// It is combat-scoped: a new fight starts clear unless something re-applies it.
func TestConfused_ClearsBetweenCombats(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
		g.initCombat()
	})

	if g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected Confusion to be gone at the start of the next combat")
	}
}

// Snecko Eye brings it back every combat, though.
func TestConfused_SneckoEyeReappliesEachCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, sneckoEye)

	for fight := range 3 {
		captureStdout(t, func() { g.initCombat() })
		if !g.player.HasPower(core.PowerConfused) {
			t.Fatalf("fight %d: expected Snecko Eye to confuse you again", fight+1)
		}
	}
}

// Confusion is worth showing: it belongs in the powers list, since nothing
// else on screen explains why a Strike suddenly costs 3.
func TestConfused_IsShownInThePowersList(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
	})

	summaries := strings.Join(g.player.PowerSummaries(), " ")
	if !strings.Contains(summaries, "Confused") {
		t.Fatalf("expected Confused among the powers, got %q", summaries)
	}
}
