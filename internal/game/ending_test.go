package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The Ending (Act 4): the fixed four-room act, its one elite, and the Corrupt
// Heart. The two statuses the Heart is built on live in core/power_ending.go
// and are exercised here, through the driver, like every other power.

// ── The act ───────────────────────────────────────────────────────────────────

// The climb ends in the Ending, on the floors the game numbers 52-55.
func TestFinalActIsTheEnding(t *testing.T) {
	if actmap.FinalAct != 4 {
		t.Fatalf("expected the run to end in Act 4, FinalAct is %d", actmap.FinalAct)
	}
	if got := actmap.ActName(4); got != "The Ending" {
		t.Fatalf("expected Act 4 to be named The Ending, got %q", got)
	}
	// Acts 1-3 take 17 floors each, so the Ending opens on floor 52.
	if got := actmap.FirstFloor(4); got != 52 {
		t.Fatalf("expected the Ending to open on floor 52, got %d", got)
	}
	if got := actmap.FloorsIn(4); got != 3 {
		t.Fatalf("expected the Ending to be three rooms deep, got %d", got)
	}
}

// The Ending is not generated: every run walks the same Rest → Shop → Elite
// into the Heart, with no branch to choose.
func TestEndingMapIsFixed(t *testing.T) {
	want := []actmap.RoomType{actmap.RoomRest, actmap.RoomShop, actmap.RoomElite}

	for _, seed := range []uint64{1, 7, 12345} {
		m := actmap.GenerateAct(core.NewRng(seed), 4)
		if m.Floors != len(want) {
			t.Fatalf("seed %d: expected %d floors, got %d", seed, len(want), m.Floors)
		}
		if m.Boss != "Corrupt Heart" {
			t.Fatalf("seed %d: expected the Corrupt Heart, got %q", seed, m.Boss)
		}
		starts := m.StartingCols()
		if len(starts) != 1 {
			t.Fatalf("seed %d: expected a single way in, got %d", seed, len(starts))
		}
		col := starts[0]
		for f, room := range want {
			n := m.NodeAt(f, col)
			if n == nil {
				t.Fatalf("seed %d: no room at floor %d", seed, f)
			}
			if n.Type != room {
				t.Fatalf("seed %d: floor %d is %s, expected %s", seed, f, n.Type, room)
			}
			// One room per floor, and one road out of it.
			for c := range m.Cols {
				if c != col && m.NodeAt(f, c) != nil {
					t.Fatalf("seed %d: floor %d has a second room at column %d", seed, f, c)
				}
			}
			wantNext := 1
			if f == len(want)-1 {
				wantNext = 0 // the elite's only exit is the boss
			}
			if len(n.Next) != wantNext {
				t.Fatalf("seed %d: floor %d has %d exits, expected %d", seed, f, len(n.Next), wantNext)
			}
		}
	}
}

// The boss floor is the one past the last room — 55, not the 67 a full-length
// act would put it on.
func TestEndingBossSitsOnFloor55(t *testing.T) {
	if got := actmap.FirstFloor(4) + actmap.FloorsIn(4); got != 55 {
		t.Fatalf("expected the Heart on floor 55, got %d", got)
	}
}

// The Ending's elite is the pair, and its boss is the Heart.
func TestEndingEncounters(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 4
	g.actMap = actmap.GenerateAct(g.rng, 4)

	for range 20 {
		foes := g.nextEliteEncounter()
		if len(foes) != 2 || foes[0].Name != "Spire Shield" || foes[1].Name != "Spire Spear" {
			t.Fatalf("expected the Spire's guards, got %v", foes)
		}
	}

	boss := g.spawnBossEncounter()
	if len(boss) != 1 || boss[0].Name != "Corrupt Heart" {
		t.Fatalf("expected the Corrupt Heart alone, got %v", boss)
	}
}

