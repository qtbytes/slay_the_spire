package core

import "testing"

// The rarity offset, worked out against the Card Rewards wiki's own description:
// the offset is added to the Rare chance and taken out of the Common one, and a
// negative offset bigger than the Rare chance eats into Uncommon as well.
func TestRarityOdds_WithOffset(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		base                   RarityOdds
		offset                 int
		rare, uncommon, common int
	}{
		// The state every run starts in: no chance of a Rare at all.
		{"normal at the start of a run", NormalCardOdds, -5, 0, 35, 65},
		{"normal once the offset is spent", NormalCardOdds, 0, 3, 37, 60},
		{"normal after a short drought", NormalCardOdds, 7, 10, 37, 53},
		{"normal at the cap", NormalCardOdds, 40, 43, 37, 20},
		// An elite's base is large enough that the opening offset only trims it.
		{"elite at the start of a run", EliteCardOdds, -5, 5, 40, 55},
		{"elite at the cap", EliteCardOdds, 40, 50, 40, 10},
		// The merchant reads the same offset, off its own base.
		{"shop at the start of a run", ShopCardOdds, -5, 4, 37, 59},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.base.WithOffset(tc.offset)
			if got.Rare != tc.rare || got.Uncommon != tc.uncommon || got.Common() != tc.common {
				t.Fatalf("got %d/%d/%d, want %d/%d/%d rare/uncommon/common",
					got.Rare, got.Uncommon, got.Common(), tc.rare, tc.uncommon, tc.common)
			}
		})
	}
}

// Whatever the offset, the table is still a hundred: a roll that fell through
// every bucket would come back Common, and the odds would be a lie.
func TestRarityOdds_AlwaysSumToAHundred(t *testing.T) {
	for _, base := range []RarityOdds{NormalCardOdds, EliteCardOdds, ShopCardOdds} {
		for offset := -100; offset <= 100; offset++ {
			odds := base.WithOffset(offset)
			if odds.Rare < 0 || odds.Uncommon < 0 || odds.Common() < 0 {
				t.Fatalf("offset %d turned %v into a negative chance: %v", offset, base, odds)
			}
			if sum := odds.Rare + odds.Uncommon + odds.Common(); sum != 100 {
				t.Fatalf("offset %d on %v sums to %d", offset, base, sum)
			}
		}
	}
}
