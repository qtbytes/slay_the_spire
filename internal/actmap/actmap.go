package actmap

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// ─── Room types ───────────────────────────────────────────────────────────────

// RoomType identifies what a map node contains.
type RoomType string

const (
	RoomMonster  RoomType = "Monster"
	RoomElite    RoomType = "Elite"
	RoomRest     RoomType = "Rest"
	RoomShop     RoomType = "Shop"
	RoomEvent    RoomType = "Event"
	RoomTreasure RoomType = "Treasure"
	RoomBoss     RoomType = "Boss"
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
	Next  []int // sorted column indices reachable at floor+1
	// Burning marks the act's one burning elite, the fight the Emerald Key is
	// taken from. Absent from saves written before the keys existed, which is
	// correct: those runs had no key to guard.
	Burning bool
}

// Icon is the marker this room flies on the map: its type's, except that a
// burning elite flies its own. The key it guards is worth a detour, and a detour
// is a thing to plan rather than to stumble into.
//
// It is the plain letter, always. What the map draws is paintedIcon; this is
// what the map measures, and what everything else compares against.
func (n *MapNode) Icon() string {
	if n == nil {
		return " "
	}
	if n.Burning {
		return "K"
	}
	return n.Type.Icon()
}

// roomColors is the map's palette. A floor of rooms is a row of single letters,
// and a colour is what lets the eye find the elite on it without reading each
// one — the letters stay, so nothing is only a colour.
//
// Monster rooms are left unpainted on purpose: they are most of the map, and a
// colour every third cell wears is not a signal.
var roomColors = map[RoomType]core.Color{
	RoomElite:    core.ColorRed,
	RoomRest:     core.ColorGreen,
	RoomShop:     core.ColorYellow,
	RoomEvent:    core.ColorCyan,
	RoomTreasure: core.ColorBrightYellow,
	RoomBoss:     core.ColorBrightMagenta,
}

// burningEliteColor is the loudest thing on the map, for the one room on it
// carrying a key.
const burningEliteColor = core.ColorBrightRed

// bossColor paints the boss row's marker and the legend that names it.
const bossColor = core.ColorBrightMagenta

// paintedIcon is the marker as the map draws it: the same single column Icon
// returns, in the room's colour. The cell around it is measured before this is
// called, so the escapes never enter the width.
func (n *MapNode) paintedIcon() string {
	if n == nil {
		return " "
	}
	if n.Burning {
		return core.Paint(burningEliteColor, n.Icon())
	}
	return core.Paint(roomColors[n.Type], n.Icon())
}

// paintedRoomIcon is a room type's marker in its own colour, for the legend that
// names what each letter means.
func paintedRoomIcon(rt RoomType) string { return core.Paint(roomColors[rt], rt.Icon()) }

// ActMap is the fully generated map for one act.
type ActMap struct {
	Nodes  [][]*MapNode // [floor][col]; nil slot = no room here
	Floors int          // number of playable floors before the boss
	Cols   int
	Boss   string // the boss awaiting at the end of the act, chosen at generation
	Act    int    // which act this map is (1 = the Exordium, 2 = the City, 3 = the Beyond)
}

// BurningElite returns the act's one burning elite — the fight the Emerald Key
// is taken from — or nil for a map without one. Every generated act has one; the
// Ending, which lies past the door the keys open, does not.
func (m *ActMap) BurningElite() *MapNode {
	if m == nil {
		return nil
	}
	for _, row := range m.Nodes {
		for _, n := range row {
			if n != nil && n.Burning {
				return n
			}
		}
	}
	return nil
}

// HasBurningElite reports whether the act's map holds a burning elite, which is
// what the legend keys off.
func (m *ActMap) HasBurningElite() bool { return m.BurningElite() != nil }

// ClearBurningElite puts the fire out: the act's elites are all ordinary ones.
// A run that already holds the Emerald Key has nothing left to take off a
// burning elite, so the acts ahead of it lay out none.
func (m *ActMap) ClearBurningElite() {
	if n := m.BurningElite(); n != nil {
		n.Burning = false
	}
}

