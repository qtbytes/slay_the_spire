package game

// The event pools: which events a ? room may roll in each act (data/act1.md,
// act2.md, act3.md). The events themselves live in the per-act files.

// sharedShrineEvents are the shrines both acts draw from — the ones act1.md and
// act2.md list under "Shrine Events" in each act.
func sharedShrineEvents() []EventDef {
	return []EventDef{
		NewBonfireSpiritsEvent(),
		NewDivineFountainEvent(),
		NewFaceTraderEvent(),
		NewGoldenShrineEvent(),
		NewLabEvent(),
		NewMatchAndKeepEvent(),
		NewNoteForYourselfEvent(),
		NewOminousForgeEvent(),
		NewPurifierEvent(),
		NewTransmogrifierEvent(),
		NewUpgradeShrineEvent(),
		NewWeMeetAgainEvent(),
		NewWheelOfChangeEvent(),
		NewWomanInBlueEvent(),
	}
}

// Act1Events is the Exordium's event pool (data/act1.md).
func Act1Events() []EventDef {
	return append([]EventDef{
		NewBigFishEvent(),
		NewClericEvent(),
		NewDeadAdventurerEvent(),
		NewGoldenIdolEvent(),
		NewLivingWallEvent(),
		NewMushroomsEvent(),
		NewScrapOozeEvent(),
		NewShiningLightEvent(),
		NewSsssserpentEvent(),
		NewWingStatueEvent(),
		NewWorldOfGoopEvent(),
	}, sharedShrineEvents()...)
}

// Act2Events is the City's event pool (data/act2.md). The City keeps every
// shared shrine and adds two of its own, on top of its regular events.
func Act2Events() []EventDef {
	return append([]EventDef{
		// Regular events.
		NewAncientWritingEvent(),
		NewAugmenterEvent(),
		NewColosseumEvent(),
		NewCouncilOfGhostsEvent(),
		NewCursedTomeEvent(),
		NewForgottenAltarEvent(),
		NewLibraryEvent(),
		NewMaskedBanditsEvent(),
		NewMausoleumEvent(),
		NewNestEvent(),
		NewOldBeggarEvent(),
		NewPleadingVagrantEvent(),
		NewVampiresEvent(),
		// Shrines the City has and the Exordium does not.
		NewDesignerInSpireEvent(),
		NewJoustEvent(),
		NewKnowingSkullEvent(),
		NewNlothEvent(),
		NewDuplicatorEvent(),
	}, sharedShrineEvents()...)
}

// withoutEvent returns the pool with one event dropped, by name.
func withoutEvent(defs []EventDef, name string) []EventDef {
	out := make([]EventDef, 0, len(defs))
	for _, def := range defs {
		if def.Name != name {
			out = append(out, def)
		}
	}
	return out
}

// Act3Events is The Beyond's event pool (act3.md). It borrows Designer In-Spire
// and the Duplicator from the City and adds the Secret Portal of its own. Of
// the shared shrines it keeps all but the Face Trader, which act3.md does not
// list this deep.
func Act3Events() []EventDef {
	return append([]EventDef{
		// Regular events.
		NewFallingEvent(),
		NewMindBloomEvent(),
		NewMoaiHeadEvent(),
		NewMysteriousSphereEvent(),
		NewSensoryStoneEvent(),
		NewTombOfLordRedMaskEvent(),
		NewWindingHallsEvent(),
		// Shrines the Exordium does not have.
		NewDesignerInSpireEvent(),
		NewDuplicatorEvent(),
		NewSecretPortalEvent(),
	}, withoutEvent(sharedShrineEvents(), "Face Trader")...)
}

// EventsForAct returns the pool a ? room draws from in the given act.
func EventsForAct(act int) []EventDef {
	switch {
	case act >= 3:
		return Act3Events()
	case act == 2:
		return Act2Events()
	default:
		return Act1Events()
	}
}
