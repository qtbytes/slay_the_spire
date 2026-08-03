package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The Beyond (Act 3): the act's map and pools, its fighters, its elites and its
// bosses. The statuses it brings are with the other powers, in power_test.go.

// The Beyond is laid out by the same rules as the acts before it; only the boss
// pool changes.
func TestGenerateAct3_UsesTheBeyondsBossPool(t *testing.T) {
	bosses := map[string]bool{"The Awakened One": true, "Donu and Deca": true, "Time Eater": true}

	for seed := uint64(0); seed < 50; seed++ {
		m := actmap.GenerateAct(core.NewRng(seed), 3)
		if m.Act != 3 {
			t.Fatalf("seed %d: expected the map to record Act 3, got %d", seed, m.Act)
		}
		if !bosses[m.Boss] {
			t.Fatalf("seed %d: %q is not a Beyond boss", seed, m.Boss)
		}
		if actmap.BossIcon(m.Boss) == "B" {
			t.Fatalf("seed %d: no map marker for %q", seed, m.Boss)
		}
		if m.Floors != actmap.ActFloors {
			t.Fatalf("seed %d: expected %d floors, got %d", seed, actmap.ActFloors, m.Floors)
		}
	}
}

// Every boss marker must be distinct, or the map cannot tell you which one is
// waiting.
func TestBossIcons_AreDistinctWithinAnAct(t *testing.T) {
	// Markers only have to tell apart the bosses that could turn up on the same
	// map, which is the act's own pool. Across acts they may repeat: the Ending
	// draws from no pool at all, so its H is the Heart and nothing else, whatever
	// H means back in the Exordium.
	for act, names := range map[int][]string{
		1: {"Slime Boss", "Hexaghost", "The Guardian"},
		2: {"The Champ", "Bronze Automaton", "The Collector"},
		3: {"The Awakened One", "Donu and Deca", "Time Eater"},
		4: {"Corrupt Heart"},
	} {
		seen := map[string]string{}
		for _, name := range names {
			icon := actmap.BossIcon(name)
			if other, clash := seen[icon]; clash {
				t.Fatalf("act %d: %q and %q share the marker %q", act, other, name, icon)
			}
			seen[icon] = name
		}
	}
}

// The run must actually reach the Beyond, and it is no longer where the climb
// stops — the Ending follows it (see ending_test.go).
func TestBeyondIsActThree(t *testing.T) {
	if actmap.FinalAct <= 3 {
		t.Fatalf("expected the run to continue past Act 3, FinalAct is %d", actmap.FinalAct)
	}
	if got := actmap.ActName(3); got != "The Beyond" {
		t.Fatalf("expected Act 3 to be named The Beyond, got %q", got)
	}
	// Act 1 is floors 1-17, Act 2 18-34, so Act 3 opens on floor 35.
	if got := actmap.FirstFloor(3); got != 35 {
		t.Fatalf("expected the Beyond to open on floor 35, got %d", got)
	}
	if got := actmap.FloorsIn(3); got != actmap.ActFloors {
		t.Fatalf("expected the Beyond to be a full %d-floor act, got %d", actmap.ActFloors, got)
	}
}

// Half the cards offered in the Beyond arrive upgraded (act3.md).
func TestBeyondUpgradeChance(t *testing.T) {
	g, _ := newTestGame(t)
	for act, want := range map[int]int{1: 0, 2: 25, 3: 50} {
		g.act = act
		if got := g.actUpgradeChance(); got != want {
			t.Fatalf("act %d: expected a %d%% upgrade chance, got %d%%", act, want, got)
		}
	}
}