type bossEntry struct {
	Name string
	Icon string
}

// actBossPools lists each act's boss encounters with the single-letter marker
// shown on the map's boss row, so the player can see which one awaits from the
// start. Index 0 is Act 1.
var actBossPools = [][]bossEntry{
	{
		{Name: "Slime Boss", Icon: "S"},
		{Name: "Hexaghost", Icon: "H"},
		{Name: "The Guardian", Icon: "G"},
	},
	{
		{Name: "The Champ", Icon: "C"},
		{Name: "Bronze Automaton", Icon: "A"},
		{Name: "The Collector", Icon: "K"},
	},
	{
		{Name: "The Awakened One", Icon: "O"},
		{Name: "Donu and Deca", Icon: "D"},
		{Name: "Time Eater", Icon: "T"},
	},
	{
		// The Ending has one boss and no pool to draw it from, so H is free to
		// mean the Heart here: markers only have to tell apart the bosses that
		// could turn up on the same map, and no map shows both this and the
		// Exordium's Hexaghost. It is a plain letter for the same reason every
		// other marker is: the map is a grid of three-column cells, and a glyph a
		// terminal may render double-width pushes its row out of line.
		{Name: "Corrupt Heart", Icon: "H"},
	},
}

// actNames labels each act, for headers and the resume summary.
var actNames = []string{"The Exordium", "The City", "The Beyond", "The Ending"}

// FinalAct is the last act implemented. Beating its boss ends the run.
const FinalAct = 4

// BossEndsTheClimb reports whether an act's boss is the last fight of the Spire
// as the run knows it: the Beyond's, past which the way on is a locked door and
// not another act, and the Ending's, past which there is nothing. Neither is
// followed by a boss chest and neither hands out rewards — the Spire pays for
// the two bosses that open a way it has already shown you, and not for these.
func BossEndsTheClimb(act int) bool { return act >= FinalAct-1 }

// ActName returns the act's title, or a bare "Act N" for one with no name yet.
func ActName(act int) string {
	if act >= 1 && act <= len(actNames) {
		return actNames[act-1]
	}
	return fmt.Sprintf("Act %d", act)
}

// bossesForAct returns the boss pool for an act, defaulting to Act 1's.
func bossesForAct(act int) []bossEntry {
	if act >= 1 && act <= len(actBossPools) {
		return actBossPools[act-1]
	}
	return actBossPools[0]
}

// BossIcon returns the map marker for a boss name, or "B" if the name is unknown
// (e.g. a map generated before a boss was assigned).
func BossIcon(name string) string {
	for _, pool := range actBossPools {
		for _, b := range pool {
			if b.Name == name {
				return b.Icon
			}
		}
	}
	return "B"
}

// ─── Generation constants ─────────────────────────────────────────────────────

// ActFloors is the number of playable floors in a generated act; the boss lives
// beyond floor ActFloors-1.
const ActFloors = 15

// endingFloors is how many playable floors the Ending has. It is not generated
// and not walked as a choice of paths: three rooms in a fixed order, then the
// Heart.
const endingFloors = 3

// FloorsIn returns the number of playable floors in an act — every act but the
// Ending is a full 15-row map.
func FloorsIn(act int) int {
	if act >= FinalAct {
		return endingFloors
	}
	return ActFloors
}

// FloorsPerAct is how many numbers one act consumes in the game's continuous
// floor count: the 15 playable rows, the boss, and the boss chest. Act 1 is
// floors 1-17, Act 2 is 18-34, so an act's boss sits on FirstFloor(act)+15.
const FloorsPerAct = ActFloors + 2

// FirstFloor is the continuous floor number of an act's first playable row —
// 1 for the Exordium, 18 for the City, 52 for the Ending. Only the Ending is
// shorter than a full act, and nothing follows it, so the uniform stride still
// lands every act on its real floor number.
func FirstFloor(act int) int {
	if act < 1 {
		act = 1
	}
	return (act-1)*FloorsPerAct + 1
}