// Nothing is handed out for putting the Heart down, and nothing for the
// Beyond's boss either: past that one lies a door rather than another act, so
// the Spire pays for the two bosses that open a way it has already shown you
// and for no others.
func TestBossesPastTheClimbGrantNoRewards(t *testing.T) {
	g, _ := newTestGame(t)
	g.inBossCombat = true

	for _, act := range []int{3, actmap.FinalAct} {
		g.act = act
		if !g.isUnrewardedBossFight() {
			t.Fatalf("expected the Act %d boss to hand out nothing", act)
		}
	}
	for _, act := range []int{1, 2} {
		g.act = act
		if g.isUnrewardedBossFight() {
			t.Fatalf("expected the Act %d boss to still pay out", act)
		}
	}
}

// The boss chest follows only the two bosses that open the next act. The
// Beyond's boss is followed by the door on floor 51 instead, which is where the
// run's card reward, gold and boss relic used to be handed out.
func TestBeyondBossHasNoBossChest(t *testing.T) {
	for act, want := range map[int]bool{1: true, 2: true, 3: false, 4: false} {
		if got := !actmap.BossEndsTheClimb(act); got != want {
			t.Errorf("act %d: boss chest = %v, want %v", act, got, want)
		}
	}
}

// ── The elite ─────────────────────────────────────────────────────────────────

// Both guards open with Artifact, so the first debuff landed on each is wasted.
func TestSpireGuardsOpenWithArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)
	captureStdout(t, func() { g.initCombat() })

	for _, foe := range g.foes {
		if got := foe.PowerAmount(core.PowerArtifact); got != 1 {
			t.Fatalf("%s: expected Artifact 1, got %d", foe.Name, got)
		}
		if foe.HP != foe.MAX_HP || foe.HP == 0 {
			t.Fatalf("%s: expected full HP, got %d/%d", foe.Name, foe.HP, foe.MAX_HP)
		}
	}
	if g.foes[0].MAX_HP != 110 || g.foes[1].MAX_HP != 160 {
		t.Fatalf("expected 110/160 HP, got %d/%d", g.foes[0].MAX_HP, g.foes[1].MAX_HP)
	}
}

// ── Surrounded and Back ───────────────────────────────────────────────────────

// The pair takes a side each, so the fight opens with the player Surrounded and
// one guard already behind them. You start facing the Spear — the half that
// actually hits — which puts the Shield at your back.
func TestSpireGuards_OpenWithTheShieldAtYourBack(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)

	out := captureStdout(t, func() { g.initCombat() })

	if !g.player.HasPower(core.PowerSurrounded) {
		t.Fatalf("expected the guards to surround the player, got:\n%s", out)
	}
	if !g.foes[0].HasPower(core.PowerBack) {
		t.Fatal("expected the Shield to open at your back")
	}
	if g.foes[1].HasPower(core.PowerBack) {
		t.Fatal("expected the Spear to be the one you are facing")
	}
}

// Surrounded is a buff and not a debuff on purpose: an Artifact charge is no
// answer to being outnumbered, and neither is a cleanse.
func TestSurrounded_IsNotADebuffAndDoesNotStack(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)
	captureStdout(t, func() { g.initCombat() })

	if core.IsDebuffPower(core.PowerSurrounded) {
		t.Fatal("expected Surrounded to count as a buff, so no cleanse or Artifact touches it")
	}
	g.player.ClearDebuffs()
	if !g.player.HasPower(core.PowerSurrounded) {
		t.Fatal("expected a cleanse to leave Surrounded where it is")
	}
	// Both guards opened with it, and it is one state either way.
	if got := g.player.PowerAmount(core.PowerSurrounded); got != 1 {
		t.Fatalf("expected Surrounded not to stack, got %d", got)
	}
}

