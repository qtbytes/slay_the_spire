package game

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	"golang.org/x/term"
	"math/rand/v2"
)

// wantsColor reports whether this terminal should be painted. Colour is asked
// for exactly once, here, and only for a real terminal that has not said no:
// NO_COLOR is honoured (https://no-color.org), a dumb or absent TERM is taken
// at its word, and a run piped into a file or captured by a test is left plain
// without either of them having to know colour exists.
func wantsColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if t := os.Getenv("TERM"); t == "" || t == "dumb" {
		return false
	}
	return term.IsTerminal(int(os.Stdout.Fd()))
}

// Run is the program entry point: it loads the card catalog, offers to resume
// an existing save, and otherwise starts and plays a fresh run to its end.
func Run() {
	core.EnableColor(wantsColor())

	catalog, err := cards.LoadCatalog()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load cards: %v\n", err)
		os.Exit(1)
	}

	// A finished run is deleted at the end; a run quit mid-way (via 'q') exits
	// the process directly and leaves its autosave, so an existing slot here is a
	// resumable run.
	if HasSave() && offerContinue(catalog) {
		return
	}

	// Ask for the seed, rolling a random one if none is given, and print it
	// either way so the player can replay this exact run later.
	seed := promptSeed(os.Stdin)
	fmt.Printf("Seed: %d\n", seed)

	g := &Game{
		rng:          core.NewRng(seed),
		catalog:      catalog,
		sessionStart: time.Now(),
	}

	g.player = NewIronclad(catalog)

	g.select_role()
	// The map before the blessing: openRun says why.
	g.openRun()
	playRun(g)

	// The run has ended (death or act complete). Drop the autosave so it cannot
	// be resumed — no save scumming.
	DeleteSave()
}

// promptSeed asks which seed to play. An empty line — the common case, a single
// Enter — rolls a random one so every run differs; typing the seed an earlier
// run printed replays that run exactly, since every game system draws from this
// one Rng. Anything that is not a seed is refused and re-asked rather than
// silently rolled, so a mistyped digit cannot quietly cost a replay.
func promptSeed(r io.Reader) uint64 {
	fmt.Print("Seed (press Enter for a random one): ")
	for {
		line := strings.TrimSpace(readLine(r))
		if line == "" {
			return rand.Uint64()
		}
		seed, err := strconv.ParseUint(line, 10, 64)
		if err != nil {
			fmt.Printf("  %q is not a seed — digits only, or Enter for a random one: ", line)
			continue
		}
		return seed
	}
}

// offerContinue prompts the player to resume the saved run or abandon it. It
// returns true if it fully handled the launch (a resumed run ran to its end),
// and false if the player abandoned the save and a fresh run should start.
func offerContinue(catalog *cards.Catalog) bool {
	// Load first so the prompt can show what the saved run actually is.
	loaded, err := LoadGame(catalog)
	if err != nil {
		fmt.Fprintf(os.Stderr, "A saved run was found but could not be loaded: %v\nStarting a new run.\n", err)
		DeleteSave()
		return false
	}

	printSaveSummary(loaded)
	fmt.Println("  1. Continue")
	fmt.Println("  2. Abandon and start a new run")

	// Read directly rather than via g.Read: this menu belongs to no live run, so
	// the global shortcuts (which dereference g.player, and whose 'r' would
	// restart into this very save) must not run wholesale.
	g := &Game{catalog: catalog}
	var choice byte
	for {
		key := g.ReadKey()
		if key == '1' || key == '2' {
			choice = key
			break
		}
		// The one shortcut that does belong here: the summary lists the saved
		// run's relics by name, and this is what they do. It reads off the
		// loaded run, which has the player the throwaway above lacks. It goes
		// unadvertised on purpose — this menu asks a numbered question, and a
		// third line under two options reads as a third option.
		if key == keyRelics {
			loaded.showOverlay("Relics", loaded.printRelicView)
			continue
		}
		if key == keyQuit {
			g.quitAndSave() // the save on disk is preserved; just exit
		}
	}
	if choice != '1' {
		DeleteSave()
		return false
	}

	playRun(loaded)
	DeleteSave()
	return true
}