const (
	mapCols  = 7
	numPaths = 6
)

// ─── Map generation ───────────────────────────────────────────────────────────

// GenerateAct1 builds a complete Act 1 map with the seeded RNG.
func GenerateAct1(rng *core.Rng) *ActMap { return GenerateAct(rng, 1) }

// GenerateAct builds a complete map for the given act with the seeded RNG.
// Every act is laid out by the same rules; only the boss pool differs.
//
// Layout rules (based on the STS map oracle):
//  1. 6 random column-walks form the skeleton; edge-crossings are fixed.
//  2. The first two paths must start at different columns.
//  3. Floor  0 (display  1): all Monster (forced).
//  4. Floor 14 (display 15): all Rest Site (forced).
//  5. Floors 0-4  (display 1-5):  Elite and Rest may not appear.
//  6. Floor  13 (display 14):     Rest may not appear.
//  7. Elite, Shop, and Rest cannot repeat in path-consecutive rooms (a Rest may
//     follow an Elite; only Rest→Rest, Elite→Elite and Shop→Shop are barred).
//  8. From one room with ≥2 outgoing paths, no two special-type (Elite/Shop/Rest)
//     destinations may share the same type.
func GenerateAct(rng *core.Rng, act int) *ActMap {
	if act >= FinalAct {
		return generateEnding(act)
	}

	paths := generatePaths(rng)

	// Allocate node grid.
	nodes := make([][]*MapNode, ActFloors)
	for f := range ActFloors {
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
		for f := range ActFloors - 1 {
			src := nodes[f][p[f]]
			dst := p[f+1]
			if !containsInt(src.Next, dst) {
				src.Next = append(src.Next, dst)
			}
		}
	}
	for f := range ActFloors {
		for col := range mapCols {
			if n := nodes[f][col]; n != nil {
				sort.Ints(n.Next)
			}
		}
	}

	// Build predecessor map, then assign room types with constraint enforcement.
	prev := buildPrevMap(nodes)
	assignRoomTypes(rng, nodes, prev)

	// Pick the boss last so it doesn't perturb node-layout RNG. Storing it on the
	// map lets the boss row reveal which boss awaits and lets runBoss spawn it.
	pool := bossesForAct(act)
	boss := pool[rng.Intn(len(pool))].Name

	// One elite burns, and the Emerald Key is what it guards. Chosen after the
	// boss for the same reason the boss is chosen after the layout: it must not
	// perturb anything laid out above it.
	markBurningElite(rng, nodes)

	return &ActMap{Nodes: nodes, Floors: ActFloors, Cols: mapCols, Boss: boss, Act: act}
}

// endingRooms is the Ending's map, in order and in full: a campfire to prepare
// at, a merchant to spend the run's last gold at, and the Spire's guards. There
// is no branch and no randomness — every run that gets this far walks the same
// three rooms into the Heart. There are no ? rooms here either, which is why
// the act needs no event pool.
var endingRooms = []RoomType{RoomRest, RoomShop, RoomElite}

// generateEnding builds the Ending's fixed map. It takes no RNG: the layout is
// the same every run, and the boss is the only one there is.
func generateEnding(act int) *ActMap {
	col := mapCols / 2
	nodes := make([][]*MapNode, len(endingRooms))
	for f, room := range endingRooms {
		nodes[f] = make([]*MapNode, mapCols)
		node := &MapNode{Type: room, Floor: f, Col: col}
		if f < len(endingRooms)-1 {
			node.Next = []int{col}
		}
		nodes[f][col] = node
	}
	return &ActMap{
		Nodes:  nodes,
		Floors: len(endingRooms),
		Cols:   mapCols,
		Boss:   bossesForAct(act)[0].Name,
		Act:    act,
	}
}

