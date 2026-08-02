package core

import (
	"fmt"
	"regexp"
)

// Energy symbols used across card, relic, and potion descriptions. Each colour
// is one Energy: [R]=Ironclad, [G]=Silent, [B]=Defect, [P]=Watcher,
// [W]=Colorless, [E]=generic (relic/potion text).
//
// A run of them is a count — "[E] [E]" is two Energy — except where the sentence
// says how many itself and the symbol is standing in for the *unit*. That
// happens on either side of the run: "Costs 1 less [R] for each time you lose
// HP" is one Energy less, not one less one Energy, and "Gain [B] equal to its
// cost" is Energy equal to a cost, not one Energy equal to it.
// energyPhrasePattern therefore matches the run together with whatever counts
// it, so the two readings can be told apart.
var (
	energySymbol        = `\[(?:R|G|B|P|W|E)\]`
	energyRun           = energySymbol + `(?:\s*` + energySymbol + `)*`
	energyQuantity      = `(?:\d+|X(?:\+\d+)?)(?: (?:less|additional|more|fewer))? `
	energyMeasure       = ` equal to`
	energyPhrasePattern = regexp.MustCompile(
		`(` + energyQuantity + `)?(` + energyRun + `)(` + energyMeasure + `)?`)
	singleEnergyPattern = regexp.MustCompile(energySymbol)
)

// NormalizeEnergy rewrites energy symbols to readable text:
//
//	[E]              -> "1 Energy"
//	[E] [E]          -> "2 Energy"
//	[R][R][R]         -> "3 Energy"
//	1 less [R]        -> "1 less Energy"
//	X+1 [G]           -> "X+1 Energy"
//	[B] equal to ...  -> "Energy equal to ..."
//
// It is idempotent (text with no symbols is returned unchanged), so it is safe
// to apply at render time even if the source was already normalized.
func NormalizeEnergy(s string) string {
	return energyPhrasePattern.ReplaceAllStringFunc(s, func(match string) string {
		parts := energyPhrasePattern.FindStringSubmatch(match)
		quantity, symbols, measure := parts[1], parts[2], parts[3]
		if quantity != "" || measure != "" {
			// The sentence counts them; the symbol only says what is counted.
			return quantity + "Energy" + measure
		}
		return fmt.Sprintf("%d Energy", len(singleEnergyPattern.FindAllString(symbols, -1)))
	})
}
