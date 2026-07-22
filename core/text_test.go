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