// printSaveSummary shows the key state of a loaded run so the player can decide
// whether to continue it: class, progress, vitals, and carried loadout.
func printSaveSummary(g *Game) {
	p := g.player
	fmt.Println("A saved run was found:")
	fmt.Printf("    Class:    %s\n", p.Name)
	fmt.Printf("    Progress: Act %d, Floor %d — %s\n", g.act, saveDisplayFloor(g), resumeDescription(g))
	fmt.Printf("    HP:       %d/%d\n", p.HP, p.MAX_HP)
	fmt.Printf("    Gold:     %d\n", p.Gold)
	fmt.Printf("    Deck:     %d cards\n", len(p.Deck))
	if len(p.Relics) > 0 {
		names := make([]string, len(p.Relics))
		for i, r := range p.Relics {
			names[i] = r.Name
		}
		fmt.Printf("    Relics:   %s\n", strings.Join(names, ", "))
	}
	if len(p.Potions) > 0 {
		names := make([]string, len(p.Potions))
		for i, pot := range p.Potions {
			names[i] = pot.Name
		}
		fmt.Printf("    Potions:  %s\n", strings.Join(names, ", "))
	}
	if held := g.keys.String(); held != "" {
		fmt.Printf("    Keys:     %s\n", held)
	}
	fmt.Println()
}

// saveDisplayFloor returns the run's continuous floor number for the resume
// summary. The map node coordinates are act-local rows, so they are offset onto
// the run-wide count the rest of the UI shows.
func saveDisplayFloor(g *Game) int {
	first := actmap.FirstFloor(g.act)
	if g.resumeCurrent != nil {
		return first + g.resumeCurrent.Floor
	}
	if g.resumePhase == phaseChoose {
		return first + g.mapNextFloor
	}
	return int(g.floor)
}

// resumeDescription phrases where in the act loop the run will pick back up.
func resumeDescription(g *Game) string {
	switch g.resumePhase {
	case phaseBoss:
		return "about to fight the boss"
	case phaseBossRewards:
		return "collecting the boss's rewards"
	case phaseBossChest:
		return "at the boss chest"
	case phaseRewards:
		if t := g.resumeRoomType(); t != "" {
			return "collecting " + t + " rewards"
		}
		return "collecting combat rewards"
	case phaseRoom:
		if t := g.resumeRoomType(); t != "" {
			return "entering a " + t + " room"
		}
		return "entering the next room"
	default: // phaseChoose
		return "choosing the next room"
	}
}

// resumeRoomType is the map room type the run resumes into, or "" if unknown.
func (g *Game) resumeRoomType() string {
	if g.actMap == nil || g.resumeCurrent == nil {
		return ""
	}
	n := g.actMap.NodeAt(g.resumeCurrent.Floor, g.resumeCurrent.Col)
	if n == nil {
		return ""
	}
	return string(n.Type)
}

// startingCard is one entry of a class's starting deck: a card name and how
// many copies to add.
type startingCard struct {
	name  string
	count int
}

// Character defines a playable class declaratively: base stats, starter relic,
// the catalog pool its cards and rewards come from, and its starting deck.
// Adding a class is adding one Character to allCharacters and writing its card
// effect resolver — role selection and combat setup need no changes.
type Character struct {
	ID           uint
	Name         string
	MaxHP        uint
	StartEnergy  int
	StarterRelic core.Relic
	// Implemented is false for classes whose card effects are not written yet.
	// Such classes appear in the menu but fall back to Ironclad when picked, so
	// nobody starts a run with a deck of no-op cards.
	Implemented bool
	// NeowMaxHP is what her "Max HP +N" blessing is worth to this class and
	// NeowMaxHPLoss what her bargain's price takes — 8/8 for the Ironclad, 6/7
	// the Silent, 7/7 the Defect and the Watcher. The bargain's larger gain is
	// twice NeowMaxHP. The wiki gives them as a table rather than as a share of
	// Max HP (6 is not a tenth of the Silent's 70), so they are stated per class
	// here. See neow.go.
	NeowMaxHP     uint
	NeowMaxHPLoss uint
	// pool selects this class's card list from the loaded catalog. It is also
	// the combat reward pool.
	pool func(*cards.Catalog) []core.CardData
	// startingDeck lists the cards, by name and count, the class begins with.
	startingDeck []startingCard
}

