package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("hello, world")
	reader := bufio.NewReader(os.Stdin)
	g := &Game{reader: reader}
	g.role = &Role{}
	g.select_role()
	g.start_event()
	g.climb()
}
