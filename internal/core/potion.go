package core

import "fmt"

// PotionRarity is a potion's tier. It decides how often the potion is rolled —
// 65% Common, 25% Uncommon, 10% Rare — and what the merchant charges for it,
// 50/75/100 gold. Both sets of numbers are global_statistics.md's.
type PotionRarity int

const (
	PotionCommon PotionRarity = iota
	PotionUncommon
	PotionRare
)

func (r PotionRarity) String() string {
	switch r {
	case PotionUncommon:
		return "Uncommon"
	case PotionRare:
		return "Rare"
	default:
		return "Common"
	}
}

type Potion struct {
	Name string
	Desc string
	// Rarity is the tier the potion is rolled and priced at. It is absent from
	// saves written before the tiers existed, where it reads as Common — which is
	// what every potion in those runs was.
	Rarity PotionRarity
	// Class names the character whose own potion this is (the Ironclad's Elixir
	// and Heart of Iron), empty for one anybody can find. The same rule the class
	// relics follow.
	Class string
}

func (p Potion) String() string {
	if p.Desc == "" {
		return p.Name
	}
	return fmt.Sprintf("%s — %s", p.Name, NormalizeEnergy(p.Desc))
}

func HasPotion(potions []Potion, name string) bool {
	for _, p := range potions {
		if p.Name == name {
			return true
		}
	}
	return false
}

func RemovePotion(potions []Potion, name string) ([]Potion, bool) {
	for i, p := range potions {
		if p.Name == name {
			return append(potions[:i], potions[i+1:]...), true
		}
	}
	return potions, false
}

func RemovePotionAt(potions []Potion, idx int) ([]Potion, bool) {
	if idx < 0 || idx >= len(potions) {
		return potions, false
	}
	return append(potions[:idx], potions[idx+1:]...), true
}

// BasicPotionPool is every potion the game can hand out, in one flat list with
// each entry carrying its own tier and class. The tiers are derived from it
// (PotionsOfRarity) rather than kept as three lists, so each potion is written
// down exactly once.
//
// It is also the pool the sources that ignore rarity draw from uniformly — the
// Cauldron, Tiny House, and the events that hand a potion over
// (global_statistics.md names them).
func BasicPotionPool() []Potion {
	return []Potion{
		// ── Common ────────────────────────────────────────────────────────────
		{
			Name:   "Attack Potion",
			Desc:   "Choose 1 of 3 random Attack cards to add to your hand this turn. It costs 0 this turn.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Blessing of the Forge",
			Desc:   "Upgrade all cards in your hand for the rest of combat.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Block Potion",
			Desc:   "Gain 12 Block.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Blood Potion",
			Desc:   "Heal 20% of your Max HP.",
			Rarity: PotionCommon,
			Class:  "Ironclad",
		},
		{
			Name:   "Colorless Potion",
			Desc:   "Choose 1 of 3 random Colorless cards to add to your hand this turn. It costs 0 this turn.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Dexterity Potion",
			Desc:   "Gain 2 Dexterity.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Energy Potion",
			Desc:   "Gain 2 Energy.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Explosive Potion",
			Desc:   "Deal 10 damage to ALL enemies.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Fear Potion",
			Desc:   "Apply 3 Vulnerable.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Fire Potion",
			Desc:   "Deal 20 damage.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Flex Potion",
			Desc:   "Gain 5 Strength this turn.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Power Potion",
			Desc:   "Choose 1 of 3 random Power cards to add to your hand this turn. It costs 0 this turn.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Skill Potion",
			Desc:   "Choose 1 of 3 random Skill cards to add to your hand this turn. It costs 0 this turn.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Speed Potion",
			Desc:   "Gain 5 Dexterity this turn.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Strength Potion",
			Desc:   "Gain 2 Strength.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Swift Potion",
			Desc:   "Draw 3 cards.",
			Rarity: PotionCommon,
		},
		{
			Name:   "Weak Potion",
			Desc:   "Apply 3 Weak.",
			Rarity: PotionCommon,
		},

		// ── Uncommon ──────────────────────────────────────────────────────────
		{
			Name:   "Ancient Potion",
			Desc:   "Gain 1 Artifact.",
			Rarity: PotionUncommon,
		},
		{
			Name:   "Distilled Chaos",
			Desc:   "Play the top 3 cards of your draw pile.",
			Rarity: PotionUncommon,
		},
		{
			Name:   "Duplication Potion",
			Desc:   "This turn, your next card is played twice.",
			Rarity: PotionUncommon,
		},
		{
			Name:   "Elixir",
			Desc:   "Exhaust any number of cards in your hand.",
			Rarity: PotionUncommon,
			Class:  "Ironclad",
		},
		{
			Name:   "Essence of Steel",
			Desc:   "Gain 4 Plated Armor.",
			Rarity: PotionUncommon,
		},
		{
			Name:   "Gambler's Brew",
			Desc:   "Discard any number of cards, then draw that many cards.",
			Rarity: PotionUncommon,
		},
		{
			Name:   "Liquid Bronze",
			Desc:   "Gain 3 Thorns.",
			Rarity: PotionUncommon,
		},
		{
			Name:   "Liquid Memories",
			Desc:   "Choose a card in your discard pile and return it to your hand. It costs 0 this turn.",
			Rarity: PotionUncommon,
		},
		{
			Name:   "Regen Potion",
			Desc:   "Gain 5 Regeneration.",
			Rarity: PotionUncommon,
		},

		// ── Rare ──────────────────────────────────────────────────────────────
		{
			Name:   "Cultist Potion",
			Desc:   "Gain 1 Ritual. (At the end of your turn, gain 1 Strength.)",
			Rarity: PotionRare,
		},
		{
			Name:   "Entropic Brew",
			Desc:   "Fill all your empty potion slots with random potions.",
			Rarity: PotionRare,
		},
		{
			Name:   "Fairy in a Bottle",
			Desc:   "When you would die, heal to 30% of your Max HP instead and discard this potion.",
			Rarity: PotionRare,
		},
		{
			Name:   "Fruit Juice",
			Desc:   "Raise your Max HP by 5.",
			Rarity: PotionRare,
		},
		{
			Name:   "Heart of Iron",
			Desc:   "Gain 6 Metallicize.",
			Rarity: PotionRare,
			Class:  "Ironclad",
		},
		{
			Name:   "Smoke Bomb",
			Desc:   "Escape from a non-boss combat. Receive no rewards.",
			Rarity: PotionRare,
		},
		{
			Name:   "Snecko Oil",
			Desc:   "Draw 5 cards. Randomize the costs of all cards in your hand for the rest of combat.",
			Rarity: PotionRare,
		},
	}
}