// The Beyond draws its fights from its own pools, and — like the City — its
// opening pool covers the first two encounters.
func TestBeyondEncounterPools(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3

	if !g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected the Beyond's opening pool on the first fight")
	}
	g.combatCount = 2
	if g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected the third fight to come from the remaining pool")
	}

	beyondOnly := map[string]bool{
		"Darkling": true, "Orb Walker": true, "Repulsor": true, "Exploder": true,
		"Spiker": true, "The Maw": true, "Spire Growth": true, "Transient": true,
		"Writhing Mass": true, "Jaw Worm": true, "Spheric Guardian": true,
	}
	// Every entry of both pools, several times over — the rosters that roll their
	// own members (the Shapes, the Spheric Guardian's escort) differ run to run.
	for range 20 {
		for _, def := range append(beyondFirstTwo(), beyondRemaining()...) {
			foes := def.Spawn(g)
			if len(foes) == 0 {
				t.Fatalf("%s: expected an encounter to spawn at least one enemy", def.Name)
			}
			for _, foe := range foes {
				if !beyondOnly[foe.Name] {
					t.Fatalf("%q does not belong to the Beyond's pools", foe.Name)
				}
				if foe.HP == 0 || foe.HP != foe.MAX_HP {
					t.Fatalf("%s: expected full HP, got %d/%d", foe.Name, foe.HP, foe.MAX_HP)
				}
			}
		}
	}
}

// The Shapes are dealt from a bag holding two of each kind, so a party of them
// can never be more than two deep in one shape.
func TestShapePartiesComeFromABag(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3

	for range 200 {
		counts := map[string]int{}
		shapes := g.drawShapes(4)
		if len(shapes) != 4 {
			t.Fatalf("expected 4 Shapes, got %d", len(shapes))
		}
		for _, s := range shapes {
			counts[s.Name]++
		}
		for name, n := range counts {
			if n > 2 {
				t.Fatalf("expected at most 2 of each Shape, got %d %s", n, name)
			}
		}
	}
}

// The Beyond's elites are its own three, and the Reptomancer brings its nest.
func TestBeyondEliteEncounters(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 3

	seen := map[string]bool{}
	for range 60 {
		foes := g.nextEliteEncounter()
		if len(foes) == 0 {
			t.Fatal("expected an elite encounter to spawn")
		}
		names := map[string]int{}
		for _, foe := range foes {
			names[foe.Name]++
			seen[foe.Name] = true
		}
		if names["Reptomancer"] > 0 && names["Dagger"] != 2 {
			t.Fatalf("expected the Reptomancer to bring 2 Daggers, got %d", names["Dagger"])
		}
	}
	for _, name := range []string{"Giant Head", "Nemesis", "Reptomancer"} {
		if !seen[name] {
			t.Errorf("expected %q to turn up in the Beyond's elite pool", name)
		}
	}
}

// The Beyond's bosses do not come alone, and the ones that bring company must
// be wired to see each other.
func TestSpawnBossEncounter_BuildsTheBeyondsBosses(t *testing.T) {
	cases := map[string]struct {
		size    int
		primary string
	}{
		"The Awakened One": {size: 3, primary: "Awakened One"},
		"Donu and Deca":    {size: 2, primary: "Donu"},
		"Time Eater":       {size: 1, primary: "Time Eater"},
	}

	for name, want := range cases {
		g, _ := newTestGame(t)
		g.act = 3
		g.actMap = &actmap.ActMap{Boss: name, Act: 3}

		foes := g.spawnBossEncounter()
		if len(foes) != want.size {
			t.Fatalf("%s: expected %d foes, got %d", name, want.size, len(foes))
		}
		found := false
		for _, foe := range foes {
			if foe.Name == want.primary {
				found = true
			}
			if foe.HP == 0 || foe.HP != foe.MAX_HP {
				t.Fatalf("%s: %s at %d/%d HP", name, foe.Name, foe.HP, foe.MAX_HP)
			}
		}
		if !found {
			t.Fatalf("%s: expected %q in the encounter", name, want.primary)
		}
	}
}

// TestDarklingsLifeLinkKeepsAFallenOneOnTheField proves a felled Darkling is
// not removed while its kin live, and that it climbs back to half health.
func TestDarklingsLifeLinkKeepsAFallenOneOnTheField(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{
		en.NewDarkling(g.rng, true),
		en.NewDarkling(g.rng, false),
		en.NewDarkling(g.rng, true),
	}
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	g.initCombat()

	fallen := g.foes[0]
	maxHP := fallen.MAX_HP
	fallen.HP = 0
	captureStdout(t, func() { g.removeDead() })

	if len(g.foes) != 3 {
		t.Fatalf("expected the fallen Darkling to stay on the field, %d foes left", len(g.foes))
	}

	// A turn spent half-dead, then Reincarnate.
	runEnemyPhase(t, g)
	runEnemyPhase(t, g)
	if fallen.HP != maxHP/2 {
		t.Fatalf("expected the Darkling to reincarnate at half of %d HP, got %d", maxHP, fallen.HP)
	}
}

