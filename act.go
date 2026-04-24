package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/qtbytes/slay_the_spire/core"
)

// ─── Room types ──────────────────────────────────────────────────────────────

// RoomType identifies what a map node contains.
type RoomType string

const (
	RoomMonster  RoomType = "Monster"  // Normal combat encounter
	RoomElite    RoomType = "Elite"    // Elite combat encounter
	RoomRest     RoomType = "Rest"     // Rest site
	RoomShop     RoomType = "Shop"     // Merchant
	RoomEvent    RoomType = "Event"    // Unknown — resolved on entry
	RoomTreasure RoomType = "Treasure" // Chest (relic reward)
	RoomBoss     RoomType = "Boss"     // Act boss
)

// Icon returns the single-character label used in the ASCII map.
func (rt RoomType) Icon() string {
	switch rt {
	case RoomMonster:
		return "M"
	case RoomElite:
		return "E"
	case RoomRest:
		return "R"
	case RoomShop:
		return "$"
	case RoomEvent:
		return "?"
	case RoomTreasure:
		return "T"
	case RoomBoss:
		return "B"
	}
	return " "
}

// ─── Map structures ───────────────────────────────────────────────────────────

// MapNode is a single room on the act map.
type MapNode struct {
	Type  RoomType
	Floor int   // 0-indexed floor (0 = first playable floor)
	Col   int   // 0-indexed column
	Next  []int // sorted column indices reachable in floor+1
}

// ActMap is the fully generated map for one act.
type ActMap struct {
	Nodes  [][]*MapNode // [floor][col]; nil slot = no room here
	Floors int          // number of playable floors before the boss
	Cols   int
}

// ─── Generation constants ─────────────────────────────────────────────────────

const (
	act1Floors = 15 // playable floors; boss lives on floor act1Floors
	mapCols    = 6
	numPaths   = 6
)

// ─── Map generation ───────────────────────────────────────────────────────────

// GenerateAct1 builds a complete Act 1 map with the seeded RNG.
//
// Algorithm:
//  1. Generate numPaths independent column-walks (random steps -1/0/+1).
//  2. Fix any edge crossings at each floor transition.
//  3. Collect unique (floor, col) pairs as nodes and wire their edges.
//  4. Assign room types: floors 0-2 are always Monster; the rest use the
//     base percentage table (53 % M / 8 % E / 12 % R / 5 % $ / 22 % ?).
func GenerateAct1(rng *core.Rng) *ActMap {
	paths := generatePaths(rng)

	// Allocate the node grid.
	nodes := make([][]*MapNode, act1Floors)
	for f := range act1Floors {
		nodes[f] = make([]*MapNode, mapCols)
	}

	// Register every (floor, col) visited by at least one path.
	for _, p := range paths {
		for f, col := range p {
			if nodes[f][col] == nil {
				nodes[f][col] = &MapNode{Floor: f, Col: col}
			}
		}
	}

	// Wire edges; deduplicate and sort Next for deterministic display.
	for _, p := range paths {
		for f := range act1Floors - 1 {
			src := nodes[f][p[f]]
			dst := p[f+1]
			if !containsInt(src.Next, dst) {
				src.Next = append(src.Next, dst)
			}
		}
	}
	for f := range act1Floors {
		for col := range mapCols {
			if n := nodes[f][col]; n != nil {
				sort.Ints(n.Next)
			}
		}
	}

	// Assign room types floor by floor.
	for f := range act1Floors {
		for col := range mapCols {
			if n := nodes[f][col]; n != nil {
				n.Type = rollRoomType(rng, f)
			}
		}
	}

	return &ActMap{Nodes: nodes, Floors: act1Floors, Cols: mapCols}
}

// generatePaths creates numPaths random column-walks of length act1Floors,
// fixing pairwise crossing edges after every floor step.
func generatePaths(rng *core.Rng) [][]int {
	paths := make([][]int, numPaths)
	for i := range numPaths {
		paths[i] = make([]int, act1Floors)
		paths[i][0] = rng.Intn(mapCols)
	}
	for f := range act1Floors - 1 {
		for i := range paths {
			prev := paths[i][f]
			paths[i][f+1] = clamp(prev+rng.Intn(3)-1, 0, mapCols-1)
		}
		fixCrossings(paths, f)
	}
	return paths
}

// fixCrossings eliminates edge crossings at the transition floor → floor+1.
// Two edges (a→c) and (b→d) cross when (a<b && c>d) or (a>b && c<d).
// Swapping c and d makes both edges non-crossing without changing which
// columns are visited.
func fixCrossings(paths [][]int, floor int) {
	n := len(paths)
	for i := range n {
		for j := i + 1; j < n; j++ {
			a, c := paths[i][floor], paths[i][floor+1]
			b, d := paths[j][floor], paths[j][floor+1]
			if (a < b && c > d) || (a > b && c < d) {
				paths[i][floor+1], paths[j][floor+1] = d, c
			}
		}
	}
}

