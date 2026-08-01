package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The deck view: the whole deck on one screen, in whichever order the question
// being asked wants it.
//
// A deck gets read for different reasons — how many Attacks are in here, what
// the curve looks like, whether that Rare really made it in, what was picked up
// last — and each of those wants its own order, so the view re-sorts on a
// keypress instead of picking one order for everyone.
//
// Three of the five orders are already visible in a row: the cost is the number
// in the brackets, the name is the name, and gain order is the order the deck
// itself is in. The other two are not, so sorting by type or by rarity groups
// the deck under headers that name each group and count it. That is most of what
// those two sorts are for — "how many Attacks?" is answered by the header rather
// than by counting rows — and it is what keeps rarity readable for a reader who
// is not seeing the colour.

// deckSort is the order the deck view is listed in.
type deckSort uint8

const (
	deckSortGained deckSort = iota // the order the cards were picked up
	deckSortType
	deckSortCost
	deckSortRarity
	deckSortName
)

// The keys that re-sort the open deck view. They are read only while the view is
// up, so 'r' here is rarity rather than the quick-restart it is at every prompt:
// an overlay takes no global keys, and nothing but this view is listening.
const (
	keyDeckSortGained = 'g'
	keyDeckSortType   = 't'
	keyDeckSortCost   = 'c'
	keyDeckSortRarity = 'r'
	keyDeckSortName   = 'n'
)

func (s deckSort) String() string {
	switch s {
	case deckSortType:
		return "type"
	case deckSortCost:
		return "cost"
	case deckSortRarity:
		return "rarity"
	case deckSortName:
		return "name"
	}
	return "gain order"
}

// deckSortForKey maps a keypress to the order it asks for, and reports whether
// the key was one of them at all — anything else closes the view.
func deckSortForKey(key byte) (deckSort, bool) {
	switch key {
	case keyDeckSortGained:
		return deckSortGained, true
	case keyDeckSortType:
		return deckSortType, true
	case keyDeckSortCost:
		return deckSortCost, true
	case keyDeckSortRarity:
		return deckSortRarity, true
	case keyDeckSortName:
		return deckSortName, true
	}
	return deckSortGained, false
}

// deckSortLegend is the prompt under the view: what each key sorts by, and that
// everything else leaves.
func deckSortLegend() string {
	return fmt.Sprintf("sort: [%c]ain order  [%c]ype  [%c]ost  [%c]arity  [%c]ame  │  any other key returns",
		keyDeckSortGained, keyDeckSortType, keyDeckSortCost, keyDeckSortRarity, keyDeckSortName)
}

// deckNameWidth is the name column. Twenty is the longest name a run can hold
// — the two eighteen-letter Colorless cards, upgraded — so no row ever pushes
// the columns to its right out of line. It is printPileView's width too.
const deckNameWidth = 20

// deckEntry is one row of the view: a card and the number of copies of it the
// deck holds. Two cards collapse into one row when they would print the same
// row, which means an upgraded copy keeps its own line.
type deckEntry struct {
	name   string // display name, upgrade marker and all
	desc   string
	cost   int
	typ    core.CardType
	rarity core.Rarity
	count  int
	gained int // where the first copy sits in the deck
}

// collectDeckEntries collapses a deck into its rows, in gain order.
func collectDeckEntries(deck []*core.Card) []deckEntry {
	index := map[string]int{}
	entries := make([]deckEntry, 0, len(deck))
	for _, c := range deck {
		if c == nil {
			continue
		}
		name, desc := cardMenuName(c), c.Desc
		if c.IsUpgraded() {
			desc = c.DescPlus
		}
		cost := c.EffectiveCost()
		key := fmt.Sprintf("%d|%s|%s", cost, name, desc)
		if i, ok := index[key]; ok {
			entries[i].count++
			continue
		}
		index[key] = len(entries)
		entries = append(entries, deckEntry{
			name:   name,
			desc:   desc,
			cost:   cost,
			typ:    c.Type,
			rarity: c.Rarity,
			count:  1,
			gained: len(entries),
		})
	}
	return entries
}