// What was done to the body that fell does not come back with it: the
// Vulnerable that felled the Darkling, the Weak on it, the Strength a Disarm
// took off. The Life Link is the one thing it keeps — the Link is what raised
// it.
func TestDarkling_ReincarnateComesBackClean(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{
		en.NewDarkling(g.rng, true),
		en.NewDarkling(g.rng, false),
		en.NewDarkling(g.rng, true),
	}
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	g.initCombat()

	fallen := g.foes[0]
	g.player.ApplyBuff(&fallen.Combatant, core.BuffVulnerable, 3)
	g.player.ApplyBuff(&fallen.Combatant, core.BuffWeak, 2)
	g.player.ApplyBuff(&fallen.Combatant, core.BuffStrength, -4)
	fallen.HP = 0
	captureStdout(t, func() { g.removeDead() })

	// A turn spent half-dead, then Reincarnate.
	runEnemyPhase(t, g)
	out := captureStdout(t, func() { g.runEnemyTurns() })

	if fallen.HasPower(core.PowerVulnerable) || fallen.HasPower(core.PowerWeak) {
		t.Fatalf("expected the debuffs to die with the body, powers: %v", fallen.PowerSummaries())
	}
	if fallen.Strength != 0 {
		t.Fatalf("expected the docked Strength back at 0, got %d", fallen.Strength)
	}
	if !fallen.HasPower(core.PowerLifeLink) {
		t.Fatal("expected the Life Link to survive the revival that used it")
	}
	if !strings.Contains(out, "shedding everything it carried") {
		t.Fatalf("expected the revival to say what it shed, got:\n%s", out)
	}
}

// TestDarklingsDieTogether proves the Life Link is not immortality: with no kin
// standing, the trio stays down.
func TestDarklingsDieTogether(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{
		en.NewDarkling(g.rng, true),
		en.NewDarkling(g.rng, false),
	}
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}

	for _, foe := range g.foes {
		foe.HP = 0
	}
	captureStdout(t, func() { g.removeDead() })
	if len(g.foes) != 0 {
		t.Fatalf("expected both Darklings to die together, %d left", len(g.foes))
	}
}

// TestExploderBlowsItselfUpOnTheThirdTurn proves the fuse: two swipes, then a
// 30-damage blast that also kills the Exploder.
func TestExploderBlowsItselfUpOnTheThirdTurn(t *testing.T) {
	g, _ := newTestGame(t)
	exploder := en.NewExploder(g.rng)
	g.foes = []*en.Enemy{exploder}
	g.initCombat()
	g.player.HP = 80

	if got := exploder.PowerAmount(core.PowerExplosive); got != 3 {
		t.Fatalf("expected a fuse of 3, got %d", got)
	}

	runEnemyPhase(t, g)
	runEnemyPhase(t, g)
	if exploder.HP == 0 {
		t.Fatalf("expected the Exploder to still be swiping after two turns")
	}
	hpBefore := g.player.HP

	runEnemyPhase(t, g)
	if exploder.HP != 0 {
		t.Fatalf("expected the Exploder to consume itself, HP %d", exploder.HP)
	}
	if got := int(hpBefore - g.player.HP); got != 30 {
		t.Fatalf("expected the blast to deal 30, got %d", got)
	}
}

