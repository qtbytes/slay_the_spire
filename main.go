package main

import (
	"bufio"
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

	// Generate a random seed so every run differs, but print it so the
	// player can replay the exact same run by supplying it later.
	seed := rand.Uint64()
	fmt.Printf("Seed: %d\n", seed)

	g := &Game{
		reader: bufio.NewReader(os.Stdin),
		rng:    core.NewRng(seed),
	}

	ic := NewIronclad(catalog)
	g.role = &ic.Role

	g.select_role()
	g.start_event()
	g.climb()
}
