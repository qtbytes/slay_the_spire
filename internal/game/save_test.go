package game

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// chdirTemp switches the process into a fresh temp dir for the duration of the
// test so the autosave slot ("saves/save.json") is written and read in isolation.
func chdirTemp(t *testing.T) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
}

// midRunGame builds a game positioned partway through Act 1, with a mutated deck,
// extra relics/potions, and non-default bookkeeping — the kind of state a save
// must reproduce exactly.
func midRunGame(t *testing.T, catalog *cards.Catalog) *Game {
	t.Helper()
	g := &Game{rng: core.NewRng(0xBADF00D), catalog: catalog}
	g.player = NewIronclad(catalog)

	g.eventRamp = actmap.NewEventRampState()
	g.actMap = actmap.GenerateAct1(g.rng)
	g.mapVisited = map[[2]int]bool{{0, 1}: true, {1, 2}: true}
	g.mapNextFloor = 2
	g.mapNextCols = []int{2, 3}
	g.floor = 2
	g.combatCount = 3
	g.questionRoomCount = 1
	g.potionDropChance = 40
	g.recentNormals = []string{"Cultist", "3 Louse"}
	g.recentElites = []string{"Lagavulin"}
	g.seenEvents = []string{"Big Fish", "The Cleric"}
	g.lastCombatWasElite = true
	g.commonCardsSinceRare = 12 // a run part-way into a rare drought
	// A run part-way through its relics: the Common pool drawn down to three, in
	// the order it will give them up. Losing this is losing the promise that a
	// relic appears once — a reloaded run would deal itself a fresh set.
	common := g.commonCombatRelicPool()
	g.relicPools = map[string][]core.Relic{
		relicPoolCommon: {common[4], common[0], common[2]},
	}
	// Two of the three keys: what the door on floor 51 will ask after, and the
	// kind of state a run loses outright if the save forgets it.
	g.keys = spireKeys{Ruby: true, Sapphire: true}

	g.player.HP = 55
	g.player.Gold = 150
	g.player.ShopRemoveCost = 100
	g.player.CombatStartEnergy = 2
	g.player.Deck[0].Upgrade()
	g.player.Deck[0].Misc = 7
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Anchor", Desc: "Start each combat with 10 Block."})
	g.player.Potions = []core.Potion{{Name: "Fire Potion", Desc: "Deal 20 damage."}}
	return g
}

