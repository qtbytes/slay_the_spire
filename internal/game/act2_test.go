package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// Every act is laid out the same way; only the boss pool changes.
func TestGenerateAct_UsesTheActsBossPool(t *testing.T) {
	act2Bosses := map[string]bool{"The Champ": true, "Bronze Automaton": true, "The Collector": true}

	for seed := uint64(0); seed < 50; seed++ {
		m := actmap.GenerateAct(core.NewRng(seed), 2)
		if m.Act != 2 {
			t.Fatalf("seed %d: expected the map to record Act 2, got %d", seed, m.Act)
		}
		if !act2Bosses[m.Boss] {
			t.Fatalf("seed %d: %q is not a City boss", seed, m.Boss)
		}
		if actmap.BossIcon(m.Boss) == "B" {
			t.Fatalf("seed %d: no map marker for %q", seed, m.Boss)
		}
		if m.Floors != actmap.ActFloors {
			t.Fatalf("seed %d: expected %d floors, got %d", seed, actmap.ActFloors, m.Floors)
		}
	}
}

// spawnBossEncounter builds whichever boss the map committed to, in any act.
func TestSpawnBoss_BuildsTheCityBosses(t *testing.T) {
	for _, name := range []string{"The Champ", "Bronze Automaton", "The Collector"} {
		g, _ := newTestGame(t)
		g.act = 2
		g.actMap = &actmap.ActMap{Boss: name, Act: 2}

		foes := g.spawnBossEncounter()
		if len(foes) != 1 {
			t.Fatalf("%s: expected the City's bosses to fight alone, got %d foes", name, len(foes))
		}
		boss := foes[0]
		if boss.Name != name {
			t.Fatalf("expected %q, got %q", name, boss.Name)
		}
		if boss.HP == 0 || boss.HP != boss.MAX_HP {
			t.Fatalf("%s: expected full HP, got %d/%d", name, boss.HP, boss.MAX_HP)
		}
	}
}

// The City draws its fights from its own pools, and its opening pool covers the
// first two encounters rather than the Exordium's three.
func TestCityEncounterPools(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 2

	if !g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected the City's opening pool on the first fight")
	}
	g.combatCount = 2
	if g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected the City's opening pool to be spent after two fights")
	}

	exordium := map[string]bool{
		"Jaw Worm": true, "Cultist": true, "Red Louse": true, "Green Louse": true,
		"Acid Slime (S)": true, "Spike Slime (S)": true,
	}
	for range 40 {
		for _, foe := range append(g.spawnCityFirstTwo(), g.spawnCityRemaining()...) {
			if foe == nil || foe.HP == 0 {
				t.Fatal("expected every spawned City enemy to be alive")
			}
			if exordium[foe.Name] && foe.Name != "Cultist" {
				t.Fatalf("%q belongs to the Exordium, not the City", foe.Name)
			}
		}
	}

	elites := map[string]bool{}
	for range 40 {
		for _, foe := range g.spawnCityElite() {
			elites[foe.Name] = true
		}
	}
	for _, want := range []string{"Gremlin Leader", "Taskmaster", "Book of Stabbing"} {
		if !elites[want] {
			t.Fatalf("expected %q among the City's elites, saw %v", want, elites)
		}
	}
}

// Card rewards come pre-upgraded a quarter of the time in the City, never in
// the Exordium (data/act2.md, "Chance for upgraded cards").
func TestActUpgradeChance(t *testing.T) {
	g, catalog := newTestGame(t)

	g.act = 1
	if got := g.actUpgradeChance(); got != 0 {
		t.Fatalf("expected no upgraded rewards in the Exordium, got %d%%", got)
	}

	g.act = 2
	if got := g.actUpgradeChance(); got != 25 {
		t.Fatalf("expected 25%% upgraded rewards in the City, got %d%%", got)
	}

	strike, ok := catalog.FindCardData("Strike")
	if !ok {
		t.Fatal("precondition: the catalog knows Strike")
	}
	upgraded := 0
	for range 200 {
		if g.applyActUpgradeChance([]core.CardData{strike})[0].Upgraded {
			upgraded++
		}
	}
	if upgraded == 0 || upgraded == 200 {
		t.Fatalf("expected some but not all rewards upgraded, got %d/200", upgraded)
	}
}

// The ? rooms of each act draw from that act's list.
func TestEventsForAct(t *testing.T) {
	act1 := map[string]bool{}
	for _, ev := range Act1Events() {
		act1[ev.Name] = true
	}
	act2 := map[string]bool{}
	for _, ev := range Act2Events() {
		act2[ev.Name] = true
	}

	if !act1["Dead Adventurer"] || act2["Dead Adventurer"] {
		t.Fatal("Dead Adventurer belongs to the Exordium alone")
	}
	if !act2["The Nest"] || act1["The Nest"] {
		t.Fatal("The Nest belongs to the City alone")
	}
	// Shrines are shared.
	for _, shared := range []string{"Purifier", "Wheel of Change"} {
		if !act1[shared] || !act2[shared] {
			t.Fatalf("expected %q in both acts' pools", shared)
		}
	}
}

