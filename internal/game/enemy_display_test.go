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
