package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/qtbytes/slay_the_spire/core"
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

// energyRunPattern matches one or more consecutive energy symbols (optionally space-separated).
// [R]=Ironclad, [G]=Silent, [B]=Defect, [P]=Watcher, [W]=Colorless/special.
// All colours mean the same thing in play: 1 Energy each.
var energyRunPattern = regexp.MustCompile(`\[(?:R|G|B|P|W)\](?:\s*\[(?:R|G|B|P|W)\])*`)

// singleEnergyPattern counts individual symbols within a matched run.
var singleEnergyPattern = regexp.MustCompile(`\[(?:R|G|B|P|W)\]`)

// replaceEnergy converts runs of energy symbols to human-readable "N Energy".
//
//	[R]        → "1 Energy"
//	[R] [R]    → "2 Energy"
//	[R][R][R]  → "3 Energy"
func replaceEnergy(s string) string {
	return energyRunPattern.ReplaceAllStringFunc(s, func(match string) string {
		count := len(singleEnergyPattern.FindAllString(match, -1))
		return fmt.Sprintf("%d Energy", count)
	})
}

// Special sentinel values for non-numeric costs.
const (
	CostX          = -1 // X-cost cards (e.g. Whirlwind)
	CostUnplayable = -2 // Unplayable cards (Status / Curse cards)
)

// parseCost handles cost string formats:
//
//	"1"          -> cost=1, costPlus=1  (same for both)
//	"1 (0)"      -> cost=1, costPlus=0  (upgraded reduces cost)
//	"X"          -> CostX (-1)
//	"Unplayable" -> CostUnplayable (-2)
func parseCost(s string) (cost int, costPlus int) {
	s = strings.TrimSpace(s)

	if strings.EqualFold(s, "X") {
		return CostX, CostX
	}

	if strings.EqualFold(s, "Unplayable") {
		return CostUnplayable, CostUnplayable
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
func parseDesc(desc, descPlus string) (base, plus string) {
	if descPlus != "" {
		return replaceEnergy(desc), replaceEnergy(descPlus)
	}
	base = replaceEnergy(descUpgradePattern.ReplaceAllString(desc, "$1"))
	plus = replaceEnergy(descUpgradePattern.ReplaceAllString(desc, "$2"))
	return base, plus
}

// inferFlags scans a card's description text and sets the boolean status flags.
// The JSON data encodes these as keywords in the description rather than
// explicit boolean fields.
//
//   - AOE      – description mentions "ALL enemies"
//   - Exhaust  – card exhausts itself after play; description ends with "Exhaust."
//   - Random   – card targets a random enemy; description mentions "random enem"
//   - Ethereal – card is auto-exhausted at end of turn; description contains "Ethereal."
func inferFlags(cd *core.CardData) {
	desc := strings.TrimSpace(cd.Desc)

	// AOE: attacks/effects that hit every enemy simultaneously.
	cd.AOE = strings.Contains(desc, "ALL enemies")

	// Exhaust (self): the card exhausts itself after being played.
	// Reliable signal: the description ends with the standalone sentence "Exhaust."
	cd.Exhaust = strings.HasSuffix(desc, "Exhaust.")

	// Random: damage is dealt to a randomly chosen enemy.
	cd.Random = strings.Contains(strings.ToLower(desc), "random enem")

	// Ethereal: automatically exhausted if still in hand at end of turn.
	cd.Ethereal = strings.Contains(desc, "Ethereal.")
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
		desc, descPlus := parseDesc(r.Desc, r.DescPlus)
		card := core.CardData{
			Name:     r.Name,
			Type:     core.CardType(r.Type),
			Rarity:   core.Rarity(r.Rarity),
			Cost:     cost,
			CostPlus: costPlus,
			Desc:     desc,
			DescPlus: descPlus,
		}
		inferFlags(&card)
		cards = append(cards, card)
	}
	return cards, nil
}

// CardCatalog holds all cards grouped by their source file / class.
type CardCatalog struct {
	Ironclad  []core.CardData
	Silent    []core.CardData
	Defect    []core.CardData
	Watcher   []core.CardData
	Colorless []core.CardData
	Curses    []core.CardData
	Statuses  []core.CardData
}

// LoadCardCatalog reads all embedded JSON files and returns the full catalog.
// Returns an error if any file fails to parse.
func LoadCardCatalog() (*CardCatalog, error) {
	type entry struct {
		data []byte
		dest *[]core.CardData
		name string
	}

	catalog := &CardCatalog{}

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
