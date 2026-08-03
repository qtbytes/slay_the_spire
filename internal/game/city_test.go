package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The City (Act 2): the act's map and pools, its fighters, and its bosses.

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
	for range 10 {
		for _, def := range append(cityFirstTwo(), cityRemaining()...) {
			for _, foe := range def.Spawn(g) {
				if foe == nil || foe.HP == 0 {
					t.Fatalf("%s: expected every spawned City enemy to be alive", def.Name)
				}
				if exordium[foe.Name] && foe.Name != "Cultist" {
					t.Fatalf("%q belongs to the Exordium, not the City", foe.Name)
				}
			}
		}
	}

	elites := map[string]bool{}
	for _, def := range cityElites() {
		for _, foe := range def.Spawn(g) {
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

// The shell is up from the opening bell. Plated Armor only plates its owner at
// the end of a turn, so the parasite has to carry the first 14 Block in with it
// — otherwise turn 1 is the one turn the advertised armour is not there.
func TestShelledParasite_OpensBehindItsShell(t *testing.T) {
	g := newBossTestGame(t)
	g.player.HP, g.player.MAX_HP = 5000, 5000
	sp := en.NewShelledParasite(g.rng)
	g.foes = []*en.Enemy{sp}

	if sp.Block != 14 {
		t.Fatalf("expected the parasite to open behind 14 Block, got %d", sp.Block)
	}
	if got := sp.PowerAmount(core.PowerPlatedArmor); got != 14 {
		t.Fatalf("expected Plated Armor 14 behind the Block, got %d", got)
	}

	// Its own turn sheds the opening shell and Plated Armor re-plates it, so the
	// player meets 14 Block every turn rather than only the first.
	runEnemyPhase(t, g)

	if sp.Block != 14 {
		t.Fatalf("expected Plated Armor to re-plate 14 Block after its turn, got %d", sp.Block)
	}
}

// Life Suck drinks the wound back as HP. That is a buff the parasite takes for
// itself, not the Block "Attack/Defend" promises — and it must still read as an
// attack, or Spot Weakness would refuse a move that hits for 10.
func TestShelledParasite_LifeSuckIsAnAttackBuff(t *testing.T) {
	g := newBossTestGame(t)
	g.player.HP, g.player.MAX_HP = 5000, 5000

	for seed := uint64(0); seed < 20; seed++ {
		sp := en.NewShelledParasite(core.NewRng(seed))
		g.foes = []*en.Enemy{sp}
		intent := strings.TrimSpace(sp.Intent(g.player))
		if !strings.HasPrefix(intent, "Life Suck") {
			continue
		}

		if !strings.Contains(intent, "(Attack/Buff)") {
			t.Fatalf("expected Life Suck to read Attack/Buff, got %q", intent)
		}
		if !sp.IntendsToAttack() {
			t.Fatal("Life Suck hits for 10 — Spot Weakness must still see an attack coming")
		}

		sp.HP = sp.MAX_HP - 20
		block := sp.Block
		captureStdout(t, func() { sp.TakeTurn(g.player, g.rng) })

		if sp.HP != sp.MAX_HP-10 {
			t.Fatalf("expected the 10 damage drunk back as HP, got %d/%d", sp.HP, sp.MAX_HP)
		}
		if sp.Block != block {
			t.Fatalf("expected no Block from Life Suck (that is what Attack/Defend means), got %d", sp.Block)
		}
		return
	}
	t.Fatal("no seed in 0..19 opened with Life Suck")
}

// An orb holding a card says which card, on the line the player is reading when
// deciding which orb to break. The theft announces itself once and then scrolls
// away, and "kill the orb to get it back" is no use without knowing which orb.
func TestBronzeOrb_RosterNamesTheCardItIsHolding(t *testing.T) {
	g, catalog := newTestGame(t)
	orb := en.NewBronzeOrb(core.NewRng(1))
	g.foes = []*en.Enemy{orb}
	sealed := mustIroncladCard(t, catalog, "Offering")
	sealed.Upgrade()
	g.player.DrawPile = []*core.Card{sealed}

	// Stasis is three turns in four, so a handful of turns is certain to reach it.
	for range 8 {
		captureStdout(t, func() { orb.TakeTurn(g.player, g.rng) })
		if orb.StolenCard != nil {
			break
		}
	}
	if orb.StolenCard == nil {
		t.Fatal("precondition: expected the orb to seal the card away within eight turns")
	}

	out := captureStdout(t, func() { g.printEnemyRoster() })
	if !strings.Contains(out, "[Stasis: Offering+]") {
		t.Fatalf("expected the roster to name the card the orb is holding, got:\n%s", out)
	}

	// Breaking it hands the card back, and the line has nothing left to say.
	orb.HP = 0
	captureStdout(t, func() { g.removeDead() })
	if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Offering" {
		t.Fatalf("expected the sealed card back in hand, got %v", g.player.Hand)
	}
	if orb.StolenCard != nil {
		t.Fatalf("expected the orb to be holding nothing once broken, got %s", orb.StolenCard.Name)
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

// champMove reduces an intent line to the move's name.
func champMove(intent string) string {
	intent = strings.TrimSpace(intent)
	for _, name := range []string{
		"Heavy Slash", "Face Slap", "Defensive Stance", "Gloat",
		"Taunt", "Anger", "Execute",
	} {
		if strings.HasPrefix(intent, name) {
			return name
		}
	}
	return intent
}

// champFollowUps runs many short fights and tallies which move follows `after`.
// Taunt is excluded because it is forced every fourth turn regardless of the
// roll, and the Champ is left undamaged so it never enrages.
func champFollowUps(t *testing.T, after string, fights, turns int) map[string]int {
	t.Helper()
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 1_000_000, 1_000_000

	counts := map[string]int{}
	captureStdout(t, func() {
		for seed := range fights {
			champ := en.NewChamp(core.NewRng(uint64(seed)))
			g.foes = []*en.Enemy{champ}
			champ.Allies = &g.foes

			prev := ""
			for range turns {
				move := champMove(champ.Intent(g.player))
				if prev == after && move != "Taunt" {
					counts[move]++
				}
				prev = move
				champ.TakeTurn(g.player, g.rng)
			}
		}
	})
	return counts
}

func fraction(counts map[string]int, name string) float64 {
	total := 0
	for _, n := range counts {
		total += n
	}
	if total == 0 {
		return 0
	}
	return float64(counts[name]) / float64(total)
}

// A move the Champ may not repeat hands its whole share to the next move in the
// chain, not to all the others in proportion. Heavy Slash is worth 45 of the
// 100 points, so barring it should push Face Slap from 25% to about 70% — under
// the old renormalising scheme it only reached about 45%.
func TestChamp_BarredMoveGivesItsShareToTheNextInTheChain(t *testing.T) {
	counts := champFollowUps(t, "Heavy Slash", 3000, 5)

	if len(counts) == 0 {
		t.Fatal("no Heavy Slash follow-ups sampled")
	}
	if counts["Heavy Slash"] != 0 {
		t.Fatalf("the Champ must never repeat a move, saw %d Heavy Slash repeats", counts["Heavy Slash"])
	}

	faceSlap := fraction(counts, "Face Slap")
	if faceSlap < 0.60 {
		t.Errorf("expected Face Slap to inherit Heavy Slash's whole share (~70%%), got %.1f%% — counts %v",
			faceSlap*100, counts)
	}
	// The other two keep their own 15 points and gain nothing.
	if got := fraction(counts, "Defensive Stance"); got > 0.25 {
		t.Errorf("expected Defensive Stance to stay near 15%%, got %.1f%% — counts %v", got*100, counts)
	}
	if got := fraction(counts, "Gloat"); got > 0.25 {
		t.Errorf("expected Gloat to stay near 15%%, got %.1f%% — counts %v", got*100, counts)
	}
}

// The Champ's Anger sheds "every debuff", and a docked stat is one: it used to
// roar off the Weak and go on swinging four Strength down.
func TestChamp_AngerShedsADockedStrength(t *testing.T) {
	g := newBossTestGame(t)
	champ := en.NewChamp(g.rng)
	g.foes = []*en.Enemy{champ}
	champ.Allies = &g.foes
	g.player.HP, g.player.MAX_HP = 5000, 5000

	// Below half it rages, and the rage opens with Anger.
	champ.HP = champ.MAX_HP / 3
	champ.Strength = -4
	g.player.ApplyBuff(&champ.Combatant, core.BuffWeak, 3)

	var out string
	for range 4 {
		out = captureStdout(t, func() { g.runEnemyTurns() })
		if strings.Contains(out, "roars") {
			break
		}
		champ.HP = champ.MAX_HP / 3 // keep it enraged, and alive
	}
	if !strings.Contains(out, "roars") {
		t.Fatalf("expected the Champ to reach Anger, last turn was:\n%s", out)
	}

	if champ.Strength != 6 {
		t.Fatalf("expected the Disarm shed and 6 Strength gained, got %d", champ.Strength)
	}
	if champ.HasPower(core.PowerWeak) {
		t.Fatalf("expected the Weak shrugged off, powers: %v", champ.PowerSummaries())
	}
}

// The chain runs the other way too: barring Face Slap feeds Heavy Slash.
func TestChamp_BarringFaceSlapFeedsHeavySlash(t *testing.T) {
	counts := champFollowUps(t, "Face Slap", 3000, 5)

	if counts["Face Slap"] != 0 {
		t.Fatalf("the Champ must never repeat a move, saw %d Face Slap repeats", counts["Face Slap"])
	}
	if got := fraction(counts, "Heavy Slash"); got < 0.60 {
		t.Errorf("expected Heavy Slash to inherit Face Slap's share (~70%%), got %.1f%% — counts %v",
			got*100, counts)
	}
}

// Whatever the roll, the Champ never uses the same move twice running.
func TestChamp_NeverRepeatsAMove(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 1_000_000, 1_000_000

	captureStdout(t, func() {
		for seed := range 300 {
			champ := en.NewChamp(core.NewRng(uint64(seed)))
			g.foes = []*en.Enemy{champ}
			champ.Allies = &g.foes

			prev := ""
			for turn := range 12 {
				move := champMove(champ.Intent(g.player))
				if move == prev {
					t.Fatalf("seed %d turn %d: repeated %s", seed, turn, move)
				}
				prev = move
				champ.TakeTurn(g.player, g.rng)
			}
		}
	})
}

// woundLine is what Painful Stabs says when it leaves one.
const woundLine = "  Painful Stabs adds a Wound to your discard.\n"

// assertWoundsFollowTheHPTheyCost checks that every Wound is announced by the
// hit that caused it: the line before it is the HP that stab took off. A Wound
// reported anywhere else — a total at the end of the flurry — cannot be read
// back to the stab it came from.
func assertWoundsFollowTheHPTheyCost(t *testing.T, out string) {
	t.Helper()
	lines := strings.Split(out, "\n")
	for i, line := range lines {
		if line+"\n" != woundLine {
			continue
		}
		if i == 0 || !strings.Contains(lines[i-1], "loses") || !strings.Contains(lines[i-1], "HP") {
			t.Fatalf("expected the Wound on line %d to follow the HP it cost, got:\n%s", i+1, out)
		}
	}
}

// Painful Stabs answers unblocked damage, so a flurry the player stands behind
// enough Block for costs them nothing: no Wounds, and no line claiming any.
func TestBookOfStabbing_ABlockedFlurryLeavesNoWounds(t *testing.T) {
	g, _ := newTestGame(t)
	book := en.NewBookOfStabbing(g.rng)
	g.foes = []*en.Enemy{book}
	g.player.HP, g.player.MAX_HP = 200, 200

	// The opening move is always Multi Stab: two stabs of 6, both absorbed.
	g.player.Block = 12
	out := captureStdout(t, func() { g.runEnemyTurns() })

	if got := countCardsNamed(g.player.DiscardPile, "Wound"); got != 0 {
		t.Fatalf("expected a fully blocked flurry to leave no Wounds, got %d", got)
	}
	if strings.Contains(out, woundLine) {
		t.Fatalf("expected no Wound line for a blocked flurry, got:\n%s", out)
	}
	if g.player.HP != 200 {
		t.Fatalf("expected the Block to have eaten the whole flurry, HP is %d", g.player.HP)
	}
}

// Block that runs out mid-flurry pays for the stabs it stopped and no more: one
// Wound for each that got through.
func TestBookOfStabbing_OnlyTheStabsThatGetThroughLeaveWounds(t *testing.T) {
	g, _ := newTestGame(t)
	book := en.NewBookOfStabbing(g.rng)
	g.foes = []*en.Enemy{book}
	g.player.HP, g.player.MAX_HP = 200, 200

	// Enough Block for the first of Multi Stab's two stabs, none for the second.
	g.player.Block = 6
	out := captureStdout(t, func() { g.runEnemyTurns() })

	if got := countCardsNamed(g.player.DiscardPile, "Wound"); got != 1 {
		t.Fatalf("expected one Wound for the one stab that landed, got %d", got)
	}
	if got := strings.Count(out, woundLine); got != 1 {
		t.Fatalf("expected one Wound line for the one stab that landed, got %d:\n%s", got, out)
	}
	assertWoundsFollowTheHPTheyCost(t, out)
}

// advanceToBigStab drives enemy turns until the Book's next move is Big Stab,
// keeping the player behind enough Block that nothing gets through on the way.
// Multi Stab cannot come three times running, so it never takes long.
func advanceToBigStab(t *testing.T, g *Game, book *en.Enemy) {
	t.Helper()
	for range 8 {
		if strings.Contains(book.Intent(g.player), "Big Stab") {
			return
		}
		g.player.Block = 500
		runEnemyPhase(t, g)
	}
	t.Fatal("expected the Book to line up a Big Stab within 8 turns")
}

// The single stab is the same rule: blocked, it leaves nothing behind.
func TestBookOfStabbing_ABlockedBigStabLeavesNoWound(t *testing.T) {
	g, _ := newTestGame(t)
	book := en.NewBookOfStabbing(g.rng)
	g.foes = []*en.Enemy{book}
	g.player.HP, g.player.MAX_HP = 200, 200
	advanceToBigStab(t, g, book)

	g.player.Block = 100
	out := captureStdout(t, func() { g.runEnemyTurns() })

	if got := countCardsNamed(g.player.DiscardPile, "Wound"); got != 0 {
		t.Fatalf("expected a blocked Big Stab to leave no Wound, got %d", got)
	}
	if strings.Contains(out, woundLine) {
		t.Fatalf("expected no Wound line for a blocked Big Stab, got:\n%s", out)
	}
}

// Unblocked, it still costs the Wound it always did.
func TestBookOfStabbing_AnUnblockedBigStabLeavesItsWound(t *testing.T) {
	g, _ := newTestGame(t)
	book := en.NewBookOfStabbing(g.rng)
	g.foes = []*en.Enemy{book}
	g.player.HP, g.player.MAX_HP = 200, 200
	advanceToBigStab(t, g, book)

	g.player.Block = 0
	out := captureStdout(t, func() { g.runEnemyTurns() })

	if got := countCardsNamed(g.player.DiscardPile, "Wound"); got != 1 {
		t.Fatalf("expected one Wound from the stab that landed, got %d", got)
	}
	if got := strings.Count(out, woundLine); got != 1 {
		t.Fatalf("expected the Big Stab to announce its one Wound, got %d:\n%s", got, out)
	}
	assertWoundsFollowTheHPTheyCost(t, out)
}

// The Gremlin Leader fights from behind its gremlins: the two it starts with
// are listed ahead of it, and the ones it rallies join them there. Appending
// them to the end of the room left the leader standing in the middle of its own
// reinforcements — and being offered as a target before half of them.
func TestSummonsJoinInFrontOfWhateverCalledThem(t *testing.T) {
	g := newBossTestGame(t)
	g.foes = en.NewGremlinLeaderEncounter(g.rng)
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	leader := g.foes[len(g.foes)-1]
	if leader.Name != "Gremlin Leader" {
		t.Fatalf("expected the leader behind its gremlins, the room is %v", g.foes)
	}
	// Clear the room so the next turn is certainly a Rally.
	g.foes = []*en.Enemy{leader}
	leader.Allies = &g.foes

	for range 6 {
		captureStdout(t, func() { g.runEnemyTurns() })
		if len(g.foes) > 1 {
			break
		}
	}
	if len(g.foes) < 2 {
		t.Fatal("expected the leader to rally at least one gremlin")
	}
	if got := g.foes[len(g.foes)-1]; got != leader {
		t.Fatalf("expected the leader to stay behind its gremlins, the room is %v", g.foes)
	}
}
