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

// noRandomGeneration lists cards that an effect conjuring a "random card" must
// never produce, even though they are ordinary reward cards: the ones that heal
// or change the run permanently, which a per-turn relic would otherwise mint
// every turn.
//
// This is the whole of the wiki's Excluded Cards list that the rarity rule in
// ConjurableCards does not already cover — every other entry on it (Shiv, Smite,
// Through Violence, Bite, Ritual Dagger, Apparition, J.A.X., Beta, Insight,
// Miracle, Safety, Omega) is a Special card, and Special cards are never sold or
// rewarded, so nothing rolls against them.
// https://slaythespire.wiki.gg/wiki/Dead_Branch
//
// Three of the five belong to classes whose cards no effect can reach yet. They
// are listed anyway: the rule is the rule, and it should hold on the day those
// classes are implemented rather than be rediscovered then.
var noRandomGeneration = map[string]bool{
	// Healing, directly or through what they hand you.
	"Feed":        true, // raises Max HP
	"Reaper":      true, // heals for the damage it deals
	"Bandage Up":  true,
	"Self Repair": true, // Defect
	"Alchemize":   true, // Silent — its potion can be a Regen Potion
	"Wish":        true, // Watcher — its gold triggers Bloody Idol
	// Not healing: a permanent Upgrade the player could mint on repeat.
	"Lesson Learned": true, // Watcher
}

// CanBeRandomlyGenerated reports whether a random-card effect may produce this
// card. Reward rolls ignore it: these cards are perfectly legal to be offered
// as a reward, just not to be conjured.
func CanBeRandomlyGenerated(cd CardData) bool {
	return !noRandomGeneration[cd.Name]
}

// ConjurableCards filters a flat card list down to what a random-card effect
// may produce, by the two rules the game applies.
//
// Only cards a shop or a card reward could have given you qualify, which is the
// Common/Uncommon/Rare rarities: it rules out the Basic starters and the
// Special cards that exist only through an event or another card (J.A.X.,
// Apparition, Bite, Ritual Dagger and the rest). And nothing that heals or
// permanently changes the run may be conjured.
//
// Which list is handed in is the caller's business, and every conjuring effect
// in the game hands in one colour: the player's own. Being sold in a shop does
// not make a Colorless card conjurable.
func ConjurableCards(cards []CardData) []CardData {
	out := make([]CardData, 0, len(cards))
	for _, cd := range cards {
		switch cd.Rarity {
		case RarityCommon, RarityUncommon, RarityRare:
		default:
			continue // Basic starters and Special cards are never sold or rewarded
		}
		if !CanBeRandomlyGenerated(cd) {
			continue
		}
		out = append(out, cd)
	}
	return out
}

// PickRandomCards draws up to n distinct cards uniformly from candidates. It
// shuffles a copy and takes a prefix, so it is distinct by construction rather
// than by a reject loop, and it never mutates the caller's slice.
func PickRandomCards(rng *Rng, candidates []CardData, n int) []CardData {
	if n <= 0 || len(candidates) == 0 {
		return nil
	}
	shuffled := append([]CardData(nil), candidates...)
	Shuffle(rng, shuffled)
	return shuffled[:min(n, len(shuffled))]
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

// RarityOdds is a rarity table: the chance in a hundred of a Rare and of an
// Uncommon, with Common taking whatever is left of the hundred. Common is not
// stored because it is never the number being reasoned about — every rule that
// bends these odds bends the top of the table and lets the bottom absorb it.
type RarityOdds struct {
	Rare     int
	Uncommon int
}

// Common is the rest of the hundred.
func (o RarityOdds) Common() int { return 100 - o.Rare - o.Uncommon }

// The base tables, from the Card Rewards wiki page. What a card reward rolls
// against depends on what was just beaten; a boss is not here because its reward
// is rare all through and rolls no rarity at all (see RollRareCards).
//
// The shop's is here for the one thing it shares with the rewards: the rarity
// offset applies to the merchant's shelf too, even though the shelf never moves
// it.
var (
	NormalCardOdds = RarityOdds{Rare: 3, Uncommon: 37}
	EliteCardOdds  = RarityOdds{Rare: 10, Uncommon: 40}
	ShopCardOdds   = RarityOdds{Rare: 9, Uncommon: 37}
)

// WithOffset shifts a table by the run's card rarity offset: the offset is added
// to the Rare chance and taken out of the Common one, so a run that has gone
// without a Rare grows more likely to be shown one and a run that has just seen
// one is turned away from another.
//
// A negative offset larger than the Rare chance eats into Uncommon as well,
// which is what happens at the start of every run: -5 against a base of 3 leaves
// no chance of a Rare at all, an Uncommon chance of 35, and a Common chance of
// 65. That is the rule that makes a Rare in the first card reward of a run
// impossible rather than merely unlikely.
func (o RarityOdds) WithOffset(offset int) RarityOdds {
	common := min(max(o.Common()-offset, 0), 100)
	rare := min(max(o.Rare+offset, 0), 100-common)
	return RarityOdds{Rare: rare, Uncommon: 100 - rare - common}
}

// RollRarity picks one rarity from a table.
func RollRarity(rng *Rng, odds RarityOdds) Rarity {
	n := rng.Intn(100)
	switch {
	case n < odds.Rare:
		return RarityRare
	case n < odds.Rare+odds.Uncommon:
		return RarityUncommon
	}
	return RarityCommon
}

// rollRarity picks a rarity this pool can actually fill: if the winning bucket
// is empty it falls back to the next lower rarity.
func (pool *CardPool) rollRarity(rng *Rng, odds RarityOdds) Rarity {
	switch RollRarity(rng, odds) {
	case RarityRare:
		if len(pool.Rare) > 0 {
			return RarityRare
		}
		fallthrough
	case RarityUncommon:
		if len(pool.Uncommon) > 0 {
			return RarityUncommon
		}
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
		return pool.RollCards(rng, n, NormalCardOdds)
	}
	return PickDistinctCards(rng, pool.Rare, n)
}

// PickDistinctCards draws n different cards out of one bucket, or all of it when
// it holds fewer than n — a bucket that is short offers everything it has rather
// than looping forever looking for a card that is not there.
//
// It is the draw behind every offer made at a fixed rarity: an act boss's rares,
// and the rarity Neow names when she offers a card to choose from.
func PickDistinctCards(rng *Rng, bucket []CardData, n int) []CardData {
	n = min(n, len(bucket))
	if n <= 0 {
		return nil
	}

	seen := make(map[string]bool, n)
	result := make([]CardData, 0, n)
	for len(result) < n {
		card := bucket[rng.Intn(len(bucket))]
		if seen[card.Name] {
			continue
		}
		seen[card.Name] = true
		result = append(result, card)
	}
	return result
}

// RollCards draws n distinct cards from the pool for a reward screen.
// Each card's rarity is chosen independently against the given table, then
// a random card is picked from that rarity bucket.
// Duplicate names are rejected and re-rolled automatically.
func (pool *CardPool) RollCards(rng *Rng, n int, odds RarityOdds) []CardData {
	seen := make(map[string]bool, n)
	result := make([]CardData, 0, n)

	for len(result) < n {
		rarity := pool.rollRarity(rng, odds)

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
