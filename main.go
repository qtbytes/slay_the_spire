// Command slay_the_spire is a terminal reimplementation of Slay the Spire.
//
// All game logic lives under internal/: core is the rules engine, enemies holds
// the enemy definitions, cards loads the card catalog, actmap generates the act
// maps, and game is the interactive driver.
package main

import "github.com/qtbytes/slay_the_spire/internal/game"

func main() {
	game.Run()
}