// generatePaths creates numPaths random column-walks of length ActFloors,
// fixing pairwise crossing edges after every floor step.
// The first two paths are guaranteed to start at different columns.
func generatePaths(rng *core.Rng) [][]int {
	paths := make([][]int, numPaths)
	for i := range numPaths {
		paths[i] = make([]int, ActFloors)
	}

	paths[0][0] = rng.Intn(mapCols)
	for i := 1; i < numPaths; i++ {
		col := rng.Intn(mapCols)
		// Guarantee the first two starting columns are different.
		if i == 1 && col == paths[0][0] {
			col = (col + 1) % mapCols
		}
		paths[i][0] = col
	}

	for f := range ActFloors - 1 {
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
// Swapping c and d makes both non-crossing without changing which columns exist.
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

// buildPrevMap returns prev[f][c] = sorted column indices in floor f-1 that
// have a path edge pointing to (f, c).
func buildPrevMap(nodes [][]*MapNode) [][][]int {
	floors := len(nodes)
	cols := len(nodes[0])
	prev := make([][][]int, floors)
	for f := range floors {
		prev[f] = make([][]int, cols)
	}
	for f := 0; f < floors-1; f++ {
		for c := range cols {
			if n := nodes[f][c]; n != nil {
				for _, nc := range n.Next {
					prev[f+1][nc] = append(prev[f+1][nc], c)
				}
			}
		}
	}
	return prev
}

// treasureFloor is floor 8 (display 9), the forced all-Treasure row.
const treasureFloor = 8

// assignRoomTypes fills in Type for every non-nil node, obeying all placement
// rules. Nodes are processed floor-by-floor, column-by-column.
//
// Rooms come from a shuffled pool sized to the whole map rather than from an
// independent roll per node. That distinction matters: Rest and Elite are
// illegal on 6 of the 13 rollable floors, so per-node rolls threw away every
// rest that landed on floors 1-5 or 14 and the map ended up with roughly half
// the campfires the percentages promise. A pool defers a room that does not fit
// here to the next node that can take it, so the map lands on its intended
// composition.
//
// Fixed floors are pre-assigned first so that the forward consecutive check
// in isValidRoomType can see them when processing adjacent floors.
func assignRoomTypes(rng *core.Rng, nodes [][]*MapNode, prev [][][]int) {
	floors := len(nodes)
	cols := len(nodes[0])

	// Pre-assign forced floors so constraint checks on adjacent floors see them.
	// Floor  0 (display  1): all Monster
	// Floor  8 (display  9): all Treasure
	// Floor 14 (display 15): all Rest
	for c := range cols {
		if n := nodes[0][c]; n != nil {
			n.Type = RoomMonster
		}
		if n := nodes[treasureFloor][c]; n != nil {
			n.Type = RoomTreasure
		}
		if n := nodes[floors-1][c]; n != nil {
			n.Type = RoomRest
		}
	}

	rolled := func(f int) bool { return f != 0 && f != treasureFloor && f != floors-1 }

	assignable := 0
	for f := range floors {
		if !rolled(f) {
			continue
		}
		for c := range cols {
			if nodes[f][c] != nil {
				assignable++
			}
		}
	}

	pool := newRoomPool(rng, assignable)

	// Visit nodes in random order. Assigning floor-by-floor would dump every
	// Rest and Elite the early floors could not take onto floor 5, the first
	// floor that accepts them — a wall of campfires on display floor 6. Random
	// order spreads the held-back rooms evenly over the floors that allow them.
	order := make([]*MapNode, 0, assignable)
	for f := range floors {
		if !rolled(f) {
			continue
		}
		for c := range cols {
			if n := nodes[f][c]; n != nil {
				order = append(order, n)
			}
		}
	}
	for i := len(order) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		order[i], order[j] = order[j], order[i]
	}

	for _, n := range order {
		n.Type = takeRoomFromPool(&pool, n.Floor, n.Col, nodes, prev)
	}
}

// roomPoolShares is the map's intended composition: 5% Shop, 12% Rest, 8% Elite,
// 22% Event, and the remaining ~53% Monster.
var roomPoolShares = []struct {
	Type  RoomType
	Share float64
}{
	{RoomShop, 0.05},
	{RoomRest, 0.12},
	{RoomElite, 0.08},
	{RoomEvent, 0.22},
}

// newRoomPool builds the shuffled bag of rooms to distribute over the map's
// assignable nodes, topped up with Monsters and shuffled with the map RNG.
func newRoomPool(rng *core.Rng, assignable int) []RoomType {
	pool := make([]RoomType, 0, assignable)
	for _, share := range roomPoolShares {
		for range int(float64(assignable)*share.Share + 0.5) {
			pool = append(pool, share.Type)
		}
	}
	for len(pool) < assignable {
		pool = append(pool, RoomMonster)
	}
	for i := len(pool) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		pool[i], pool[j] = pool[j], pool[i]
	}
	return pool
}

