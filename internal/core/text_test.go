package core

import "testing"

func TestNormalizeEnergy(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Every 3 times you shuffle your draw pile, gain [E] [E].", "Every 3 times you shuffle your draw pile, gain 2 Energy."},
		{"Every 3 turns, gain [E].", "Every 3 turns, gain 1 Energy."},
		{"Start each combat with an additional [E].", "Start each combat with an additional 1 Energy."},
		{"[R][R][R]", "3 Energy"},
		{"Gain 2 Dexterity.", "Gain 2 Dexterity."}, // no symbols → unchanged
		{"", ""},

		// A run the sentence has already counted is the unit, not the count:
		// Blood for Blood costs one Energy less, not one less one Energy.
		{
			"Costs 1 less [R] for each time you lose HP this combat. Deal 18 damage.",
			"Costs 1 less Energy for each time you lose HP this combat. Deal 18 damage.",
		},
		{
			"Costs 1 additional [G] for each time you lose HP this combat. Deal 12 damage.",
			"Costs 1 additional Energy for each time you lose HP this combat. Deal 12 damage.",
		},
		{"Gain 1 less [W] at the start of each turn.", "Gain 1 less Energy at the start of each turn."},
		{"Next turn, draw X cards and gain X [G]. Exhaust.", "Next turn, draw X cards and gain X Energy. Exhaust."},
		{"Next turn, draw X+1 cards and gain X+1 [G]. Exhaust.", "Next turn, draw X+1 cards and gain X+1 Energy. Exhaust."},

		// The count can also come after the run.
		{"Exhaust a card. Gain [B] equal to its cost.", "Exhaust a card. Gain Energy equal to its cost."},

		// A number earlier in the sentence does not count the run: only one
		// sitting directly in front of it does.
		{"Lose 3 HP. Gain [R] [R].", "Lose 3 HP. Gain 2 Energy."},
		{"Gain [B] for every 4 cards in your draw pile.", "Gain 1 Energy for every 4 cards in your draw pile."},
	}
	for _, c := range cases {
		if got := NormalizeEnergy(c.in); got != c.want {
			t.Errorf("NormalizeEnergy(%q) = %q, want %q", c.in, got, c.want)
		}
		// Idempotent: normalizing already-clean text is a no-op.
		if got := NormalizeEnergy(c.want); got != c.want {
			t.Errorf("NormalizeEnergy is not idempotent for %q: got %q", c.want, got)
		}
	}
}

func TestRelicStringNormalizesEnergy(t *testing.T) {
	r := Relic{Name: "Sundial", Desc: "Every 3 times you shuffle your draw pile, gain [E] [E]."}
	got := r.String()
	if want := "Sundial — Every 3 times you shuffle your draw pile, gain 2 Energy."; got != want {
		t.Fatalf("Relic.String() = %q, want %q", got, want)
	}
}

func TestPotionStringNormalizesEnergy(t *testing.T) {
	p := Potion{Name: "Energy Potion", Desc: "Gain [E] [E]."}
	if got := p.String(); got != "Energy Potion — Gain 2 Energy." {
		t.Fatalf("Potion.String() = %q", got)
	}
}
