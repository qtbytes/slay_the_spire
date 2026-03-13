package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// the floor you meet boss
const FIRST_STAGE = 15
const SECOND_STAGE = 30
const THIRD_STAGE = 45
const FINAL_STAGE = 50

type Game struct {
	// you have climbed to which floor
	floor uint8
	// you can choose from 4 roles
	role    *Role
	enemies []*Role
	// whether successfully meet the first boss (start event depends on it)
	successd bool
	// handle user input
	reader *bufio.Reader
	// seeded rng shared across all game systems (card rewards, enemies, events, etc.)
	rng *Rng
}

func (g Game) Read(limit uint8) uint {
	// the max input should less then limit
	for {
		input, err := g.reader.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "Can't read from user: %v", err)
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil || !(1 <= n && uint8(n) <= limit) {
			fmt.Fprintf(os.Stderr, "%v is not a valid input, input need be numbers between 1 and %v\n", n, limit)
			continue
		}
		return uint(n)
	}
}

func (g Game) select_role() {
	fmt.Printf("Select a role from 1-4\n")
	roleID := g.Read(4)
	g.role.New(roleID)
	fmt.Printf("You selected %v\n", g.role)
}

// https://slay-the-spire.fandom.com/wiki/Neow
func (g Game) start_event() {
	fmt.Printf("Select a start option\n")
	var startEvent []Event
	if !g.successd {
		// If you failed to reach the Boss of the Exordium in your last run, the Blessings you can have are:
		// Max HP +8/6/7/7 (Ironclad/Silent/Defect/Watcher)
		// NeowsBlessing Enemies in the next three combat will have one health.
		startEvent = append(startEvent, Event{Buff: AddMaxHP{id: g.role.id}})
		startEvent = append(startEvent, Event{Buff: NeowsBlessing{}})
	} else {
		// If you reached the Boss of the Exordium, Neow will offer you four Blessings, and you can choose one of them.

		// The first Blessing will be a card-related reward from the following list:
		// Remove a card.
		// Transform a card.
		// Upgrade a card.
		// Choose a card to obtain. (Choose one of 3 random cards from your Class)
		// Choose an uncommon colorless card to obtain.
		// Obtain a random rare card.
	}
	for i, event := range startEvent {
		fmt.Printf("Option %v: %v\n", i+1, event)
	}
	n := len(startEvent)
	option := g.Read(uint8(n)) - 1
	startEvent[option].Apply(g.role)
}

func (g Game) climb() {
	g.role.PrintDeck()
}