// takeRoomFromPool removes and returns the first pooled room that may sit at
// (floor, col), leaving the rest of the pool for later nodes. A node no pooled
// room fits becomes a Monster, which is always legal.
func takeRoomFromPool(pool *[]RoomType, floor, col int, nodes [][]*MapNode, prev [][][]int) RoomType {
	for i, t := range *pool {
		if !floorAllowsRoomType(t, floor) || !isValidRoomType(t, floor, col, nodes, prev) {
			continue
		}
		*pool = append((*pool)[:i], (*pool)[i+1:]...)
		return t
	}
	return RoomMonster
}

// floorAllowsRoomType applies the per-floor bans: Elite and Rest may not appear
// on floors 0-4 (display 1-5), and Rest may not appear on floor 13 (display 14),
// the floor below the forced Rest row.
func floorAllowsRoomType(t RoomType, floor int) bool {
	switch t {
	case RoomRest:
		return floor >= 5 && floor != 13
	case RoomElite:
		return floor >= 5
	}
	return true
}

// isValidRoomType reports whether type t may be placed at node (floor, col)
// given the rooms already assigned to earlier columns on the same floor and to
// the previous and next floors.
//
// Constraints (only checked for "special" types — Elite, Shop, Rest) — each is
// about repeating the SAME type, per the map oracle's "Elite, Merchant and Rest
// Site cannot be consecutive". An Elite following a Rest is legal, and so is a
// Rest on the floor below the forced Rest row:
//  1. Consecutive (backward): no predecessor node at floor-1 carries type t.
//  2. Consecutive (forward):  no already-assigned successor node at floor+1
//     carries type t (catches the floor-13 → forced-Rest-14 case).
//  3. Uniqueness: no sibling node at the same floor that shares a predecessor
//     may already carry type t.
func isValidRoomType(t RoomType, floor, col int, nodes [][]*MapNode, prev [][][]int) bool {
	if !isSpecial(t) {
		// Monster and Event are structurally unconstrained beyond floor rules.
		return true
	}
	if floor == 0 {
		// Floor 0 is all Monster; special types are never rolled here.
		return true
	}

	// 1. Consecutive constraint — backward (predecessors).
	for _, pc := range prev[floor][col] {
		if pn := nodes[floor-1][pc]; pn != nil && pn.Type == t {
			return false
		}
	}

	// 2. Consecutive constraint — forward (successors, may be pre-assigned).
	if floor+1 < len(nodes) {
		if curNode := nodes[floor][col]; curNode != nil {
			for _, nc := range curNode.Next {
				if succ := nodes[floor+1][nc]; succ != nil && succ.Type == t {
					return false
				}
			}
		}
	}

	// 3. Uniqueness constraint: siblings sharing a predecessor cannot both be t.
	for _, pc := range prev[floor][col] {
		pn := nodes[floor-1][pc]
		if pn == nil {
			continue
		}
		for _, nc := range pn.Next {
			if nc == col {
				continue
			}
			if sib := nodes[floor][nc]; sib != nil && sib.Type == t {
				return false
			}
		}
	}

	return true
}

