package core

import (
	"math/rand/v2"
)

// Rng is a seeded, deterministic random number generator.
// The same seed always produces the same sequence of results,
// which makes runs fully reproducible.
type Rng struct {
	src  *rand.PCG // held so the exact stream position can be (un)marshaled
	r    *rand.Rand
	Seed uint64
}

// NewRng creates a new Rng from a seed.
func NewRng(seed uint64) *Rng {
	src := rand.NewPCG(seed, 0)
	return &Rng{
		src:  src,
		r:    rand.New(src),
		Seed: seed,
	}
}

// MarshalState returns the RNG's exact stream position so a run can be resumed
// with an identical future sequence. It captures the live PCG source shared with
// the underlying *rand.Rand, so it reflects every value consumed so far.
func (rng *Rng) MarshalState() ([]byte, error) {
	return rng.src.MarshalBinary()
}

// LoadState restores the RNG stream position previously captured by MarshalState.
func (rng *Rng) LoadState(state []byte) error {
	return rng.src.UnmarshalBinary(state)
}

// Intn returns a random int in [0, n).
func (rng *Rng) Intn(n int) int {
	return rng.r.IntN(n)
}

// Pick returns a random element from a non-empty slice.
func Pick[T any](rng *Rng, items []T) T {
	return items[rng.Intn(len(items))]
}

// Shuffle randomises the order of a slice in place.
func Shuffle[T any](rng *Rng, items []T) {
	rng.r.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})
}

// WeightedIndex returns a random index chosen by relative integer weights.
// weights[i] is the relative chance of selecting index i.
//
// Example — 25 % index 0, 30 % index 1, 45 % index 2:
//
//	WeightedIndex(rng, []int{25, 30, 45})
func WeightedIndex(rng *Rng, weights []int) int {
	total := 0
	for _, w := range weights {
		total += w
	}
	n := rng.Intn(total)
	for i, w := range weights {
		n -= w
		if n < 0 {
			return i
		}
	}
	return len(weights) - 1
}

// ---------------------------------------------------------------------------
// CardPool
// ---------------------------------------------------------------------------

// CardPool holds a character's available cards split by rarity,
// ready for weighted random selection.
type CardPool struct {
	Common   []CardData
	Uncommon []CardData
	Rare     []CardData
}

// NewCardPool builds a CardPool from a flat slice of cards.
// Basic cards (Starter) and unplayable cards are excluded — they are never
// offered as rewards.
func NewCardPool(cards []CardData) *CardPool {
	pool := &CardPool{}
	for _, c := range cards {
		switch c.Rarity {
		case RarityCommon:
			pool.Common = append(pool.Common, c)
		case RarityUncommon:
			pool.Uncommon = append(pool.Uncommon, c)
		case RarityRare:
			pool.Rare = append(pool.Rare, c)
		}
	}
	return pool
}

// Rarity weight table — matches Slay the Spire's approximate reward odds.
//
//	Rare      3 %   (slots  0 –  2)
//	Uncommon 37 %   (slots  3 – 39)
//	Common   60 %   (slots 40 – 99)
const (
	weightRare     = 3
	weightUncommon = 37
	// weightCommon is the remainder up to 100
)

// rollRarity picks a rarity using the weight table, with rareWeight standing in
// for the default rare slice so a relic can widen it (N'loth's Gift triples it).
// If the winning bucket is empty it falls back to the next lower rarity.
func (pool *CardPool) rollRarity(rng *Rng, rareWeight int) Rarity {
	n := rng.Intn(100)
	if n < rareWeight && len(pool.Rare) > 0 {
		return RarityRare
	}
	if n < rareWeight+weightUncommon && len(pool.Uncommon) > 0 {
		return RarityUncommon
	}
	return RarityCommon
}

// RollRareCards draws n distinct Rare cards — the card reward an act boss drops,
// which skips the rarity roll and offers rares outright.
// A pool with no rares (an unimplemented class) falls back to the weighted roll
// so a boss always has something to offer, and a short rare bucket offers all of
// it rather than looping forever.
func (pool *CardPool) RollRareCards(rng *Rng, n int) []CardData {
	if len(pool.Rare) == 0 {
		return pool.RollCards(rng, n)
	}
	n = min(n, len(pool.Rare))

	seen := make(map[string]bool, n)
	result := make([]CardData, 0, n)
	for len(result) < n {
		card := pool.Rare[rng.Intn(len(pool.Rare))]
		if seen[card.Name] {
			continue
		}
		seen[card.Name] = true
		result = append(result, card)
	}
	return result
}

// RollCards draws n distinct cards from the pool for a reward screen.
// Each card's rarity is chosen independently with the weighted table, then
// a random card is picked from that rarity bucket.
// Duplicate names are rejected and re-rolled automatically.
func (pool *CardPool) RollCards(rng *Rng, n int) []CardData {
	return pool.RollCardsRareWeighted(rng, n, weightRare)
}

// RollCardsRareWeighted is RollCards with the rare slice of the weight table
// widened to rareWeight, which is how N'loth's Gift triples the rare odds
// without every caller having to know about the relic.
func (pool *CardPool) RollCardsRareWeighted(rng *Rng, n, rareWeight int) []CardData {
	seen := make(map[string]bool, n)
	result := make([]CardData, 0, n)

	for len(result) < n {
		rarity := pool.rollRarity(rng, rareWeight)

		var bucket []CardData
		switch rarity {
		case RarityRare:
			bucket = pool.Rare
		case RarityUncommon:
			bucket = pool.Uncommon
		default:
			bucket = pool.Common
		}

		if len(bucket) == 0 {
			continue
		}

		card := bucket[rng.Intn(len(bucket))]
		if !seen[card.Name] {
			seen[card.Name] = true
			result = append(result, card)
		}
	}

	return result
}
