package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The City's fighters (city.go, city_elites.go). Its bosses are in
// city_bosses_test.go, and the act's own structure in act2_test.go.

// openingIntents builds an enemy across many seeds and tallies the move it
// opens with, so a first-turn distribution can be asserted.
func openingIntents(t *testing.T, build func(*core.Rng) *en.Enemy, samples int) map[string]int {
	t.Helper()
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 5000, 5000

	counts := map[string]int{}
	captureStdout(t, func() {
		for seed := range samples {
			foe := build(core.NewRng(uint64(seed)))
			g.foes = []*en.Enemy{foe}
			foe.Allies = &g.foes
			counts[strings.TrimSpace(foe.Intent(g.player))]++
		}
	})
	return counts
}

// countMatching sums the tallies whose key contains name.
func countMatching(counts map[string]int, name string) int {
	total := 0
	for intent, n := range counts {
		if strings.Contains(intent, name) {
			total += n
		}
	}
	return total
}

// Every City enemy has to survive a dozen turns of its own AI: an intent that
// renders, a move that resolves, and a next move that is always legal.
func TestCityEnemies_TakeTurnsWithoutStalling(t *testing.T) {
	builders := map[string]func(*core.Rng) *en.Enemy{
		"Byrd":             en.NewByrd,
		"Chosen":           en.NewChosen,
		"Shelled Parasite": en.NewShelledParasite,
		"Spheric Guardian": en.NewSphericGuardian,
		"Snake Plant":      en.NewSnakePlant,
		"Snecko":           en.NewSnecko,
		"Centurion":        en.NewCenturion,
		"Mystic":           en.NewMystic,
		"Mugger":           en.NewMugger,
		"Taskmaster":       en.NewTaskmaster,
		"Gremlin Leader":   en.NewGremlinLeader,
		"Book of Stabbing": en.NewBookOfStabbing,
		"Bronze Automaton": en.NewBronzeAutomaton,
		"Bronze Orb":       en.NewBronzeOrb,
		"The Champ":        en.NewChamp,
		"The Collector":    en.NewCollector,
		"Torch Head":       en.NewTorchHead,
		"Pointy":           en.NewPointy,
		"Romeo":            en.NewRomeo,
		"Bear":             en.NewBear,
	}

	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			g := newBossTestGame(t)
			g.player.HP, g.player.MAX_HP = 5000, 5000
			foe := build(g.rng)
			g.foes = []*en.Enemy{foe}
			foe.Allies = &g.foes

			captureStdout(t, func() {
				for range 12 {
					if intent := foe.Intent(g.player); intent == "" {
						t.Errorf("%s: empty intent", name)
						return
					}
					g.runEnemyTurns()
					if len(g.foes) == 0 {
						return // fled (Mugger) — nothing left to drive
					}
					foe.HP = foe.MAX_HP // keep it alive so the pattern keeps running
				}
			})
		})
	}
}

// A summoned enemy joins the fight, but only acts from the following turn.
func TestSummonsJoinAfterTheTurnThatCalledThem(t *testing.T) {
	g := newBossTestGame(t)
	collector := en.NewCollector(g.rng)
	g.foes = []*en.Enemy{collector}
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}

	beforeHP := g.player.HP
	captureStdout(t, func() { g.runEnemyTurns() }) // Spawn

	if len(g.foes) != 3 {
		t.Fatalf("expected the Collector and 2 Torch Heads, got %d foes", len(g.foes))
	}
	if g.player.HP != beforeHP {
		t.Fatalf("newborn Torch Heads must not act on the turn they were summoned (HP %d→%d)", beforeHP, g.player.HP)
	}

	out := captureStdout(t, func() { g.runEnemyTurns() })
	if !strings.Contains(out, "Torch Head uses Tackle") {
		t.Fatalf("expected the Torch Heads to act on the next turn, got:\n%s", out)
	}
}

// summonedCollectorFight opens a Collector fight and lets it spawn its two Torch
// Heads, returning the Collector.
func summonedCollectorFight(t *testing.T) (*Game, *en.Enemy) {
	t.Helper()
	g := newBossTestGame(t)
	collector := en.NewCollector(g.rng)
	g.foes = []*en.Enemy{collector}
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	captureStdout(t, func() { g.runEnemyTurns() }) // Spawn
	if len(g.foes) != 3 {
		t.Fatalf("expected the Collector and 2 Torch Heads, got %d foes", len(g.foes))
	}
	return g, collector
}