// Aiming is turning: the guard you point at comes out of your back, and the
// other one goes into it.
func TestBack_MovesToWhicheverGuardYouTurnFrom(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)
	captureStdout(t, func() { g.initCombat() })

	// Aim at the guard behind you — the Shield, the first of the pair.
	g.queuedKeys = []byte{'1'}
	out := captureStdout(t, func() { g.chooseTarget() })

	if g.foes[0].HasPower(core.PowerBack) {
		t.Fatalf("expected turning towards the Shield to take it out of your back, got:\n%s", out)
	}
	if !g.foes[1].HasPower(core.PowerBack) {
		t.Fatalf("expected the Spear to end up behind you, got:\n%s", out)
	}
	if !strings.Contains(out, "at your back") {
		t.Fatalf("expected the turn to be announced, got:\n%s", out)
	}
}

// A rolled target is still a target. A card that picks who it hits for you
// turns you to whatever it picked, so the roll can never land on your back and
// leave it there.
func TestBack_ARandomTargetTurnsThePlayerToo(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)
	captureStdout(t, func() { g.initCombat() })

	captureStdout(t, func() {
		for roll := range 20 {
			picked := g.RandomEnemy()
			if picked == nil {
				t.Fatalf("roll %d: expected a living guard", roll)
			}
			if picked.HasPower(core.PowerBack) {
				t.Fatalf("roll %d: expected %s to be faced once it was picked", roll, picked.Name)
			}
		}
	})
}

// Juggernaut is not the player aiming: it is the Block they just gained going
// off on its own account. Whatever it lands on, they are still looking where
// they were looking.
func TestBack_JuggernautDoesNotTurnThePlayer(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)
	captureStdout(t, func() { g.initCombat() })

	// The Shield opens at your back; it must still be there afterwards.
	captureStdout(t, func() {
		for range 20 {
			g.DealRawDamageToRandomEnemy(1)
		}
	})

	if len(g.foes) != 2 {
		t.Fatalf("expected both guards to survive 20 points, got %d", len(g.foes))
	}
	if !g.foes[0].HasPower(core.PowerBack) {
		t.Fatal("expected the Shield to still be at your back")
	}
	if g.foes[1].HasPower(core.PowerBack) {
		t.Fatal("expected the Spear to still be the one you are facing")
	}
}

// Killing what you are facing turns you to what is left. The survivor was
// standing behind you; with nothing in front of it any more, it is not.
func TestBack_AKillTurnsThePlayerToWhatIsLeft(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)
	captureStdout(t, func() { g.initCombat() })

	// The Spear is the one you open facing: put it down.
	g.foes[1].HP = 0
	captureStdout(t, func() { g.removeDead() })

	if len(g.foes) != 1 {
		t.Fatalf("expected one guard left, got %d", len(g.foes))
	}
	if g.foes[0].HasPower(core.PowerBack) {
		t.Fatal("expected the last guard standing to come round in front of you")
	}
}

// Killing what is behind you does not turn you away from what is in front.
func TestBack_AKillBehindYouLeavesYourFacingAlone(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)
	captureStdout(t, func() { g.initCombat() })

	// The Shield opens at your back.
	g.foes[0].HP = 0
	captureStdout(t, func() { g.removeDead() })

	if len(g.foes) != 1 || g.foes[0].Name != "Spire Spear" {
		t.Fatalf("expected the Spear alone, got %v", g.foes)
	}
	if g.foes[0].HasPower(core.PowerBack) {
		t.Fatal("expected the Spear to still be the one you are facing")
	}
}

// What the two halves are worth: a hit from behind lands half again as hard.
func TestBack_LandsHalfAgainOnASurroundedPlayer(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(50)
	g.foes = []*en.Enemy{foe}
	g.player.AddPower(core.PowerSurrounded, 1)
	foe.AddPower(core.PowerBack, 1)

	if got := foe.CalcDamage(&g.player.Combatant, 10); got != 15 {
		t.Fatalf("expected a hit from behind to land 15 of 10, got %d", got)
	}

	// Neither half means anything alone: face it and the same swing is a swing.
	captureStdout(t, func() { g.faceEnemy(&foe.Combatant) })
	if got := foe.CalcDamage(&g.player.Combatant, 10); got != 10 {
		t.Fatalf("expected the guard in front of you to hit for 10, got %d", got)
	}
	foe.AddPower(core.PowerBack, 1)
	g.player.RemovePower(core.PowerSurrounded)
	if got := foe.CalcDamage(&g.player.Combatant, 10); got != 10 {
		t.Fatalf("expected Back to mean nothing to a player with no back, got %d", got)
	}
}