// Beating an act's boss is what lets the run move on, and the last act ends it.
func TestFinishAct_MarksTheActComplete(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 1

	out := captureStdout(t, func() { g.finishAct() })

	if !g.actCompleted {
		t.Fatal("expected the act to be marked complete")
	}
	if !strings.Contains(out, "Act 1 complete!") {
		t.Fatalf("expected the act to be announced complete, got:\n%s", out)
	}
	if actmap.ActName(2) != "The City" || actmap.ActName(1) != "The Exordium" {
		t.Fatalf("unexpected act names: %q, %q", actmap.ActName(1), actmap.ActName(2))
	}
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

// Simplicity upgrades the starting Strikes and Defends and nothing else.
func TestAncientWriting_SimplicitySharpensTheBasicsOnly(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Bash"),
	}

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewAncientWritingEvent(), "Simplicity").Actions {
			a.Apply(g)
		}
	})

	if !g.player.Deck[0].Upgraded || !g.player.Deck[1].Upgraded {
		t.Fatal("expected Simplicity to upgrade the Strike and the Defend")
	}
	if g.player.Deck[2].Upgraded {
		t.Fatal("Simplicity must leave everything else alone")
	}
}

// Elegance removes one card of your choosing — any card, not just a basic.
func TestAncientWriting_EleganceRemovesOneChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Bash"),
	}
	g.queuedInputs = []uint{3} // remove Bash

	captureStdout(t, func() {
		for _, a := range findChoice(t, NewAncientWritingEvent(), "Elegance").Actions {
			a.Apply(g)
		}
	})

	if len(g.player.Deck) != 2 {
		t.Fatalf("expected exactly one card removed, deck: %v", g.player.Deck)
	}
	for _, c := range g.player.Deck {
		if c.Name == "Bash" {
			t.Fatalf("expected the chosen card to be the one removed, deck: %v", g.player.Deck)
		}
	}
}

// A choice with a prerequisite is only offered when it holds.
func TestForgottenAltar_OffersTheIdolOnlyWhenHeld(t *testing.T) {
	g, _ := newTestGame(t)
	altar := NewForgottenAltarEvent()

	offered := func() bool {
		for _, c := range altar.Choices {
			if c.Label == "Offer the Golden Idol" {
				return c.Prereq == nil || c.Prereq(g)
			}
		}
		return false
	}

	if offered() {
		t.Fatal("expected the idol offer to be hidden without a Golden Idol")
	}
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Golden Idol", Desc: "Gain 25% more gold."})
	if !offered() {
		t.Fatal("expected the idol offer once the Golden Idol is held")
	}

	captureStdout(t, func() { TradeRelic{give: "Golden Idol", take: bloodyIdol}.Apply(g) })
	if core.HasRelic(g.player.Relics, "Golden Idol") || !core.HasRelic(g.player.Relics, "Bloody Idol") {
		t.Fatalf("expected the idol to be traded, relics: %v", g.player.Relics)
	}
}

// Beating a boss heals every point of missing HP on the way into the next act.
func TestHealBetweenActs_RestoresAllMissingHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 31

	captureStdout(t, func() { g.healBetweenActs() })

	if g.player.HP != g.player.MAX_HP {
		t.Fatalf("expected a full heal between acts, got %d/%d", g.player.HP, g.player.MAX_HP)
	}
}

// At full HP it stays quiet rather than reporting a heal of nothing.
func TestHealBetweenActs_SaysNothingAtFullHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 80

	out := captureStdout(t, func() { g.healBetweenActs() })

	if strings.TrimSpace(out) != "" {
		t.Fatalf("expected no output when already at full HP, got:\n%s", out)
	}
	if g.player.HP != 80 {
		t.Fatalf("expected HP unchanged, got %d", g.player.HP)
	}
}

// The run numbers floors continuously across acts: the Exordium is 1-15 with
// its boss on 16, and the City picks up at 18 with its boss on 33.
func TestFloorNumbering_IsContinuousAcrossActs(t *testing.T) {
	for _, tc := range []struct {
		act, row, want int
	}{
		{act: 1, row: 0, want: 1},
		{act: 1, row: 14, want: 15},
		{act: 2, row: 0, want: 18},
		{act: 2, row: 14, want: 32},
	} {
		if got := actmap.FirstFloor(tc.act) + tc.row; got != tc.want {
			t.Errorf("act %d row %d: expected floor %d, got %d", tc.act, tc.row, tc.want, got)
		}
	}

	if got := actmap.FirstFloor(1) + actmap.ActFloors; got != 16 {
		t.Errorf("expected the Exordium's boss on floor 16, got %d", got)
	}
	if got := actmap.FirstFloor(2) + actmap.ActFloors; got != 33 {
		t.Errorf("expected the City's boss on floor 33, got %d", got)
	}
}

// Event prerequisites are stated per act, so they must gate on the row within
// the act rather than drift as the continuous floor count grows.
func TestMinFloor_GatesOnTheRowWithinTheAct(t *testing.T) {
	g, _ := newTestGame(t)
	gate := minFloor(7)

	g.act = 2
	g.floor = uint8(actmap.FirstFloor(2) + 2) // row 3 of the City
	if gate(g) {
		t.Fatal("expected a floor-7 gate to stay shut on row 3 of Act 2")
	}

	g.floor = uint8(actmap.FirstFloor(2) + 6) // row 7 of the City
	if !gate(g) {
		t.Fatal("expected a floor-7 gate to open on row 7 of Act 2")
	}
}