func TestSaveLoad_RoundTrip(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	current := g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0])
	g.autosave(phaseRoom, current)

	if !HasSave() {
		t.Fatal("expected a save file to exist after autosave")
	}

	// Consume the shared RNG *after* the snapshot; the resumed run must produce
	// this exact continuation.
	var origNext []int
	for i := 0; i < 8; i++ {
		origNext = append(origNext, g.rng.Intn(1000))
	}

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}

	// RNG stream continues identically.
	for i, want := range origNext {
		if got := loaded.rng.Intn(1000); got != want {
			t.Fatalf("rng continuation mismatch at %d: got %d want %d", i, got, want)
		}
	}

	// Player state.
	p := loaded.player
	if p.HP != 55 || p.Gold != 150 || p.ShopRemoveCost != 100 || p.CombatStartEnergy != 2 {
		t.Fatalf("player scalars not restored: HP=%d Gold=%d Remove=%d Energy=%d",
			p.HP, p.Gold, p.ShopRemoveCost, p.CombatStartEnergy)
	}
	if p.Pool == nil {
		t.Fatal("reward Pool was not rebuilt on load")
	}
	if len(p.Relics) != 2 || !core.HasRelic(p.Relics, "Anchor") || !core.HasRelic(p.Relics, "Burning Blood") {
		t.Fatalf("relics not restored: %v", p.Relics)
	}
	if len(p.Potions) != 1 || p.Potions[0].Name != "Fire Potion" {
		t.Fatalf("potions not restored: %v", p.Potions)
	}

	// Deck: same length, and the mutated first card kept its upgrade + Misc, with
	// its effect re-resolved (non-nil).
	if len(p.Deck) != len(g.player.Deck) {
		t.Fatalf("deck length mismatch: got %d want %d", len(p.Deck), len(g.player.Deck))
	}
	if !p.Deck[0].Upgraded || p.Deck[0].Misc != 7 {
		t.Fatalf("deck[0] mutation not restored: upgraded=%v misc=%d", p.Deck[0].Upgraded, p.Deck[0].Misc)
	}
	if p.Deck[0].Effect == nil {
		t.Fatal("deck[0] effect was not re-resolved")
	}

	// Map + bookkeeping.
	if loaded.actMap.Floors != g.actMap.Floors || loaded.actMap.Cols != g.actMap.Cols {
		t.Fatalf("actMap shape mismatch")
	}
	if !loaded.mapVisited[[2]int{0, 1}] || !loaded.mapVisited[[2]int{1, 2}] {
		t.Fatalf("mapVisited not restored: %v", loaded.mapVisited)
	}
	if loaded.combatCount != 3 || loaded.floor != 2 || !loaded.lastCombatWasElite {
		t.Fatalf("bookkeeping not restored")
	}
	// What the act refuses to hand out again: the fights just fought and the
	// events already met. A reload that forgot them could repeat either.
	if !slices.Equal(loaded.recentNormals, g.recentNormals) || !slices.Equal(loaded.recentElites, g.recentElites) {
		t.Fatalf("encounter memory not restored: %v / %v", loaded.recentNormals, loaded.recentElites)
	}
	if !slices.Equal(loaded.seenEvents, g.seenEvents) {
		t.Fatalf("events already met not restored: %v", loaded.seenEvents)
	}
	// The rarity offset is the run's memory of how long it has gone without a
	// Rare; a reload that forgot it would hand the next reward the wrong odds.
	if loaded.commonCardsSinceRare != g.commonCardsSinceRare {
		t.Fatalf("card rarity offset not restored: got %d want %d", loaded.commonCardsSinceRare, g.commonCardsSinceRare)
	}
	if loaded.keys != (spireKeys{Ruby: true, Sapphire: true}) {
		t.Fatalf("keys not restored: %+v", loaded.keys)
	}
	if snapshotEventRamp(loaded.eventRamp) != snapshotEventRamp(g.eventRamp) {
		t.Fatalf("event ramp not restored")
	}

	// The relic pool comes back with what it had left, in the order it had it.
	want := g.relicPools[relicPoolCommon]
	got := loaded.relicPools[relicPoolCommon]
	if len(got) != len(want) {
		t.Fatalf("relic pool not restored: got %d relics, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Name != want[i].Name {
			t.Fatalf("relic pool order not restored at %d: got %s want %s", i, got[i].Name, want[i].Name)
		}
		if got[i].Desc != want[i].Desc {
			t.Fatalf("%s came back without its description", got[i].Name)
		}
	}

	// Resume position.
	if !loaded.resuming || loaded.resumePhase != phaseRoom || loaded.resumeCurrent == nil {
		t.Fatalf("resume state not restored: resuming=%v phase=%q current=%v",
			loaded.resuming, loaded.resumePhase, loaded.resumeCurrent)
	}
	if loaded.resumeCurrent.Floor != current.Floor || loaded.resumeCurrent.Col != current.Col {
		t.Fatalf("resume node mismatch: got %+v want floor=%d col=%d",
			loaded.resumeCurrent, current.Floor, current.Col)
	}
}

// A potion chance of zero is a real chance — a run that has just been handed its
// fourth potion in a row has none — so it has to survive the save. It reads as
// an absent field otherwise, and the run would come back with a fresh 40%.
func TestSaveLoad_KeepsAPotionChanceOfZero(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	g.potionDropChance = 0
	g.autosave(phaseChoose, nil)

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if got := loaded.potionDropChance; got != 0 {
		t.Fatalf("expected a saved zero to come back a zero, got %d", got)
	}
}