// And the roster says which one it is, so the intent can be read for what it is.
func TestBack_ShowsOnTheGuardThatHasIt(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)
	captureStdout(t, func() { g.initCombat() })

	out := captureStdout(t, func() { g.printEnemyRoster() })

	lines := strings.Split(out, "\n")
	if len(lines) < 2 || !strings.Contains(lines[0], "Back") {
		t.Fatalf("expected the guard at your back to say so, got:\n%s", out)
	}
	if strings.Contains(lines[1], "Back") {
		t.Fatalf("expected no Back on the guard you face, got:\n%s", out)
	}
}

// Fortify and Piercer are "Team" moves: each reaches both guards, not just the
// one that used it.
func TestSpireGuardsBuffEachOther(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = en.NewSpireGuardiansEncounter(g.rng)
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 500
	g.player.MAX_HP = 500

	shield, spear := g.foes[0], g.foes[1]

	// Walk the pair's own schedule until each Team move has landed once: the
	// Shield fortifies in its first pair of turns, the Spear pierces in its
	// second. Block is shed at the start of every enemy phase, so Fortify has to
	// be caught on the turn it lands.
	fortified, pierced := false, false
	for turn := 1; turn <= 6 && !(fortified && pierced); turn++ {
		runEnemyPhase(t, g)
		if shield.Block > 0 && spear.Block > 0 {
			fortified = true
		}
		if shield.Strength >= 2 && spear.Strength >= 2 {
			pierced = true
		}
	}

	if !fortified {
		t.Fatal("expected Fortify to shield both guards")
	}
	if !pierced {
		t.Fatalf("expected Piercer to arm both guards (%d / %d)", shield.Strength, spear.Strength)
	}
}

// The Shield's Smash lands every third turn and turns its own swing into Block.
func TestSpireShieldSmashesEveryThirdTurn(t *testing.T) {
	g, _ := newTestGame(t)
	shield := en.NewSpireShield(g.rng)
	g.foes = []*en.Enemy{shield}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 900
	g.player.MAX_HP = 900

	for turn := 1; turn <= 9; turn++ {
		intent := shield.Intent(g.player)
		smashing := strings.HasPrefix(intent, "Smash")
		if want := turn%3 == 0; smashing != want {
			t.Fatalf("turn %d: intent %q, expected Smash=%v", turn, intent, want)
		}
		runEnemyPhase(t, g)
		// Smash is worth its own damage in Block (34), which is not what Fortify
		// (30) leaves behind.
		if smashing && shield.Block != 34 {
			t.Fatalf("turn %d: expected Smash to leave 34 Block, got %d", turn, shield.Block)
		}
	}
}

// The Spear opens with Burn Strike — two hits and two Burns into the discard —
// and Skewers on every third turn from the second.
func TestSpireSpearOpensWithBurnStrike(t *testing.T) {
	g, _ := newTestGame(t)
	spear := en.NewSpireSpear(g.rng)
	g.foes = []*en.Enemy{spear}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 900
	g.player.MAX_HP = 900

	if intent := spear.Intent(g.player); !strings.HasPrefix(intent, "Burn Strike") {
		t.Fatalf("expected the Spear to open with Burn Strike, got %q", intent)
	}
	burnsBefore := countCardsNamed(g.player.DiscardPile, "Burn")
	runEnemyPhase(t, g)
	if got := countCardsNamed(g.player.DiscardPile, "Burn") - burnsBefore; got != 2 {
		t.Fatalf("expected Burn Strike to leave 2 Burns in the discard pile, got %d", got)
	}

	for turn := 2; turn <= 8; turn++ {
		intent := spear.Intent(g.player)
		if want := turn%3 == 2; strings.HasPrefix(intent, "Skewer") != want {
			t.Fatalf("turn %d: intent %q, expected Skewer=%v", turn, intent, want)
		}
		runEnemyPhase(t, g)
	}
}