// isSpecial reports whether a room type is subject to the consecutive and
// uniqueness placement constraints.
func isSpecial(t RoomType) bool {
	return t == RoomElite || t == RoomShop || t == RoomRest
}

// ─── Unknown room resolution with ramp ───────────────────────────────────────

// EventRampState tracks the evolving probabilities for Unknown (?) room resolution.
//
// Each type starts at a base probability and ramps up by its ramp value every
// time it is NOT the result of a resolve. When it IS the result, its probability
// resets to the base. The Event (shrine/text) probability is the remainder after
// all other types are summed; if the total exceeds 100 the excess is taken from
// Event first (floored at 0), then Treasure, then Shop.
//
// Base / ramp values (from global_statistics.md):
//
//	Monster  10 / +10
//	Shop      3 /  +3
//	Treasure  2 /  +2
//	Event       = remainder
//
// Elite fights are not resolved from ? rooms in this implementation.
type EventRampState struct {
	monsterChance  int
	shopChance     int
	treasureChance int
}

// NewEventRampState returns a fresh ramp state at the start-of-act base values.
func NewEventRampState() *EventRampState {
	return &EventRampState{
		monsterChance:  10,
		shopChance:     3,
		treasureChance: 2,
	}
}

// Chances returns the current ramp counters, in the order the ramp applies
// them. It exists so the driver can serialize a run's ? room state without the
// counters themselves becoming writable from outside.
func (s *EventRampState) Chances() (monster, shop, treasure int) {
	if s == nil {
		return 0, 0, 0
	}
	return s.monsterChance, s.shopChance, s.treasureChance
}

// RestoreEventRamp rebuilds a ramp state from counters produced by Chances,
// used when a saved run is loaded.
func RestoreEventRamp(monster, shop, treasure int) *EventRampState {
	return &EventRampState{
		monsterChance:  monster,
		shopChance:     shop,
		treasureChance: treasure,
	}
}

