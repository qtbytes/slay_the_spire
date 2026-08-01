package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

func loadTestCatalog(t *testing.T) *cards.Catalog {
	t.Helper()
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("failed to load card catalog: %v", err)
	}
	return catalog
}

func deckCounts(role *core.Role) map[string]int {
	counts := map[string]int{}
	for _, c := range role.Deck {
		counts[c.Name]++
	}
	return counts
}

// TestIroncladCharacterBuildsStartingState pins the Ironclad build so the move
// to the declarative Character abstraction is behavior-preserving.
func TestIroncladCharacterBuildsStartingState(t *testing.T) {
	catalog := loadTestCatalog(t)
	role := ironcladCharacter.build(catalog)

	if role.Name != "Ironclad" || role.MAX_HP != 80 || role.HP != 80 || role.MaxEnergy != 3 {
		t.Fatalf("unexpected Ironclad base stats: %+v", role)
	}
	if len(role.Relics) != 1 || role.Relics[0].Name != "Burning Blood" {
		t.Fatalf("expected Ironclad to start with Burning Blood, got %+v", role.Relics)
	}
	if got := len(role.Deck); got != 10 {
		t.Fatalf("expected a 10-card starting deck, got %d", got)
	}
	counts := deckCounts(role)
	for name, want := range map[string]int{"Strike": 5, "Defend": 4, "Bash": 1} {
		if counts[name] != want {
			t.Fatalf("expected %d %s in starting deck, got %d", want, name, counts[name])
		}
	}
}

// TestStubClassesBuildFromOwnPool proves the abstraction generalizes: each
// not-yet-implemented class builds with its canonical stats and its own
// starting deck drawn from its own catalog pool. Their card effects are no-ops
// until resolvers are written, which is why they are gated as not Implemented.
func TestStubClassesBuildFromOwnPool(t *testing.T) {
	catalog := loadTestCatalog(t)

	cases := []struct {
		char      Character
		maxHP     uint
		relic     string
		deckSize  int
		signature string // a class-unique starter card
	}{
		{silentCharacter, 70, "Ring of the Snake", 12, "Neutralize"},
		{defectCharacter, 75, "Cracked Core", 10, "Zap"},
		{watcherCharacter, 72, "Pure Water", 10, "Eruption"},
	}

	for _, tc := range cases {
		t.Run(tc.char.Name, func(t *testing.T) {
			if tc.char.Implemented {
				t.Fatalf("%s is marked Implemented but has no card effects yet", tc.char.Name)
			}
			role := tc.char.build(catalog)
			if role.MAX_HP != tc.maxHP {
				t.Fatalf("expected %s to have %d Max HP, got %d", tc.char.Name, tc.maxHP, role.MAX_HP)
			}
			if len(role.Relics) != 1 || role.Relics[0].Name != tc.relic {
				t.Fatalf("expected %s to start with %s, got %+v", tc.char.Name, tc.relic, role.Relics)
			}
			if got := len(role.Deck); got != tc.deckSize {
				t.Fatalf("expected %s to have a %d-card deck, got %d", tc.char.Name, tc.deckSize, got)
			}
			if deckCounts(role)[tc.signature] != 1 {
				t.Fatalf("expected %s starting deck to contain %s from its own pool", tc.char.Name, tc.signature)
			}
		})
	}
}

// TestAllCharactersRegistry checks the menu registry is consistent: IDs are
// 1..N in order and exactly Ironclad is currently playable.
func TestAllCharactersRegistry(t *testing.T) {
	chars := allCharacters()
	if len(chars) != 4 {
		t.Fatalf("expected 4 characters, got %d", len(chars))
	}
	for i, c := range chars {
		if c.ID != uint(i+1) {
			t.Fatalf("expected character %d to have ID %d, got %d", i, i+1, c.ID)
		}
	}
	if !ironcladCharacter.Implemented {
		t.Fatal("Ironclad should be Implemented")
	}
	for _, c := range []Character{silentCharacter, defectCharacter, watcherCharacter} {
		if c.Implemented {
			t.Fatalf("%s should not yet be Implemented", c.Name)
		}
	}
}

