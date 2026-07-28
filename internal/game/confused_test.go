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

// Orange Pellets removes all debuffs, and Confusion is one of them — it is the
// only way to shed a Snecko roll mid-combat.
func TestConfused_OrangePelletsRemovesIt(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
		g.player.AddPower(core.PowerHex, 1)
		g.player.AddPower(core.PowerWeak, 2)
		g.player.AddPower(core.PowerArtifact, 1) // a charge, not a debuff
		g.player.ClearDebuffs()
	})

	for _, id := range []core.PowerID{core.PowerConfused, core.PowerHex, core.PowerWeak} {
		if g.player.HasPower(id) {
			t.Errorf("expected %s to be cleansed", id)
		}
	}
	if !g.player.HasPower(core.PowerArtifact) {
		t.Error("expected Artifact to survive a debuff cleanse")
	}
}

// Upgrading a card mid-combat re-prices it at its printed cost, which is how
// Armaments rescues a card Confusion priced at 3.
func TestConfused_UpgradingClearsTheRandomisedCost(t *testing.T) {
	_, catalog := newTestGame(t)
	cd, ok := catalog.FindCardData("Strike")
	if !ok {
		t.Fatal("catalog has no Strike")
	}
	card := core.NewCard(cd, core.ResolveCardEffect(cd.Name))

	card.RandomizeCostForCombat(3)
	if got := card.EffectiveCost(); got != 3 {
		t.Fatalf("expected the Confused roll to price it at 3, got %d", got)
	}

	card.UpgradeForCombat()
	if got := card.EffectiveCost(); got != cd.CostPlus {
		t.Fatalf("expected the upgrade to restore the printed cost %d, got %d", cd.CostPlus, got)
	}
}

// A cost a card effect set is not a Confusion roll, so an upgrade must leave it
// alone — otherwise Armaments would undo Madness.
func TestConfused_UpgradingKeepsACostSetByACardEffect(t *testing.T) {
	_, catalog := newTestGame(t)
	cd, ok := catalog.FindCardData("Strike")
	if !ok {
		t.Fatal("catalog has no Strike")
	}
	card := core.NewCard(cd, core.ResolveCardEffect(cd.Name))

	card.SetCombatCost(0) // Madness
	card.UpgradeForCombat()

	if got := card.EffectiveCost(); got != 0 {
		t.Fatalf("expected the effect-set cost of 0 to survive an upgrade, got %d", got)
	}
}

// A Confusion roll is not re-rolled for a card put into hand rather than drawn,
// and X-cost cards are never priced at all.
func TestConfused_LeavesSentinelCostsAlone(t *testing.T) {
	_, catalog := newTestGame(t)
	cd, ok := catalog.FindCardData("Whirlwind") // an X-cost Attack
	if !ok {
		t.Skip("catalog has no X-cost card to check")
	}
	card := core.NewCard(cd, core.ResolveCardEffect(cd.Name))

	card.RandomizeCostForCombat(3)
	if got := card.EffectiveCost(); got != core.CostX {
		t.Fatalf("expected an X cost to survive Confusion, got %d", got)
	}
}

// A duplicate keeps the cost the original rolled.
func TestConfused_DuplicatesKeepTheRolledCost(t *testing.T) {
	_, catalog := newTestGame(t)
	cd, ok := catalog.FindCardData("Strike")
	if !ok {
		t.Fatal("catalog has no Strike")
	}
	card := core.NewCard(cd, core.ResolveCardEffect(cd.Name))
	card.RandomizeCostForCombat(2)

	if got := card.Clone().EffectiveCost(); got != 2 {
		t.Fatalf("expected the duplicate to keep the rolled cost 2, got %d", got)
	}
}

// The other half of the relic: two extra cards at the start of each turn.
func TestSneckoEye_DrawsTwoExtraCardsEachTurn(t *testing.T) {
	withRelic := func(hasEye bool) int {
		g, _ := newTestGame(t)
		if hasEye {
			g.player.Relics = append(g.player.Relics, sneckoEye)
		}
		captureStdout(t, func() {
			g.initCombat()
			g.HandleUserTurn()
		})
		return len(g.player.Hand)
	}

	plain, eye := withRelic(false), withRelic(true)
	if plain != 5 {
		t.Fatalf("expected a 5-card opening hand, got %d", plain)
	}
	if eye != 7 {
		t.Fatalf("expected Snecko Eye to draw 2 more (7 cards), got %d", eye)
	}
}