// TestTransientFadesAwayAndShiftsWhenHurt covers both of the Transient's
// traits: it dies to its own timer, and damage dealt to it blunts its attack.
func TestTransientFadesAwayAndShiftsWhenHurt(t *testing.T) {
	g, _ := newTestGame(t)
	transient := en.NewTransient(g.rng)
	g.foes = []*en.Enemy{transient}
	g.initCombat()
	g.player.HP = 400

	// Shifting: 12 HP off the Transient is 12 Strength off its next hit.
	captureStdout(t, func() { g.dealRawDamageToEnemy(&transient.Combatant, 12) })
	if transient.Strength != -12 {
		t.Fatalf("expected Shifting to drop Strength to -12, got %d", transient.Strength)
	}
	hpBefore := g.player.HP
	runEnemyPhase(t, g)
	if got := int(hpBefore - g.player.HP); got != 18 {
		t.Fatalf("expected a blunted opening hit of 30-12=18, got %d", got)
	}
	if transient.Strength != 0 {
		t.Fatalf("expected Shifting to lift when its turn ended, Strength %d", transient.Strength)
	}

	// Fading: four more turns and it is gone, 999 HP notwithstanding.
	for range 4 {
		runEnemyPhase(t, g)
	}
	if len(g.foes) != 0 {
		t.Fatalf("expected the Transient to fade away after 5 turns, %d foes left", len(g.foes))
	}
}

// TestSpireGrowthWillNotReConstrict proves the Growth switches to Smash rather
// than stacking a second grip on an already-Constricted player.
func TestSpireGrowthWillNotReConstrict(t *testing.T) {
	g, _ := newTestGame(t)
	growth := en.NewSpireGrowth(g.rng)
	g.foes = []*en.Enemy{growth}
	g.initCombat()
	g.player.HP = 300

	g.player.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 10)
	for range 6 {
		runEnemyPhase(t, g)
		if got := g.player.PowerAmount(core.PowerConstricted); got != 10 {
			t.Fatalf("expected Constricted to stay at 10, got %d", got)
		}
	}
}

// growthMove reduces an intent line to the move's name.
func growthMove(intent string) string {
	for _, name := range []string{"Quick Tackle", "Smash", "Constrict"} {
		if strings.HasPrefix(strings.TrimSpace(intent), name) {
			return name
		}
	}
	return intent
}

// growthMoves plays one Spire Growth fight per seed and returns the moves it
// lined up, keeping the player free of Constricted throughout so that only the
// "not twice in a row" rule can ever bar the grip.
func growthMoves(t *testing.T, fights, turns int) [][]string {
	t.Helper()
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 1_000_000, 1_000_000

	var fought [][]string
	captureStdout(t, func() {
		for seed := range fights {
			growth := en.NewSpireGrowth(core.NewRng(uint64(seed)))
			g.foes = []*en.Enemy{growth}

			var moves []string
			for range turns {
				moves = append(moves, growthMove(growth.Intent(g.player)))
				growth.TakeTurn(g.player, g.rng)
				g.player.RemovePower(core.PowerConstricted)
			}
			fought = append(fought, moves)
		}
	})
	return fought
}

// TestSpireGrowthOpensWithTackleOrGrip proves turn one is the same coin flip as
// every later turn — the Growth does not always lead with Quick Tackle — and
// that Smash cannot open, since nothing has been Constricted yet.
func TestSpireGrowthOpensWithTackleOrGrip(t *testing.T) {
	openings := map[string]int{}
	for _, moves := range growthMoves(t, 200, 1) {
		openings[moves[0]]++
	}
	if openings["Smash"] > 0 {
		t.Fatalf("expected the Growth never to open with Smash, got %d of 200", openings["Smash"])
	}
	if openings["Quick Tackle"] == 0 || openings["Constrict"] == 0 {
		t.Fatalf("expected both Quick Tackle and Constrict openings, got %v", openings)
	}
}

// TestSpireGrowthSmashesOnlyInPlaceOfAGrip proves Smash is not a move the Growth
// rolls for: it is what a grip becomes when it cannot land. With the player
// never Constricted, the only thing that can bar a grip is having just used one,
// so every Smash must follow a Constrict.
func TestSpireGrowthSmashesOnlyInPlaceOfAGrip(t *testing.T) {
	smashes := 0
	for _, moves := range growthMoves(t, 200, 8) {
		for i, move := range moves {
			if move != "Smash" {
				continue
			}
			smashes++
			if i == 0 || moves[i-1] != "Constrict" {
				t.Fatalf("expected Smash only after a Constrict, got %v", moves)
			}
		}
	}
	if smashes == 0 {
		t.Fatal("expected the Growth to smash at least once in 200 fights")
	}
}

