package main

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
)

func TestGenerateAct1_Floor0IsAllMonster(t *testing.T) {
	rng := core.NewRng(42)
	m := GenerateAct1(rng)

	for col := range m.Cols {
		n := m.Nodes[0][col]
		if n == nil {
			continue
		}
		if n.Type != RoomMonster {
			t.Errorf("floor 0 col %d: got %s, want Monster", col, n.Type)
		}
	}
}

func TestGenerateAct1_LastFloorIsAllRest(t *testing.T) {
	rng := core.NewRng(42)
	m := GenerateAct1(rng)

	lastF := m.Floors - 1
	for col := range m.Cols {
		n := m.Nodes[lastF][col]
		if n == nil {
			continue
		}
		if n.Type != RoomRest {
			t.Errorf("floor %d (last) col %d: got %s, want Rest", lastF, col, n.Type)
		}
	}
}

func TestGenerateAct1_NoEliteOrRestOnFloors0to4(t *testing.T) {
	for seed := range uint64(20) {
		m := GenerateAct1(core.NewRng(seed))
		for f := range 5 {
			for col := range m.Cols {
				n := m.Nodes[f][col]
				if n == nil {
					continue
				}
				if n.Type == RoomElite || n.Type == RoomRest {
					t.Errorf("seed %d floor %d col %d: got %s, Elite/Rest not allowed below floor 5",
						seed, f, col, n.Type)
				}
			}
		}
	}
}

func TestGenerateAct1_NoRestOnFloor13(t *testing.T) {
	for seed := range uint64(20) {
		m := GenerateAct1(core.NewRng(seed))
		for col := range m.Cols {
			n := m.Nodes[13][col]
			if n == nil {
				continue
			}
			if n.Type == RoomRest {
				t.Errorf("seed %d floor 13 col %d: Rest not allowed on floor 13 (display 14)",
					seed, col)
			}
		}
	}
}

func TestGenerateAct1_NoConsecutiveSpecialRooms(t *testing.T) {
	isSpecial := func(rt RoomType) bool {
		return rt == RoomElite || rt == RoomShop || rt == RoomRest
	}
	for seed := range uint64(20) {
		m := GenerateAct1(core.NewRng(seed))
		for f := 0; f < m.Floors-1; f++ {
			for col := range m.Cols {
				src := m.Nodes[f][col]
				if src == nil || !isSpecial(src.Type) {
					continue
				}
				for _, dc := range src.Next {
					dst := m.Nodes[f+1][dc]
					if dst != nil && isSpecial(dst.Type) {
						t.Errorf("seed %d floor %d col %d (%s) → floor %d col %d (%s): consecutive special rooms",
							seed, f, col, src.Type, f+1, dc, dst.Type)
					}
				}
			}
		}
	}
}

func TestGenerateAct1_AllNodesHaveNextExceptLastFloor(t *testing.T) {
	rng := core.NewRng(42)
	m := GenerateAct1(rng)

	for f := 0; f < m.Floors-1; f++ {
		for col := range m.Cols {
			n := m.Nodes[f][col]
			if n == nil {
				continue
			}
			if len(n.Next) == 0 {
				t.Errorf("floor %d col %d: node has no Next edges", f, col)
			}
		}
	}
}

func TestGenerateAct1_NoEdgeCrossings(t *testing.T) {
	rng := core.NewRng(42)
	m := GenerateAct1(rng)

	for f := 0; f < m.Floors-1; f++ {
		// Collect all edges (src, dst) at this floor transition.
		type edge struct{ src, dst int }
		var edges []edge
		for col := range m.Cols {
			n := m.Nodes[f][col]
			if n == nil {
				continue
			}
			for _, dst := range n.Next {
				edges = append(edges, edge{col, dst})
			}
		}
		// Check every pair for crossings.
		for i := 0; i < len(edges); i++ {
			for j := i + 1; j < len(edges); j++ {
				a, c := edges[i].src, edges[i].dst
				b, d := edges[j].src, edges[j].dst
				if (a < b && c > d) || (a > b && c < d) {
					t.Errorf("floor %d→%d: edges (%d→%d) and (%d→%d) cross",
						f, f+1, a, c, b, d)
				}
			}
		}
	}
}

func TestGenerateAct1_NextColumnsAreValid(t *testing.T) {
	rng := core.NewRng(99)
	m := GenerateAct1(rng)

	for f := 0; f < m.Floors-1; f++ {
		for col := range m.Cols {
			n := m.Nodes[f][col]
			if n == nil {
				continue
			}
			for _, dst := range n.Next {
				if dst < 0 || dst >= m.Cols {
					t.Errorf("floor %d col %d: Next contains out-of-range col %d", f, col, dst)
				}
				if m.Nodes[f+1][dst] == nil {
					t.Errorf("floor %d col %d: Next col %d has no node at floor %d", f, col, dst, f+1)
				}
			}
		}
	}
}

func TestGenerateAct1_IsDeterministic(t *testing.T) {
	seed := uint64(12345)

	m1 := GenerateAct1(core.NewRng(seed))
	m2 := GenerateAct1(core.NewRng(seed))

	for f := range m1.Floors {
		for col := range m1.Cols {
			n1 := m1.Nodes[f][col]
			n2 := m2.Nodes[f][col]
			if (n1 == nil) != (n2 == nil) {
				t.Fatalf("floor %d col %d: presence differs between runs", f, col)
			}
			if n1 == nil {
				continue
			}
			if n1.Type != n2.Type {
				t.Errorf("floor %d col %d: type %s vs %s", f, col, n1.Type, n2.Type)
			}
			if len(n1.Next) != len(n2.Next) {
				t.Errorf("floor %d col %d: Next len %d vs %d", f, col, len(n1.Next), len(n2.Next))
			}
		}
	}
}

func TestGenerateAct1_HasStartingNodes(t *testing.T) {
	rng := core.NewRng(7)
	m := GenerateAct1(rng)

	starts := m.StartingCols()
	if len(starts) == 0 {
		t.Fatal("no starting columns on floor 0")
	}
	for _, col := range starts {
		if col < 0 || col >= m.Cols {
			t.Errorf("starting col %d out of range [0, %d)", col, m.Cols)
		}
	}
}

func TestResolveEvent_AlwaysReturnsValidType(t *testing.T) {
	valid := map[RoomType]bool{
		RoomMonster: true, RoomElite: true, RoomShop: true,
		RoomTreasure: true, RoomEvent: true,
	}
	rng := core.NewRng(0)
	for range 1000 {
		rt := ResolveEvent(rng)
		if !valid[rt] {
			t.Errorf("ResolveEvent returned unexpected type %q", rt)
		}
	}
}

func TestActMap_Print_DoesNotPanic(t *testing.T) {
	m := GenerateAct1(core.NewRng(42))
	visited := map[[2]int]bool{
		{0, 0}: true,
		{1, 0}: true,
	}
	// Should print without panicking for any combination of args.
	m.Print(visited, 2, []int{0, 1})
	m.Print(visited, -1, nil)
	m.Print(map[[2]int]bool{}, 0, m.StartingCols())
}