// TestPromptSeedAcceptsTypedSeed pins the replay path: a seed the player types
// is the seed the run is built from, digits exactly as an earlier run printed
// them.
// Every act opens the potion faucet again at 40%, not just the first: a run
// that went dry in the Exordium does not carry the drought into the City, and
// one that was drowning in potions does not carry that either.
// The path before the blessing. Neow's offer is worth what the act ahead makes
// it worth, so the act is laid out and on screen before the offer is made —
// which it was not, and the player had to choose blind.
func TestOpenRun_ShowsTheActBeforeAskingForTheBlessing(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{1} // take the first blessing on offer

	out := captureStdout(t, func() { g.openRun() })

	header := strings.Index(out, "═══ Act 1:")
	grid := strings.Index(out, "  Col │")
	boss := strings.Index(out, " Boss │")
	offer := strings.Index(out, "Select a start option:")

	for _, want := range []struct {
		what string
		at   int
	}{{"the act header", header}, {"the map grid", grid}, {"the boss row", boss}, {"Neow's offer", offer}} {
		if want.at < 0 {
			t.Fatalf("expected %s in the opening, got:\n%s", want.what, out)
		}
	}
	if !(header < grid && grid < boss && boss < offer) {
		t.Fatalf("expected the whole map above Neow's offer, got:\n%s", out)
	}
}

// What was shown is what will be walked: the act is left open, which is how
// beginAct knows not to lay a second one over it.
func TestOpenRun_LeavesTheActItShowedOpen(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{1}

	captureStdout(t, func() { g.openRun() })

	if g.act != 1 {
		t.Fatalf("expected the run to open on act 1, got %d", g.act)
	}
	if g.actMap == nil {
		t.Fatal("expected the act's map to be installed, not just printed")
	}
	if g.openedAct != g.act {
		t.Fatalf("expected act %d left open, got %d", g.act, g.openedAct)
	}
	if len(g.mapNextCols) == 0 {
		t.Fatal("expected the starting rooms to be marked")
	}

	// The next act is not open, so beginAct will lay it out when the run gets
	// there.
	g.act = 2
	if g.openedAct == g.act {
		t.Fatal("expected an act nobody has shown to be closed")
	}
}

func TestStartActState_OpensThePotionChanceAtForty(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 2
	g.potionDropChance = 90 // an act's worth of dry fights

	g.startActState(actmap.GenerateAct(core.NewRng(3), g.act))

	if got := g.potionDropChance; got != potionDropChanceStart {
		t.Fatalf("expected act %d to open at %d%%, got %d", g.act, potionDropChanceStart, got)
	}
}

func TestPromptSeedAcceptsTypedSeed(t *testing.T) {
	for _, want := range []uint64{0, 42, 18446744073709551615} {
		in := strings.NewReader(fmt.Sprintf("%d\n", want))
		var got uint64
		captureStdout(t, func() { got = promptSeed(in) })
		if got != want {
			t.Fatalf("expected seed %d, got %d", want, got)
		}
	}
}

// TestPromptSeedRollsOnEmptyLine covers the common case — a bare Enter rolls a
// seed — and that the roll consumes exactly that line, leaving the input stream
// where the prompts that follow expect it.
func TestPromptSeedRollsOnEmptyLine(t *testing.T) {
	in := strings.NewReader("\n7\n")
	var rolled, typed uint64
	captureStdout(t, func() {
		rolled = promptSeed(in)
		typed = promptSeed(in)
	})
	if typed != 7 {
		t.Fatalf("expected the empty line to consume only itself, next seed was %d not 7", typed)
	}
	// Nothing to assert about the rolled value itself beyond it being produced;
	// colliding with the next line's 7 is a 2⁻⁶⁴ event.
	if rolled == 7 {
		t.Fatalf("rolled seed %d suspiciously equals the next line's seed", rolled)
	}
}

// TestPromptSeedRejectsNonSeed proves a mistyped seed is re-asked rather than
// silently rolled, which would cost the player the replay they wanted.
func TestPromptSeedRejectsNonSeed(t *testing.T) {
	in := strings.NewReader("abc\n-1\n99999999999999999999999\n  123  \n")
	var got uint64
	out := captureStdout(t, func() { got = promptSeed(in) })
	if got != 123 {
		t.Fatalf("expected the first valid seed (123), got %d", got)
	}
	if strings.Count(out, "is not a seed") != 3 {
		t.Fatalf("expected each of the 3 bad lines to be refused, got:\n%s", out)
	}
}

// TestPromptSeedRollsAtEndOfInput keeps a closed stdin (piped input, EOF) from
// hanging or crashing the launch: it behaves like an empty line.
func TestPromptSeedRollsAtEndOfInput(t *testing.T) {
	captureStdout(t, func() { promptSeed(strings.NewReader("")) })
}
