package core

import (
	"fmt"
	"regexp"
)

// Energy symbols used across card, relic, and potion descriptions. Each colour
// is one Energy: [R]=Ironclad, [G]=Silent, [B]=Defect, [P]=Watcher,
// [W]=Colorless, [E]=generic (relic/potion text). energyRunPattern matches a run
// of them (optionally space-separated) so "[E] [E]" collapses to a single count.
var (
	energyRunPattern    = regexp.MustCompile(`\[(?:R|G|B|P|W|E)\](?:\s*\[(?:R|G|B|P|W|E)\])*`)
	singleEnergyPattern = regexp.MustCompile(`\[(?:R|G|B|P|W|E)\]`)
)

// NormalizeEnergy rewrites runs of energy symbols to human-readable "N Energy":
//
//	[E]        -> "1 Energy"
//	[E] [E]    -> "2 Energy"
//	[R][R][R]  -> "3 Energy"
//
// It is idempotent (text with no symbols is returned unchanged), so it is safe
// to apply at render time even if the source was already normalized.
func NormalizeEnergy(s string) string {
	return energyRunPattern.ReplaceAllStringFunc(s, func(match string) string {
		count := len(singleEnergyPattern.FindAllString(match, -1))
		return fmt.Sprintf("%d Energy", count)
	})
}