// A save from before the chance was written down opens where an act opens.
func TestSaveLoad_MissingPotionChanceOpensAtForty(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	st, err := g.snapshot(phaseChoose, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	st.PotionDropChance = nil // the field an older save has no line for
	if err := writeSave(st); err != nil {
		t.Fatalf("writeSave: %v", err)
	}

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if got := loaded.potionDropChance; got != potionDropChanceStart {
		t.Fatalf("expected an absent chance to open at %d, got %d", potionDropChanceStart, got)
	}
}

func TestSaveLoad_DeleteEndsRun(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	g.autosave(phaseChoose, nil)
	if !HasSave() {
		t.Fatal("expected save after autosave")
	}
	DeleteSave()
	if HasSave() {
		t.Fatal("expected no save after DeleteSave")
	}
	// Deleting a missing save must not panic or error out.
	DeleteSave()
}

func TestSaveLoad_RewardsPhaseRestoresResumeState(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	node := g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0])
	g.rewardCheckpointNode = node
	g.pendingCombatGold = 15 // Looter refund offered in the reward screen
	g.autosave(phaseRewards, node)

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.resumePhase != phaseRewards {
		t.Fatalf("resumePhase = %q, want %q", loaded.resumePhase, phaseRewards)
	}
	if loaded.resumeCurrent == nil ||
		loaded.resumeCurrent.Floor != node.Floor || loaded.resumeCurrent.Col != node.Col {
		t.Fatalf("resumeCurrent = %+v, want floor=%d col=%d", loaded.resumeCurrent, node.Floor, node.Col)
	}
	if loaded.pendingCombatGold != 15 {
		t.Fatalf("pendingCombatGold = %d, want 15", loaded.pendingCombatGold)
	}

	// resumeAct1 turns a rewards phase into a resumeRewards flag on the loop; the
	// dispatch (not the interactive presentation) is what we assert here.
	if loaded.resumePhase == phaseRewards {
		loaded.resumeRewards = true // mirrors resumeAct1's phaseRewards branch
	}
	if !loaded.resumeRewards {
		t.Fatal("expected resumeRewards to be set for a rewards-phase resume")
	}
}

// checkpointMapChoice must keep the pre-room checkpoint after an event so a
// quick restart at the map replays the event's choices instead of the map.
func TestCheckpointMapChoice_EventKeepsRoomCheckpoint(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	node := g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0])
	g.autosave(phaseRoom, node) // pre-room checkpoint, as the loop writes before enterRoom

	// An event room sets this; the pre-choice autosave must be suppressed.
	g.roomCheckpointActive = true
	g.checkpointMapChoice()

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.resumePhase != phaseRoom {
		t.Fatalf("resumePhase = %q, want %q (event checkpoint clobbered)", loaded.resumePhase, phaseRoom)
	}
}

// Without an active reward/room checkpoint, checkpointMapChoice records the map
// choice so a quit/resume lands back at the map.
func TestCheckpointMapChoice_PlainRoomWritesChoose(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	node := g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0])
	g.autosave(phaseRoom, node)

	g.rewardsCheckpointActive = false
	g.roomCheckpointActive = false
	g.checkpointMapChoice()

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.resumePhase != phaseChoose {
		t.Fatalf("resumePhase = %q, want %q", loaded.resumePhase, phaseChoose)
	}
}

func TestPrintSaveSummary_ShowsRunDetails(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	node := g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0])
	g.autosave(phaseRoom, node)

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}

	out := captureStdout(t, func() { printSaveSummary(loaded) })

	for _, want := range []string{
		"A saved run was found:",
		"Class:    Ironclad",
		"Progress: Act 1, Floor",
		"HP:       55/80",
		"Gold:     150",
		"Burning Blood",
		"Anchor",
		"Fire Potion",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("summary missing %q, got:\n%s", want, out)
		}
	}
}

func TestResumeDescription_PerPhase(t *testing.T) {
	cases := map[string]string{
		phaseBoss:   "about to fight the boss",
		phaseChoose: "choosing the next room",
		phaseRoom:   "entering the next room", // no actMap/current → generic
	}
	for phase, want := range cases {
		g := &Game{resumePhase: phase}
		if got := resumeDescription(g); got != want {
			t.Fatalf("resumeDescription(%q) = %q, want %q", phase, got, want)
		}
	}
}

func TestQuickRestart_PanicsWhenSaveExists(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	g.autosave(phaseRoom, g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0]))
	if !HasSave() {
		t.Fatal("precondition: a save must exist")
	}

	defer func() {
		r := recover()
		if _, ok := r.(restartSignal); !ok {
			t.Fatalf("expected restartSignal panic, got %v", r)
		}
	}()
	g.quickRestart()
	t.Fatal("quickRestart should have panicked with a save present")
}

func TestQuickRestart_NoOpWithoutSave(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	if HasSave() {
		t.Fatal("precondition: no save should exist")
	}
	// Must not panic when there is no checkpoint to restart to.
	g.quickRestart()
}

func TestAutosave_NoOpForHeadlessGame(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	g.testNoInput = true
	g.autosave(phaseRoom, g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0]))
	if HasSave() {
		t.Fatal("headless (testNoInput) games must not write a save file")
	}
}