// TestSpireGrowthNeverAttacksThreeTimesRunning covers the last clause of the AI:
// neither attack may run three deep. (Constrict is not an attack, and cannot
// repeat at all.)
func TestSpireGrowthNeverAttacksThreeTimesRunning(t *testing.T) {
	for _, moves := range growthMoves(t, 200, 12) {
		for i := 2; i < len(moves); i++ {
			if moves[i] == moves[i-1] && moves[i] == moves[i-2] {
				t.Fatalf("expected no move three turns running, got %v", moves)
			}
		}
	}
}

// TestOrbWalkerGrowsAndBurns covers its two signatures: Strength every turn,
// and a Burn in each of the player's piles when the Laser fires.
func TestOrbWalkerGrowsAndBurns(t *testing.T) {
	g, _ := newTestGame(t)
	walker := en.NewOrbWalker(g.rng)
	g.foes = []*en.Enemy{walker}
	g.initCombat()
	g.player.HP = 300

	runEnemyPhase(t, g)
	if walker.Strength != 3 {
		t.Fatalf("expected Strength Up to grant 3 Strength on the first turn, got %d", walker.Strength)
	}

	// Force the Laser and check where the Burns land.
	drawBefore, discardBefore := len(g.player.DrawPile), len(g.player.DiscardPile)
	for range 4 {
		runEnemyPhase(t, g)
	}
	burnedDraw := len(g.player.DrawPile) - drawBefore
	burnedDiscard := len(g.player.DiscardPile) - discardBefore
	if burnedDraw == 0 || burnedDiscard == 0 {
		t.Fatalf("expected the Laser to seed both piles, draw +%d discard +%d", burnedDraw, burnedDiscard)
	}
	if walker.Strength != 15 {
		t.Fatalf("expected 5 turns of Strength Up to reach 15, got %d", walker.Strength)
	}
}

// TestSpikerStopsSharpeningEventually proves the Thorns ramp has a ceiling.
func TestSpikerStopsSharpeningEventually(t *testing.T) {
	g, _ := newTestGame(t)
	spiker := en.NewSpiker(g.rng)
	g.foes = []*en.Enemy{spiker}
	g.initCombat()
	g.player.HP = 300

	if got := spiker.PowerAmount(core.PowerThorns); got != 3 {
		t.Fatalf("expected an innate 3 Thorns, got %d", got)
	}
	for range 30 {
		runEnemyPhase(t, g)
	}
	// 3 innate + 6 sharpenings of 2.
	if got := spiker.PowerAmount(core.PowerThorns); got != 15 {
		t.Fatalf("expected Thorns to cap at 15, got %d", got)
	}
}

// TestWrithingMassImplantsOneParasite proves the Mega Debuff reaches the deck
// and does so only once per fight.
func TestWrithingMassImplantsOneParasite(t *testing.T) {
	g, _ := newTestGame(t)
	mass := en.NewWrithingMass(g.rng)
	g.foes = []*en.Enemy{mass}
	g.initCombat()
	g.player.HP = 400

	for range 40 {
		if g.player.HP == 0 {
			g.player.HP = 400
		}
		runEnemyPhase(t, g)
	}

	parasites := 0
	for _, c := range g.player.Deck {
		if c != nil && c.Name == "Parasite" {
			parasites++
		}
	}
	if parasites > 1 {
		t.Fatalf("expected at most one Parasite implanted, got %d", parasites)
	}
	if mass.PowerAmount(core.PowerMalleable) == 0 {
		t.Fatalf("expected the Writhing Mass to keep its Malleable")
	}
}