// rollRoomType selects a room type for the given 0-indexed floor.
//
// Floors 0-2 (the "First Three Combat Encounters") are always Monster so
// the player eases into the run before harder room types appear.
// Floors 3-14 use the base percentage table from the wiki:
//
//	Monster 53 % | Elite 8 % | Rest 12 % | Shop 5 % | Unknown 22 %
func rollRoomType(rng *core.Rng, floor int) RoomType {
	if floor < 3 {
		return RoomMonster
	}
	weights := []int{53, 8, 12, 5, 22}
	types := []RoomType{RoomMonster, RoomElite, RoomRest, RoomShop, RoomEvent}
	return types[core.WeightedIndex(rng, weights)]
}

// ─── Unknown room resolution ──────────────────────────────────────────────────

// ResolveEvent determines the actual content when a player enters an Unknown
// (Event / ?) room. Ramp variants are collapsed into their base type (they
// differ only in when they become available, not in gameplay mechanics).
// "Deadly Events" Elites are included — they always lurk in the unknown.
//
//	Monster  20 %  (10 Normal + 10 Normal-Ramp)
//	Elite    40 %  (20 Deadly + 20 Deadly-Ramp)
//	Shop      6 %  (3 Shop + 3 Shop-Ramp)
//	Treasure  8 %  (2 + 2 Ramp + 4 Deadly-Ramp)
//	Event    26 %  (actual shrine / text event; remainder to 100)
func ResolveEvent(rng *core.Rng) RoomType {
	weights := []int{20, 40, 6, 8, 26}
	types := []RoomType{RoomMonster, RoomElite, RoomShop, RoomTreasure, RoomEvent}
	return types[core.WeightedIndex(rng, weights)]
}

// ─── ActMap helpers ───────────────────────────────────────────────────────────

// StartingCols returns the sorted column indices that have a node at floor 0.
func (m *ActMap) StartingCols() []int {
	var cols []int
	for col, n := range m.Nodes[0] {
		if n != nil {
			cols = append(cols, col)
		}
	}
	sort.Ints(cols)
	return cols
}

// NodeAt returns the node at (floor, col), or nil if the slot is empty.
func (m *ActMap) NodeAt(floor, col int) *MapNode {
	if floor < 0 || floor >= m.Floors {
		return nil
	}
	return m.Nodes[floor][col]
}

// ─── ASCII map display ────────────────────────────────────────────────────────

// Print renders the act map to stdout.
//
// Cell styles (3 chars wide):
//
//	(X) — room has been visited (key in visitedSet)
//	{X} — room is reachable next (nextFloor + one of nextCols)
//	 X  — room exists but is neither visited nor next
//	    — empty slot (no node at this position)
//
// Pass nextFloor = -1 to suppress {X} highlighting (e.g. initial display
// before the player has chosen a starting room).
func (m *ActMap) Print(visitedSet map[[2]int]bool, nextFloor int, nextCols []int) {
	// Build a fast lookup for next-accessible columns on nextFloor.
	nextSet := make(map[int]bool, len(nextCols))
	for _, c := range nextCols {
		nextSet[c] = true
	}

	cellW := 3
	ruler := strings.Repeat("─", cellW*m.Cols)
	dRuler := strings.Repeat("═", cellW*m.Cols)

	// Column header.
	fmt.Println()
	var hdr strings.Builder
	hdr.WriteString("  Col │")
	for col := range m.Cols {
		fmt.Fprintf(&hdr, " %d ", col)
	}
	fmt.Println(hdr.String())
	fmt.Printf("──────┼%s\n", ruler)

	// Floor rows (top = floor 1, bottom = floor 15).
	for f := range m.Floors {
		var row strings.Builder
		fmt.Fprintf(&row, "  %3d │", f+1)
		for col := range m.Cols {
			n := m.Nodes[f][col]
			switch {
			case n == nil:
				row.WriteString(strings.Repeat(" ", cellW))
			case visitedSet[[2]int{f, col}]:
				// Already visited.
				row.WriteString("(" + n.Type.Icon() + ")")
			case f == nextFloor && nextSet[col]:
				// Reachable next.
				row.WriteString("{" + n.Type.Icon() + "}")
			default:
				row.WriteString(" " + n.Type.Icon() + " ")
			}
		}
		fmt.Println(row.String())
	}

	// Boss row.
	fmt.Printf("══════╪%s\n", dRuler)
	var bossRow strings.Builder
	bossRow.WriteString(" Boss │")
	bossCol := m.Cols / 2
	for col := range m.Cols {
		if col == bossCol {
			bossRow.WriteString(" B ")
		} else {
			bossRow.WriteString("   ")
		}
	}
	fmt.Println(bossRow.String())

	// Legend.
	fmt.Println()
	fmt.Println("  M=Monster  E=Elite  R=Rest  $=Shop  ?=Event  T=Treasure")
	fmt.Println("  (X)=Visited  {X}=Next choice")
	fmt.Println()
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func containsInt(s []int, v int) bool {
	return slices.Contains(s, v)
}