// A minion has nothing left to fight for once every enemy that was not summoned
// is dead: it flees, and the fight is over.
// https://slay-the-spire.fandom.com/wiki/Minion
func TestMinionsFleeWhenTheLastNonMinionFalls(t *testing.T) {
	g, collector := summonedCollectorFight(t)

	collector.HP = 0
	out := captureStdout(t, func() { g.removeDead() })

	if len(g.foes) != 0 {
		t.Fatalf("expected the Torch Heads to flee with the Collector dead, %d foes left", len(g.foes))
	}
	if !strings.Contains(out, "Torch Head flees") {
		t.Fatalf("expected the Torch Heads to be reported fleeing, got:\n%s", out)
	}
	if strings.Contains(out, "Torch Head has been slain") {
		t.Fatalf("fleeing is not dying — no kill should be announced, got:\n%s", out)
	}
}

// Minions stand their ground while the enemy that called them still lives.
func TestMinionsStayWhileTheirSummonerLives(t *testing.T) {
	g, _ := summonedCollectorFight(t)

	g.foes[1].HP = 0
	captureStdout(t, func() { g.removeDead() })

	if len(g.foes) != 2 {
		t.Fatalf("expected the Collector and one Torch Head to remain, got %d foes", len(g.foes))
	}
}

// Byrd opens with Peck or Caw only, never Swoop, at roughly 62.5% / 37.5%.
func TestByrd_OpeningMoveIsPeckOrCaw(t *testing.T) {
	const samples = 800
	counts := openingIntents(t, en.NewByrd, samples)

	peck := countMatching(counts, "Peck")
	caw := countMatching(counts, "Caw")
	if peck+caw != samples {
		t.Fatalf("expected only Peck or Caw on turn 1, got %v", counts)
	}
	if countMatching(counts, "Swoop") != 0 {
		t.Fatalf("Byrd must never open with Swoop, got %v", counts)
	}
	// 62.5% of 800 is 500; allow generous sampling slack.
	if peck < 430 || peck > 570 {
		t.Errorf("expected Peck around 62.5%% (~500 of %d), got %d", samples, peck)
	}
}

// Shelled Parasite opens with Double Strike or Life Suck, evenly split.
func TestShelledParasite_OpeningMoveIsAnEvenSplit(t *testing.T) {
	const samples = 800
	counts := openingIntents(t, en.NewShelledParasite, samples)

	double := countMatching(counts, "Double Strike")
	suck := countMatching(counts, "Life Suck")
	if double+suck != samples {
		t.Fatalf("expected only Double Strike or Life Suck on turn 1, got %v", counts)
	}
	if double < 330 || double > 470 {
		t.Errorf("expected Double Strike around 50%% (~400 of %d), got %d", samples, double)
	}
}

// Bronze Orb no longer always opens on Stasis: 75% Stasis, 17.5% Support Beam,
// 7.5% Beam.
func TestBronzeOrb_OpeningMoveFollowsItsWeights(t *testing.T) {
	const samples = 2000
	counts := openingIntents(t, en.NewBronzeOrb, samples)

	stasis := countMatching(counts, "Stasis")
	support := countMatching(counts, "Support Beam")
	// "Beam" also matches "Support Beam", so subtract to isolate it.
	beam := countMatching(counts, "Beam") - support

	if stasis+support+beam != samples {
		t.Fatalf("expected only Stasis, Support Beam or Beam on turn 1, got %v", counts)
	}
	if stasis == samples {
		t.Fatal("Bronze Orb must not always open with Stasis")
	}
	// 75% / 17.5% / 7.5% of 2000 is 1500 / 350 / 150.
	if stasis < 1380 || stasis > 1620 {
		t.Errorf("expected Stasis around 75%% (~1500 of %d), got %d", samples, stasis)
	}
	if support < 260 || support > 450 {
		t.Errorf("expected Support Beam around 17.5%% (~350 of %d), got %d", samples, support)
	}
	if beam < 90 || beam > 220 {
		t.Errorf("expected Beam around 7.5%% (~150 of %d), got %d", samples, beam)
	}
}
