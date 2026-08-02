package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Save/load mirrors Slay the Spire's continuous autosave: a single slot that is
// written after every room, resumed on the next launch, and deleted the moment
// the run ends (death or act complete). There is no manual save and no scumming.
//
// Scope: state is captured at room boundaries (out of combat). Between rooms the
// player carries no powers, no Block, and no live combat hooks — those are all
// cleared by resetPlayerPostCombatState — so the serializable surface is just the
// run's persistent state: the deck, relics, potions, gold, HP, the generated act
// map, the run bookkeeping counters, and the exact RNG stream position. Card
// effects and the reward pool are re-derived on load (effects by name, the pool
// from the character), so nothing that holds a function pointer is serialized.

// saveFormatVersion guards against loading an incompatible on-disk layout.
const saveFormatVersion = 1

// saveDir/saveFile locate the single autosave slot, relative to the working
// directory the game is launched from.
const saveDir = "saves"
const saveFile = "save.json"

func savePath() string { return filepath.Join(saveDir, saveFile) }

// Resume phases: where in the act loop the saved run should continue.
const (
	phaseChoose  = "choose"  // about to choose the next room (mapNextFloor/mapNextCols)
	phaseRoom    = "room"    // about to enter Current (a committed room)
	phaseRewards = "rewards" // combat won; about to open the reward screen for Current
	phaseBoss    = "boss"    // about to fight the act boss
	// The boss has no map node, so its two post-fight screens carry their own
	// phases rather than riding on phaseRewards/phaseRoom with a Current node.
	phaseBossRewards = "boss-rewards" // boss beaten; about to open its reward screen
	// phaseBossChest is no longer written: the chest keeps the boss's reward
	// checkpoint so a restart at an unopened chest reopens the rewards. It is
	// still understood, for a save left behind by an older build.
	phaseBossChest = "boss-chest" // about to enter the boss chest room
)

// nodeRef is a serializable (floor, col) map coordinate — JSON cannot key a map
// by an array, so mapVisited is stored as a slice of these.
type nodeRef struct {
	Floor int
	Col   int
}

// eventRampSave snapshots the unexported actmap.EventRampState counters.
type eventRampSave struct {
	Monster  int
	Shop     int
	Treasure int
}

// cardSave stores a deck card as its full data plus the permanent Misc counter
// (Ritual Dagger damage, Genetic Algorithm block, Searing Blow upgrades). The
// effect is re-resolved by name on load; combat-scoped fields (CombatMisc,
// CombatUpgrade, temp costs) are already cleared between rooms.
type cardSave struct {
	Data core.CardData
	Misc int
	// Bottled is the mark a Bottled Flame/Lightning/Tornado put on this card.
	// Absent from saves written before the bottles existed, which is correct:
	// nothing in those runs was bottled.
	Bottled bool
}

// refreshCardData rebuilds a saved card's static data from the catalog, keeping
// only what the run actually changed: whether the card has been upgraded.
//
// The save stores the whole CardData blob, which freezes the card rules as they
// stood when the run was suspended. Any later correction to the data — a cost,
// a description, and above all a flag that did not exist yet — would otherwise
// stay wrong for the life of that run: a save written before ExhaustPlus
// existed comes back with it false on every card, and Shockwave+ quietly stops
// exhausting. The JSON catalog is the source of truth, so it wins on load.
//
// A name the catalog does not know (a card generated at runtime) keeps its
// saved data, since there is nothing better to fall back to.
func refreshCardData(catalog *cards.Catalog, saved core.CardData) core.CardData {
	fresh, ok := catalog.FindCardData(saved.Name)
	if !ok {
		return saved
	}
	fresh.Upgraded = saved.Upgraded
	return fresh
}

// playerSave holds the persistent, out-of-combat player state.
type playerSave struct {
	ID                uint
	Name              string
	HP                uint
	MaxHP             uint
	MaxEnergy         int
	Gold              int
	Relics            []core.Relic
	Potions           []core.Potion
	Deck              []cardSave
	ShopRemoveCost    int
	ToolboxPending    bool
	CombatStartEnergy int // queued out of combat by Ancient Tea Set

	// RelicCounters holds the progress of relics whose counters span combats
	// (Happy Flower). Combat-scoped counters are not saved — they reset on the
	// next combat anyway. Absent in saves written before this field existed, in
	// which case the counters simply start at zero.
	RelicCounters map[string]int
}