// Resolve picks a room type for a ? room, then updates the ramp state.
func (s *EventRampState) Resolve(rng *core.Rng) RoomType {
	m := s.monsterChance
	sh := s.shopChance
	tr := s.treasureChance
	ev := 100 - m - sh - tr

	// If the sum exceeds 100, bleed excess from Event → Treasure → Shop.
	if ev < 0 {
		excess := -ev
		ev = 0
		if tr >= excess {
			tr -= excess
		} else {
			excess -= tr
			tr = 0
			if sh >= excess {
				sh -= excess
			} else {
				sh = 0
			}
		}
	}

	weights := []int{m, sh, tr, ev}
	types := []RoomType{RoomMonster, RoomShop, RoomTreasure, RoomEvent}
	result := types[core.WeightedIndex(rng, weights)]

	// Reset rolled type to base; ramp up all others.
	if result == RoomMonster {
		s.monsterChance = 10
	} else {
		s.monsterChance += 10
	}
	if result == RoomShop {
		s.shopChance = 3
	} else {
		s.shopChance += 3
	}
	if result == RoomTreasure {
		s.treasureChance = 2
	} else {
		s.treasureChance += 2
	}

	return result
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
// The map is a grid of fixed-width cells: labelW characters of floor label and
// the divider, then cellW per column with the room's glyph in the middle of it.
// The path rows between the floors are laid out against the same two numbers.
const (
	labelW = 7
	cellW  = 3
)

// pathRow draws the edges from floor f to the floor above it: a │ where a room
// leads straight up, a \\ or a / where it leads to the column beside it.
//
// Those three are the whole alphabet, because every step a path takes is to a
// neighbouring column — see generatePaths, which is what the edges are. Which is
// also the answer to the question the map used to raise: a room directly above
// another is not reachable from it unless a path actually made that step, and
// without these lines there was nothing on the screen that said so.
func (m *ActMap) pathRow(f int) string {
	if f < 0 || f+1 >= m.Floors {
		return ""
	}
	line := make([]rune, labelW+cellW*m.Cols)
	for i := range line {
		line[i] = ' '
	}
	// The label column's divider runs on down between the floors.
	line[labelW-1] = '│'

	drawn := false
	for col := range m.Cols {
		n := m.Nodes[f][col]
		if n == nil {
			continue
		}
		glyph := labelW + cellW*col + 1
		for _, next := range n.Next {
			switch next - col {
			case 0:
				line[glyph] = '│'
			case 1:
				line[glyph+1] = '\\'
			case -1:
				line[glyph-1] = '/'
			}
			drawn = true
		}
	}
	if !drawn {
		return ""
	}
	return string(line)
}

func (m *ActMap) Print(visitedSet map[[2]int]bool, nextFloor int, nextCols []int) {
	// Build a fast lookup for next-accessible columns on nextFloor.
	nextSet := make(map[int]bool, len(nextCols))
	for _, c := range nextCols {
		nextSet[c] = true
	}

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

	// Floor rows, labelled with the run's continuous floor number: 1-15 in the
	// Exordium, 18-32 in the City.
	first := FirstFloor(m.Act)
	for f := range m.Floors {
		var row strings.Builder
		fmt.Fprintf(&row, "  %3d │", first+f)
		for col := range m.Cols {
			n := m.Nodes[f][col]
			switch {
			case n == nil:
				row.WriteString(strings.Repeat(" ", cellW))
			case visitedSet[[2]int{f, col}]:
				// Already visited.
				row.WriteString("(" + n.paintedIcon() + ")")
			case f == nextFloor && nextSet[col]:
				// Reachable next.
				row.WriteString("{" + n.paintedIcon() + "}")
			default:
				row.WriteString(" " + n.paintedIcon() + " ")
			}
		}
		fmt.Println(row.String())
		if f < m.Floors-1 {
			if line := m.pathRow(f); line != "" {
				fmt.Println(line)
			}
		}
	}

	// Boss row.
	fmt.Printf("══════╪%s\n", dRuler)
	var bossRow strings.Builder
	bossRow.WriteString(" Boss │")
	bossCol := m.Cols / 2
	marker := BossIcon(m.Boss)
	for col := range m.Cols {
		if col == bossCol {
			bossRow.WriteString(" " + core.Paint(bossColor, marker) + " ")
		} else {
			bossRow.WriteString("   ")
		}
	}
	fmt.Println(bossRow.String())

	// Legend. Each letter wears the colour it wears on the map above, so the
	// legend is where the palette is learned.
	fmt.Println()
	fmt.Printf("  %s=Monster  %s=Elite  %s=Rest  %s=Shop  %s=Event  %s=Treasure\n",
		paintedRoomIcon(RoomMonster), paintedRoomIcon(RoomElite), paintedRoomIcon(RoomRest),
		paintedRoomIcon(RoomShop), paintedRoomIcon(RoomEvent), paintedRoomIcon(RoomTreasure))
	if m.HasBurningElite() {
		fmt.Printf("  %s=Burning Elite — it guards the Emerald Key\n", core.Paint(burningEliteColor, "K"))
	}
	fmt.Println("  (X)=Visited  {X}=Next choice")
	if m.Boss != "" {
		fmt.Printf("  Boss: %s = %s\n", core.Paint(bossColor, marker), m.Boss)
	}
	fmt.Println()
}

// markBurningElite sets one of the act's elites alight. Every generated act has
// exactly one, which is the only place its Emerald Key can be taken from — the
// Ending is not generated and has none, being past the door the keys open.
func markBurningElite(rng *core.Rng, nodes [][]*MapNode) {
	elites := make([]*MapNode, 0, 8)
	for _, row := range nodes {
		for _, n := range row {
			if n != nil && n.Type == RoomElite {
				elites = append(elites, n)
			}
		}
	}
	if len(elites) == 0 {
		return
	}
	elites[rng.Intn(len(elites))].Burning = true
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