// ── The Heart ─────────────────────────────────────────────────────────────────

// Invincible rations the Heart: 300 damage a turn is all it will take, however
// much is thrown at it, and the allowance refills when its turn comes round.
func TestHeartInvincibleCapsDamagePerTurn(t *testing.T) {
	g, _ := newTestGame(t)
	heart := en.NewCorruptHeart(g.rng)
	g.foes = []*en.Enemy{heart}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 900
	g.player.MAX_HP = 900

	captureStdout(t, func() { g.player.DealDamage(&heart.Combatant, 1000) })
	if got := heart.MAX_HP - heart.HP; got != 300 {
		t.Fatalf("expected Invincible to cap the hit at 300, %d landed", got)
	}
	// A second swing in the same turn is worth nothing: the budget is spent.
	captureStdout(t, func() { g.player.DealDamage(&heart.Combatant, 1000) })
	if got := heart.MAX_HP - heart.HP; got != 300 {
		t.Fatalf("expected the spent allowance to hold, %d landed", got)
	}

	// The Heart's own turn refills it.
	runEnemyPhase(t, g)
	captureStdout(t, func() { g.player.DealDamage(&heart.Combatant, 1000) })
	if got := heart.MAX_HP - heart.HP; got != 600 {
		t.Fatalf("expected the allowance to refill, %d has landed in total", got)
	}
}

// Beat of Death charges the player for every card played, Block first.
func TestHeartBeatOfDeathChargesPerCard(t *testing.T) {
	g, _ := newTestGame(t)
	heart := en.NewCorruptHeart(g.rng)
	g.foes = []*en.Enemy{heart}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 80
	g.player.MAX_HP = 80

	captureStdout(t, func() {
		for range 5 {
			heart.OnPlayerCardPlayed(heart, g.player, core.TypeAttack)
		}
	})
	if g.player.HP != 75 {
		t.Fatalf("expected 5 cards to cost 5 HP, HP is %d", g.player.HP)
	}

	// Block soaks it, the same way it soaks Constricted.
	g.player.Block = 3
	captureStdout(t, func() { heart.OnPlayerCardPlayed(heart, g.player, core.TypeSkill) })
	if g.player.HP != 75 || g.player.Block != 2 {
		t.Fatalf("expected Block to soak the beat, HP %d Block %d", g.player.HP, g.player.Block)
	}
}

// The Heart opens with Debilitate: two of every duration debuff and one of
// every status card in the game, shuffled into the draw pile.
func TestHeartOpensWithDebilitate(t *testing.T) {
	g, _ := newTestGame(t)
	heart := en.NewCorruptHeart(g.rng)
	g.foes = []*en.Enemy{heart}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 900
	g.player.MAX_HP = 900

	if intent := heart.Intent(g.player); !strings.HasPrefix(intent, "Debilitate") {
		t.Fatalf("expected the Heart to open with Debilitate, got %q", intent)
	}
	before := len(g.player.DrawPile)
	runEnemyPhase(t, g)

	for _, id := range []core.PowerID{core.PowerVulnerable, core.PowerWeak, core.PowerFrail} {
		if got := g.player.PowerAmount(id); got != 2 {
			t.Fatalf("expected %s 2, got %d", id, got)
		}
	}
	if got := len(g.player.DrawPile) - before; got != 5 {
		t.Fatalf("expected 5 status cards in the draw pile, got %d", got)
	}
	for _, name := range []string{"Slimed", "Wound", "Burn", "Dazed", "Void"} {
		if countCardsNamed(g.player.DrawPile, name) == 0 {
			t.Fatalf("expected a %s in the draw pile", name)
		}
	}
}