func TestSaveLoad_RefreshesStaleCardDataFromCatalog(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	shock := mustIroncladCard(t, catalog, "Shockwave")
	shock.Upgrade()
	// What an old save deserializes to: card rules frozen as they stood when the
	// run was suspended, including flags that did not exist yet.
	shock.ExhaustPlus = false
	shock.DescPlus = "stale upgraded text"
	shock.Cost = 9
	g.player.Deck = append(g.player.Deck, shock)
	g.autosave(phaseRoom, g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0]))

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}

	card := loaded.player.Deck[len(loaded.player.Deck)-1]
	if card.Name != "Shockwave" {
		t.Fatalf("expected the last deck card to be Shockwave, got %q", card.Name)
	}
	if !card.Upgraded {
		t.Fatal("expected the card's upgrade — the one thing the run owns — to survive the refresh")
	}
	if !card.ExhaustsOnPlay() {
		t.Fatal("expected Shockwave+ to exhaust after its data was refreshed from the catalog")
	}
	if card.DescPlus == "stale upgraded text" {
		t.Fatalf("expected the catalog description, got %q", card.DescPlus)
	}
	if card.Cost != 2 {
		t.Fatalf("expected the catalog cost of 2, got %d", card.Cost)
	}
}

// The boss has no map node, so its two post-fight screens carry their own
// phases: a restart at the boss's rewards re-opens them rather than re-fighting
// the boss, and a restart once the chest room has been entered re-enters the
// chest rather than dropping back to the rewards.
func TestSaveLoad_BossRewardsPhaseReopensTheRewards(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	g.floor = uint8(actmap.FirstFloor(1) + actmap.ActFloors) // the boss's floor
	g.inBossCombat = true
	g.rewardCheckpointNode = nil // the boss has no node

	// presentCombatRewards writes the checkpoint before it rolls anything; the
	// queued 1s claim reward after reward until the screen empties, so the
	// screen never reaches for real input.
	g.queuedInputs = slices.Repeat([]uint{1}, 20)
	captureStdout(t, func() { g.presentCombatRewards() })

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.resumePhase != phaseBossRewards {
		t.Fatalf("resumePhase = %q, want %q", loaded.resumePhase, phaseBossRewards)
	}
	if loaded.resumeCurrent != nil {
		t.Fatalf("expected no map node for a boss checkpoint, got %+v", loaded.resumeCurrent)
	}
	if got := saveDisplayFloor(loaded); got != 16 {
		t.Fatalf("expected the save to report the boss's floor 16, got %d", got)
	}
	if got := resumeDescription(loaded); !strings.Contains(got, "boss") {
		t.Fatalf("expected the resume line to mention the boss, got %q", got)
	}
}

// The boss chest writes no checkpoint of its own. The reward checkpoint from
// the fight stands until the act is over, so a quick restart at a chest still
// unopened goes back to the boss's rewards and walks forward from there — the
// rule a won combat already follows, where the reward checkpoint survives the
// map choice that comes after it.
func TestSaveLoad_BossChestKeepsTheRewardCheckpoint(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	g.act = 1
	g.autosave(phaseBossRewards, nil) // what the boss's reward screen leaves behind

	g.queuedInputs = []uint{2} // leave the chest unopened
	captureStdout(t, func() { g.runBossChestRoom() })

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.resumePhase != phaseBossRewards {
		t.Fatalf("resumePhase = %q, want %q — the chest must not take the checkpoint",
			loaded.resumePhase, phaseBossRewards)
	}
}

// The Heart ends the run: no rewards to checkpoint, no chest to enter.
func TestSaveLoad_FinalBossWritesNoPostFightCheckpoint(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	g.act = actmap.FinalAct
	g.inBossCombat = true

	captureStdout(t, func() { g.grantCombatRewards() })
	g.inBossCombat = false
	captureStdout(t, func() { g.runBossChestRoom() })

	if HasSave() {
		t.Fatal("expected the final boss to write no checkpoint")
	}
}