// SaveState is the complete on-disk representation of a suspended run.
type SaveState struct {
	Version  int
	Seed     uint64
	RngState []byte

	Player playerSave

	Floor uint8
	// PlayedSeconds is the run clock: how long the run has been played across
	// every sitting. Only the Secret Portal reads it. Absent from saves written
	// before the clock existed, which start those runs back at zero.
	PlayedSeconds      int
	Successd           bool
	NeowsLamentCharges int
	CombatCount        int
	QuestionRoomCount  int
	// PotionDropChance is a pointer because zero is a real chance — a run that
	// has just been handed four potions in a row has no chance of a fifth — and
	// an absent field is not: a save written before this was tracked opens at
	// the act's own 40%.
	PotionDropChance *int
	// RecentNormalEncounters / RecentEliteEncounters are the act's anti-repeat
	// memory (encounters.go). Absent from saves written before the memory went
	// past a single fight; such a run resumes with an empty one, which risks one
	// repeated fight and nothing worse.
	RecentNormalEncounters []string
	RecentEliteEncounters  []string
	// SeenEvents is which events this act's ? rooms have already shown. Absent
	// from saves written before an act stopped repeating them.
	SeenEvents         []string
	LastCombatWasElite bool
	PendingCombatGold  int // Looter refund, offered in the reward screen
	// CommonCardsSinceRare is the card rarity offset, as the count it is derived
	// from. Absent from saves written before it existed, which come back at zero —
	// the state a run starts in.
	CommonCardsSinceRare int
	// RelicPools is what each relic pool has left, in the order it will give it
	// up — names only, since the descriptions are the game's own. Absent from
	// saves written before the pools were dealt at the start of a run, and from
	// any run that has not yet drawn a relic; both deal a fresh set on the next
	// draw.
	RelicPools        map[string][]string
	StrangeSpoonSet   bool
	StrangeSpoonValue bool

	Act int // which act the run is in; 0 in saves written before Act 2
	// Keys is which of the three the run has found. Absent from saves written
	// before the door on floor 51 existed, which come back with none — correct,
	// since no such run was ever offered one.
	Keys         spireKeys
	ActMap       *actmap.ActMap
	MapVisited   []nodeRef
	MapNextFloor int
	MapNextCols  []int
	EventRamp    eventRampSave

	Phase   string
	Current *nodeRef
}

// ── EventRampState (de)serialization ──────────────────────────────────────────
// actmap owns the ramp counters and keeps them unexported; these adapt its
// Chances/RestoreEventRamp pair to the save file's flat representation.

func snapshotEventRamp(s *actmap.EventRampState) eventRampSave {
	monster, shop, treasure := s.Chances()
	return eventRampSave{Monster: monster, Shop: shop, Treasure: treasure}
}

func restoreEventRamp(v eventRampSave) *actmap.EventRampState {
	return actmap.RestoreEventRamp(v.Monster, v.Shop, v.Treasure)
}

// ── Relic pool (de)serialization ──────────────────────────────────────────────

// relicPoolNames reduces the run's remaining relics to the names, which is all
// the save needs: a name is enough to find the relic again in the pool it came
// from, and the order they are in is the run's own.
func relicPoolNames(pools map[string][]core.Relic) map[string][]string {
	if len(pools) == 0 {
		return nil
	}
	out := make(map[string][]string, len(pools))
	for key, pool := range pools {
		names := make([]string, 0, len(pool))
		for _, relic := range pool {
			names = append(names, relic.Name)
		}
		out[key] = names
	}
	return out
}

// restoreRelicPools rebuilds the dealt pools from the saved names, in the saved
// order. It deals nothing itself: a name the game no longer has a relic for is
// dropped, and an empty save leaves the pools unbuilt so the resumed run deals
// them on its first draw. Nothing here may touch the Rng — the resumed stream
// has to continue exactly where the saved one stopped.
func (g *Game) restoreRelicPools(saved map[string][]string) {
	if len(saved) == 0 {
		return
	}
	catalog := g.relicPoolCatalog()
	g.relicPools = make(map[string][]core.Relic, len(relicPoolKeys))
	for _, key := range relicPoolKeys {
		// A pool the save does not mention (one added since it was written) is
		// left out entirely, for the first draw against it to deal.
		names, ok := saved[key]
		if !ok {
			continue
		}
		byName := make(map[string]core.Relic, len(catalog[key]))
		for _, relic := range catalog[key] {
			byName[relic.Name] = relic
		}
		pool := make([]core.Relic, 0, len(names))
		for _, name := range names {
			if relic, ok := byName[name]; ok {
				pool = append(pool, relic)
			}
		}
		g.relicPools[key] = pool
	}
}

// ── Snapshot ──────────────────────────────────────────────────────────────────

