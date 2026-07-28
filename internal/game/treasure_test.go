package game

import "testing"

func TestChestSpecForRoll_SizeThresholds(t *testing.T) {
	cases := []struct {
		roll int
		name string
	}{
		{0, "small"}, {49, "small"},
		{50, "medium"}, {82, "medium"},
		{83, "large"}, {99, "large"},
	}
	for _, c := range cases {
		if got := chestSpecForRoll(c.roll).name; got != c.name {
			t.Errorf("chestSpecForRoll(%d).name = %q, want %q", c.roll, got, c.name)
		}
	}
}

func TestChestSpec_GoldRangesNonEmpty(t *testing.T) {
	// Every size must offer a valid, non-degenerate gold range so the amount roll
	// (goldMin + Intn(goldMax-goldMin+1)) is well-formed.
	for _, roll := range []int{0, 50, 83} {
		s := chestSpecForRoll(roll)
		if s.goldMax < s.goldMin {
			t.Fatalf("%s chest: goldMax %d < goldMin %d", s.name, s.goldMax, s.goldMin)
		}
		if s.goldChance <= 0 || s.goldChance > 100 {
			t.Fatalf("%s chest: goldChance %d out of range", s.name, s.goldChance)
		}
	}
}

func TestRunTreasure_LeaveTakesNothing(t *testing.T) {
	g, _ := newTestGame(t)
	beforeRelics := len(g.player.Relics)
	beforeGold := g.player.Gold
	g.queuedInputs = []uint{2} // choose "Leave it"

	g.runTreasure()

	if got := len(g.player.Relics); got != beforeRelics {
		t.Fatalf("leaving the chest should grant no relic: %d -> %d", beforeRelics, got)
	}
	if got := g.player.Gold; got != beforeGold {
		t.Fatalf("leaving the chest should grant no gold: %d -> %d", beforeGold, got)
	}
}
