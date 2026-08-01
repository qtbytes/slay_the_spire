package game

import (
	"bytes"
	"io"
	"os"
	"regexp"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The scaffolding every test file in the package reaches for: a headless game,
// a card by name, a dummy enemy, and the stdout capture the driver's printing
// makes necessary. Helpers that only one subject needs stay with it (the save
// tests' temp dir, the event tests' choice filters).

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w

	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	fn()

	_ = w.Close()
	os.Stdout = old
	out := <-done
	_ = r.Close()
	return out
}

// ansiPattern matches the escapes core.Paint wraps text in. Colour is off in
// tests — nothing here goes through a terminal — so this is only for the tests
// that turn it on to check what it did.
var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

func stripANSI(s string) string { return ansiPattern.ReplaceAllString(s, "") }

func mustCurseCard(t *testing.T, catalog *cards.Catalog, name string) *core.Card {
	t.Helper()
	data, ok := core.FindCard(catalog.Curses, name)
	if !ok {
		t.Fatalf("missing curse card %q", name)
	}
	return core.NewCard(data, core.ResolveCardEffect(name))
}

func mustIroncladCard(t *testing.T, catalog *cards.Catalog, name string) *core.Card {
	t.Helper()
	data, ok := core.FindCard(catalog.Ironclad, name)
	if !ok {
		t.Fatalf("missing ironclad card %q", name)
	}
	return core.NewCard(data, core.ResolveCardEffect(name))
}

func newTestGame(t *testing.T) (*Game, *cards.Catalog) {
	t.Helper()

	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}

	g := &Game{
		rng:         core.NewRng(1),
		catalog:     catalog,
		testNoInput: true,
		// beginAct opens every act at this; a test's game never runs one.
		potionDropChance: potionDropChanceStart,
	}
	g.player = NewIronclad(catalog)
	g.initCombat()
	return g, catalog
}

func newDummyEnemy(hp uint) *en.Enemy {
	return &en.Enemy{
		Combatant: core.Combatant{
			Name:   "Dummy",
			HP:     hp,
			MAX_HP: hp,
		},
	}
}

func mustColorlessCard(t *testing.T, catalog *cards.Catalog, name string) *core.Card {
	t.Helper()
	data, ok := core.FindCard(catalog.Colorless, name)
	if !ok {
		t.Fatalf("missing colorless card %q", name)
	}
	return core.NewCard(data, core.ResolveCardEffect(name))
}

// The Exordium's bosses (bosses_exordium.go), and the split mechanic the Slime
// Boss brings with it. The act's other fighters are in exordium_enemies_test.go.
//
// newBossTestGame lives here because every act's boss tests reach for it.

func newBossTestGame(t *testing.T) *Game {
	t.Helper()

	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}

	g := &Game{
		rng: core.NewRng(1),
	}
	g.player = NewIronclad(catalog)
	g.initCombat()
	return g
}

// runEnemyPhase plays one full enemy phase quietly and reports nothing — the
// tests read the resulting state.
func runEnemyPhase(t *testing.T, g *Game) {
	t.Helper()
	captureStdout(t, func() { g.runEnemyTurns() })
}