// snapshot captures the current run into a SaveState. phase/current describe the
// resume point. It must only be called at a room boundary (out of combat).
func (g *Game) snapshot(phase string, current *actmap.MapNode) (*SaveState, error) {
	rngState, err := g.rng.MarshalState()
	if err != nil {
		return nil, fmt.Errorf("marshal rng: %w", err)
	}

	p := g.player
	deck := make([]cardSave, 0, len(p.Deck))
	for _, c := range p.Deck {
		if c == nil {
			continue
		}
		deck = append(deck, cardSave{Data: c.CardData, Misc: c.Misc, Bottled: c.Bottled})
	}

	visited := make([]nodeRef, 0, len(g.mapVisited))
	for k, ok := range g.mapVisited {
		if ok {
			visited = append(visited, nodeRef{Floor: k[0], Col: k[1]})
		}
	}

	var cur *nodeRef
	if current != nil {
		cur = &nodeRef{Floor: current.Floor, Col: current.Col}
	}

	st := &SaveState{
		Version:  saveFormatVersion,
		Seed:     g.rng.Seed,
		RngState: rngState,
		Player: playerSave{
			ID:                p.ID,
			Name:              p.Name,
			HP:                p.HP,
			MaxHP:             p.MAX_HP,
			MaxEnergy:         p.MaxEnergy,
			Gold:              p.Gold,
			Relics:            append([]core.Relic(nil), p.Relics...),
			Potions:           append([]core.Potion(nil), p.Potions...),
			Deck:              deck,
			ShopRemoveCost:    p.ShopRemoveCost,
			ToolboxPending:    p.ToolboxPending,
			CombatStartEnergy: p.CombatStartEnergy,
			RelicCounters:     p.PersistentRelicCounters(),
		},
		Floor:                  g.floor,
		PlayedSeconds:          int(g.runElapsed().Seconds()),
		Successd:               g.successd,
		NeowsLamentCharges:     g.neowsLamentCharges,
		CombatCount:            g.combatCount,
		QuestionRoomCount:      g.questionRoomCount,
		PotionDropChance:       &g.potionDropChance,
		RecentNormalEncounters: append([]string(nil), g.recentNormals...),
		RecentEliteEncounters:  append([]string(nil), g.recentElites...),
		SeenEvents:             append([]string(nil), g.seenEvents...),
		LastCombatWasElite:     g.lastCombatWasElite,
		PendingCombatGold:      g.pendingCombatGold,
		CommonCardsSinceRare:   g.commonCardsSinceRare,
		RelicPools:             relicPoolNames(g.relicPools),
		Act:                    g.act,
		Keys:                   g.keys,
		ActMap:                 g.actMap,
		MapVisited:             visited,
		MapNextFloor:           g.mapNextFloor,
		MapNextCols:            append([]int(nil), g.mapNextCols...),
		EventRamp:              snapshotEventRamp(g.eventRamp),
		Phase:                  phase,
		Current:                cur,
	}
	if g.strangeSpoonOverride != nil {
		st.StrangeSpoonSet = true
		st.StrangeSpoonValue = *g.strangeSpoonOverride
	}
	return st, nil
}

// autosave writes the current run to the slot. It is a no-op for headless test
// games. Failures warn but never abort the run.
func (g *Game) autosave(phase string, current *actmap.MapNode) {
	if g == nil || g.testNoInput {
		return
	}
	st, err := g.snapshot(phase, current)
	if err != nil {
		fmt.Fprintf(os.Stderr, "autosave: %v\n", err)
		return
	}
	if err := writeSave(st); err != nil {
		fmt.Fprintf(os.Stderr, "autosave: %v\n", err)
	}
}

func writeSave(st *SaveState) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal save: %w", err)
	}
	if err := os.MkdirAll(saveDir, 0o755); err != nil {
		return fmt.Errorf("create save dir: %w", err)
	}
	// Write atomically so a crash mid-write can't corrupt the slot.
	tmp := savePath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write save: %w", err)
	}
	if err := os.Rename(tmp, savePath()); err != nil {
		return fmt.Errorf("commit save: %w", err)
	}
	return nil
}

// ── Quick restart driver ──────────────────────────────────────────────────────

// runWithRestart runs the act and reports whether the player requested a quick
// restart, which quickRestart signals by panicking with restartSignal. Any other
// panic is a real fault and is re-raised.
func (g *Game) runWithRestart() (restart bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(restartSignal); ok {
				restart = true
				return
			}
			panic(r)
		}
	}()
	g.runRun()
	return false
}

// playRun drives a run to its end, reloading the last checkpoint each time the
// player triggers a quick restart ('r'). The reloaded game resumes from its saved
// phase — re-fighting a room, or re-opening a combat's reward screen.
func playRun(g *Game) {
	for {
		if !g.runWithRestart() {
			return
		}
		reloaded, err := LoadGame(g.catalog)
		if err != nil {
			fmt.Fprintf(os.Stderr, "quick restart could not load the save: %v\n", err)
			return
		}
		g = reloaded
		fmt.Println("\n↩  Restarted from the last checkpoint.")
	}
}