// build instantiates a fresh Role for this class from the catalog: base stats,
// starter relic, reward pool, and starting deck (data from the catalog, effects
// from the shared resolver chain).
func (c Character) build(catalog *cards.Catalog) *core.Role {
	role := &core.Role{
		Combatant: core.Combatant{
			ID:        c.ID,
			Name:      c.Name,
			HP:        c.MaxHP,
			MAX_HP:    c.MaxHP,
			MaxEnergy: c.StartEnergy,
			Relics:    []core.Relic{c.StarterRelic},
		},
	}

	cards := c.pool(catalog)
	role.Pool = core.NewCardPool(cards)
	for _, sc := range c.startingDeck {
		data, ok := core.FindCard(cards, sc.name)
		if !ok {
			continue
		}
		for range sc.count {
			role.AddCard(core.NewCard(data, core.ResolveCardEffect(data.Name)))
		}
	}
	return role
}

// allCharacters returns every class in menu order.
func allCharacters() []Character {
	return []Character{
		ironcladCharacter,
		silentCharacter,
		defectCharacter,
		watcherCharacter,
	}
}

// NewIronclad builds a fresh Ironclad Role. Kept as a named helper for tests
// and callers that specifically want the starting class.
func NewIronclad(catalog *cards.Catalog) *core.Role {
	return ironcladCharacter.build(catalog)
}

var ironcladCharacter = Character{
	ID:            1,
	Name:          "Ironclad",
	MaxHP:         80,
	StartEnergy:   3,
	StarterRelic:  core.NewBurningBlood(),
	Implemented:   true,
	NeowMaxHP:     8,
	NeowMaxHPLoss: 8,
	pool:          func(c *cards.Catalog) []core.CardData { return c.Ironclad },
	startingDeck: []startingCard{
		{"Strike", 5},
		{"Defend", 4},
		{"Bash", 1},
	},
}

var silentCharacter = Character{
	ID:            2,
	Name:          "Silent",
	MaxHP:         70,
	StartEnergy:   3,
	StarterRelic:  core.Relic{Name: "Ring of the Snake", Desc: "At the start of each combat, draw 2 additional cards."},
	Implemented:   false,
	NeowMaxHP:     6,
	NeowMaxHPLoss: 7,
	pool:          func(c *cards.Catalog) []core.CardData { return c.Silent },
	startingDeck: []startingCard{
		{"Strike", 5},
		{"Defend", 5},
		{"Neutralize", 1},
		{"Survivor", 1},
	},
}

var defectCharacter = Character{
	ID:            3,
	Name:          "Defect",
	MaxHP:         75,
	StartEnergy:   3,
	StarterRelic:  core.Relic{Name: "Cracked Core", Desc: "At the start of each combat, Channel 1 Lightning orb."},
	Implemented:   false,
	NeowMaxHP:     7,
	NeowMaxHPLoss: 7,
	pool:          func(c *cards.Catalog) []core.CardData { return c.Defect },
	startingDeck: []startingCard{
		{"Strike", 4},
		{"Defend", 4},
		{"Zap", 1},
		{"Dualcast", 1},
	},
}

var watcherCharacter = Character{
	ID:            4,
	Name:          "Watcher",
	MaxHP:         72,
	StartEnergy:   3,
	StarterRelic:  core.Relic{Name: "Pure Water", Desc: "Add a Miracle card into your hand at the start of each combat."},
	Implemented:   false,
	NeowMaxHP:     7,
	NeowMaxHPLoss: 7,
	pool:          func(c *cards.Catalog) []core.CardData { return c.Watcher },
	startingDeck: []startingCard{
		{"Strike", 4},
		{"Defend", 4},
		{"Eruption", 1},
		{"Vigilance", 1},
	},
}