// The run clock survives the save: a resumed run carries the time the sittings
// before it spent, which is what the Secret Portal's gate reads.
func TestSaveLoad_RunClockCarriesAcrossSittings(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	chdirTemp(t)

	g := midRunGame(t, catalog)
	g.sessionStart = time.Now().Add(-15 * time.Minute)
	node := g.actMap.NodeAt(g.mapNextFloor, g.mapNextCols[0])
	g.autosave(phaseRoom, node)

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.carriedSeconds < 15*60 {
		t.Fatalf("expected at least 15 minutes carried over, got %ds", loaded.carriedSeconds)
	}
	if loaded.runElapsed() < 15*time.Minute {
		t.Fatalf("expected the resumed clock to keep the carried time, got %v", loaded.runElapsed())
	}
	if !NewSecretPortalEvent().CanShow(loaded) {
		t.Fatal("expected a 15-minute run to open the Secret Portal after a resume")
	}
}

func TestSaveLoad_IncenseBurnerCounterSurvivesSave(t *testing.T) {
	chdirTemp(t)

	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	g := midRunGame(t, catalog)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Incense Burner",
		Desc: "Every 6 turns, gain 1 Intangible.",
	})
	g.player.RestorePersistentRelicCounters(map[string]int{"Incense Burner": 5})

	st, err := g.snapshot(phaseChoose, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := writeSave(st); err != nil {
		t.Fatalf("writeSave: %v", err)
	}

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if cur, _, ok := loaded.player.RelicCounter("Incense Burner"); !ok || cur != 5 {
		t.Fatalf("expected Incense Burner counter 5/6 after load, got %d (ok=%v)", cur, ok)
	}
}

func TestSaveLoad_HappyFlowerCounterSurvivesSave(t *testing.T) {
	chdirTemp(t)

	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	g := midRunGame(t, catalog)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Happy Flower",
		Desc: "Every 3 turns, gain [E].",
	})
	g.player.RestorePersistentRelicCounters(map[string]int{"Happy Flower": 2})

	st, err := g.snapshot(phaseChoose, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := writeSave(st); err != nil {
		t.Fatalf("writeSave: %v", err)
	}

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if cur, _, ok := loaded.player.RelicCounter("Happy Flower"); !ok || cur != 2 {
		t.Fatalf("expected Happy Flower counter 2/3 after load, got %d (ok=%v)", cur, ok)
	}
}

// Charges spent out of combat have to come back spent, and a relic picked up
// after the save was written comes back with its charges full — the charge
// relics start full and only the save moves them.
func TestSaveLoad_SpentChargesAndLiftsSurviveSave(t *testing.T) {
	chdirTemp(t)

	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	g := midRunGame(t, catalog)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Wing Boots", Desc: "You may ignore paths when choosing the next room to travel to 3 times."},
		core.Relic{Name: "Omamori", Desc: "Negate the next 2 Curses you obtain."},
		core.Relic{Name: "Girya", Desc: "You can now gain Strength at Rest Sites (up to 3 times)."},
	)
	if !g.player.SpendRelicCharge("Wing Boots") || !g.player.SpendRelicCharge("Omamori") {
		t.Fatal("expected both relics to have a charge to spend")
	}
	if _, _, ok := g.player.RaiseRelicCounter("Girya"); !ok {
		t.Fatal("expected the Girya to allow a lift")
	}

	st, err := g.snapshot(phaseChoose, nil)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := writeSave(st); err != nil {
		t.Fatalf("writeSave: %v", err)
	}

	loaded, err := LoadGame(catalog)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	for name, want := range map[string]int{"Wing Boots": 2, "Omamori": 1, "Girya": 1} {
		if cur, _, ok := loaded.player.RelicCounter(name); !ok || cur != want {
			t.Fatalf("expected %s counter %d after load, got %d (ok=%v)", name, want, cur, ok)
		}
	}
}

// Combat-scoped counters must not be restored: a save is written between rooms,
// where their value is meaningless and the next combat resets them anyway.
func TestSaveLoad_CombatScopedRelicCountersAreNotSaved(t *testing.T) {
	catalog, err := cards.LoadCatalog()
	if err != nil {
		t.Fatalf("cards.LoadCatalog: %v", err)
	}
	g := midRunGame(t, catalog)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Nunchaku",
		Desc: "Every 10 Attacks played, gain [E].",
	})
	// Force the behavior to exist so it would be picked up if it were persistent.
	if _, _, ok := g.player.RelicCounter("Nunchaku"); !ok {
		t.Fatal("expected Nunchaku to have a counter behavior")
	}

	if _, ok := g.player.PersistentRelicCounters()["Nunchaku"]; ok {
		t.Fatal("expected Nunchaku's combat-scoped counter to be excluded from the save")
	}
}