// ── Load ──────────────────────────────────────────────────────────────────────

// HasSave reports whether a resumable run exists on disk.
func HasSave() bool {
	info, err := os.Stat(savePath())
	return err == nil && !info.IsDir()
}

// DeleteSave removes the autosave slot. Called when a run ends so a finished run
// cannot be resumed (no save scumming). Missing file is not an error.
func DeleteSave() {
	if err := os.Remove(savePath()); err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "delete save: %v\n", err)
	}
}

// characterByID returns the class definition matching id, defaulting to Ironclad.
func characterByID(id uint) Character {
	for _, c := range allCharacters() {
		if c.ID == id {
			return c
		}
	}
	return ironcladCharacter
}

// LoadGame reads the autosave slot and reconstructs a *Game positioned to resume.
// The returned game has g.resuming set; runRun continues from the saved phase.
func LoadGame(catalog *cards.Catalog) (*Game, error) {
	data, err := os.ReadFile(savePath())
	if err != nil {
		return nil, fmt.Errorf("read save: %w", err)
	}
	var st SaveState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("parse save: %w", err)
	}
	if st.Version != saveFormatVersion {
		return nil, fmt.Errorf("incompatible save version %d (expected %d)", st.Version, saveFormatVersion)
	}

	rng := core.NewRng(st.Seed)
	if err := rng.LoadState(st.RngState); err != nil {
		return nil, fmt.Errorf("restore rng: %w", err)
	}

	// Rebuild the role from its class so the reward Pool is correct, then overlay
	// the persisted deck and stats.
	role := characterByID(st.Player.ID).build(catalog)
	role.ID = st.Player.ID
	role.Name = st.Player.Name
	role.HP = st.Player.HP
	role.MAX_HP = st.Player.MaxHP
	role.MaxEnergy = st.Player.MaxEnergy
	role.Gold = st.Player.Gold
	role.Relics = st.Player.Relics
	role.Potions = st.Player.Potions
	role.ShopRemoveCost = st.Player.ShopRemoveCost
	role.ToolboxPending = st.Player.ToolboxPending
	role.CombatStartEnergy = st.Player.CombatStartEnergy
	// After Relics, which is what decides who has a behavior to restore into.
	role.RestorePersistentRelicCounters(st.Player.RelicCounters)

	deck := make([]*core.Card, 0, len(st.Player.Deck))
	for _, cs := range st.Player.Deck {
		card := core.NewCard(refreshCardData(catalog, cs.Data), core.ResolveCardEffect(cs.Data.Name))
		card.Misc = cs.Misc
		card.Bottled = cs.Bottled
		deck = append(deck, card)
	}
	role.Deck = deck

	visited := make(map[[2]int]bool, len(st.MapVisited))
	for _, n := range st.MapVisited {
		visited[[2]int{n.Floor, n.Col}] = true
	}

	// A saved zero is a run with no chance of a potion until the next dry fight;
	// a missing one is a save from before the chance was written down.
	potionChance := potionDropChanceStart
	if st.PotionDropChance != nil {
		potionChance = *st.PotionDropChance
	}

	g := &Game{
		rng:     rng,
		catalog: catalog,
		player:  role,
		floor:   st.Floor,
		// The clock picks up where the save left it; this sitting starts now.
		carriedSeconds:       st.PlayedSeconds,
		sessionStart:         time.Now(),
		successd:             st.Successd,
		neowsLamentCharges:   st.NeowsLamentCharges,
		combatCount:          st.CombatCount,
		questionRoomCount:    st.QuestionRoomCount,
		potionDropChance:     potionChance,
		recentNormals:        st.RecentNormalEncounters,
		recentElites:         st.RecentEliteEncounters,
		seenEvents:           st.SeenEvents,
		lastCombatWasElite:   st.LastCombatWasElite,
		pendingCombatGold:    st.PendingCombatGold,
		commonCardsSinceRare: st.CommonCardsSinceRare,
		act:                  max(st.Act, 1),
		keys:                 st.Keys,
		actMap:               st.ActMap,
		mapVisited:           visited,
		mapNextFloor:         st.MapNextFloor,
		mapNextCols:          st.MapNextCols,
		eventRamp:            restoreEventRamp(st.EventRamp),
		resuming:             true,
		resumePhase:          st.Phase,
		resumeCurrent:        st.Current,
	}
	if st.StrangeSpoonSet {
		v := st.StrangeSpoonValue
		g.strangeSpoonOverride = &v
	}
	// After the player is in place: the pools a name is looked up in are the
	// class's own — Red Skull, Brimstone, and the Black Blood that replaces the
	// starter still being carried.
	g.restoreRelicPools(st.RelicPools)
	return g, nil
}
