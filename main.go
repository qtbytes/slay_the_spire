package main

import (
	"fmt"
	"math/rand/v2"
	"os"

	"github.com/qtbytes/slay_the_spire/core"
)

func main() {
	catalog, err := LoadCardCatalog()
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
		rng:     core.NewRng(seed),
		catalog: catalog,
	}

	g.player = NewIronclad(catalog)

	g.select_role()
	g.start_event()
	g.runAct1()

	// The run has ended (death or act complete). Drop the autosave so it cannot
	// be resumed — no save scumming.
	DeleteSave()
}

// offerContinue prompts the player to resume the saved run or abandon it. It
// returns true if it fully handled the launch (a resumed run ran to its end),
// and false if the player abandoned the save and a fresh run should start.
func offerContinue(catalog *CardCatalog) bool {
	fmt.Println("A saved run was found.")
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

	loaded, err := LoadGame(catalog)
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not load save: %v\nStarting a new run.\n", err)
		DeleteSave()
		return false
	}

	loaded.runAct1()
	DeleteSave()
	return true
}