// PotionsOfRarity is the entries of pool at one tier.
func PotionsOfRarity(pool []Potion, rarity PotionRarity) []Potion {
	out := make([]Potion, 0, len(pool))
	for _, p := range pool {
		if p.Rarity == rarity {
			out = append(out, p)
		}
	}
	return out
}

// PotionsForClass drops the potions that belong to another character, leaving the
// ones this run can actually find.
func PotionsForClass(pool []Potion, class string) []Potion {
	out := make([]Potion, 0, len(pool))
	for _, p := range pool {
		if p.Class == "" || p.Class == class {
			out = append(out, p)
		}
	}
	return out
}

// potionRarityWeights is the 65/25/10 roll, Common first.
var potionRarityWeights = []struct {
	rarity PotionRarity
	chance int
}{
	{PotionCommon, 65},
	{PotionUncommon, 25},
	{PotionRare, 10},
}

// RandomPotionFrom rolls one potion out of pool by rarity. A tier the pool has
// nothing at falls through to the next one, so a pool thinned by the class
// filter — or one tier short — still yields a potion instead of nothing.
func RandomPotionFrom(rng interface{ Intn(int) int }, pool []Potion) Potion {
	if len(pool) == 0 {
		return Potion{}
	}
	roll := rng.Intn(100)
	start := 0
	for i, w := range potionRarityWeights {
		if roll < w.chance {
			start = i
			break
		}
		roll -= w.chance
		start = i
	}
	// From the rolled tier downwards, then wrapping, so an empty tier is skipped
	// rather than returning an empty potion.
	for i := range potionRarityWeights {
		tier := PotionsOfRarity(pool, potionRarityWeights[(start+i)%len(potionRarityWeights)].rarity)
		if len(tier) > 0 {
			return tier[rng.Intn(len(tier))]
		}
	}
	return Potion{}
}

// UniformPotionFrom rolls one potion out of pool ignoring rarity, which is how
// the Cauldron, Tiny House and the potion events hand theirs over.
func UniformPotionFrom(rng interface{ Intn(int) int }, pool []Potion) Potion {
	if len(pool) == 0 {
		return Potion{}
	}
	return pool[rng.Intn(len(pool))]
}

// RandomPotion rolls a potion by rarity out of the whole pool.
func RandomPotion(rng interface{ Intn(int) int }) Potion {
	return RandomPotionFrom(rng, BasicPotionPool())
}

type PotionHolder interface {
	CurrentPotions() []Potion
	AddPotion(Potion) bool
	RemovePotionAt(idx int) bool
}