// typeRank and rarityRank are the orders the two grouping sorts read in: types
// in the order the game lists them, rarities richest first. rarityRank is the
// draw pile's order too — the one it falls back to when it may not show its real
// one — so the two lists rank a card the same way.
func typeRank(t core.CardType) int {
	switch t {
	case core.TypeAttack:
		return 0
	case core.TypeSkill:
		return 1
	case core.TypePower:
		return 2
	case core.TypeStatus:
		return 3
	case core.TypeCurse:
		return 4
	}
	return 5
}

func rarityRank(r core.Rarity) int {
	switch r {
	case core.RarityRare:
		return 0
	case core.RarityUncommon:
		return 1
	case core.RarityCommon:
		return 2
	case core.RarityBasic:
		return 3
	case core.RaritySpecial:
		return 4
	case core.RarityCurse:
		return 5
	}
	return 6
}

// costRank sorts a curve. The two non-numeric costs are stored as negatives, so
// they have to be lifted past the numbers rather than sorted with them: an
// unplayable Burn is not cheaper than a Strike.
func costRank(cost int) int {
	switch cost {
	case core.CostX:
		return 100
	case core.CostUnplayable:
		return 101
	}
	return cost
}

// sortDeckEntries orders rows for one of the sorts. Every sort ends up total:
// ties inside a group fall back to name and then to gain order, so the same deck
// always renders the same way.
func sortDeckEntries(entries []deckEntry, mode deckSort) {
	slices.SortStableFunc(entries, func(a, b deckEntry) int {
		switch mode {
		case deckSortType:
			if d := typeRank(a.typ) - typeRank(b.typ); d != 0 {
				return d
			}
			if d := costRank(a.cost) - costRank(b.cost); d != 0 {
				return d
			}
		case deckSortCost:
			if d := costRank(a.cost) - costRank(b.cost); d != 0 {
				return d
			}
		case deckSortRarity:
			if d := rarityRank(a.rarity) - rarityRank(b.rarity); d != 0 {
				return d
			}
			if d := costRank(a.cost) - costRank(b.cost); d != 0 {
				return d
			}
		case deckSortName:
		default: // gain order, which the rows are already in
			return a.gained - b.gained
		}
		if d := strings.Compare(a.name, b.name); d != 0 {
			return d
		}
		return a.gained - b.gained
	})
}

// deckGroup is the header a row belongs under, or "" for the sorts whose key is
// already a column.
func (e deckEntry) deckGroup(mode deckSort) string {
	switch mode {
	case deckSortType:
		return string(e.typ)
	case deckSortRarity:
		return string(e.rarity)
	}
	return ""
}

// printDeckView renders the deck for the overlay: one line per card, identical
// copies collapsed into a single "×N" line so a large deck stays scannable, in
// the order the player last asked for.
func (g *Game) printDeckView() {
	deck := g.player.Deck
	fmt.Printf("  %s's Deck — %d cards — sorted by %v\n\n", g.player.Name, len(deck), g.deckSort)

	entries := collectDeckEntries(deck)
	sortDeckEntries(entries, g.deckSort)

	group := ""
	for i, e := range entries {
		if next := e.deckGroup(g.deckSort); next != group {
			group = next
			if i > 0 {
				fmt.Println()
			}
			fmt.Printf("  ── %s (%d) ──\n", group, groupSize(entries[i:], g.deckSort, group))
		}
		countStr := ""
		if e.count > 1 {
			countStr = fmt.Sprintf("×%d", e.count)
		}
		name := core.PadTo(core.Paint(e.rarity.Color(), e.name), e.name, deckNameWidth)
		fmt.Printf("  [%s] %s %-4s %s\n", formatCost(e.cost), name, countStr, e.desc)
	}
}

// groupSize counts the cards — not the rows — a header covers. Rows are sorted,
// so a group is the run of them at the front of what is left.
func groupSize(rest []deckEntry, mode deckSort, group string) int {
	total := 0
	for _, e := range rest {
		if e.deckGroup(mode) != group {
			break
		}
		total += e.count
	}
	return total
}

// showDeckView opens the deck overlay. It stays open for as long as sort keys
// are pressed, and closes on anything else.
func (g *Game) showDeckView() {
	g.showLiveOverlay("Deck", deckSortLegend(), g.printDeckView, func(key byte) bool {
		mode, ok := deckSortForKey(key)
		if ok {
			g.deckSort = mode
		}
		return ok
	})
}