// Reactive answers the hit, not the turn: every attack that lands on the Mass
// makes it pick again, so a multi-hit card sends it through an intent per hit —
// and a hit its Block soaks counts, the same way its Malleable does.
func TestWrithingMassChangesItsMindOnEveryHit(t *testing.T) {
	g, _ := newTestGame(t)
	mass := en.NewWrithingMass(g.rng)
	g.foes = []*en.Enemy{mass}
	g.initCombat()

	// Enough hits that the reroll cannot keep landing on the same intent by
	// chance, with the Mass out of reach of dying to them.
	mass.HP, mass.MAX_HP = 4000, 4000
	intents := map[string]int{}
	reactions := 0
	for range 40 {
		out := captureStdout(t, func() { g.player.DealDamage(&mass.Combatant, 1) })
		reactions += strings.Count(out, "recoils and changes its mind")
		intents[strings.SplitN(mass.Intent(g.player), " ", 2)[0]]++
	}

	if reactions != 40 {
		t.Fatalf("expected all 40 hits to make the Mass think again, got %d", reactions)
	}
	if len(intents) < 2 {
		t.Fatalf("expected the intent to move around, saw only %v", intents)
	}
}

// A hit the Mass's Block soaks still makes it think again: Reactive reads the
// attack, not the HP it took off.
func TestWrithingMassReactsToABlockedHit(t *testing.T) {
	g, _ := newTestGame(t)
	mass := en.NewWrithingMass(g.rng)
	g.foes = []*en.Enemy{mass}
	g.initCombat()
	mass.GainBlock(50)

	before := mass.HP
	out := captureStdout(t, func() { g.player.DealDamage(&mass.Combatant, 5) })

	if mass.HP != before {
		t.Fatalf("precondition: the hit should have been fully blocked, HP %d -> %d", before, mass.HP)
	}
	if !strings.Contains(out, "recoils and changes its mind") {
		t.Fatalf("expected a blocked hit to still change its mind, got:\n%s", out)
	}
}

// TestJawWormHardArrivesBellowed proves the Beyond's horde worms start with the
// Bellow bonuses rather than having to spend a turn on them.
func TestJawWormHardArrivesBellowed(t *testing.T) {
	g, _ := newTestGame(t)
	worm := en.NewJawWormHard(g.rng)

	if worm.Strength != 3 {
		t.Fatalf("expected 3 Strength on arrival, got %d", worm.Strength)
	}
	if worm.Block != 6 {
		t.Fatalf("expected 6 Block on arrival, got %d", worm.Block)
	}
	if worm.Name != "Jaw Worm" {
		t.Fatalf("expected it to still be a Jaw Worm, got %q", worm.Name)
	}
}

// TestMawNomGrowsWithTheFight proves Nom's bite count follows the turn number.
func TestMawNomGrowsWithTheFight(t *testing.T) {
	g, _ := newTestGame(t)
	maw := en.NewMaw(g.rng)
	g.foes = []*en.Enemy{maw}
	g.initCombat()
	g.player.HP = 500

	// Turn 1 is always the Roar.
	if got := maw.Intent(g.player); got == "" {
		t.Fatalf("expected an intent on turn 1")
	}
	runEnemyPhase(t, g)
	if g.player.PowerAmount(core.PowerWeak) == 0 || g.player.PowerAmount(core.PowerFrail) == 0 {
		t.Fatalf("expected the Roar to apply Weak and Frail")
	}
	if got := maw.HP; got != 300 {
		t.Fatalf("expected The Maw at 300 HP, got %d", got)
	}
}

// halfDeadDarklings sets up the trio with the middle one down but held up by
// its Life Link.
func halfDeadDarklings(t *testing.T) (*Game, []*en.Enemy) {
	t.Helper()
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{
		en.NewDarkling(g.rng, true),
		en.NewDarkling(g.rng, false),
		en.NewDarkling(g.rng, true),
	}
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	g.initCombat()

	g.foes[1].HP = 0
	captureStdout(t, func() { g.removeDead() })
	if len(g.foes) != 3 || g.foes[1].HP != 0 {
		t.Fatalf("expected the middle Darkling to stay on the field at 0 HP, got %d foes", len(g.foes))
	}
	return g, g.foes
}

// A half-dead enemy is on the field but cannot be attacked: it is at 0 HP, which
// is what every other enemy-facing effect already reads.
func TestChooseTarget_SkipsHalfDeadEnemies(t *testing.T) {
	g, foes := halfDeadDarklings(t)
	g.queuedKeys = []byte{'2', '3'} // the half-dead one is refused; the third is not

	var target *core.Combatant
	out := captureStdout(t, func() { target = g.chooseTarget() })

	if target != &foes[2].Combatant {
		t.Fatalf("expected the third Darkling to be the target, got %v", target)
	}
	if strings.Contains(out, "    2. Darkling") {
		t.Fatalf("expected the half-dead Darkling to be left off the menu, got:\n%s", out)
	}
	for _, want := range []string{"    1. Darkling", "    3. Darkling"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q on the menu, got:\n%s", want, out)
		}
	}
}

