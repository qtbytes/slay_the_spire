package cards

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// jsonCardData mirrors the structure of the JSON card files.
// Cost is a string because it can be formats like "1", "0", "1 (0)", or "X".
type jsonCardData struct {
	Name     string `json:"Name"`
	Type     string `json:"Type"`
	Rarity   string `json:"Rarity"`
	Cost     string `json:"Cost"`
	Desc     string `json:"Desc"`
	DescPlus string `json:"DescPlus"`
}

//go:embed "data/Ironclad Cards.json"
var ironcladCardsJSON []byte

//go:embed "data/Silent Cards.json"
var silentCardsJSON []byte

//go:embed "data/Defect Cards.json"
var defectCardsJSON []byte

//go:embed "data/Watcher Cards.json"
var watcherCardsJSON []byte

//go:embed "data/Colorless Cards.json"
var colorlessCardsJSON []byte

//go:embed "data/Curse Cards.json"
var curseCardsJSON []byte

//go:embed "data/Status Cards.json"
var statusCardsJSON []byte

// descUpgradePattern matches embedded "base (plus)" numeric pairs inside description text,
// e.g. the "8 (10)" in "Deal 8 (10) damage."
var descUpgradePattern = regexp.MustCompile(`(\d+) \((\d+)\)`)

// replaceEnergy converts runs of energy symbols to human-readable "N Energy".
// It delegates to core.NormalizeEnergy so cards, relics, and potions share one
// implementation.
func replaceEnergy(s string) string {
	return core.NormalizeEnergy(s)
}

// parseCost handles cost string formats:
//
//	"1"          -> cost=1, costPlus=1  (same for both)
//	"1 (0)"      -> cost=1, costPlus=0  (upgraded reduces cost)
//	"X"          -> core.CostX (-1)
//	"Unplayable" -> core.CostUnplayable (-2)
func parseCost(s string) (cost int, costPlus int) {
	s = strings.TrimSpace(s)

	if strings.EqualFold(s, "X") {
		return core.CostX, core.CostX
	}

	if strings.EqualFold(s, "Unplayable") {
		return core.CostUnplayable, core.CostUnplayable
	}

	// Format: "base (plus)"  e.g. "1 (0)"
	if open := strings.Index(s, "("); open != -1 {
		close := strings.Index(s, ")")
		if close > open {
			base := strings.TrimSpace(s[:open])
			plus := strings.TrimSpace(s[open+1 : close])
			baseCost, _ := strconv.Atoi(base)
			plusCost, _ := strconv.Atoi(plus)
			return baseCost, plusCost
		}
	}

	// Plain number
	n, _ := strconv.Atoi(s)
	return n, n
}

// parseDesc resolves base and upgraded descriptions, mirroring parseCost logic.
//
// When DescPlus is already provided (non-empty), both are used as-is:
//
//	Desc:     "Apply 2 Weak."
//	DescPlus: "Apply 2 Weak to ALL enemies."  →  kept exactly
//
// When DescPlus is empty, upgrade values are embedded inside Desc as
// "base (plus)" numeric pairs and are split out:
//
//	"Deal 8 (10) damage. Apply 2 (3) Vulnerable."
//	  → Desc:     "Deal 8 damage. Apply 2 Vulnerable."
//	  → DescPlus: "Deal 10 damage. Apply 3 Vulnerable."
//
// If Desc contains no such pairs, both return values are identical.
//
// merged is that same combined "base (plus)" text, kept for upgrade prompts:
// showing "Deal 8 (10) damage. Apply 2 (3) Vulnerable." reads far better than
// repeating the whole line either side of an arrow. It is empty when there is
// nothing to merge — a card whose upgrade rewrites its text (DescPlus given in
// the data) or changes nothing.
func parseDesc(desc, descPlus string) (base, plus, merged string) {
	if descPlus != "" {
		return replaceEnergy(desc), replaceEnergy(descPlus), ""
	}
	base = replaceEnergy(descUpgradePattern.ReplaceAllString(desc, "$1"))
	plus = replaceEnergy(descUpgradePattern.ReplaceAllString(desc, "$2"))
	if base != plus {
		merged = replaceEnergy(desc)
	}
	return base, plus, merged
}

// inferFlags scans a card's description text and sets the boolean status flags.
// The JSON data encodes these as keywords in the description rather than
// explicit boolean fields.
//
//   - AOE      – description mentions "ALL enemies"
//   - Exhaust  – card exhausts itself after play; description ends with "Exhaust."
//   - Random   – card targets a random enemy; description mentions "random enem"
//   - Ethereal – card is auto-exhausted at end of turn; description contains "Ethereal."
//   - Innate   – card opens the combat in hand; description contains "Innate."
func inferFlags(cd *core.CardData) {
	desc := strings.TrimSpace(cd.Desc)

	// AOE: attacks/effects that hit every enemy simultaneously.
	cd.AOE = strings.Contains(desc, "ALL enemies")

	// Exhaust (self): the card exhausts itself after being played.
	// Reliable signal: the description ends with the standalone sentence
	// "Exhaust.". The upgraded text is read separately because upgrading can
	// remove it (Limit Break+, Discovery+, Thinking Ahead+, the Secrets).
	cd.Exhaust = strings.HasSuffix(desc, "Exhaust.")
	cd.ExhaustPlus = strings.HasSuffix(strings.TrimSpace(cd.DescPlus), "Exhaust.")

	// Random: damage is dealt to a randomly chosen enemy.
	cd.Random = strings.Contains(strings.ToLower(desc), "random enem")

	// Ethereal: automatically exhausted if still in hand at end of turn.
	cd.Ethereal = strings.Contains(desc, "Ethereal.")

	// Innate: dealt into the opening hand. Read from both texts because
	// Brutality is only innate upgraded, and Mind Blast is innate either way.
	cd.Innate = strings.Contains(desc, "Innate.")
	cd.InnatePlus = strings.Contains(strings.TrimSpace(cd.DescPlus), "Innate.")

	// Targeted: non-attack cards that must be aimed at a chosen enemy. Attacks
	// are targeted via their type, so this only marks Skills/Powers.
	cd.Targeted = targetedNonAttackCards[cd.Name]

	// Unplayable: the data says so through the cost column ("Unplayable"), which
	// parses to the core.CostUnplayable sentinel. Without lifting it into the flag the
	// card-play guard never sees it, and a Burn or Regret drawn from the catalog
	// would be playable.
	cd.Unplayable = cd.Cost == core.CostUnplayable

	// Unremovable: two curses say so outright; Necronomicurse says it in
	// character ("There is no escape from this Curse.") and means the same.
	cd.Unremovable = strings.Contains(desc, "Cannot be removed from your deck.") ||
		cd.Name == "Necronomicurse"
}

