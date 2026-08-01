package actmap

import (
	"io"
	"os"
	"regexp"
	"slices"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// ansiPattern matches the escapes core.Paint wraps text in, for the tests that
// check what colour did and did not change.
var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

// captureOutput runs f with stdout redirected, and returns what it printed.
func captureOutput(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	saved := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = saved }()

	printed := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(r)
		printed <- string(b)
	}()
	f()
	w.Close()
	return <-printed
}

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

func TestGenerateAct1_Floor8IsAllTreasure(t *testing.T) {
	for seed := range uint64(20) {
		m := GenerateAct1(core.NewRng(seed))
		for col := range m.Cols {
			n := m.Nodes[8][col]
			if n == nil {
				continue
			}
			if n.Type != RoomTreasure {
				t.Errorf("seed %d floor 8 col %d: got %s, want Treasure", seed, col, n.Type)
			}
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

// The rule bars a special room from repeating along a path — Elite→Elite,
// Shop→Shop, Rest→Rest. Different special types may follow one another (an
// Elite leading into a Rest is a normal, and desirable, map shape).
func TestGenerateAct1_NoRepeatedSpecialRoomsAlongAPath(t *testing.T) {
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
					if dst != nil && dst.Type == src.Type {
						t.Errorf("seed %d floor %d col %d (%s) → floor %d col %d (%s): repeated special room",
							seed, f, col, src.Type, f+1, dc, dst.Type)
					}
				}
			}
		}
	}
}

// The floor below the forced Rest row may still hold an Elite or a Shop; only a
// second Rest is barred there. Treating every special as blocking made floor 13
// (display 14) permanently Monster/Event.
func TestGenerateAct1_Floor13AllowsEliteAndShop(t *testing.T) {
	var sawElite, sawShop bool
	for seed := range uint64(60) {
		m := GenerateAct1(core.NewRng(seed))
		for col := range m.Cols {
			n := m.Nodes[13][col]
			if n == nil {
				continue
			}
			switch n.Type {
			case RoomElite:
				sawElite = true
			case RoomShop:
				sawShop = true
			}
		}
	}
	if !sawElite {
		t.Error("expected floor 13 (display 14) to host an Elite in at least one of 60 maps")
	}
	if !sawShop {
		t.Error("expected floor 13 (display 14) to host a Shop in at least one of 60 maps")
	}
}