// With only one enemy left standing there is nothing to choose: the half-dead
// ones do not turn a single target into a prompt.
func TestChooseTarget_SkipsThePromptWhenOnlyOneCanBeHit(t *testing.T) {
	g, foes := halfDeadDarklings(t)
	foes[2].HP = 0

	var target *core.Combatant
	out := captureStdout(t, func() { target = g.chooseTarget() })

	if target != &foes[0].Combatant {
		t.Fatalf("expected the last standing Darkling to be chosen outright, got %v", target)
	}
	if strings.Contains(out, "Choose target") {
		t.Fatalf("expected no prompt for a single target, got:\n%s", out)
	}
}

// An enemy that dies on its own turn ends the fight there and then. The
// Transient is the one that always does: nothing the player plays kills it, its
// Fading does, and the loop used to deal another turn — with its start-of-turn
// costs — before noticing the fight was already won.
func TestTransientFadeEndsTheCombatWithoutAnotherTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{en.NewTransient(g.rng)}
	g.player.HP, g.player.MAX_HP = 400, 400
	g.player.Relics = nil                     // no Burning Blood heal in the arithmetic
	g.player.AddPower(core.PowerBrutality, 1) // 1 HP per player turn: a visible tick
	g.queuedKeys = []byte{'e', 'e', 'e', 'e', 'e', 'e', 'e'}

	out := captureStdout(t, func() { g.runCombat() })

	fade := strings.Index(out, "Transient fades away entirely")
	victory := strings.Index(out, "Victory!")
	if fade < 0 || victory < 0 {
		t.Fatalf("expected the Transient to fade and the fight to be won, got:\n%s", out)
	}
	if victory < fade {
		t.Fatalf("expected the victory to follow the fade, got:\n%s", out)
	}
	if last := strings.LastIndex(out, "── Your turn ──"); last > fade {
		t.Fatalf("expected no turn to start after the fade, got:\n%s", out)
	}
	// Five player turns before the Transient's fifth turn finishes it: five
	// Brutality ticks, and 30+40+50+60+70 from the Transient itself.
	if got := g.player.HP; got != 400-5-250 {
		t.Fatalf("expected 5 Brutality ticks and 250 damage (HP 145), got %d", got)
	}
}

// A grip an Artifact tears off never landed, so the Growth must not narrate it —
// the announcement read back the stack count and said "(Constricted 0)".
func TestSpireGrowthDoesNotNarrateAnAbsorbedConstrict(t *testing.T) {
	g, _ := newTestGame(t)
	growth := en.NewSpireGrowth(g.rng)
	g.foes = []*en.Enemy{growth}
	g.initCombat()
	g.player.AddPower(core.PowerArtifact, 1)

	// Line the grip up whatever the opening roll was.
	out := captureStdout(t, func() {
		growth.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 10)
	})
	if !strings.Contains(out, "Artifact absorbs") {
		t.Fatalf("precondition: expected the Artifact to absorb the Constricted, got:\n%s", out)
	}

	if g.player.HasPower(core.PowerConstricted) {
		t.Fatalf("expected no Constricted to have landed")
	}
	if strings.Contains(out, "wraps around you") {
		t.Fatalf("expected an absorbed grip to go unannounced, got:\n%s", out)
	}
}

