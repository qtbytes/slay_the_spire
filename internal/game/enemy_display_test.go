package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// allEnemyBuilders is every single-enemy constructor, for invariants that must
// hold across the whole roster.
func allEnemyBuilders() map[string]func(*core.Rng) *en.Enemy {
	return map[string]func(*core.Rng) *en.Enemy{
		"Acid Slime (L)":   en.NewAcidSlimeL,
		"Acid Slime (M)":   en.NewAcidSlimeM,
		"Acid Slime (S)":   en.NewAcidSlimeS,
		"Bear":             en.NewBear,
		"Blue Slaver":      en.NewBlueSlaver,
		"Book of Stabbing": en.NewBookOfStabbing,
		"Bronze Automaton": en.NewBronzeAutomaton,
		"Bronze Orb":       en.NewBronzeOrb,
		"Byrd":             en.NewByrd,
		"Centurion":        en.NewCenturion,
		"Chosen":           en.NewChosen,
		"Cultist":          en.NewCultist,
		"Fat Gremlin":      en.NewFatGremlin,
		"Fungi Beast":      en.NewFungiBeast,
		"Green Louse":      en.NewGreenLouse,
		"Gremlin Leader":   en.NewGremlinLeader,
		"Gremlin Nob":      en.NewGremlinNob,
		"Gremlin Wizard":   en.NewGremlinWizard,
		"Guardian":         en.NewGuardian,
		"Hexaghost":        en.NewHexaghost,
		"Jaw Worm":         en.NewJawWorm,
		"Lagavulin":        en.NewLagavulin,
		"Looter":           en.NewLooter,
		"Mad Gremlin":      en.NewMadGremlin,
		"Mugger":           en.NewMugger,
		"Mystic":           en.NewMystic,
		"Pointy":           en.NewPointy,
		"Red Louse":        en.NewRedLouse,
		"Red Slaver":       en.NewRedSlaver,
		"Romeo":            en.NewRomeo,
		"Sentry":           func(rng *core.Rng) *en.Enemy { return en.NewSentry(rng, false) },
		"Shelled Parasite": en.NewShelledParasite,
		"Shield Gremlin":   en.NewShieldGremlin,
		"Slime Boss":       en.NewSlimeBoss,
		"Snake Plant":      en.NewSnakePlant,
		"Sneaky Gremlin":   en.NewSneakyGremlin,
		"Snecko":           en.NewSnecko,
		"Spheric Guardian": en.NewSphericGuardian,
		"Spike Slime (L)":  en.NewSpikeSlimeL,
		"Spike Slime (M)":  en.NewSpikeSlimeM,
		"Spike Slime (S)":  en.NewSpikeSlimeS,
		"Taskmaster":       en.NewTaskmaster,
		"The Champ":        en.NewChamp,
		"The Collector":    en.NewCollector,
		"Torch Head":       en.NewTorchHead,
	}
}

// An enemy's innate blurb must not name a power it actually carries, or the
// trait is printed twice — once as a frozen string and once live. That is how
// a Shelled Parasite came to show "[Plated Armor 14 (…)] [Plated Armor 13]".
func TestEnemyInnateDesc_DoesNotRepeatALivePower(t *testing.T) {
	for name, build := range allEnemyBuilders() {
		e := build(core.NewRng(1))
		if e.InnateDesc == "" {
			continue
		}
		for _, p := range e.Powers {
			if strings.Contains(e.InnateDesc, string(p.ID())) {
				t.Errorf("%s: innate blurb %q repeats its live %s power",
					name, e.InnateDesc, p.ID())
			}
		}
	}
}

// The reported line, end to end: a Shelled Parasite must show Plated Armor once,
// with the live value.
func TestPrintEnemyRoster_ShowsPlatedArmorOnce(t *testing.T) {
	g, _ := newTestGame(t)
	parasite := en.NewShelledParasite(core.NewRng(1))
	g.foes = []*en.Enemy{parasite}

	out := captureStdout(t, func() { g.printEnemyRoster() })

	if got := strings.Count(out, "Plated Armor"); got != 1 {
		t.Fatalf("expected Plated Armor to appear once, saw %d times in:\n%s", got, out)
	}
	if !strings.Contains(out, "Plated Armor 14 (blocks, and only HP damage dents it)") {
		t.Fatalf("expected the live Plated Armor with its explanation, got:\n%s", out)
	}
}

// And it tracks the real value as the armour is dented.
func TestPrintEnemyRoster_PlatedArmorShowsTheLiveValue(t *testing.T) {
	g, _ := newTestGame(t)
	parasite := en.NewShelledParasite(core.NewRng(1))
	g.foes = []*en.Enemy{parasite}

	parasite.AddPower(core.PowerPlatedArmor, -1) // 14 -> 13
	out := captureStdout(t, func() { g.printEnemyRoster() })

	if !strings.Contains(out, "Plated Armor 13") {
		t.Fatalf("expected the roster to show Plated Armor 13, got:\n%s", out)
	}
	if strings.Contains(out, "Plated Armor 14") {
		t.Fatalf("expected no stale Plated Armor 14, got:\n%s", out)
	}
}

// An intent is a promise about what the move does. Attack/Defend has to mean
// the enemy gains Block; a move that damages you and leaves a debuff behind is
// Attack/Debuff. The Mystic used to claim Attack/Defend while never blocking.
func TestEnemyIntents_AttackDebuffMovesAreLabelledAsSuch(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 100000, 100000

	for name, build := range allEnemyBuilders() {
		foe := build(core.NewRng(3))
		g.foes = []*en.Enemy{foe}
		foe.Allies = &g.foes

		captureStdout(t, func() {
			for range 10 {
				intent := foe.Intent(g.player)
				before := foe.Block

				beforeDebuffs := playerDebuffCount(g)
				foe.TakeTurn(g.player, g.rng)
				gainedBlock := foe.Block > before
				debuffed := playerDebuffCount(g) > beforeDebuffs

				if strings.Contains(intent, "Attack/Defend") && debuffed && !gainedBlock {
					t.Errorf("%s: %q debuffed without gaining Block — that is Attack/Debuff", name, intent)
					return
				}
				if strings.Contains(intent, "Attack/Debuff") && gainedBlock {
					t.Errorf("%s: %q gained Block — that is Attack/Defend", name, intent)
					return
				}
				foe.HP = foe.MAX_HP
				if len(g.foes) == 0 {
					return
				}
			}
		})
	}
}

// playerDebuffCount totals the debuff stacks on the player, so a move that
// leaves one behind can be spotted.
func playerDebuffCount(g *Game) int {
	total := 0
	for _, id := range []core.PowerID{
		core.PowerWeak, core.PowerVulnerable, core.PowerFrail,
		core.PowerEntangle, core.PowerHex, core.PowerConfused,
	} {
		total += g.player.PowerAmount(id)
	}
	return total
}

// The Mystic specifically: the move that started this.
func TestMystic_AttackIsLabelledAttackDebuff(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	mystic := en.NewMystic(core.NewRng(1))
	g.foes = []*en.Enemy{mystic}
	mystic.Allies = &g.foes

	found := false
	captureStdout(t, func() {
		for range 8 {
			if strings.Contains(mystic.Intent(g.player), "Attack") {
				found = true
				if !strings.Contains(mystic.Intent(g.player), "Attack/Debuff") {
					t.Fatalf("expected the Mystic's attack to read Attack/Debuff, got %q", mystic.Intent(g.player))
				}
			}
			mystic.TakeTurn(g.player, g.rng)
		}
	})
	if !found {
		t.Fatal("the Mystic never lined up its attack")
	}
}
