package game

import (
	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// startingCard is one entry of a class's starting deck: a card name and how
// many copies to add.
type startingCard struct {
	name  string
	count int
}

// Character defines a playable class declaratively: base stats, starter relic,
// the catalog pool its cards and rewards come from, and its starting deck.
// Adding a class is adding one Character to allCharacters and writing its card
// effect resolver — role selection and combat setup need no changes.
type Character struct {
	ID           uint
	Name         string
	MaxHP        uint
	StartEnergy  int
	StarterRelic core.Relic
	// Implemented is false for classes whose card effects are not written yet.
	// Such classes appear in the menu but fall back to Ironclad when picked, so
	// nobody starts a run with a deck of no-op cards.
	Implemented bool
	// pool selects this class's card list from the loaded catalog. It is also
	// the combat reward pool.
	pool func(*cards.Catalog) []core.CardData
	// startingDeck lists the cards, by name and count, the class begins with.
	startingDeck []startingCard
}

// build instantiates a fresh Role for this class from the catalog: base stats,
// starter relic, reward pool, and starting deck (data from the catalog, effects
// from the shared resolver chain).
func (c Character) build(catalog *cards.Catalog) *core.Role {
	role := &core.Role{
		Combatant: core.Combatant{
			ID:        c.ID,
			Name:      c.Name,
			HP:        c.MaxHP,
			MAX_HP:    c.MaxHP,
			MaxEnergy: c.StartEnergy,
		},
		Relics: []core.Relic{c.StarterRelic},
	}

	cards := c.pool(catalog)
	role.Pool = core.NewCardPool(cards)
	for _, sc := range c.startingDeck {
		data, ok := core.FindCard(cards, sc.name)
		if !ok {
			continue
		}
		for range sc.count {
			role.AddCard(core.NewCard(data, core.ResolveCardEffect(data.Name)))
		}
	}
	return role
}

// allCharacters returns every class in menu order.
func allCharacters() []Character {
	return []Character{
		ironcladCharacter,
		silentCharacter,
		defectCharacter,
		watcherCharacter,
	}
}

// NewIronclad builds a fresh Ironclad Role. Kept as a named helper for tests
// and callers that specifically want the starting class.
func NewIronclad(catalog *cards.Catalog) *core.Role {
	return ironcladCharacter.build(catalog)
}

var ironcladCharacter = Character{
	ID:           1,
	Name:         "Ironclad",
	MaxHP:        80,
	StartEnergy:  3,
	StarterRelic: core.NewBurningBlood(),
	Implemented:  true,
	pool:         func(c *cards.Catalog) []core.CardData { return c.Ironclad },
	startingDeck: []startingCard{
		{"Strike", 5},
		{"Defend", 4},
		{"Bash", 1},
	},
}

var silentCharacter = Character{
	ID:           2,
	Name:         "Silent",
	MaxHP:        70,
	StartEnergy:  3,
	StarterRelic: core.Relic{Name: "Ring of the Snake", Desc: "At the start of each combat, draw 2 additional cards."},
	Implemented:  false,
	pool:         func(c *cards.Catalog) []core.CardData { return c.Silent },
	startingDeck: []startingCard{
		{"Strike", 5},
		{"Defend", 5},
		{"Neutralize", 1},
		{"Survivor", 1},
	},
}

var defectCharacter = Character{
	ID:           3,
	Name:         "Defect",
	MaxHP:        75,
	StartEnergy:  3,
	StarterRelic: core.Relic{Name: "Cracked Core", Desc: "At the start of each combat, Channel 1 Lightning orb."},
	Implemented:  false,
	pool:         func(c *cards.Catalog) []core.CardData { return c.Defect },
	startingDeck: []startingCard{
		{"Strike", 4},
		{"Defend", 4},
		{"Zap", 1},
		{"Dualcast", 1},
	},
}

var watcherCharacter = Character{
	ID:           4,
	Name:         "Watcher",
	MaxHP:        72,
	StartEnergy:  3,
	StarterRelic: core.Relic{Name: "Pure Water", Desc: "Add a Miracle card into your hand at the start of each combat."},
	Implemented:  false,
	pool:         func(c *cards.Catalog) []core.CardData { return c.Watcher },
	startingDeck: []startingCard{
		{"Strike", 4},
		{"Defend", 4},
		{"Eruption", 1},
		{"Vigilance", 1},
	},
}