// The Heart buffs on turns 4, 7 and 10, taking the list in order: Artifact 2,
// another Beat of Death, Painful Stabs, then Strength by the bucket.
func TestHeartBuffsOnScheduleAndInOrder(t *testing.T) {
	g, _ := newTestGame(t)
	heart := en.NewCorruptHeart(g.rng)
	g.foes = []*en.Enemy{heart}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 9000
	g.player.MAX_HP = 9000

	buffTurns := map[int]bool{4: true, 7: true, 10: true, 13: true, 16: true}
	for turn := 1; turn <= 16; turn++ {
		intent := heart.Intent(g.player)
		if want := buffTurns[turn]; strings.HasPrefix(intent, "Buff") != want {
			t.Fatalf("turn %d: intent %q, expected Buff=%v", turn, intent, want)
		}
		runEnemyPhase(t, g)

		switch turn {
		case 4:
			if got := heart.PowerAmount(core.PowerArtifact); got != 2 {
				t.Fatalf("expected the first buff to be Artifact 2, got %d", got)
			}
		case 7:
			if got := heart.PowerAmount(core.PowerBeatOfDeath); got != 2 {
				t.Fatalf("expected the second buff to quicken Beat of Death to 2, got %d", got)
			}
		case 10:
			if !heart.HasPower(core.PowerPainfulStabs) {
				t.Fatal("expected the third buff to be Painful Stabs")
			}
		case 13:
			// Buff 4: Strength 10 on top of the 2 every Buff grants — 8 Strength
			// from the four buffs so far, plus 10.
			if heart.Strength != 18 {
				t.Fatalf("expected 18 Strength after the fourth buff, got %d", heart.Strength)
			}
		case 16:
			if heart.Strength != 70 {
				t.Fatalf("expected 70 Strength after the fifth buff, got %d", heart.Strength)
			}
		}
	}
}

// Painful Stabs, once taken, puts a Wound in the discard pile for every hit the
// Heart lands on an unblocked player — and not before. (What Block does to it is
// the Book of Stabbing's business, in city_test.go.)
func TestHeartPainfulStabsWoundsPerHit(t *testing.T) {
	g, _ := newTestGame(t)
	heart := en.NewCorruptHeart(g.rng)
	g.foes = []*en.Enemy{heart}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 900
	g.player.MAX_HP = 900

	// Turn 1 is Debilitate, whose Wound goes into the draw pile, not the discard.
	runEnemyPhase(t, g)
	if got := countCardsNamed(g.player.DiscardPile, "Wound"); got != 0 {
		t.Fatalf("expected no Wounds in the discard before Painful Stabs, got %d", got)
	}

	// Turns 2 and 3 are Blood Shots and Echo in one order or the other — 13 hits
	// either way, so 13 Wounds either way.
	heart.AddPower(core.PowerPainfulStabs, 1)
	runEnemyPhase(t, g)
	runEnemyPhase(t, g)
	if got := countCardsNamed(g.player.DiscardPile, "Wound"); got != 13 {
		t.Fatalf("expected one Wound per hit across Blood Shots and Echo (13), got %d", got)
	}
}

// The Heart's Buff hands back whatever Strength has been taken off it, which is
// what makes a Strength-down deck a delaying tactic rather than a plan.
func TestHeartBuffCleansesStrengthDown(t *testing.T) {
	g, _ := newTestGame(t)
	heart := en.NewCorruptHeart(g.rng)
	g.foes = []*en.Enemy{heart}
	captureStdout(t, func() { g.initCombat() })
	g.player.HP = 900
	g.player.MAX_HP = 900

	// Three turns of Debilitate and attacks, then the Buff on turn 4.
	for range 3 {
		runEnemyPhase(t, g)
	}
	heart.Strength = -9
	runEnemyPhase(t, g)
	if heart.Strength != 2 {
		t.Fatalf("expected the lost Strength cleansed and 2 gained, got %d", heart.Strength)
	}
}

// countCardsNamed counts the cards in a pile with the given name.
func countCardsNamed(pile []*core.Card, name string) int {
	n := 0
	for _, card := range pile {
		if card != nil && card.Name == name {
			n++
		}
	}
	return n
}
