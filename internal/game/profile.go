package game

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// What outlives a run.
//
// Almost nothing does: the autosave is deleted the moment a run ends, and the
// next climb starts from nothing. Two things are the Spire remembering you
// between runs rather than within one, and they live here, beside the autosave
// but outlasting exactly what it does not:
//
//   - whether the last run reached the Exordium's boss, which decides whether
//     Neow offers two blessings or four (neow.go), and
//   - the card A Note For Yourself is holding, left there by whoever last made
//     the exchange (event_shrines.go).
//
// A headless game (a test) neither reads nor writes any of it: tests must not
// depend on the player's files, nor leave anything behind in them. They set the
// in-memory fields directly instead, which is what the accessors below fall back
// on.

const profileFile = "profile.json"

func profilePath() string { return filepath.Join(saveDir, profileFile) }

// runProfile is what carries across runs, as it sits on disk.
type runProfile struct {
	ReachedFirstBoss bool   `json:"reachedFirstBoss"`
	NoteCard         string `json:"noteCard,omitempty"`
}

func readRunProfile() runProfile {
	var p runProfile
	data, err := os.ReadFile(profilePath())
	if err != nil {
		return p
	}
	// A profile that will not parse is a profile that says nothing, which is the
	// shortlist and a fresh note — never a reason to refuse to start a run.
	_ = json.Unmarshal(data, &p)
	return p
}

func writeRunProfile(p runProfile) {
	if err := os.MkdirAll(saveDir, 0o755); err != nil {
		return
	}
	data, err := json.Marshal(p)
	if err != nil {
		return
	}
	_ = os.WriteFile(profilePath(), data, 0o644)
}

// updateRunProfile rewrites one part of the profile and leaves the rest where it
// is: the two things kept here are written at completely different moments, and
// neither may erase the other.
func updateRunProfile(edit func(*runProfile)) {
	p := readRunProfile()
	edit(&p)
	writeRunProfile(p)
}

// takeLastRunsBossMark reads the mark the last run left and clears it for this
// one, so a run that quits at the first room leaves the next one the shortlist.
func (g *Game) takeLastRunsBossMark() bool {
	if g == nil || g.testNoInput {
		return false
	}
	reached := readRunProfile().ReachedFirstBoss
	updateRunProfile(func(p *runProfile) { p.ReachedFirstBoss = false })
	return reached
}

// markReachedFirstBoss records that this run got as far as the Exordium's boss —
// what earns the next run the full four blessings. Only Act 1's boss counts;
// getting further is getting past it.
func (g *Game) markReachedFirstBoss() {
	if g == nil || g.testNoInput || g.act != 1 {
		return
	}
	updateRunProfile(func(p *runProfile) { p.ReachedFirstBoss = true })
}

// defaultNoteCard is what A Note For Yourself holds before anyone has left
// anything there — the note a save begins with, whichever class opens it.
const defaultNoteCard = "Iron Wave"

// storedNoteCard is the card the note is holding.
func (g *Game) storedNoteCard() string {
	if g == nil {
		return defaultNoteCard
	}
	name := g.noteCard
	if name == "" && !g.testNoInput {
		name = readRunProfile().NoteCard
	}
	if name == "" {
		return defaultNoteCard
	}
	return name
}

// storeNoteCard leaves a card with the note, for whoever finds it next — this
// run, or a run long after it.
func (g *Game) storeNoteCard(name string) {
	if g == nil || name == "" {
		return
	}
	g.noteCard = name
	if g.testNoInput {
		return
	}
	updateRunProfile(func(p *runProfile) { p.NoteCard = name })
}