// Siblings — two rooms on the same floor reachable from one room — must differ
// in type when they are special, so a fork never offers the same choice twice.
func TestGenerateAct1_SiblingSpecialsAreUnique(t *testing.T) {
	isSpecial := func(rt RoomType) bool {
		return rt == RoomElite || rt == RoomShop || rt == RoomRest
	}
	for seed := range uint64(40) {
		m := GenerateAct1(core.NewRng(seed))
		// Stop before the forced all-Rest row, whose duplicate Rests are the
		// fixed floor, not a rolled choice.
		for f := 0; f < m.Floors-2; f++ {
			for col := range m.Cols {
				src := m.Nodes[f][col]
				if src == nil || len(src.Next) < 2 {
					continue
				}
				seen := map[RoomType]int{}
				for _, dc := range src.Next {
					if dst := m.Nodes[f+1][dc]; dst != nil && isSpecial(dst.Type) {
						seen[dst.Type]++
						if seen[dst.Type] > 1 {
							t.Errorf("seed %d floor %d col %d: two %s destinations from one room", seed, f, col, dst.Type)
						}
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
	state := NewEventRampState()
	for range 1000 {
		rt := state.Resolve(rng)
		if !valid[rt] {
			t.Errorf("Resolve returned unexpected type %q", rt)
		}
	}
}

func TestEventRampState_RampIncreasesChance(t *testing.T) {
	// After many resolves that never hit Monster, monsterChance must have grown.
	// We verify by checking the internal state directly after forced non-monster rolls.
	s := NewEventRampState()
	if s.monsterChance != 10 {
		t.Fatalf("initial monsterChance = %d, want 10", s.monsterChance)
	}
	// Simulate 3 consecutive non-monster results by manually bumping.
	// (Use a seeded RNG that reliably avoids Monster for these iterations.)
	// Instead just check that the base state matches spec.

	if s.shopChance != 3 {
		t.Errorf("initial shopChance = %d, want 3", s.shopChance)
	}
	if s.treasureChance != 2 {
		t.Errorf("initial treasureChance = %d, want 2", s.treasureChance)
	}

	// After a Monster result the monster chance resets; all others ramp.
	rng := core.NewRng(0)
	state := NewEventRampState()
	for range 50 {
		result := state.Resolve(rng)
		if result != RoomMonster {
			if state.monsterChance <= 10 {
				t.Errorf("monsterChance should be ramping up, got %d", state.monsterChance)
			}
		} else {
			// Monster was rolled: monster resets, others ramp.
			if state.monsterChance != 10 {
				t.Errorf("after Monster roll, monsterChance = %d, want 10", state.monsterChance)
			}
			break
		}
	}
}

// TestActMap_RandomTraversal generates a map then walks it floor-by-floor,
// printing the map state at each step and randomly choosing the next node.
// It validates path integrity and exercises the Print function end-to-end.
func TestActMap_RandomTraversal(t *testing.T) {
	rng := core.NewRng(77)
	m := GenerateAct1(rng)

	visited := make(map[[2]int]bool)

	// Pick a random starting column.
	starts := m.StartingCols()
	if len(starts) == 0 {
		t.Fatal("no starting columns on floor 0")
	}
	startCol := starts[rng.Intn(len(starts))]
	current := m.NodeAt(0, startCol)
	if current == nil {
		t.Fatalf("starting node at col %d is nil", startCol)
	}

	for {
		nextCols := append([]int(nil), current.Next...)

		// Print map: current node is visited, its exits highlighted as next.
		// m.Print(visited, current.Floor+1, nextCols)
		t.Logf("Floor %2d col %d  type=%-8s  next=%v",
			current.Floor+1, current.Col, current.Type, nextCols)

		// Mark as visited after printing (so it shows as (X) next iteration).
		visited[[2]int{current.Floor, current.Col}] = true

		// Reached the last playable floor — done.
		if current.Floor+1 >= m.Floors {
			break
		}

		if len(current.Next) == 0 {
			t.Errorf("floor %d col %d: no outgoing edges", current.Floor+1, current.Col)
			break
		}

		// Randomly choose next.
		nextCol := current.Next[rng.Intn(len(current.Next))]
		next := m.NodeAt(current.Floor+1, nextCol)
		if next == nil {
			t.Fatalf("next node (floor %d col %d) is nil — broken edge",
				current.Floor+2, nextCol)
		}
		current = next
	}

	// Print the final fully-visited state.
	m.Print(visited, -1, nil)
	t.Logf("traversal complete: visited %d rooms", len(visited))
}

// Every step a path takes is to a neighbouring column, which is the whole reason
// three characters can draw every edge — and the reason a room directly above
// another is not always reachable from it.
func TestGenerateAct_EveryEdgeStepsOneColumn(t *testing.T) {
	for seed := range uint64(200) {
		m := GenerateAct(core.NewRng(seed), 1)
		for f := range m.Floors {
			for col := range m.Cols {
				n := m.Nodes[f][col]
				if n == nil {
					continue
				}
				for _, next := range n.Next {
					if next < col-1 || next > col+1 {
						t.Fatalf("seed %d: floor %d col %d steps to col %d", seed, f, col, next)
					}
				}
			}
		}
	}
}

// And nothing on the map is stranded: every room above the first floor is the
// far end of somebody's edge. A room with no way in would be a generation bug
// rather than a path the player has to walk around.
func TestGenerateAct_EveryRoomHasAWayIn(t *testing.T) {
	for seed := range uint64(200) {
		m := GenerateAct(core.NewRng(seed), 1)
		for f := 1; f < m.Floors; f++ {
			for col := range m.Cols {
				if m.Nodes[f][col] == nil {
					continue
				}
				reached := false
				for from := range m.Cols {
					if prev := m.Nodes[f-1][from]; prev != nil && slices.Contains(prev.Next, col) {
						reached = true
						break
					}
				}
				if !reached {
					t.Fatalf("seed %d: floor %d col %d has no way in", seed, f, col)
				}
			}
		}
	}
}

// The path row puts its three marks where the rooms are: straight up under the
// glyph, and a lean into the gap on the side it leans towards.
func TestPathRow_DrawsTheThreeStepsWhereTheyBelong(t *testing.T) {
	m := &ActMap{
		Nodes: [][]*MapNode{
			{nil, {Floor: 0, Col: 1, Next: []int{0, 1, 2}}, nil},
			{{Floor: 1, Col: 0}, {Floor: 1, Col: 1}, {Floor: 1, Col: 2}},
		},
		Floors: 2,
		Cols:   3,
	}

	//              │ then the three cells, the middle room leaning both ways.
	want := "      │   /│\\   "
	if got := m.pathRow(0); got != want {
		t.Fatalf("path row\n got %q\nwant %q", got, want)
	}

	// A floor whose rooms lead nowhere draws no row at all rather than a blank.
	m.Nodes[0][1].Next = nil
	if got := m.pathRow(0); got != "" {
		t.Fatalf("expected no row when nothing connects, got %q", got)
	}
}

// The rows the map draws between its floors are made of those three characters
// and nothing else — a stray glyph would be an edge nobody can read.
func TestPathRow_UsesOnlyTheThreeMarks(t *testing.T) {
	m := GenerateAct(core.NewRng(9), 2)
	for f := range m.Floors - 1 {
		for _, r := range m.pathRow(f) {
			switch r {
			case ' ', '│', '\\', '/':
			default:
				t.Fatalf("floor %d: unexpected %q in a path row", f, r)
			}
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

// Colour is added last and changes nothing else. Strip the escapes back out of a
// painted map and what is left is the plain one, character for character —
// which is what keeps the three-column grid from skewing, since a painted glyph
// is longer without being wider.
func TestActMap_Print_ColourChangesNothingButTheColour(t *testing.T) {
	m := GenerateAct1(core.NewRng(9))
	visited := map[[2]int]bool{{0, 0}: true}
	render := func() string {
		return captureOutput(t, func() { m.Print(visited, 1, []int{0, 1}) })
	}

	plain := render()

	core.EnableColor(true)
	defer core.EnableColor(false)
	painted := render()

	if painted == plain {
		t.Fatal("expected the map to be painted once colour is on")
	}
	if got := ansiPattern.ReplaceAllString(painted, ""); got != plain {
		t.Fatalf("colour changed more than the colour:\n--- plain ---\n%s\n--- painted, stripped ---\n%s", plain, got)
	}
}

// The room carrying a key is the loudest thing on the map, and does not wear the
// colour of the elites it is otherwise one of.
func TestMapNode_BurningEliteIsPaintedApartFromTheRest(t *testing.T) {
	core.EnableColor(true)
	defer core.EnableColor(false)

	elite := &MapNode{Type: RoomElite}
	burning := &MapNode{Type: RoomElite, Burning: true}

	if elite.paintedIcon() == burning.paintedIcon() {
		t.Fatal("expected the burning elite to be painted apart from a plain one")
	}
	// The letters underneath are still the letters: colour is never the only
	// thing saying what a room is.
	if elite.Icon() != "E" || burning.Icon() != "K" {
		t.Fatalf("expected plain E and K underneath, got %q and %q", elite.Icon(), burning.Icon())
	}
}

// The map's composition comes from a pool sized to the whole map, so the room
// shares are a property of every map rather than an average the RNG drifts
// around. Per-node rolls could not hold these: rooms rolled onto floors that
// ban them were simply lost, leaving the map short of Rests and Elites.
func TestGenerateAct1_RoomSharesMatchTheIntendedComposition(t *testing.T) {
	const maps = 200
	counts := map[RoomType]int{}
	assignable := 0

	for seed := range uint64(maps) {
		m := GenerateAct1(core.NewRng(seed))
		for f := range m.Floors {
			if f == 0 || f == treasureFloor || f == m.Floors-1 {
				continue // fixed rows are not drawn from the pool
			}
			for c := range m.Cols {
				if n := m.Nodes[f][c]; n != nil {
					counts[n.Type]++
					assignable++
				}
			}
		}
	}

	for _, want := range []struct {
		Type     RoomType
		Lo, Hi   float64
		Expected float64
	}{
		{RoomRest, 0.10, 0.13, 0.12},
		{RoomElite, 0.065, 0.09, 0.08},
		{RoomShop, 0.04, 0.06, 0.05},
		{RoomEvent, 0.20, 0.24, 0.22},
	} {
		got := float64(counts[want.Type]) / float64(assignable)
		if got < want.Lo || got > want.Hi {
			t.Errorf("%s share %.3f, want ~%.2f (within %.3f–%.3f)", want.Type, got, want.Expected, want.Lo, want.Hi)
		}
	}
}

// Rooms held back from the floors that ban them must spread over the floors that
// allow them, not pile onto the first legal floor. Assigning in floor order put
// a wall of campfires on display floor 6.
func TestGenerateAct1_RestsSpreadEvenlyOverEligibleFloors(t *testing.T) {
	const maps = 200
	eligible := []int{5, 6, 7, 9, 10, 11, 12}
	perFloor := map[int]int{}

	for seed := range uint64(maps) {
		m := GenerateAct1(core.NewRng(seed))
		for _, f := range eligible {
			for c := range m.Cols {
				if n := m.Nodes[f][c]; n != nil && n.Type == RoomRest {
					perFloor[f]++
				}
			}
		}
	}

	lo, hi := perFloor[eligible[0]], perFloor[eligible[0]]
	for _, f := range eligible {
		lo = min(lo, perFloor[f])
		hi = max(hi, perFloor[f])
	}
	if lo == 0 || float64(hi) > 2*float64(lo) {
		t.Errorf("Rests are not spread over eligible floors: per-floor totals %v (min %d, max %d)", perFloor, lo, hi)
	}
}

// Pooling also means a map is never left without campfires to route through.
func TestGenerateAct1_EveryMapHasRolledRestsAndElites(t *testing.T) {
	for seed := range uint64(200) {
		m := GenerateAct1(core.NewRng(seed))
		rests, elites := 0, 0
		for f := 0; f < m.Floors-1; f++ {
			for c := range m.Cols {
				n := m.Nodes[f][c]
				if n == nil {
					continue
				}
				switch n.Type {
				case RoomRest:
					rests++
				case RoomElite:
					elites++
				}
			}
		}
		if rests < 2 {
			t.Errorf("seed %d: only %d Rest sites outside the forced row", seed, rests)
		}
		if elites < 2 {
			t.Errorf("seed %d: only %d Elites", seed, elites)
		}
	}
}

// Every generated act sets exactly one of its elites alight: the Emerald Key has
// to be findable, and it must not be findable twice in one act.
func TestBurningElite_OnePerGeneratedAct(t *testing.T) {
	for seed := range uint64(100) {
		for act := 1; act < FinalAct; act++ {
			m := GenerateAct(core.NewRng(seed), act)
			burning := 0
			for _, row := range m.Nodes {
				for _, n := range row {
					if n == nil || !n.Burning {
						continue
					}
					burning++
					if n.Type != RoomElite {
						t.Fatalf("seed %d act %d: a %s room is burning", seed, act, n.Type)
					}
				}
			}
			if burning != 1 {
				t.Fatalf("seed %d act %d: %d burning elites, want 1", seed, act, burning)
			}
		}
	}
}

// The Ending is past the door the keys open, so it guards none of them.
func TestBurningElite_NotInTheEnding(t *testing.T) {
	m := GenerateAct(core.NewRng(9), FinalAct)
	if m.HasBurningElite() {
		t.Fatal("expected the Ending to hold no burning elite")
	}
}

// It flies its own marker, so a key can be planned for rather than stumbled on.
func TestBurningElite_ShowsAsKOnTheMap(t *testing.T) {
	m := GenerateAct(core.NewRng(3), 1)
	n := m.BurningElite()
	if n == nil {
		t.Fatal("expected a burning elite")
	}
	if got := n.Icon(); got != "K" {
		t.Fatalf("expected the burning elite to show as K, got %q", got)
	}
	if got := m.NodeAt(n.Floor, n.Col).Icon(); got != "K" {
		t.Fatalf("expected the map to agree, got %q", got)
	}
}

// Every marker has to be one plain ASCII column wide. The map is a grid of
// three-column cells built by concatenation, so a multi-byte glyph — and above
// all one a terminal renders double-width, as it did the Heart's — pushes the
// row it sits on out of line with every other row.
func TestBossIcons_AreOneASCIIColumn(t *testing.T) {
	for _, pool := range actBossPools {
		for _, boss := range pool {
			if len(boss.Icon) != 1 || boss.Icon[0] < 0x21 || boss.Icon[0] > 0x7e {
				t.Errorf("%s is marked %q, which is not a single printable ASCII column", boss.Name, boss.Icon)
			}
		}
	}
	for _, room := range []RoomType{RoomMonster, RoomElite, RoomRest, RoomShop, RoomEvent, RoomTreasure, RoomBoss} {
		if icon := room.Icon(); len(icon) != 1 {
			t.Errorf("%s is marked %q, which is not a single ASCII column", room, icon)
		}
	}
}
