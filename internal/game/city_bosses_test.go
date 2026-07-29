package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// champMove reduces an intent line to the move's name.
func champMove(intent string) string {
	intent = strings.TrimSpace(intent)
	for _, name := range []string{
		"Heavy Slash", "Face Slap", "Defensive Stance", "Gloat",
		"Taunt", "Anger", "Execute",
	} {
		if strings.HasPrefix(intent, name) {
			return name
		}
	}
	return intent
}

// champFollowUps runs many short fights and tallies which move follows `after`.
// Taunt is excluded because it is forced every fourth turn regardless of the
// roll, and the Champ is left undamaged so it never enrages.
func champFollowUps(t *testing.T, after string, fights, turns int) map[string]int {
	t.Helper()
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 1_000_000, 1_000_000

	counts := map[string]int{}
	captureStdout(t, func() {
		for seed := range fights {
			champ := en.NewChamp(core.NewRng(uint64(seed)))
			g.foes = []*en.Enemy{champ}
			champ.Allies = &g.foes

			prev := ""
			for range turns {
				move := champMove(champ.Intent(g.player))
				if prev == after && move != "Taunt" {
					counts[move]++
				}
				prev = move
				champ.TakeTurn(g.player, g.rng)
			}
		}
	})
	return counts
}

func fraction(counts map[string]int, name string) float64 {
	total := 0
	for _, n := range counts {
		total += n
	}
	if total == 0 {
		return 0
	}
	return float64(counts[name]) / float64(total)
}

// A move the Champ may not repeat hands its whole share to the next move in the
// chain, not to all the others in proportion. Heavy Slash is worth 45 of the
// 100 points, so barring it should push Face Slap from 25% to about 70% — under
// the old renormalising scheme it only reached about 45%.
func TestChamp_BarredMoveGivesItsShareToTheNextInTheChain(t *testing.T) {
	counts := champFollowUps(t, "Heavy Slash", 3000, 5)

	if len(counts) == 0 {
		t.Fatal("no Heavy Slash follow-ups sampled")
	}
	if counts["Heavy Slash"] != 0 {
		t.Fatalf("the Champ must never repeat a move, saw %d Heavy Slash repeats", counts["Heavy Slash"])
	}

	faceSlap := fraction(counts, "Face Slap")
	if faceSlap < 0.60 {
		t.Errorf("expected Face Slap to inherit Heavy Slash's whole share (~70%%), got %.1f%% — counts %v",
			faceSlap*100, counts)
	}
	// The other two keep their own 15 points and gain nothing.
	if got := fraction(counts, "Defensive Stance"); got > 0.25 {
		t.Errorf("expected Defensive Stance to stay near 15%%, got %.1f%% — counts %v", got*100, counts)
	}
	if got := fraction(counts, "Gloat"); got > 0.25 {
		t.Errorf("expected Gloat to stay near 15%%, got %.1f%% — counts %v", got*100, counts)
	}
}

// The chain runs the other way too: barring Face Slap feeds Heavy Slash.
func TestChamp_BarringFaceSlapFeedsHeavySlash(t *testing.T) {
	counts := champFollowUps(t, "Face Slap", 3000, 5)

	if counts["Face Slap"] != 0 {
		t.Fatalf("the Champ must never repeat a move, saw %d Face Slap repeats", counts["Face Slap"])
	}
	if got := fraction(counts, "Heavy Slash"); got < 0.60 {
		t.Errorf("expected Heavy Slash to inherit Face Slap's share (~70%%), got %.1f%% — counts %v",
			got*100, counts)
	}
}

// Whatever the roll, the Champ never uses the same move twice running.
func TestChamp_NeverRepeatsAMove(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 1_000_000, 1_000_000

	captureStdout(t, func() {
		for seed := range 300 {
			champ := en.NewChamp(core.NewRng(uint64(seed)))
			g.foes = []*en.Enemy{champ}
			champ.Allies = &g.foes

			prev := ""
			for turn := range 12 {
				move := champMove(champ.Intent(g.player))
				if move == prev {
					t.Fatalf("seed %d turn %d: repeated %s", seed, turn, move)
				}
				prev = move
				champ.TakeTurn(g.player, g.rng)
			}
		}
	})
}
