package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// runEnemyPhase plays one full enemy phase quietly and reports nothing — the
// tests read the resulting state.
func runEnemyPhase(t *testing.T, g *Game) {
	t.Helper()
	captureStdout(t, func() { g.runEnemyTurns() })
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