// targetedNonAttackCards lists Skills/Powers that are played on a single chosen
// enemy (their effect reads the target), so playCard must prompt for one.
// Without an entry here the effect receives a nil target and silently no-ops.
// Note: the upgraded Blind and Trip hit all enemies, but their base versions are
// single-target, so both stay targeted (the effect branches on upgrade itself).
var targetedNonAttackCards = map[string]bool{
	"Spot Weakness": true,
	"Disarm":        true,
	"Blind":         true,
	"Dark Shackles": true,
	"Trip":          true,
}

// parseCards unmarshals raw JSON bytes into a slice of CardData.
func parseCards(data []byte) ([]core.CardData, error) {
	var raw []jsonCardData
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parseCards: %w", err)
	}

	cards := make([]core.CardData, 0, len(raw))
	for _, r := range raw {
		cost, costPlus := parseCost(r.Cost)
		desc, descPlus, descUpgrade := parseDesc(r.Desc, r.DescPlus)
		card := core.CardData{
			Name:        r.Name,
			Type:        core.CardType(r.Type),
			Rarity:      core.Rarity(r.Rarity),
			Cost:        cost,
			CostPlus:    costPlus,
			Desc:        desc,
			DescPlus:    descPlus,
			DescUpgrade: descUpgrade,
		}
		inferFlags(&card)
		cards = append(cards, card)
	}
	return cards, nil
}

// Catalog holds all cards grouped by their source file / class.
type Catalog struct {
	Ironclad  []core.CardData
	Silent    []core.CardData
	Defect    []core.CardData
	Watcher   []core.CardData
	Colorless []core.CardData
	Curses    []core.CardData
	Statuses  []core.CardData
}

// ColorlessRewards is the colorless cards a reward, a shop shelf or a
// random-colorless effect may produce: the Common, Uncommon and Rare ones.
//
// Colorless holds the Special cards too — Shiv, Miracle, Smite, Ritual Dagger,
// Apparition, and the Wish's Fame and Fortune / Become Almighty / Live Forever.
// Those exist only through the card or event that makes them, so nothing rolls
// against them. This is the same rule core.ConjurableCards applies to class
// cards, spelled for the one group whose Special cards sit in the same list as
// its ordinary ones.
func (c *Catalog) ColorlessRewards() []core.CardData {
	if c == nil {
		return nil
	}
	out := make([]core.CardData, 0, len(c.Colorless))
	for _, cd := range c.Colorless {
		switch cd.Rarity {
		case core.RarityCommon, core.RarityUncommon, core.RarityRare:
			out = append(out, cd)
		}
	}
	return out
}

// FindCardData looks a card up by name across every group in the catalog.
// Names are unique across the files, so the first match is the card.
func (c *Catalog) FindCardData(name string) (core.CardData, bool) {
	if c == nil {
		return core.CardData{}, false
	}
	for _, group := range [][]core.CardData{
		c.Ironclad, c.Silent, c.Defect, c.Watcher, c.Colorless, c.Curses, c.Statuses,
	} {
		if data, ok := core.FindCard(group, name); ok {
			return data, true
		}
	}
	return core.CardData{}, false
}

// LoadCatalog reads all embedded JSON files and returns the full catalog.
// Returns an error if any file fails to parse.
func LoadCatalog() (*Catalog, error) {
	type entry struct {
		data []byte
		dest *[]core.CardData
		name string
	}

	catalog := &Catalog{}

	entries := []entry{
		{ironcladCardsJSON, &catalog.Ironclad, "Ironclad Cards"},
		{silentCardsJSON, &catalog.Silent, "Silent Cards"},
		{defectCardsJSON, &catalog.Defect, "Defect Cards"},
		{watcherCardsJSON, &catalog.Watcher, "Watcher Cards"},
		{colorlessCardsJSON, &catalog.Colorless, "Colorless Cards"},
		{curseCardsJSON, &catalog.Curses, "Curse Cards"},
		{statusCardsJSON, &catalog.Statuses, "Status Cards"},
	}

	for _, e := range entries {
		cards, err := parseCards(e.data)
		if err != nil {
			return nil, fmt.Errorf("loading %s: %w", e.name, err)
		}
		*e.dest = cards
	}

	return catalog, nil
}
