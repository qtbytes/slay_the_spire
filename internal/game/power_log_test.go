package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Demon Form's Strength appeared on the header from nowhere: the power changed
// the board every turn without saying so.
func TestDemonForm_AnnouncesTheStrengthItGrants(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerDemonForm, 2)

	out := captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })

	if !strings.Contains(out, "Demon Form grants 2 Strength.") {
		t.Fatalf("expected Demon Form to announce its Strength, got:\n%s", out)
	}
	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected 2 Strength, got %d", got)
	}
	// The running total is what makes the header add up on later turns.
	if !strings.Contains(out, "(Str 2)") {
		t.Fatalf("expected the new Strength total in the line, got:\n%s", out)
	}
}

// It reports the total, not just the increment, as Strength accumulates.
func TestDemonForm_ReportsTheRunningStrengthTotal(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerDemonForm, 2)

	captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })
	out := captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })

	if !strings.Contains(out, "(Str 4)") {
		t.Fatalf("expected the second turn to report Str 4, got:\n%s", out)
	}
}

// Berserk was silent in the same way — the extra Energy simply appeared.
func TestBerserk_AnnouncesTheEnergyItGrants(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerBerserk, 1)
	g.player.Energy = 3
	g.player.MaxEnergy = 3

	out := captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })

	if !strings.Contains(out, "Berserk grants 1 Energy. (4/3)") {
		t.Fatalf("expected Berserk to announce its Energy, got:\n%s", out)
	}
}

// Every power that changes the board at the start of a turn should say so, so
// nothing on the header is unexplained.
func TestStartOfTurnPowers_AnnounceThemselves(t *testing.T) {
	for _, tc := range []struct {
		id   core.PowerID
		want string
	}{
		{id: core.PowerDemonForm, want: "Demon Form"},
		{id: core.PowerBerserk, want: "Berserk"},
	} {
		g, _ := newTestGame(t)
		g.player.AddPower(tc.id, 1)

		out := captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })

		if !strings.Contains(out, tc.want) {
			t.Errorf("expected %s to announce itself at turn start, got:\n%s", tc.id, out)
		}
	}
}
