package enemies

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// What each enemy promises before it acts, checked against the game's own move
// tables (slaythespire.wiki.gg, one page per enemy — the intent icon on each
// row is what these assertions encode).
//
// This test lives in the enemies package rather than with the rest of the suite
// because an enemy's actions are unexported: the table it checks is the table
// itself, not anything the driver can see.

// intentOf returns the intent an enemy's named move promises, or "" if the
// enemy has no such move.
func intentOf(e *Enemy, move string) IntentType {
	for _, a := range e.actions {
		if a.Name == move {
			return a.Intent
		}
	}
	return ""
}

// The strong debuffs: the moves the game draws with its own second debuff icon,
// because they are the ones worth spending a turn or a potion to avoid. A Weak
// stacked on you and a Snecko's Confused are not the same warning.
func TestStrongDebuffsAreTheirOwnIntent(t *testing.T) {
	rng := core.NewRng(1)
	cases := []struct {
		enemy string
		build func(*core.Rng) *Enemy
		move  string
	}{
		{"Red Slaver", NewRedSlaver, "Entangle"},
		{"Lagavulin", NewLagavulin, "Siphon Soul"},
		{"The Guardian", NewGuardian, "Vent Steam"},
		{"Slime Boss", NewSlimeBoss, "Goop Spray"},
		{"Snake Plant", NewSnakePlant, "Enfeebling Spores"},
		{"Snecko", NewSnecko, "Perplexing Glare"},
		{"Chosen", NewChosen, "Hex"},
		{"Bronze Orb", NewBronzeOrb, "Stasis"},
		{"The Collector", NewCollector, "Mega Debuff"},
		{"Spire Growth", NewSpireGrowth, "Constrict"},
		{"The Maw", NewMaw, "Roar"},
		{"Writhing Mass", NewWrithingMass, "Implant"},
		{"Corrupt Heart", NewCorruptHeart, "Debilitate"},
	}
	for _, tc := range cases {
		if got := intentOf(tc.build(rng), tc.move); got != IntentStrongDebuff {
			t.Errorf("%s's %s promises %q, want %q", tc.enemy, tc.move, got, IntentStrongDebuff)
		}
	}
}

// And the ordinary ones stay ordinary: the distinction is worth nothing if
// every debuff claims to be the dangerous kind.
func TestOrdinaryDebuffsStayOrdinary(t *testing.T) {
	rng := core.NewRng(1)
	cases := []struct {
		enemy string
		build func(*core.Rng) *Enemy
		move  string
	}{
		{"Green Louse", NewGreenLouse, "Spit Web"},
		{"Acid Slime (M)", NewAcidSlimeM, "Lick"},
		{"Sentry", func(rng *core.Rng) *Enemy { return NewSentry(rng, true) }, "Bolt"},
		{"Repulsor", NewRepulsor, "Repulse"},
		{"Giant Head", NewGiantHead, "Glare"},
		{"Nemesis", NewNemesis, "Scorch"},
		{"Bear", NewBear, "Bear Hug"},
	}
	for _, tc := range cases {
		if got := intentOf(tc.build(rng), tc.move); got != IntentDebuff {
			t.Errorf("%s's %s promises %q, want %q", tc.enemy, tc.move, got, IntentDebuff)
		}
	}
}

// A strong debuff renders as itself, and the word is what carries the
// difference — a terminal with no colour must still show which kind it is.
func TestStrongDebuffIntentReadsAsStrong(t *testing.T) {
	snecko := NewSnecko(core.NewRng(1))
	for i, a := range snecko.actions {
		if a.Name == "Perplexing Glare" {
			snecko.currentIdx = i
		}
	}
	player := &core.Role{Combatant: core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}}

	if got := snecko.Intent(player); got != "Perplexing Glare (Strong Debuff)" {
		t.Fatalf("expected the Glare to read as a strong debuff, got %q", got)
	}
}
