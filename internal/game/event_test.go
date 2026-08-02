package game

import "testing"

// Which event a ? room draws (availableEvents / randomEvent in game.go). The
// events themselves are in the per-act files; this is the drawing.

// An act never shows the same event twice, however many ? rooms it has — least
// of all in the room straight after.
func TestRandomEvent_AnActNeverRepeatsAnEvent(t *testing.T) {
	for act := 1; act <= 3; act++ {
		g, _ := newTestGame(t)
		g.act = act
		g.floor = 10 // past the floor prerequisites the shallow events carry

		pool := len(g.availableEvents())
		if pool < 10 {
			t.Fatalf("act %d: expected a pool worth drawing from, got %d events", act, pool)
		}

		seen := map[string]bool{}
		for range pool {
			name := g.randomEvent().Name
			if seen[name] {
				t.Fatalf("act %d: %q was shown twice", act, name)
			}
			seen[name] = true
		}
	}
}

// The pool holds far more events than an act has ? rooms, but a run that did
// somehow drain it still gets an event rather than an empty room.
func TestRandomEvent_DrainedPoolStillShowsSomething(t *testing.T) {
	g, _ := newTestGame(t)
	g.floor = 10

	for range len(g.availableEvents()) {
		g.randomEvent()
	}
	if got := g.randomEvent(); len(got.Choices) == 0 {
		t.Fatalf("expected a repeat rather than nothing, got %+v", got)
	}
}

// The list is the act's, not the run's: the shrines every act shares can be met
// again in the next one.
func TestStartActState_ForgetsTheEventsAlreadyMet(t *testing.T) {
	g, _ := newTestGame(t)
	g.seenEvents = []string{"The Cleric", "Purifier"}

	g.startActState(nil)

	if len(g.seenEvents) != 0 {
		t.Fatalf("expected a fresh act to have met no events, got %v", g.seenEvents)
	}
}

// Drawing an event does not route around its prerequisites: an event that
// cannot show still cannot show once others have been met.
func TestRandomEvent_KeepsHonouringPrerequisites(t *testing.T) {
	g, _ := newTestGame(t)
	g.floor = 1 // too shallow for the events that ask for depth

	blocked := map[string]bool{}
	for _, def := range EventsForAct(1) {
		if def.CanShow != nil && !def.CanShow(g) {
			blocked[def.Name] = true
		}
	}
	if len(blocked) == 0 {
		t.Skip("no Act 1 event is gated on floor 1")
	}

	for range 40 {
		if name := g.randomEvent().Name; blocked[name] {
			t.Fatalf("%q showed despite its prerequisite", name)
		}
	}
}
