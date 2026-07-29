package game

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Run is the program entry point: it loads the card catalog, offers to resume
// an existing save, and otherwise starts and plays a fresh run to its end.
func Run() {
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

	// Generate a random seed so every run differs, but print it so the
	// player can replay the exact same run by supplying it later.
	seed := rand.Uint64()
	fmt.Printf("Seed: %d\n", seed)

	g := &Game{
		rng:          core.NewRng(seed),
		catalog:      catalog,
		sessionStart: time.Now(),
	}

	g.player = NewIronclad(catalog)

	g.select_role()
	g.start_event()
	playRun(g)

	// The run has ended (death or act complete). Drop the autosave so it cannot
	// be resumed — no save scumming.
	DeleteSave()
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

	// Read directly rather than via g.Read: at this menu there is no player yet,
	// so the pile/deck global shortcuts (which dereference g.player) must not run.
	g := &Game{catalog: catalog}
	var choice byte
	for {
		key := g.ReadKey()
		if key == '1' || key == '2' {
			choice = key
			break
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