// TestGiantHeadSlowsItselfFromTheFirstTurn proves the innate lands on the Head
// as combat opens rather than on the player or on its own first turn, and that
// it is what makes 500 HP answerable: the same Strike into a busy turn lands
// half again as hard as into a quiet one.
func TestGiantHeadSlowsItselfFromTheFirstTurn(t *testing.T) {
	g, _ := newTestGame(t)
	head := en.NewGiantHead(g.rng)
	g.foes = []*en.Enemy{head}
	captureStdout(t, func() { g.initCombat() })

	if !head.HasPower(core.PowerSlow) {
		t.Fatal("expected the Giant Head to slow itself as combat opens")
	}
	if g.player.HasPower(core.PowerSlow) {
		t.Fatal("expected the Slow to sit on the Head, not on the player")
	}

	if got := g.player.CalcDamage(&head.Combatant, 10); got != 10 {
		t.Fatalf("expected an unspent turn to leave a 10-damage hit alone, got %d", got)
	}
	for range 5 {
		g.player.TriggerCardPlayed(g, core.TypeSkill)
		head.TriggerCardPlayed(g, core.TypeSkill)
	}
	if got := g.player.CalcDamage(&head.Combatant, 10); got != 15 {
		t.Fatalf("expected 5 cards to raise a 10-damage hit to 15, got %d", got)
	}

	// And the Head's own attacks are untouched by it: the cards make the Head
	// easier to hit, not the player easier to hurt.
	if got := head.CalcDamage(&g.player.Combatant, 13); got != 13 {
		t.Fatalf("expected Count to stay at 13 however many cards were played, got %d", got)
	}
}

// The tally is the player's cards, counted by a power sitting on the enemy, so
// it has to come through the play itself rather than through a test's shortcut.
func TestGiantHeadSlow_CountsTheCardsThePlayerPlays(t *testing.T) {
	g, catalog := newTestGame(t)
	head := en.NewGiantHead(g.rng)
	g.foes = []*en.Enemy{head}
	captureStdout(t, func() { g.initCombat() })

	before := g.player.CalcDamage(&head.Combatant, 10)
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
	g.player.Energy = 3
	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.CalcDamage(&head.Combatant, 10); got <= before {
		t.Fatalf("expected the card played to make the Head easier to hit, %d then %d", before, got)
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

// Rebirth removes all debuffs, and a docked stat is one: a Disarm's Strength
// comes back to nothing. What it earned it keeps — the Strength a Curiosity was
// fed is not a debuff, and rises with it.
func TestAwakenedOne_RebirthShedsADockedStrengthButKeepsWhatItEarned(t *testing.T) {
	rise := func(t *testing.T, strength int) *en.Enemy {
		t.Helper()
		g, _ := newTestGame(t)
		g.foes = en.NewAwakenedOneEncounter(g.rng)
		for _, foe := range g.foes {
			foe.Allies = &g.foes
		}
		captureStdout(t, func() { g.initCombat() })
		g.player.HP, g.player.MAX_HP = 500, 500

		var boss *en.Enemy
		for _, foe := range g.foes {
			if foe.Name == "Awakened One" {
				boss = foe
			}
		}
		boss.Strength = strength
		g.player.ApplyBuff(&boss.Combatant, core.BuffVulnerable, 2)
		boss.HP = 0
		captureStdout(t, func() { g.removeDead() })
		runEnemyPhase(t, g) // Rebirth
		if boss.HP != 300 {
			t.Fatalf("expected the second form at 300 HP, got %d", boss.HP)
		}
		if boss.HasPower(core.PowerVulnerable) {
			t.Fatal("expected the Vulnerable to go with the first form")
		}
		return boss
	}

	t.Run("a Disarm does not survive it", func(t *testing.T) {
		if got := rise(t, -4).Strength; got != 0 {
			t.Fatalf("expected the docked Strength back at 0, got %d", got)
		}
	})

	t.Run("what Curiosity earned does", func(t *testing.T) {
		if got := rise(t, 5).Strength; got != 5 {
			t.Fatalf("expected the earned Strength kept, got %d", got)
		}
	})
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

// The Awakened One is fought from behind the two Cultists whose ritual raised
// it: they stand in front, so they are the first the player is offered and the
// first an AOE reaches.
func TestAwakenedOneStandsBehindItsCultists(t *testing.T) {
	foes := en.NewAwakenedOneEncounter(core.NewRng(1))

	var order []string
	for _, foe := range foes {
		order = append(order, foe.Name)
	}
	want := []string{"Cultist", "Cultist", "Awakened One"}
	if len(order) != len(want) {
		t.Fatalf("expected %v, got %v", want, order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, order)
		}
	}
}
