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
	role *Role
	// whether successfully meet the first boss (start event depends on it)
	successd bool
	// handle user input
	reader *bufio.Reader
}

func (g Game) Read(limit uint8) uint8 {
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
		return uint8(n)
	}
}

func (g Game) select_role() {
	fmt.Printf("Select a role from 1-4\n")
	roleID := g.Read(4)
	g.role.New(roleID)
	fmt.Printf("You selected %v\n", g.role)
}

func (g Game) start_event() {

}

func (g Game) climb() {

}
