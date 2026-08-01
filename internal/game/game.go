package game

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The five pools a run deals its relics from. Every source draws on these and
// only these: the tier a combat reward, chest or shelf rolls against, the Boss
// tier, and the merchant's own.
const (
	relicPoolCommon   = "common"
	relicPoolUncommon = "uncommon"
	relicPoolRare     = "rare"
	relicPoolBoss     = "boss"
	relicPoolShop     = "shop"
)

// relicPoolKeys is the order the pools are dealt in — fixed, because a map's
// iteration order is not, and a run dealt in a random order would not replay
// from its seed.
var relicPoolKeys = []string{
	relicPoolCommon,
	relicPoolUncommon,
	relicPoolRare,
	relicPoolBoss,
	relicPoolShop,
}

// relicPoolCatalog is what each pool holds before the run touches it.
func (g *Game) relicPoolCatalog() map[string][]core.Relic {
	return map[string][]core.Relic{
		relicPoolCommon:   g.commonCombatRelicPool(),
		relicPoolUncommon: g.uncommonCombatRelicPool(),
		relicPoolRare:     g.rareCombatRelicPool(),
		relicPoolBoss:     g.bossRelicPool(),
		relicPoolShop:     g.shopExclusiveRelicPool(),
	}
}

// relicTierColors paints a relic by its tier. A Relic is only a name and a
// description — it does not carry its tier — so the tier is the pool it is
// offered from, which is the same thing said in the place the game already says
// it. Common is unpainted with the card rarities, and a relic no pool offers (an
// event's, a starter) is unpainted because it has no tier to name.
var relicTierColors = map[string]core.Color{
	relicPoolUncommon: core.ColorBrightBlue,
	relicPoolRare:     core.ColorBrightYellow,
	relicPoolBoss:     core.ColorBrightRed,
	relicPoolShop:     core.ColorBrightGreen,
}

// relicColor is the colour of a relic's tier, indexed on first use: which pool
// holds which relic is the class's, and a class does not change mid-run. The
// index is over the pools as they were dealt, not what is left in them, so a
// relic keeps its colour after it has been taken.
func (g *Game) relicColor(name string) core.Color {
	if g.relicColors == nil {
		g.relicColors = make(map[string]core.Color)
		for key, pool := range g.relicPoolCatalog() {
			color, ok := relicTierColors[key]
			if !ok {
				continue
			}
			for _, relic := range pool {
				g.relicColors[relic.Name] = color
			}
		}
	}
	return g.relicColors[name]
}

// paintedRelicName is a relic's name in its tier's colour, for a line that shows
// one. The plain name is what any column width is measured on.
func (g *Game) paintedRelicName(name string) string {
	return core.Paint(g.relicColor(name), name)
}

// initRelicPools deals the run's relics: each pool shuffled once, the first time
// anything draws from one.
//
// The order is rolled here, at the start, rather than an index rolled per draw,
// because that is what makes a relic appear once. Every source — combat rewards,
// chests, the merchant's shelf, events, the boss chest, Shovel's dig — takes off
// the front of these same lists and what it takes is gone, so a relic the run
// has already shown you cannot resurface from a different source. The pool *is*
// the run's remaining relics, not a per-source note of what each has shown.
func (g *Game) initRelicPools() {
	if g == nil || g.relicPools != nil {
		return
	}
	catalog := g.relicPoolCatalog()
	g.relicPools = make(map[string][]core.Relic, len(relicPoolKeys))
	for _, key := range relicPoolKeys {
		pool := catalog[key]
		core.Shuffle(g.rng, pool)
		g.relicPools[key] = pool
	}
}

// relicPoolFor is a pool as it stands, dealing the run's relics if nothing has
// drawn yet. A pool a restored save did not carry — one added to the game since
// that save was written — is dealt on its own, the first time it is asked for.
func (g *Game) relicPoolFor(key string) []core.Relic {
	g.initRelicPools()
	pool, dealt := g.relicPools[key]
	if !dealt {
		pool = g.relicPoolCatalog()[key]
		core.Shuffle(g.rng, pool)
		g.relicPools[key] = pool
	}
	return pool
}

// drawRelic takes the next relic a pool will give up: the first one from the
// front the player does not already hold and that may still be offered at this
// depth, to this deck. What is returned leaves the pool for good.
//
// Skipping is not taking. A relic held back by a gate — a Bottled Flame passed
// over by a deck with no Attacks, a Dream Catcher too deep in the run — keeps
// its place for a later draw, as does one the asking source itself will not
// take: allow is the shelf's own condition (the merchant does not sell Old
// Coin), and a relic a shop refuses is still there for a chest to hold.
func (g *Game) drawRelic(key string, allow func(core.Relic) bool) (core.Relic, bool) {
	pool := g.relicPoolFor(key)
	for i, relic := range pool {
		if !g.relicOfferable(relic.Name) {
			continue
		}
		if allow != nil && !allow(relic) {
			continue
		}
		g.relicPools[key] = append(pool[:i], pool[i+1:]...)
		return relic, true
	}
	return core.Relic{}, false
}

func (g *Game) commonCombatRelicPool() []core.Relic {
	pool := []core.Relic{
		{Name: "Akabeko", Desc: "Your first Attack each combat deals 8 additional damage."},
		{Name: "Anchor", Desc: "Start each combat with 10 Block."},
		{Name: "Ancient Tea Set", Desc: "Whenever you enter a Rest Site, start the next combat with [E] [E]."},
		{Name: "Art of War", Desc: "If you do not play any Attacks during your turn, gain an additional [E] next turn."},
		{Name: "Bag of Marbles", Desc: "At the start of each combat, apply 1 Vulnerable to ALL enemies."},
		{Name: "Bag of Preparation", Desc: "At the start of each combat, draw 2 additional cards."},
		{Name: "Blood Vial", Desc: "At the start of each combat, heal 2 HP."},
		{Name: "Bronze Scales", Desc: "Start each combat with 3 Thorns."},
		{Name: "Centennial Puzzle", Desc: "The first time you lose HP each combat, draw 3 cards."},
		{Name: "Ceramic Fish", Desc: "Whenever you add a card to your deck, gain 9 Gold."},
		{Name: "Dream Catcher", Desc: "Whenever you Rest, you may add a card into your deck."},
		{Name: "Happy Flower", Desc: "Every 3 turns, gain [E]."},
		{Name: "Juzu Bracelet", Desc: "Normal enemy combats are no longer encountered in ? rooms."},
		{Name: "Lantern", Desc: "Start each combat with an additional [E]."},
		{Name: "Maw Bank", Desc: "Whenever you climb a floor, gain 12 Gold. No longer works when you spend any Gold at a shop."},
		{Name: "Meal Ticket", Desc: "Whenever you enter a shop, heal 15 HP."},
		{Name: "Nunchaku", Desc: "Every time you play 10 Attacks, gain [E]."},
		{Name: "Oddly Smooth Stone", Desc: "Start each combat with 1 Dexterity."},
		{Name: "Omamori", Desc: "Negate the next 2 Curses you obtain."},
		{Name: "Orichalcum", Desc: "If you end your turn without Block, gain 6 Block."},
		{Name: "Pen Nib", Desc: "Every 10th Attack you play deals double damage."},
		{Name: "Potion Belt", Desc: "Upon pickup, gain 2 Potion slots."},
		{Name: "Preserved Insect", Desc: "Enemies in Elite combats have 25% less HP."},
		{Name: "Regal Pillow", Desc: "Whenever you Rest, heal an additional 15 HP."},
		{Name: "Smiling Mask", Desc: "The Merchant's card removal service now always costs 50 Gold."},
		{Name: "Strawberry", Desc: "Upon pickup, raise your Max HP by 7."},
		{Name: "The Boot", Desc: "Whenever you would deal 4 or less unblocked attack damage, increase it to 5."},
		{Name: "Tiny Chest", Desc: "Every 4th ? room is a Treasure room."},
		{Name: "Toy Ornithopter", Desc: "Whenever you use a potion, heal 5 HP."},
		{Name: "Vajra", Desc: "Start each combat with 1 Strength."},
		{Name: "War Paint", Desc: "Upon pickup, Upgrade 2 random Skills."},
		{Name: "Whetstone", Desc: "Upon pickup, Upgrade 2 random Attacks."},
	}
	return g.withClassRelics(relicPoolCommon, pool)
}

func (g *Game) uncommonCombatRelicPool() []core.Relic {
	return g.withClassRelics(relicPoolUncommon, []core.Relic{
		{Name: "Blue Candle", Desc: "Unplayable Curse cards can now be played. Whenever you play a Curse, lose 1 HP and Exhaust it."},
		{Name: "Bottled Flame", Desc: "Upon pickup, choose an Attack. Start each combat with this card in your hand."},
		{Name: "Bottled Lightning", Desc: "Upon pickup, choose a Skill. Start each combat with this card in your hand."},
		{Name: "Bottled Tornado", Desc: "Upon pickup, choose a Power card. Start each combat with this card in your hand."},
		{Name: "Darkstone Periapt", Desc: "Whenever you obtain a Curse, increase your Max HP by 6."},
		{Name: "Eternal Feather", Desc: "For every 5 cards in your deck, heal 3 HP whenever you enter a Rest Site."},
		{Name: "Frozen Egg", Desc: "Whenever you add a Power card into your deck, Upgrade it."},
		{Name: "Gremlin Horn", Desc: "Whenever an enemy dies, gain [E] and draw 1 card."},
		{Name: "Horn Cleat", Desc: "At the start of your 2nd turn, gain 14 Block."},
		{Name: "Ink Bottle", Desc: "Whenever you play 10 cards, draw 1 card."},
		{Name: "Kunai", Desc: "Every time you play 3 Attacks in a single turn, gain 1 Dexterity."},
		{Name: "Letter Opener", Desc: "Every time you play 3 Skills in a single turn, deal 5 damage to ALL enemies."},
		{Name: "Matryoshka", Desc: "The next 2 non-Boss chests you open contain 2 Relics."},
		{Name: "Meat on the Bone", Desc: "If your HP is at or below 50% at the end of combat, heal 12 HP."},
		{Name: "Mercury Hourglass", Desc: "At the start of your turn, deal 3 damage to ALL enemies."},
		{Name: "Molten Egg", Desc: "Whenever you add an Attack into your deck, Upgrade it."},
		{Name: "Mummified Hand", Desc: "Whenever you play a Power card, a random card in your hand costs 0 that turn."},
		{Name: "Ornamental Fan", Desc: "Every time you play 3 Attacks in a single turn, gain 4 Block."},
		{Name: "Pantograph", Desc: "At the start of Boss combats, heal 25 HP."},
		{Name: "Pear", Desc: "Upon pickup, raise your Max HP by 10."},
		{Name: "Question Card", Desc: "Future card rewards have 1 additional card to choose from."},
		{Name: "Shuriken", Desc: "Every time you play 3 Attacks in a single turn, gain 1 Strength."},
		{Name: "Singing Bowl", Desc: "When adding cards into your deck, you may raise your Max HP by 2 instead."},
		{Name: "Strike Dummy", Desc: "Cards containing \"Strike\" deal 3 additional damage."},
		{Name: "Sundial", Desc: "Every 3 times you shuffle your draw pile, gain [E] [E]."},
		{Name: "The Courier", Desc: "The Merchant restocks cards, relics, and potions. All prices are reduced by 20%."},
		{Name: "Toxic Egg", Desc: "Whenever you add a Skill into your deck, Upgrade it."},
		{Name: "White Beast Statue", Desc: "Potions always appear in combat rewards."},
	})
}

func (g *Game) rareCombatRelicPool() []core.Relic {
	return g.withClassRelics(relicPoolRare, []core.Relic{
		{Name: "Bird-Faced Urn", Desc: "Whenever you play a Power, heal 2 HP."},
		{Name: "Calipers", Desc: "At the start of your turn, lose 15 less Block than normal."},
		{Name: "Captain's Wheel", Desc: "At the start of your 3rd turn, gain 18 Block."},
		{Name: "Dead Branch", Desc: "Whenever you Exhaust a card, add a random card to your hand."},
		{Name: "Du-Vu Doll", Desc: "For each Curse in your deck, start each combat with 1 Strength."},
		{Name: "Fossilized Helix", Desc: "Prevent the first time you would lose HP each combat."},
		{Name: "Gambling Chip", Desc: "At the start of each combat, discard any number of cards, then draw that many cards."},
		{Name: "Ginger", Desc: "You can no longer become Weakened."},
		{Name: "Girya", Desc: "You can now gain Strength at Rest Sites (up to 3 times)."},
		{Name: "Ice Cream", Desc: "Energy is now conserved between turns."},
		{Name: "Incense Burner", Desc: "Every 6 turns, gain 1 Intangible."},
		{Name: "Lizard Tail", Desc: "When you would die, heal to 50% of your Max HP instead (works once)."},
		{Name: "Mango", Desc: "Upon pickup, raise your Max HP by 14."},
		{Name: "Old Coin", Desc: "Upon pickup, gain 300 Gold."},
		{Name: "Peace Pipe", Desc: "You can now remove cards from your deck at Rest Sites."},
		{Name: "Pocketwatch", Desc: "Whenever you play 3 or less cards during your turn, draw 3 additional cards at the start of your next turn."},
		{Name: "Prayer Wheel", Desc: "Normal enemies drop an additional card reward."},
		{Name: "Shovel", Desc: "You can now Dig for relics at Rest Sites."},
		{Name: "Stone Calendar", Desc: "At the end of turn 7, deal 52 damage to ALL enemies."},
		{Name: "Thread and Needle", Desc: "Start each combat with 4 Plated Armor."},
		{Name: "Torii", Desc: "Whenever you would receive 5 or less unblocked Attack damage, reduce it to 1."},
		{Name: "Tungsten Rod", Desc: "Whenever you would lose HP, lose 1 less."},
		{Name: "Turnip", Desc: "You can no longer become Frail."},
		{Name: "Unceasing Top", Desc: "Whenever you have no cards in hand during your turn, draw a card."},
		{Name: "Wing Boots", Desc: "You may ignore paths when choosing the next room to travel to 3 times."},
	})
}

// bossRelicPool is the Boss-tier pool: the reward for felling an act boss, and
// what Neow trades for your starter relic. Nearly every one is a large upside
// bought with a real drawback, which is why they are their own tier rather than
// the top of the rare pool.
func (g *Game) bossRelicPool() []core.Relic {
	return g.withClassRelics(relicPoolBoss, []core.Relic{
		{Name: "Astrolabe", Desc: "Upon pickup, Transform 3 cards, then Upgrade them."},
		{Name: "Black Star", Desc: "Elites drop an additional relic when defeated."},
		{Name: "Busted Crown", Desc: "Gain [E] at the start of your turn. Future card rewards have 2 less cards to choose from."},
		{Name: "Calling Bell", Desc: "Upon pickup, obtain a unique Curse and 3 relics."},
		{Name: "Coffee Dripper", Desc: "Gain [E] at the start of your turn. You can no longer Rest at Rest Sites."},
		{Name: "Cursed Key", Desc: "Gain [E] at the start of your turn. Whenever you open a non-Boss chest, obtain a Curse."},
		{Name: "Ectoplasm", Desc: "Gain [E] at the start of your turn. You can no longer gain Gold."},
		{Name: "Empty Cage", Desc: "Upon pickup, remove 2 cards from your deck."},
		{Name: "Fusion Hammer", Desc: "Gain [E] at the start of your turn. You can no longer Smith at Rest Sites."},
		{Name: "Pandora's Box", Desc: "Upon pickup, Transform all Strike and Defend cards."},
		{Name: "Philosopher's Stone", Desc: "Gain [E] at the start of your turn. ALL enemies start combat with 1 Strength."},
		{Name: "Runic Dome", Desc: "Gain [E] at the start of your turn. You can no longer see enemy intents."},
		{Name: "Runic Pyramid", Desc: "At the end of your turn, you no longer discard your hand."},
		{Name: "Sacred Bark", Desc: "Double the effectiveness of potions."},
		{Name: "Slaver's Collar", Desc: "During Boss and Elite combats, gain [E] at the start of your turn."},
		{Name: "Snecko Eye", Desc: "At the start of your turn, draw 2 additional cards. Start each combat Confused."},
		{Name: "Sozu", Desc: "Gain [E] at the start of your turn. You can no longer obtain potions."},
		{Name: "Tiny House", Desc: "Upon pickup, obtain 1 potion. Gain 50 Gold. Raise your Max HP by 5. Obtain 1 card. Upgrade 1 random card."},
		{Name: "Velvet Choker", Desc: "Gain [E] at the start of your turn. You cannot play more than 6 cards per turn."},
	})
}

// classRelics are the relics a class alone is offered, by the pool they belong
// to. A class relic is in its own class's pools and nobody else's, which is the
// Class-Specific column of data/relics.md — ten of them are the Ironclad's, and
// they are listed here rather than among the shared ones so that a pool cannot
// pick one up by accident.
//
// Black Blood is here like the rest: it is the Ironclad's Boss relic. That it is
// offered only while Burning Blood is still held is a condition on the offer,
// not on the class, and lives in relicHeldGates.
var classRelics = map[string]map[string][]core.Relic{
	"Ironclad": {
		relicPoolCommon: {
			{Name: "Red Skull", Desc: "While your HP is at or below 50%, you have 3 additional Strength."},
		},
		relicPoolUncommon: {
			{Name: "Paper Phrog", Desc: "Enemies with Vulnerable take 75% more damage rather than 50%."},
			{Name: "Self-Forming Clay", Desc: "Whenever you lose HP, gain 3 Block next turn."},
		},
		relicPoolRare: {
			{Name: "Champion Belt", Desc: "Whenever you apply Vulnerable, apply 1 Weak."},
			{Name: "Charon's Ashes", Desc: "Whenever you Exhaust a card, deal 3 damage to ALL enemies."},
			{Name: "Magic Flower", Desc: "Healing is 50% more effective during combat."},
		},
		relicPoolBoss: {
			{Name: "Black Blood", Desc: "Replaces Burning Blood. At the end of combat, heal 12 HP."},
			{Name: "Mark of Pain", Desc: "Gain [E] at the start of your turn. At the start of combat, shuffle 2 Wounds into your draw pile."},
			{Name: "Runic Cube", Desc: "Whenever you lose HP, draw 1 card."},
		},
		relicPoolShop: {
			{Name: "Brimstone", Desc: "At the start of your turn, gain 2 Strength and ALL enemies gain 1 Strength."},
		},
	},
}

// withClassRelics adds the running class's own relics to a pool's shared ones.
func (g *Game) withClassRelics(key string, pool []core.Relic) []core.Relic {
	if g == nil || g.player == nil {
		return pool
	}
	return append(pool, classRelics[g.player.Name][key]...)
}

// bossEnergyRelics are the Boss relics whose upside is "Gain [E] at the start of
// your turn" — they permanently raise the energy the player refills to. Slaver's
// Collar is not among them: its energy is conditional on the fight, so it is
// granted per combat instead.
var bossEnergyRelics = map[string]bool{
	"Busted Crown":        true,
	"Coffee Dripper":      true,
	"Cursed Key":          true,
	"Ectoplasm":           true,
	"Fusion Hammer":       true,
	"Mark of Pain":        true,
	"Philosopher's Stone": true,
	"Runic Dome":          true,
	"Sozu":                true,
	"Velvet Choker":       true,
}

// randomBossRelics draws up to n distinct Boss relics the player does not own.
// All n leave the pool, the two the boss chest is offered alongside the one
// taken included: what the Spire showed you it does not show you twice.
func (g *Game) randomBossRelics(n int) []core.Relic {
	picks := make([]core.Relic, 0, n)
	for range n {
		relic, ok := g.drawRelic(relicPoolBoss, nil)
		if !ok {
			break
		}
		picks = append(picks, relic)
	}
	return picks
}

// relicFloorGates is the last floor on which a relic may still be offered, from
// the "Conditions for Spawning" column of data/relics.md. Nearly all of them
// are relics whose payoff needs a run still ahead of it: a Dream Catcher found
// on floor 50 has one Rest left to trigger on, and Prayer Wheel two fights.
// The gates only start to bite in The Beyond, which is the point. A relic
// absent from the map has no gate.
var relicFloorGates = map[string]int{
	// Below floor 49.
	"Ancient Tea Set":   48,
	"Ceramic Fish":      48,
	"Darkstone Periapt": 48,
	"Dream Catcher":     48,
	"Frozen Egg":        48,
	"Girya":             48,
	"Juzu Bracelet":     48,
	"Maw Bank":          48,
	"Meal Ticket":       48,
	"Meat on the Bone":  48,
	"Molten Egg":        48,
	"Old Coin":          48,
	"Omamori":           48,
	"Peace Pipe":        48,
	"Potion Belt":       48,
	"Prayer Wheel":      48,
	"Question Card":     48,
	"Regal Pillow":      48,
	"Shovel":            48,
	"Singing Bowl":      48,
	"Smiling Mask":      48,
	"The Courier":       48,
	"Toxic Egg":         48,
	// Deeper and shallower gates.
	"Preserved Insect": 52,
	"Matryoshka":       40,
	"Wing Boots":       40,
	"Tiny Chest":       35,
}

// relicActGates restricts a relic to a single act. Ectoplasm buys its energy
// with every scrap of gold you would earn afterwards, which is only a trade
// worth offering while the whole run is still ahead.
var relicActGates = map[string]int{"Ectoplasm": 1}

// relicHeldGates are the relics whose offer depends on another relic still
// being held. Black Blood replaces Burning Blood, so once Neow has taken the
// Ironclad's starter there is nothing left for it to replace. bossRelicPool
// applies the same condition, but the run's pools are dealt before Neow's
// trade, so the gate is what holds afterwards.
var relicHeldGates = map[string]string{"Black Blood": "Burning Blood"}

// relicsNeverSoldInShops are the four the merchant does not stock, from the
// "not in a shop" half of relics.md's spawning conditions. Each would be bought
// with the gold it is about to hand back, or would pay for itself at the till it
// was bought from: Maw Bank stops the moment gold is spent in a shop, Smiling
// Mask and The Courier discount the very shop selling them, and the Old Coin's
// 300 Gold would come straight back off the price.
var relicsNeverSoldInShops = map[string]bool{
	"Maw Bank":     true,
	"Old Coin":     true,
	"Smiling Mask": true,
	"The Courier":  true,
}

// relicDeckGates are the relics that need something in the deck to be worth
// offering, from the deck half of relics.md's spawning conditions. A bottle with
// nothing to hold is not a relic.
var relicDeckGates = map[string]func(*Game) bool{
	"Bottled Flame":     func(g *Game) bool { return g.deckHasBottleableCard(core.TypeAttack) },
	"Bottled Lightning": func(g *Game) bool { return g.deckHasBottleableCard(core.TypeSkill) },
	"Bottled Tornado":   func(g *Game) bool { return g.deckHasBottleableCard(core.TypePower) },
}

// campfireRelics are the three that each add an option to the Rest Site menu.
// The spire hands out at most two of them in a run — the third is not offered
// once two are held, which is the "Max 2 campfire relics" half of their
// spawning conditions.
var campfireRelics = map[string]bool{
	"Girya":      true,
	"Peace Pipe": true,
	"Shovel":     true,
}

const maxCampfireRelics = 2

// campfireRelicsHeld counts how many of the Rest Site relics the player owns.
func (g *Game) campfireRelicsHeld() int {
	held := 0
	for name := range campfireRelics {
		if core.HasRelic(g.player.Relics, name) {
			held++
		}
	}
	return held
}

// relicAvailableHere reports whether a relic may still be offered at the run's
// current depth, and to this deck.
func (g *Game) relicAvailableHere(name string) bool {
	if act, ok := relicActGates[name]; ok && g.act != act {
		return false
	}
	if last, ok := relicFloorGates[name]; ok && int(g.floor) > last {
		return false
	}
	if eligible, ok := relicDeckGates[name]; ok && !eligible(g) {
		return false
	}
	if held, ok := relicHeldGates[name]; ok && (g.player == nil || !core.HasRelic(g.player.Relics, held)) {
		return false
	}
	if campfireRelics[name] && g.campfireRelicsHeld() >= maxCampfireRelics {
		return false
	}
	return true
}

// relicOfferable reports whether a relic may be handed to the player right now:
// not already held, and past every gate its spawning conditions set.
func (g *Game) relicOfferable(name string) bool {
	if g.player != nil && core.HasRelic(g.player.Relics, name) {
		return false
	}
	return g.relicAvailableHere(name)
}

// availableRelics filters a pool down to what may be offered here.
func (g *Game) availableRelics(pool []core.Relic) []core.Relic {
	available := make([]core.Relic, 0, len(pool))
	for _, relic := range pool {
		if g.relicOfferable(relic.Name) {
			available = append(available, relic)
		}
	}
	return available
}

// combatRelicTiers are the three pools a relic drop rolls against, indexed the
// way the 50/33/17 rarity roll returns.
var combatRelicTiers = []string{relicPoolCommon, relicPoolUncommon, relicPoolRare}

func (g *Game) randomCombatRelic() (core.Relic, bool) {
	return g.randomCombatRelicWhere(nil)
}

// randomCombatRelicWhere is the combat drop with a condition of the asking
// source laid over it, for the one source that has one — see notACampfireRelic.
func (g *Game) randomCombatRelicWhere(allow func(core.Relic) bool) (core.Relic, bool) {
	rarity := core.WeightedIndex(g.rng, []int{50, 33, 17})
	for _, idx := range []int{rarity, (rarity + 1) % 3, (rarity + 2) % 3} {
		if relic, ok := g.drawRelic(combatRelicTiers[idx], allow); ok {
			return relic, true
		}
	}
	return core.Relic{}, false
}

// notACampfireRelic refuses the three Rest Site relics. It is what Black Star's
// extra drop is drawn through: the cap that allows two of them counts the ones
// held, and two relics rolled for the same elite are rolled before either is
// picked up, so without this a run holding one could come away with three.
func notACampfireRelic(relic core.Relic) bool { return !campfireRelics[relic.Name] }

// chestSpec describes a treasure-room chest size: the relic-rarity weights it
// rolls (common / uncommon / rare) plus its gold pile — a per-size chance to
// contain gold and the amount range it awards. Values follow the Treasure Room
// wiki.
type chestSpec struct {
	name       string
	relicWts   []int
	goldChance int
	goldMin    int
	goldMax    int
}

// chestSpecForRoll maps a d100 roll to a chest size: Small 50%, Medium 33%,
// Large 17%.
func chestSpecForRoll(roll int) chestSpec {
	switch {
	case roll < 50:
		return chestSpec{name: "small", relicWts: []int{75, 25, 0}, goldChance: 50, goldMin: 23, goldMax: 27}
	case roll < 83:
		return chestSpec{name: "medium", relicWts: []int{35, 50, 15}, goldChance: 35, goldMin: 45, goldMax: 55}
	default:
		return chestSpec{name: "large", relicWts: []int{0, 75, 25}, goldChance: 50, goldMin: 68, goldMax: 82}
	}
}

// chestRelic rolls a relic whose rarity is chosen by the given weights, falling
// back to the other rarities (uncommon, rare, common) if the chosen pool is
// exhausted.
func (g *Game) chestRelic(weights []int) (core.Relic, bool) {
	order := []int{core.WeightedIndex(g.rng, weights), 1, 2, 0}
	seen := map[int]bool{}
	for _, idx := range order {
		if seen[idx] {
			continue
		}
		seen[idx] = true
		if relic, ok := g.drawRelic(combatRelicTiers[idx], nil); ok {
			return relic, true
		}
	}
	return core.Relic{}, false
}

func (g *Game) randomFaceRelic() core.Relic {
	faces := []core.Relic{
		{Name: "Cultist Headpiece", Desc: "You feel more talkative."},
		{Name: "Face Of Cleric", Desc: "The face smiles benevolently."},
		{Name: "Gremlin Visage", Desc: "Start each combat with 1 Weak."},
		{Name: "N'Loth's Hungry Face", Desc: "The face looks hungry."},
		{Name: "Ssserpent Head", Desc: "Whenever you enter a ? room, gain 50 Gold."},
	}
	return faces[g.rng.Intn(len(faces))]
}

func (g *Game) availableEvents() []EventDef {
	all := EventsForAct(g.act)
	available := make([]EventDef, 0, len(all))
	for _, event := range all {
		if event.CanShow == nil || event.CanShow(g) {
			available = append(available, event)
		}
	}
	return available
}

func (g *Game) randomEvent() EventDef {
	events := g.availableEvents()
	if len(events) == 0 {
		return EventDef{}
	}
	return events[g.rng.Intn(len(events))]
}

func (g *Game) removeDeckCardAt(idx int) bool {
	if idx < 0 || idx >= len(g.player.Deck) {
		return false
	}
	// The two kinds of card that never leave: the ones that say so, and the one a
	// bottle is holding. The menus filter both out already; this is the rule
	// itself, so no caller can route around it. Transforming is not removing —
	// transformDeckCard splices the deck itself, and a bottled card may be
	// transformed (the bottle empties with it).
	if c := g.player.Deck[idx]; c != nil && (c.Unremovable || c.Bottled) {
		return false
	}
	removed := g.player.Deck[idx]
	g.player.Deck = append(g.player.Deck[:idx], g.player.Deck[idx+1:]...)
	fmt.Printf("  Removed %s from your deck.\n", removed.Name)
	return true
}

func (g *Game) randomTransformTarget(excludeName string) (*core.Card, bool) {
	if g.catalog == nil || g.player == nil || g.player.Pool == nil {
		return nil, false
	}

	pool := make([]core.CardData, 0, len(g.player.Pool.Common)+len(g.player.Pool.Uncommon)+len(g.player.Pool.Rare))
	pool = append(pool, g.player.Pool.Common...)
	pool = append(pool, g.player.Pool.Uncommon...)
	pool = append(pool, g.player.Pool.Rare...)

	candidates := make([]core.CardData, 0, len(pool))
	for _, data := range pool {
		if data.Name != excludeName {
			candidates = append(candidates, data)
		}
	}
	if len(candidates) == 0 {
		return nil, false
	}

	data := candidates[g.rng.Intn(len(candidates))]
	return core.NewCard(data, core.ResolveCardEffect(data.Name)), true
}

func (g *Game) transformDeckCard(idx int) bool {
	if idx < 0 || idx >= len(g.player.Deck) {
		return false
	}
	oldCard := g.player.Deck[idx]
	newCard, ok := g.randomTransformTarget(oldCard.Name)
	if !ok {
		return false
	}
	// Remove the original card and append the transformed card at the end of
	// the deck, rather than replacing it in place.
	g.player.Deck = append(g.player.Deck[:idx], g.player.Deck[idx+1:]...)
	g.player.Deck = append(g.player.Deck, newCard)
	fmt.Printf("  Transformed %s into %s.\n", oldCard.Name, newCard.Name)
	// What comes out of a Transform is a card added to the deck, and the relics
	// that answer that answer this: an egg hatches over it, and the Ceramic Fish
	// pays for it. A Pandora's Box under a Toxic Egg is six upgraded Skills.
	g.cardEnteredDeck(newCard)
	return true
}

// canUpgrade reports whether a card may be picked in an upgrade menu. Statuses
// and curses never can, and an upgraded card is done — except Searing Blow,
// which upgrades any number of times.
func canUpgrade(c *core.Card) bool {
	if c == nil || c.Type == core.TypeStatus || c.Type == core.TypeCurse {
		return false
	}
	return !c.Upgraded || c.Name == "Searing Blow"
}

// upgradeChoiceDesc renders a card's description for an upgrade menu, showing
// what the upgrade changes. Cards whose upgrade only moves numbers carry a
// merged "Deal 8 (10) damage." description from the card data, which reads far
// better than repeating the entire line either side of an arrow; cards that
// rewrite their text have no merged form and fall back to "before  →  after".
// Searing Blow builds its pair live, since its next upgrade depends on how many
// it has already had.
func upgradeChoiceDesc(c *core.Card) string {
	if c.Name == "Searing Blow" {
		return core.SearingBlowDesc(c, true)
	}
	if c.DescUpgrade != "" {
		return c.DescUpgrade
	}
	if c.DescPlus != "" && c.DescPlus != c.Desc {
		return fmt.Sprintf("%s  →  %s", c.Desc, c.DescPlus)
	}
	return c.Desc
}

// upgradeChoiceCost renders the cost cell for an upgrade menu, using the same
// "1 (0)" form as the merged descriptions when the upgrade would change it.
func upgradeChoiceCost(c *core.Card) string {
	cost := c.EffectiveCost()
	if !c.Upgraded && c.CostPlus != c.Cost && c.CostPlus != core.CostX {
		return fmt.Sprintf("[%s (%d)]", formatCost(cost), c.CostPlus)
	}
	return fmt.Sprintf("[%s]", formatCost(cost))
}

// printCardMenu lists cards as numbered menu rows. With upgradePreview set the
// rows show what one upgrade would change (merged "8 (10)" values); otherwise
// they show each card as it stands. The cost column is sized to its widest cell
// so the names line up whether or not any card's cost changes on upgrade.
func printCardMenu(cards []*core.Card, upgradePreview bool) {
	costOf := func(c *core.Card) string { return fmt.Sprintf("[%s]", formatCost(c.EffectiveCost())) }
	descOf := cardMenuDesc
	if upgradePreview {
		costOf, descOf = upgradeChoiceCost, upgradeChoiceDesc
	}

	width := 0
	for _, c := range cards {
		width = max(width, len(costOf(c)))
	}
	// The name column is painted by rarity, so it is laid out against the plain
	// name — see core.PadTo.
	const nameColumn = 20
	for i, c := range cards {
		fmt.Printf("    %2d. %-*s %s %s\n", i+1, width, costOf(c),
			core.PadTo(paintedMenuName(c), cardMenuName(c), nameColumn), descOf(c))
	}
}

// deckCardFilter narrows which of the deck's cards a prompt will list.
type deckCardFilter int

const (
	// anyDeckCard lists everything (duplicating a card, for instance).
	anyDeckCard deckCardFilter = iota
	// upgradeableDeckCards lists only cards that can still be upgraded, and
	// shows each with its upgrade preview.
	upgradeableDeckCards
	// transformableDeckCards hides only the cards that may never leave the deck
	// at all. A bottled card is transformable — the bottle empties with it — but
	// not removable, which is why this is not the same list.
	transformableDeckCards
	// removableDeckCards hides the cards that may never leave the deck, so a
	// removal or transform cannot be pointed at Ascender's Bane, Curse of the
	// Bell or a Necronomicurse.
	removableDeckCards
)

// chooseDeckCard lists the deck and returns the chosen index, or -1.
//
// backOut labels the escape row and enables it; "" offers no way out. The word
// matters: "Skip" declines something free, "Cancel" backs out of a transaction,
// and the rest of the UI keeps that distinction.
func (g *Game) chooseDeckCard(prompt string, backOut string, filter deckCardFilter) int {
	if len(g.player.Deck) == 0 {
		return -1
	}

	eligible := func(c *core.Card) bool {
		switch filter {
		case upgradeableDeckCards:
			return canUpgrade(c)
		case transformableDeckCards:
			return c == nil || !c.Unremovable
		case removableDeckCards:
			// A bottled card cannot be removed: the bottle holds it in the deck.
			return c == nil || (!c.Unremovable && !c.Bottled)
		}
		return true
	}
	return g.chooseDeckCardWhere(prompt, backOut, eligible, filter == upgradeableDeckCards)
}

// chooseDeckCardWhere is chooseDeckCard over an arbitrary rule, for the prompts
// whose eligibility is not one of the standing filters — the three bottles,
// which each want a non-basic card of one type. showUpgrades previews what an
// upgrade would do to each listed card.
func (g *Game) chooseDeckCardWhere(prompt string, backOut string, eligible func(*core.Card) bool, showUpgrades bool) int {
	if len(g.player.Deck) == 0 {
		return -1
	}

	options := make([]int, 0, len(g.player.Deck))
	listed := make([]*core.Card, 0, len(g.player.Deck))
	for i, c := range g.player.Deck {
		if !eligible(c) {
			continue
		}
		options = append(options, i)
		listed = append(listed, c)
	}

	fmt.Println(prompt)
	printCardMenu(listed, showUpgrades)

	if len(options) == 0 {
		return -1
	}

	limit := len(options)
	read := g.Read
	if backOut != "" {
		limit++
		fmt.Printf("    %2d. %s\n", limit, backOut)
		// Esc is that row. A prompt with no row has no Esc either: the choice is
		// the price of whatever opened it.
		read = g.ReadCancellable
	}

	choice := int(read(uint8(limit))) - 1
	if backOut != "" && (choice == len(options) || choice < 0) {
		return -1
	}
	return options[choice]
}

// eventChoiceText is the line a choice offers itself with: its own Description
// when it has one, otherwise whatever its actions describe themselves as — a
// fight or a card draft would read as "Nothing happens." without that fallback.
// cardGrantingAction is an event action that puts named cards into the deck.
// The menu asks it what they are, so each action answers with the same data it
// would build the card from.
type cardGrantingAction interface {
	grantedCards(g *Game) []core.CardData
}

// grantedCardLines describes the cards a choice would add, one line per distinct
// card. The choice text names them and stops there — "Become Cursed: Pain",
// "Obtain 5 Apparitions" — which is no basis for a decision when the whole of a
// curse is its text. Choices that add no cards add no lines.
func (g *Game) grantedCardLines(choice EventChoice) []string {
	var lines []string
	seen := map[string]bool{}
	for _, action := range choice.Actions {
		granter, ok := action.(cardGrantingAction)
		if !ok {
			continue
		}
		for _, data := range granter.grantedCards(g) {
			if data.Name == "" || data.Desc == "" || seen[data.Name] {
				continue
			}
			seen[data.Name] = true
			lines = append(lines, cardNameAndDesc(data))
		}
	}
	return lines
}

func eventChoiceText(choice EventChoice) string {
	if choice.Description != "" {
		return choice.Description
	}
	if text := choice.String(); text != "" {
		return text
	}
	return "Nothing happens."
}

func (g *Game) runEvent() {
	event := g.randomEvent()
	if len(event.Choices) == 0 {
		fmt.Println("  You encounter a mysterious shrine. (Events not yet implemented)")
		return
	}

	choices := event.Choices
	if event.Name == "We Meet Again" {
		filtered := make([]EventChoice, 0, len(event.Choices))
		for _, choice := range event.Choices {
			switch choice.Label {
			case "Give Potion":
				if len(g.CurrentPotions()) > 0 {
					filtered = append(filtered, choice)
				}
			case "Give Gold":
				if g.player.Gold >= 50 {
					filtered = append(filtered, choice)
				}
			case "Give Card":
				// Offered only when there is something to offer, on the same rule
				// the prompt lists by — see meetingCardOffer.
				if slices.ContainsFunc(g.player.Deck, meetingCardOffer) {
					filtered = append(filtered, choice)
				}
			default:
				filtered = append(filtered, choice)
			}
		}
		choices = filtered
	}

	// Choices that carry their own prerequisite are only offered when it holds.
	available := make([]EventChoice, 0, len(choices))
	for _, choice := range choices {
		if choice.Prereq == nil || choice.Prereq(g) {
			available = append(available, choice)
		}
	}
	choices = available

	if len(choices) == 0 {
		fmt.Println("  Nothing here seems available right now.")
		return
	}

	fmt.Printf("  Event: %s\n", event.Name)
	// Potions are already shown by the room-entry status line (enterRoom); don't
	// print them again here.
	for i, choice := range choices {
		fmt.Printf("    %d. %s — %s\n", i+1, choice.Label, eventChoiceText(choice))
		for _, line := range g.grantedCardLines(choice) {
			fmt.Printf("       %s\n", line)
		}
	}

	choiceIdx := int(g.Read(uint8(len(choices)))) - 1
	choice := choices[choiceIdx]
	fmt.Printf("  Chose: %s — %s\n", choice.Label, eventChoiceText(choice))
	for _, action := range choice.Actions {
		if action != nil {
			action.Apply(g)
		}
	}
}

// the floor you meet boss

type Game struct {
	// you have climbed to which floor
	floor uint8
	// you can choose from 4 roles
	player *core.Role
	foes   []*en.Enemy
	// whether successfully meet the first boss (start event depends on it)
	successd bool
	// seeded rng shared across all game systems (card rewards, enemies, events, etc.)
	rng *core.Rng
	// loaded card catalog used by rewards, shops, and other generators
	catalog *cards.Catalog

	// per-turn / per-combat relic bookkeeping
	queuedInputs         []uint
	queuedKeys           []byte // scripted raw keys drained by ReadKey (tests)
	strangeSpoonOverride *bool

	// deckSort is the order the deck overlay lists the deck in, kept across
	// openings so the player's answer to "sorted how?" holds for the sitting. It
	// is a view preference rather than run state, so it is not saved.
	deckSort deckSort

	// combat bookkeeping
	inCombat             bool
	inBossCombat         bool // this fight is the act boss (Slaver's Collar)
	xCostEnergy          int  // X of the card resolving now (see XCostEnergy)
	currentEnemyAttacker *en.Enemy
	attackCards          []core.CardData
	skipCombatLoop       bool
	testNoInput          bool

	// act map state
	// openedAct is the act whose map has been generated and shown but not yet
	// walked. It exists so Act 1 can be laid out before Neow's offer and not laid
	// out a second time after it; it is derived state and is not saved.
	openedAct    int
	act          int       // 1 = the Exordium, 2 = the City
	keys         spireKeys // the three that open the door past the Beyond
	actCompleted bool      // the current act's boss has fallen; runRun may move on
	actMap       *actmap.ActMap
	mapVisited   map[[2]int]bool
	mapNextFloor int
	mapNextCols  []int
	eventRamp    *actmap.EventRampState

	// combat reward / relic state
	lastCombatWasElite  bool
	neowsLamentCharges  int
	combatCount         int
	questionRoomCount   int
	potionDropChance    int
	lastNormalEncounter string
	// commonCardsSinceRare is the run's card rarity offset, held as the count it
	// is derived from — see cardRarityOffset.
	commonCardsSinceRare int
	// relicPools is what the run has left to give, per pool, in the order it
	// will give it — dealt once by initRelicPools and drawn down from the front.
	relicPools map[string][]core.Relic
	// relicColors indexes every relic the run could be offered by its tier's
	// colour. Derived from the pools, so it is rebuilt rather than saved.
	relicColors       map[string]core.Color
	pendingCombatGold int
	// escapedCombat is set by a Smoke Bomb: the fight ends at the end of the
	// player's turn, with the enemies still standing and no rewards to claim.
	escapedCombat bool
	// suppressEliteRelicDrop withholds the relic an elite fight would drop,
	// because the event that started the fight is paying that relic out of its
	// own table (the Dead Adventurer's corpse holds exactly one). Everything else
	// the fight is worth — gold, the card reward, the potion roll — is untouched.
	// It lives only for the length of that fight, so it is not saved: a run
	// resumed mid-event re-enters the event and reaches the fight the same way.
	suppressEliteRelicDrop bool
	// forcedTurnEnd is set by an effect that ends the player's turn from inside a
	// card play (Time Warp); the turn loop honours it once the card resolves.
	forcedTurnEnd bool
	// skipToBoss is set by the Secret Portal: the act loop stops walking the map
	// and goes straight to the boss after the room that set it.
	skipToBoss bool

	// The run clock. sessionStart is when the current sitting began;
	// carriedSeconds is what the sittings before it added up to, restored from
	// the save. Only the Secret Portal reads it — the portal opens for a run
	// that has been going a while, and nothing else in the Spire cares what time
	// it is. A zero sessionStart (a Game assembled directly, as tests do) simply
	// contributes nothing, so the clock never starts on its own.
	sessionStart   time.Time
	carriedSeconds int

	// resume state, populated by LoadGame when continuing a saved run.
	resuming      bool
	resumePhase   string
	resumeCurrent *nodeRef

	// currentRoomNode is the map node currently being played; rewardCheckpointNode
	// is that node when the current combat's rewards should be checkpointed (set
	// for monster/elite rooms, nil for event combats and the boss). resumeRewards
	// is set when a loaded run must re-open a combat's reward screen without
	// re-fighting.
	currentRoomNode      *actmap.MapNode
	rewardCheckpointNode *actmap.MapNode
	resumeRewards        bool
	// rewardsCheckpointActive is set for the current room once a reward-phase
	// checkpoint has been written, so the following map-choice does not overwrite
	// it with a phaseChoose checkpoint — a quick restart at the map still returns
	// to the reward screen rather than locking in the claimed reward.
	rewardsCheckpointActive bool
	// roomCheckpointActive is the event analogue: set for an event room so the
	// following map-choice keeps the pre-room (phaseRoom) checkpoint instead of
	// overwriting it with phaseChoose. A quick restart at the map then re-enters
	// the event and replays its choices rather than locking in the outcome.
	roomCheckpointActive bool
}

func (g *Game) SetDrawPile(cards []*core.Card) {
	g.player.DrawPile = cards
}

func (g *Game) GainGold(amount int) {
	if amount <= 0 || g == nil || g.player == nil {
		return
	}
	if core.HasRelic(g.player.Relics, "Ectoplasm") {
		fmt.Printf("  Ectoplasm consumes the %d gold.\n", amount)
		return
	}
	g.player.Gold += amount
	if core.HasRelic(g.player.Relics, "Bloody Idol") {
		if healed := g.restoreHP(5); healed > 0 {
			fmt.Printf("  Bloody Idol heals %d HP. (%d/%d)\n", healed, g.player.HP, g.player.MAX_HP)
		}
	}
	fmt.Printf("  Gained %d gold. (Gold: %d)\n", amount, g.player.Gold)
}

// addCardToDeck is every card the run puts into the deck — a reward taken, a
// card bought, a curse inflicted. announce is the line that says where it came
// from ("  Added Bash to your deck.", "  Dolly's Mirror duplicates Bash."), and
// it is printed as the card lands: after Omamori has had its chance to refuse
// the card, so nothing is announced that never arrived, and before the relics
// that answer a card arriving get their say, so a Ceramic Fish's gold reads
// underneath the card that earned it rather than above it. An egg hatching
// announces itself on the line below, which is the order those happen in.
//
// Pass "" for the callers that speak for themselves: a matched pair, five
// Apparitions summarised in one line.
//
// It reports whether the card landed, which is the answer core's GameState
// signature cannot carry — Omamori is the only thing that turns one away.
func (g *Game) addCardToDeck(card *core.Card, announce string) bool {
	if g == nil || g.player == nil || card == nil {
		return false
	}
	if g.omamoriNegates(card) {
		return false
	}
	g.player.Deck = append(g.player.Deck, card)
	if announce != "" {
		fmt.Println(announce)
	}
	g.cardEnteredDeck(card)
	return true
}

// cardEnteredDeck is what happens to a card once it is in the deck, whichever
// door it came through: the egg that hatches over it, and the relics that pay
// out for it. A card reward, an event's gift and a Transform are all the same
// event to those relics — "whenever you add a card to your deck" does not ask
// where the card came from.
//
// It reads the card off the end of the deck, so it is called with the card
// already appended.
func (g *Game) cardEnteredDeck(card *core.Card) {
	g.hatchEggRelic(len(g.player.Deck) - 1)
	g.payForObtainedCard(card)
}

func (g *Game) resetPlayerPostCombatState() {
	if g == nil || g.player == nil {
		return
	}

	for _, c := range g.player.Deck {
		if c != nil {
			c.ClearCombatUpgrade()
		}
	}

	g.player.Block = 0
	g.player.Powers = nil // no powers persist between combats
	g.player.Strength = 0
	g.player.Dexterity = 0
	g.player.Focus = 0
	g.player.CannotDrawThisTurn = false
	g.player.HPDamageTakenThisCombat = 0
	g.player.ArmamentsAllThisCombat = false
	g.player.Barricade = false
	g.player.Corruption = false
	g.player.Powers = nil
	g.player.NoBlockFromCardsTurns = 0
	g.player.OnCardExhausted = nil
	g.player.OnCardDrawn = nil
	g.player.OnGainBlock = nil
	g.player.OnLoseHP = nil
	g.player.OnAttackSequenceLoseHP = nil
	g.player.OnAttacked = nil
	g.player.SurviveLethal = nil
	g.player.PlayedAttackThisTurn = false
	g.player.PlayedSkillThisTurn = false
	g.player.PlayedPowerThisTurn = false
	g.player.DuplicationCharges = 0
	g.player.Energy = 0
}

func (g *Game) select_role() {
	chars := allCharacters()

	fmt.Print("Select a role:\n ")
	for _, c := range chars {
		label := c.Name
		if !c.Implemented {
			label += " (coming soon)"
		}
		fmt.Printf(" %d. %s ", c.ID, label)
	}
	fmt.Println()

	roleID := g.Read(uint8(len(chars)))
	pick := chars[roleID-1]
	if !pick.Implemented {
		fmt.Printf("%s is not yet playable — starting as Ironclad.\n", pick.Name)
		pick = ironcladCharacter
	}
	g.player = pick.build(g.catalog)
	fmt.Printf("You selected %v\n", g.player)
}

// https://slay-the-spire.fandom.com/wiki/Neow
func (g *Game) start_event() {
	fmt.Println("Select a start option:")
	var startEvent []Event
	if !g.successd {
		startEvent = append(startEvent, Event{Actions: []EventAction{AddMaxHP{percent: 10}}})
		startEvent = append(startEvent, Event{Actions: []EventAction{NeowsBlessing{}}})
		startEvent = append(startEvent, Event{Actions: []EventAction{BossRelicSwap{}}})
	}
	for i, event := range startEvent {
		fmt.Printf("  %d. %v\n", i+1, event)
	}
	option := g.Read(uint8(len(startEvent))) - 1
	startEvent[option].Apply(g)
}

// ─── Act navigation ───────────────────────────────────────────────────────────

// runElapsed is how long this run has been played, across every sitting.
func (g *Game) runElapsed() time.Duration {
	elapsed := time.Duration(g.carriedSeconds) * time.Second
	if !g.sessionStart.IsZero() {
		elapsed += time.Since(g.sessionStart)
	}
	return elapsed
}

// runRun plays the whole run: act after act, each one generated, walked room by
// room and finished at its boss. A resumed run picks up mid-act instead, then
// carries on into the acts that follow.
func (g *Game) runRun() {
	if g.resuming {
		g.resumeAct()
	} else {
		g.player.Gold = 99 // starting gold
		if core.HasRelic(g.player.Relics, "Neow's Lament") && g.neowsLamentCharges == 0 {
			g.neowsLamentCharges = 3
		}
		g.act = 1
		g.beginAct()
	}

	// Each act sets actCompleted when its boss falls; anything else (death,
	// quitting at a prompt) ends the run here.
	for g.actCompleted && g.player.HP > 0 && g.act < actmap.FinalAct {
		// The Beyond does not open into the Ending on its own: what follows its
		// boss is a door, and a run without the three keys stops at it.
		if actmap.BossEndsTheClimb(g.act) && !g.runSpireGate() {
			return
		}
		g.act++
		g.healBetweenActs()
		g.beginAct()
	}
	if g.actCompleted && g.player.HP > 0 && g.act >= actmap.FinalAct {
		fmt.Println("\nThe Heart is still. The Spire is yours — the climb is over.")
	}
}

// actFloor is the 1-indexed row within the current act, recovered from the
// run's continuous floor number. Event prerequisites are stated per act, so
// they gate on this rather than on g.floor.
func (g *Game) actFloor() uint8 {
	within := int(g.floor) - actmap.FirstFloor(g.act) + 1
	if within < 1 {
		return 1
	}
	return uint8(within)
}

// healBetweenActs restores every point of missing HP as the run climbs into the
// next act — the reward for putting down a boss. Ascension 5 and above cut this
// to 75% of the missing HP; this game has no Ascension, so it is always full.
func (g *Game) healBetweenActs() {
	missing := int(g.player.MAX_HP) - int(g.player.HP)
	if missing <= 0 {
		return
	}
	fmt.Printf("\n  The climb behind you, your wounds close over.\n")
	g.Heal(missing)
}

// openAct generates the current act's map, installs it, and shows it with its
// starting rooms marked. It stops there: nothing is walked and nothing is
// committed, so an act can be laid out and looked at before the run does
// anything about it. That is what lets Act 1 be on the table while Neow's offer
// is being weighed — see openRun.
func (g *Game) openAct() {
	fmt.Printf("\n═══ Act %d: %s ═══\n", g.act, actmap.ActName(g.act))
	m := actmap.GenerateAct(g.rng, g.act)
	// An elite burns only while there is a key to guard. Once the Emerald is
	// taken, the acts still to come lay out their elites like any other — the map
	// is generated either way, so a seed's layout does not depend on what the run
	// happens to be carrying.
	if g.keys.Emerald {
		m.ClearBurningElite()
	}
	g.startActState(m)

	// Show initial map with starting columns highlighted as {X}.
	g.mapNextFloor = 0
	g.mapNextCols = g.actMap.StartingCols()
	g.openedAct = g.act
	g.printMapView()
}

// beginAct walks the current act from its first room, laying the act out first
// if nothing has yet — which is every act but the first, the first having been
// laid out before Neow was asked anything.
func (g *Game) beginAct() {
	if g.openedAct != g.act {
		g.openAct()
	}

	g.autosave(phaseChoose, nil)
	current := g.chooseNextRoom(0, g.mapNextCols)
	if g.player.HP <= 0 {
		return
	}

	g.runActLoop(current)
}

// openRun opens the run: the first act is laid out and shown, and only then is
// Neow's offer put on the table.
//
// The order is the point. A blessing is worth what the act ahead makes it worth
// — 10% more Max HP reads differently on a map with two elites in the way than
// on one with three rest sites — and asking for the choice before showing the
// path made the player guess at something the game already knew.
//
// Nothing is committed by the time the offer is made: the act's autosave is
// written by beginAct, after Neow has been answered, so the run's first
// checkpoint still holds what the blessing did.
func (g *Game) openRun() {
	g.act = 1
	g.openAct()
	g.start_event()
}

// startActState installs a freshly generated map and resets everything that is
// scoped to one act: the visited rooms, the ? room ramp, and the encounter
// bookkeeping that decides which pool a fight is drawn from.
func (g *Game) startActState(m *actmap.ActMap) {
	g.actMap = m
	g.mapVisited = make(map[[2]int]bool)
	g.eventRamp = actmap.NewEventRampState()
	g.combatCount = 0
	g.lastNormalEncounter = ""
	g.skipToBoss = false
	g.actCompleted = false
	// The potion faucet opens again with the act, at the same 40% every act
	// opens at: a run that went dry in the Exordium does not carry the drought
	// into the City, and one that was drowning in potions does not carry that
	// either. A resumed run does not come through here, so it keeps the chance
	// its act had already walked to.
	g.potionDropChance = potionDropChanceStart
}

// resumeAct continues a run loaded from the autosave slot, dispatching on the
// phase captured when the run was suspended.
func (g *Game) resumeAct() {
	fmt.Printf("\n═══ Act %d: %s (resumed) ═══\n", g.act, actmap.ActName(g.act))
	switch g.resumePhase {
	case phaseBoss:
		g.printMapView()
		g.runBoss()
		if g.player.HP <= 0 {
			fmt.Println("\nYou have been defeated.")
			return
		}
		g.runBossChestRoom()
		g.finishAct()
	case phaseBossRewards:
		// The boss is already down; its rewards are rolled again from the
		// restored RNG position, so the same ones come back.
		g.inBossCombat = true
		g.presentCombatRewards()
		g.inBossCombat = false
		g.runBossChestRoom()
		g.finishAct()
	case phaseBossChest:
		g.runBossChestRoom()
		g.finishAct()
	case phaseRoom:
		if g.resumeCurrent == nil {
			return
		}
		current := g.actMap.NodeAt(g.resumeCurrent.Floor, g.resumeCurrent.Col)
		if current == nil {
			return
		}
		g.runActLoop(current)
	case phaseRewards:
		if g.resumeCurrent == nil {
			return
		}
		current := g.actMap.NodeAt(g.resumeCurrent.Floor, g.resumeCurrent.Col)
		if current == nil {
			return
		}
		g.resumeRewards = true
		g.runActLoop(current)
	default: // phaseChoose
		g.printMapView()
		current := g.chooseNextRoom(g.mapNextFloor, g.mapNextCols)
		if g.player.HP <= 0 {
			return
		}
		g.runActLoop(current)
	}
}

// finishAct marks the act beaten, which is what lets runRun move on to the next.
func (g *Game) finishAct() {
	g.actCompleted = true
	fmt.Printf("\nAct %d complete!\n", g.act)
}

// runActLoop walks room-by-room starting from current, autosaving at every
// decision boundary, until the player dies or reaches the boss.
func (g *Game) runActLoop(current *actmap.MapNode) {
	for {
		g.floor = uint8(actmap.FirstFloor(g.act) + current.Floor)
		g.currentRoomNode = current
		g.rewardsCheckpointActive = false
		g.roomCheckpointActive = false

		// Mark current room as visited; pre-compute exits for mid-combat map view.
		g.mapVisited[[2]int{current.Floor, current.Col}] = true
		nextCols := append([]int(nil), current.Next...)
		sort.Ints(nextCols)
		g.mapNextFloor = current.Floor + 1
		g.mapNextCols = nextCols

		if g.resumeRewards {
			// Resumed straight into a won combat's reward screen: re-open the
			// rewards (regenerated deterministically) without re-fighting, then
			// fall through to the next-room choice.
			g.resumeRewards = false
			g.rewardCheckpointNode = current
			g.printMapView()
			fmt.Printf("  ── Floor %d: %s (rewards) ──\n", g.floor, current.Type)
			g.presentCombatRewards()
		} else {
			// Autosave the committed room before entering it. On resume the room
			// is re-entered from this exact pre-room state; mid-combat progress is
			// not preserved (a restart re-fights the room from the start).
			g.autosave(phaseRoom, current)

			g.printMapView()
			fmt.Printf("  ── Floor %d: %s ──\n", g.floor, current.Type)
			if core.HasRelic(g.player.Relics, "Maw Bank") {
				fmt.Println("  Maw Bank grants 12 Gold.")
				g.GainGold(12)
			}
			g.enterRoom(current)
		}

		if g.player.HP <= 0 {
			fmt.Println("\nYou have been defeated.")
			return
		}

		// After the last playable floor, the boss awaits — but it is never entered
		// automatically. The prompt sits *before* the phaseBoss checkpoint, so the
		// room just played (the pre-boss rest site) is still the restore point: a
		// quick restart here goes back to it instead of into the boss fight.
		if g.skipToBoss || current.Floor+1 >= g.actMap.Floors {
			g.skipToBoss = false
			g.printMapView()
			g.chooseBossRoom()
			g.autosave(phaseBoss, nil)
			g.runBoss()
			if g.player.HP <= 0 {
				fmt.Println("\nYou have been defeated.")
				return
			}
			g.runBossChestRoom()
			g.finishAct()
			return
		}

		// Show updated map then let the player explicitly choose next room.
		g.printMapView()
		g.checkpointMapChoice()
		current = g.chooseNextRoom(current.Floor+1, nextCols)
		if g.player.HP <= 0 {
			return
		}
	}
}

// checkpointMapChoice writes the pre-choice (phaseChoose) autosave before the
// player picks the next room — unless the room just played already holds a
// restore checkpoint that should survive the choice: a combat's reward-phase
// checkpoint (rewardsCheckpointActive) or an event's pre-room checkpoint
// (roomCheckpointActive). Keeping those lets a quick restart at the map re-open
// the rewards / replay the event instead of locking in the outcome.
func (g *Game) checkpointMapChoice() {
	if g.rewardsCheckpointActive || g.roomCheckpointActive {
		return
	}
	g.autosave(phaseChoose, nil)
}

// chooseNextRoom shows the player the available nodes at `floor` limited to
// `cols` and returns the chosen one. Always prompts — never auto-selects.
//
// Wing Boots adds a row of its own when the floor holds a room the paths do not
// reach: taking it opens the whole floor and spends one of the boots' three
// flights. Backing out of that list spends nothing, so looking is free.
func (g *Game) chooseNextRoom(floor int, cols []int) *actmap.MapNode {
	var options []*actmap.MapNode
	for _, col := range cols {
		if n := g.actMap.NodeAt(floor, col); n != nil {
			options = append(options, n)
		}
	}

	for {
		fmt.Printf("\n  Choose your path to Floor %d:\n", floor+1)
		for i, n := range options {
			fmt.Printf("    %d. %s\n", i+1, n.Type)
		}

		fly := 0
		if left, _, ok := g.player.RelicCounter("Wing Boots"); ok && left > 0 && len(g.nodesOnFloor(floor)) > len(options) {
			fly = len(options) + 1
			fmt.Printf("    %d. Fly   — Wing Boots ignores the paths (%d left)\n", fly, left)
		}

		rows := len(options)
		if fly > 0 {
			rows = fly
		}
		choice := int(g.Read(uint8(rows)))
		if fly > 0 && choice == fly {
			flight := g.chooseFlightRoom(floor)
			if flight == nil {
				continue // backed out — the paths are still there to choose from
			}
			g.player.SpendRelicCharge("Wing Boots")
			left, _, _ := g.player.RelicCounter("Wing Boots")
			fmt.Printf("  The Wing Boots carry you off the path. (%d left)\n", left)
			return flight
		}
		return options[choice-1]
	}
}

// chooseFlightRoom is the list Wing Boots opens: every room on the floor,
// whether a path leads to it or not. A nil return is a back-out.
func (g *Game) chooseFlightRoom(floor int) *actmap.MapNode {
	options := g.nodesOnFloor(floor)
	fmt.Printf("\n  Wing Boots — fly to any room on Floor %d:\n", floor+1)
	for i, n := range options {
		fmt.Printf("    %d. %s\n", i+1, n.Type)
	}
	fmt.Printf("    %d. Back\n", len(options)+1)

	choice := int(g.Read(uint8(len(options) + 1)))
	if choice < 1 || choice > len(options) {
		return nil
	}
	return options[choice-1]
}

// nodesOnFloor is every room on a map floor, in column order.
func (g *Game) nodesOnFloor(floor int) []*actmap.MapNode {
	nodes := make([]*actmap.MapNode, 0, g.actMap.Cols)
	for col := range g.actMap.Cols {
		if n := g.actMap.NodeAt(floor, col); n != nil {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// chooseBossRoom is the boss room's counterpart to chooseNextRoom: a single
// option the player must confirm. It exists so the step into the boss is a
// deliberate one — it is the last point where a quick restart still rewinds to
// the rest site below, and the last chance to drink an out-of-combat potion.
func (g *Game) chooseBossRoom() {
	fmt.Println("\n  Choose your path to the Boss:")
	if g.actMap != nil && g.actMap.Boss != "" {
		fmt.Printf("    1. %s — %s\n", actmap.RoomBoss, g.actMap.Boss)
	} else {
		fmt.Printf("    1. %s\n", actmap.RoomBoss)
	}
	g.Read(1)
}

// enterRoom dispatches to the correct handler for the node's room type.
// Unknown (Event) rooms are resolved first, then the resolved type is run.
func (g *Game) enterRoom(node *actmap.MapNode) {
	roomType := node.Type
	if roomType == actmap.RoomEvent {
		g.questionRoomCount++
		if core.HasRelic(g.player.Relics, "Tiny Chest") && g.questionRoomCount%4 == 0 {
			fmt.Println("  Tiny Chest transforms this ? room into a Treasure room.")
			roomType = actmap.RoomTreasure
		} else {
			if core.HasRelic(g.player.Relics, "Ssserpent Head") {
				fmt.Println("  Ssserpent Head grants 50 Gold.")
				g.GainGold(50)
			}
			if g.eventRamp != nil {
				resolved := g.eventRamp.Resolve(g.rng)
				if core.HasRelic(g.player.Relics, "Juzu Bracelet") && resolved == actmap.RoomMonster {
					fmt.Println("  Juzu Bracelet wards off a normal enemy from the ? room.")
					resolved = actmap.RoomEvent
				}
				fmt.Printf("  The unknown room reveals: %s!\n", resolved)
				roomType = resolved
			}
		}
	}

	switch roomType {
	case actmap.RoomMonster:
		g.runMonsterRoom(false)
	case actmap.RoomElite:
		g.runMonsterRoom(true)
	case actmap.RoomRest:
		if core.HasRelic(g.player.Relics, "Ancient Tea Set") {
			g.player.CombatStartEnergy += 2
			fmt.Printf("  Ancient Tea Set readies 2 extra Energy for your next combat. (%d queued)\n", g.player.CombatStartEnergy)
		}
		if core.HasRelic(g.player.Relics, "Eternal Feather") {
			if healed := g.restoreHP((len(g.player.Deck) / 5) * 3); healed > 0 {
				fmt.Printf("  Eternal Feather heals %d HP. (%d/%d)\n", healed, g.player.HP, g.player.MAX_HP)
			}
		}
		fmt.Printf("\n  %v\n", g.player)
		g.runRestSite()
	case actmap.RoomShop:
		if core.HasRelic(g.player.Relics, "Meal Ticket") {
			if healed := g.restoreHP(15); healed > 0 {
				fmt.Printf("  Meal Ticket heals %d HP. (%d/%d)\n", healed, g.player.HP, g.player.MAX_HP)
			}
		}
		// runShop prints the HP/gold status line itself, refreshed per purchase.
		g.runShop()
	case actmap.RoomTreasure:
		fmt.Printf("\n  %v\n", g.player)
		g.runTreasure()
	case actmap.RoomEvent:
		// Keep the pre-room (phaseRoom) checkpoint active through the following
		// map choice so a quick restart replays the event's choices instead of
		// locking in the outcome.
		g.roomCheckpointActive = true
		fmt.Printf("\n  %v │ Gold %d\n", g.player, g.player.Gold)
		fmt.Printf("  Potions: %s\n", g.PotionSummary())
		g.runEvent()
	}
}

// ─── Room handlers ────────────────────────────────────────────────────────────

// shouldUseFirstThreeEncounterPool reports whether this fight comes from the
// act's opening pool — the first three encounters in the Exordium, the first two
// in the City and the Beyond (act1.md / act2.md / act3.md).
func (g *Game) shouldUseFirstThreeEncounterPool(elite bool) bool {
	opening := 3
	if g.act >= 2 {
		opening = 2
	}
	return !elite && g.combatCount < opening
}

func (g *Game) encounterSignature(foes []*en.Enemy) string {
	if len(foes) == 0 {
		return ""
	}
	names := make([]string, 0, len(foes))
	for _, foe := range foes {
		if foe == nil {
			continue
		}
		names = append(names, foe.Name)
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

func (g *Game) runMonsterRoom(elite bool) {
	g.lastCombatWasElite = elite
	// Combat won in a map room gets a reward-phase checkpoint, so a quick restart
	// re-opens rewards instead of re-fighting.
	g.rewardCheckpointNode = g.currentRoomNode
	if elite {
		fmt.Println("\n  ⚠  An elite enemy blocks your path!")
		g.foes = g.spawnEliteEncounter()
		g.applyBurningEliteBuff()
		g.applyPreservedInsect()
	} else if g.shouldUseFirstThreeEncounterPool(elite) {
		g.foes = g.spawnFirstThreeEncounter()
		g.lastNormalEncounter = g.encounterSignature(g.foes)
	} else {
		g.foes = g.spawnRemainingEncounter()
		signature := g.encounterSignature(g.foes)
		for attempts := 0; attempts < 8 && signature != "" && signature == g.lastNormalEncounter; attempts++ {
			g.foes = g.spawnRemainingEncounter()
			signature = g.encounterSignature(g.foes)
		}
		g.lastNormalEncounter = signature
	}
	g.combatCount++

	if g.neowsLamentCharges > 0 {
		for _, foe := range g.foes {
			foe.HP = 1
			if foe.MAX_HP > 0 {
				foe.MAX_HP = max(foe.MAX_HP, 1)
			}
		}
		fmt.Printf("  Neow's Lament weakens your foes. (%d combat%s remaining)\n",
			g.neowsLamentCharges, map[bool]string{true: "", false: "s"}[g.neowsLamentCharges == 1])
		g.neowsLamentCharges--
		if g.neowsLamentCharges == 0 {
			g.player.Relics = core.RemoveRelic(g.player.Relics, "Neow's Lament")
			fmt.Println("  Neow's Lament fades.")
		}
	}

	if len(g.foes) > 1 {
		for _, foe := range g.foes {
			foe.Allies = &g.foes
		}
	}

	g.initCombat()
	if g.skipCombatLoop {
		// No runCombat to lower it on the way out.
		g.inCombat = false
		return
	}
	g.runCombat()
}

// applyPreservedInsect takes a quarter off the HP of every foe in an elite
// fight. It reads the relic at the point the elites are spawned, so it covers
// the elites an event spawns as well as the ones a map room does — the relic
// says "Elite combats", and an event's elite is one.
func (g *Game) applyPreservedInsect() {
	if !core.HasRelic(g.player.Relics, "Preserved Insect") {
		return
	}
	for _, foe := range g.foes {
		if foe == nil || foe.MAX_HP == 0 {
			continue
		}
		reduced := foe.MAX_HP * 75 / 100
		if reduced == 0 {
			reduced = 1
		}
		foe.MAX_HP = reduced
		if foe.HP > foe.MAX_HP {
			foe.HP = foe.MAX_HP
		}
	}
	fmt.Println("  Preserved Insect weakens the elite foes.")
}

// runEventCombatNoRelic fights an event's elite and withholds the relic that
// elite would drop, because the event pays the relic out of its own table:
// "any rewards obtained before fighting an Elite are removed from that Elite's
// normal drops". The fight is worth everything else it would normally be worth —
// 25–35 gold, a card reward, a potion roll.
//
// Black Star needs no special case to be the documented exception here. All it
// does is add to an elite's relic drop, and this fight has none to add to.
func (g *Game) runEventCombatNoRelic(foes []*en.Enemy) {
	g.suppressEliteRelicDrop = true
	defer func() { g.suppressEliteRelicDrop = false }()
	g.runEventCombat(foes, true)
}

// runEventCombat starts a combat spawned by an event (Mushrooms, Dead
// Adventurer), then returns control to the map. runCombat grants rewards on
// victory. elite selects elite reward scaling.
func (g *Game) runEventCombat(foes []*en.Enemy, elite bool) {
	if len(foes) == 0 {
		return
	}
	g.lastCombatWasElite = elite
	// Event combats are nested inside an event that may continue after the fight,
	// so their rewards are not separately checkpointed: a restart re-enters the
	// whole event (re-fights) rather than skipping to rewards.
	g.rewardCheckpointNode = nil
	g.foes = foes
	if len(g.foes) > 1 {
		for _, foe := range g.foes {
			foe.Allies = &g.foes
		}
	}
	if elite {
		g.applyPreservedInsect()
	}
	g.combatCount++
	g.initCombat()
	if g.skipCombatLoop {
		// No runCombat to lower it on the way out.
		g.inCombat = false
		return
	}
	g.runCombat()
}

// ── Encounter spawners ────────────────────────────────────────────────────────

// spawnFirstThreeEncounter picks from the First Three Encounters pool.
// Weights from act1.md: Cultist 2, Jaw Worm 2, 2 Louse 2, Small Slimes 2.
func (g *Game) spawnFirstThreeEncounter() []*en.Enemy {
	if g.act >= 3 {
		return g.spawnBeyondFirstTwo()
	}
	if g.act == 2 {
		return g.spawnCityFirstTwo()
	}
	switch core.WeightedIndex(g.rng, []int{2, 2, 2, 2}) {
	case 0:
		return []*en.Enemy{en.NewCultist(g.rng)}
	case 1:
		return []*en.Enemy{en.NewJawWorm(g.rng)}
	case 2:
		// 2 Louse — each independently 50 % Red / 50 % Green.
		return []*en.Enemy{
			en.NewRedOrGreenLouse(g.rng),
			en.NewRedOrGreenLouse(g.rng),
		}
	default: // 3 — Small Slimes: either Spike(M)+Acid(S) or Acid(M)+Spike(S)
		if g.rng.Intn(2) == 0 {
			return []*en.Enemy{en.NewSpikeSlimeM(g.rng), en.NewAcidSlimeS(g.rng)}
		}
		return []*en.Enemy{en.NewAcidSlimeM(g.rng), en.NewSpikeSlimeS(g.rng)}
	}
}

// spawnRemainingEncounter picks from the Remaining Encounters pool.
// Fractional weights (1.5) are doubled so all weights are integers.
//
//	Gremlin Gang 2 | Large Slime 4 | Lots of Slimes 2 | Blue Slaver 4
//	Red Slaver 2   | 3 Louse 4     | 2 Fungi Beasts 4 | Exordium Thugs 3
//	Exordium Wildlife 3 | Looter 4
func (g *Game) spawnRemainingEncounter() []*en.Enemy {
	if g.act >= 3 {
		return g.spawnBeyondRemaining()
	}
	if g.act == 2 {
		return g.spawnCityRemaining()
	}
	weights := []int{2, 4, 2, 4, 2, 4, 4, 3, 3, 4}
	switch core.WeightedIndex(g.rng, weights) {
	case 0: // Gremlin Gang — 4 random gremlins from the 8-member pool
		return en.NewGremlinGang(g.rng)
	case 1: // Large Slime — Spike(L) or Acid(L)
		if g.rng.Intn(2) == 0 {
			return []*en.Enemy{en.NewSpikeSlimeL(g.rng)}
		}
		return []*en.Enemy{en.NewAcidSlimeL(g.rng)}
	case 2: // Lots of Slimes — 3×Spike(S) + 2×Acid(S)
		return []*en.Enemy{
			en.NewSpikeSlimeS(g.rng),
			en.NewSpikeSlimeS(g.rng),
			en.NewSpikeSlimeS(g.rng),
			en.NewAcidSlimeS(g.rng),
			en.NewAcidSlimeS(g.rng),
		}
	case 3: // Blue Slaver
		return []*en.Enemy{en.NewBlueSlaver(g.rng)}
	case 4: // Red Slaver
		return []*en.Enemy{en.NewRedSlaver(g.rng)}
	case 5: // 3 Louse — each independently 50 % Red / 50 % Green
		return []*en.Enemy{
			en.NewRedOrGreenLouse(g.rng),
			en.NewRedOrGreenLouse(g.rng),
			en.NewRedOrGreenLouse(g.rng),
		}
	case 6: // 2 Fungi Beasts
		return []*en.Enemy{en.NewFungiBeast(g.rng), en.NewFungiBeast(g.rng)}
	case 7: // Exordium Thugs
		return g.spawnExordiumThugs()
	case 8: // Exordium Wildlife
		return g.spawnExordiumWildlife()
	default: // 9 — Looter
		return []*en.Enemy{en.NewLooter(g.rng)}
	}
}

// spawnEliteEncounter picks from the act's three Elite encounters (equal
// weight). The Ending has only one, and it is the only fight on the way to the
// Heart.
func (g *Game) spawnEliteEncounter() []*en.Enemy {
	if g.act >= actmap.FinalAct {
		return en.NewSpireGuardiansEncounter(g.rng)
	}
	if g.act >= 3 {
		return g.spawnBeyondElite()
	}
	if g.act == 2 {
		return g.spawnCityElite()
	}
	switch g.rng.Intn(3) {
	case 0:
		return []*en.Enemy{en.NewGremlinNob(g.rng)}
	case 1:
		return []*en.Enemy{en.NewLagavulin(g.rng)}
	default:
		return en.NewThreeSentries(g.rng)
	}
}

// ── The City's encounters (act2.md) ───────────────────────────────────────────

// spawnCityFirstTwo picks from the City's First Two Encounters pool, all of
// equal weight: Spheric Guardian, Chosen, Shelled Parasite, 3 Byrds, 2 Thieves.
func (g *Game) spawnCityFirstTwo() []*en.Enemy {
	switch g.rng.Intn(5) {
	case 0:
		return []*en.Enemy{en.NewSphericGuardian(g.rng)}
	case 1:
		return []*en.Enemy{en.NewChosen(g.rng)}
	case 2:
		return []*en.Enemy{en.NewShelledParasite(g.rng)}
	case 3:
		return []*en.Enemy{en.NewByrd(g.rng), en.NewByrd(g.rng), en.NewByrd(g.rng)}
	default: // 2 Thieves — Looter on the left, Mugger on the right
		return []*en.Enemy{en.NewLooter(g.rng), en.NewMugger(g.rng)}
	}
}

// spawnCityRemaining picks from the City's Remaining Encounters pool.
//
//	Chosen and Byrds 2 | Cultist and Chosen 3 | Sentry and Sphere 2
//	Snake Plant 6      | Snecko 4             | Centurion and Healer 6
//	3 Cultists 3       | Shelled Parasite and Fungi 3
func (g *Game) spawnCityRemaining() []*en.Enemy {
	weights := []int{2, 3, 2, 6, 4, 6, 3, 3}
	switch core.WeightedIndex(g.rng, weights) {
	case 0: // Chosen and Byrds
		return []*en.Enemy{en.NewChosen(g.rng), en.NewByrd(g.rng)}
	case 1: // Cultist and Chosen
		return []*en.Enemy{en.NewChosen(g.rng), en.NewCultist(g.rng)}
	case 2: // Sentry and Sphere
		return []*en.Enemy{en.NewSentry(g.rng, true), en.NewSphericGuardian(g.rng)}
	case 3:
		return []*en.Enemy{en.NewSnakePlant(g.rng)}
	case 4:
		return []*en.Enemy{en.NewSnecko(g.rng)}
	case 5: // Centurion and Healer
		return []*en.Enemy{en.NewCenturion(g.rng), en.NewMystic(g.rng)}
	case 6: // 3 Cultists
		return []*en.Enemy{en.NewCultist(g.rng), en.NewCultist(g.rng), en.NewCultist(g.rng)}
	default: // Shelled Parasite and Fungi
		return []*en.Enemy{en.NewShelledParasite(g.rng), en.NewFungiBeast(g.rng)}
	}
}

// spawnCityElite picks from the City's three Elite encounters (equal weight):
// Gremlin Leader, the Slavers, and the Book of Stabbing.
func (g *Game) spawnCityElite() []*en.Enemy {
	switch g.rng.Intn(3) {
	case 0:
		return en.NewGremlinLeaderEncounter(g.rng)
	case 1:
		return en.NewSlaversEncounter(g.rng)
	default:
		return []*en.Enemy{en.NewBookOfStabbing(g.rng)}
	}
}

// ── The Beyond's encounters (act3.md) ─────────────────────────────────────────

// newShape builds one of the Beyond's three Shapes by index.
func (g *Game) newShape(kind int) *en.Enemy {
	switch kind {
	case 0:
		return en.NewRepulsor(g.rng)
	case 1:
		return en.NewExploder(g.rng)
	default:
		return en.NewSpiker(g.rng)
	}
}

// drawShapes deals n Shapes out of a bag holding two of each kind, without
// replacement — act3.md's "3 from [2x Repulsor, 2x Exploder, 2x Spiker]". A
// party of Shapes therefore never doubles up more than twice on one kind.
func (g *Game) drawShapes(n int) []*en.Enemy {
	bag := []int{0, 0, 1, 1, 2, 2}
	out := make([]*en.Enemy, 0, n)
	for range n {
		if len(bag) == 0 {
			break
		}
		i := g.rng.Intn(len(bag))
		out = append(out, g.newShape(bag[i]))
		bag = append(bag[:i], bag[i+1:]...)
	}
	return out
}

// newDarklingTrio builds the three Darklings. The middle one has no Chomp, so
// where it stands in the line-up matters.
func (g *Game) newDarklingTrio() []*en.Enemy {
	return []*en.Enemy{
		en.NewDarkling(g.rng, true),
		en.NewDarkling(g.rng, false),
		en.NewDarkling(g.rng, true),
	}
}

// spawnBeyondFirstTwo picks from the Beyond's First Two Encounters pool, all of
// equal weight: 3 Darklings, an Orb Walker, or 3 Shapes.
func (g *Game) spawnBeyondFirstTwo() []*en.Enemy {
	switch g.rng.Intn(3) {
	case 0:
		return g.newDarklingTrio()
	case 1:
		return []*en.Enemy{en.NewOrbWalker(g.rng)}
	default:
		return g.drawShapes(3)
	}
}

// spawnBeyondRemaining picks from the Beyond's Remaining Encounters pool. Every
// entry carries the same weight (act3.md), so this is a flat roll of eight.
//
//	4 Shapes | Maw | Spheric Guardian + 2 Shapes | 3 Darklings
//	Spire Growth | Transient | Jaw Worm Horde | Writhing Mass
func (g *Game) spawnBeyondRemaining() []*en.Enemy {
	switch g.rng.Intn(8) {
	case 0:
		return g.drawShapes(4)
	case 1:
		return []*en.Enemy{en.NewMaw(g.rng)}
	case 2:
		// The two Shapes here are chosen independently, so this one can double up.
		return []*en.Enemy{
			en.NewSphericGuardian(g.rng),
			g.newShape(g.rng.Intn(3)),
			g.newShape(g.rng.Intn(3)),
		}
	case 3:
		return g.newDarklingTrio()
	case 4:
		return []*en.Enemy{en.NewSpireGrowth(g.rng)}
	case 5:
		return []*en.Enemy{en.NewTransient(g.rng)}
	case 6: // Jaw Worm Horde — three of the hard version
		return []*en.Enemy{
			en.NewJawWormHard(g.rng),
			en.NewJawWormHard(g.rng),
			en.NewJawWormHard(g.rng),
		}
	default:
		return []*en.Enemy{en.NewWrithingMass(g.rng)}
	}
}

// spawnBeyondElite picks from the Beyond's three Elite encounters (equal
// weight): the Giant Head, the Nemesis, and the Reptomancer with its Daggers.
func (g *Game) spawnBeyondElite() []*en.Enemy {
	switch g.rng.Intn(3) {
	case 0:
		return []*en.Enemy{en.NewGiantHead(g.rng)}
	case 1:
		return []*en.Enemy{en.NewNemesis(g.rng)}
	default:
		return en.NewReptomancerEncounter(g.rng)
	}
}

// spawnExordiumThugs builds the Exordium Thugs two-enemy encounter.
//   - First : 50 % Louse (any) | 50 % Medium Slime (any)
//   - Second: 1/3 Slaver (any) | 1/3 Cultist | 1/3 Looter
func (g *Game) spawnExordiumThugs() []*en.Enemy {
	var first *en.Enemy
	if g.rng.Intn(2) == 0 {
		first = en.NewRedOrGreenLouse(g.rng)
	} else if g.rng.Intn(2) == 0 {
		first = en.NewSpikeSlimeM(g.rng)
	} else {
		first = en.NewAcidSlimeM(g.rng)
	}

	var second *en.Enemy
	switch g.rng.Intn(3) {
	case 0: // Slaver (any)
		if g.rng.Intn(2) == 0 {
			second = en.NewBlueSlaver(g.rng)
		} else {
			second = en.NewRedSlaver(g.rng)
		}
	case 1:
		second = en.NewCultist(g.rng)
	default:
		second = en.NewLooter(g.rng)
	}
	return []*en.Enemy{first, second}
}

// spawnExordiumWildlife builds the Exordium Wildlife two-enemy encounter.
//   - First : 50 % Fungi Beast | 50 % Jaw Worm
//   - Second: 50 % Louse (any) | 50 % Medium Slime (any)
func (g *Game) spawnExordiumWildlife() []*en.Enemy {
	var first *en.Enemy
	if g.rng.Intn(2) == 0 {
		first = en.NewFungiBeast(g.rng)
	} else {
		first = en.NewJawWorm(g.rng)
	}

	var second *en.Enemy
	if g.rng.Intn(2) == 0 {
		second = en.NewRedOrGreenLouse(g.rng)
	} else if g.rng.Intn(2) == 0 {
		second = en.NewSpikeSlimeM(g.rng)
	} else {
		second = en.NewAcidSlimeM(g.rng)
	}
	return []*en.Enemy{first, second}
}

// The Rest Site menu's actions. Rest and Smith are always on it (unless a boss
// relic has closed one), Leave always ends it; the middle three are each bought
// with a campfire relic and appear only while it is held, and Recall stands
// there until the run has taken the Ruby Key it offers.
const (
	restActionRest = iota
	restActionSmith
	restActionLift   // Girya
	restActionToke   // Peace Pipe
	restActionDig    // Shovel
	restActionRecall // the Ruby Key, once per run
	restActionLeave
)

// runRestSite lets the player rest (heal 30 % max HP) or smith (upgrade a card),
// plus whatever the campfire relics have added: Girya's lift, Peace Pipe's toke,
// Shovel's dig. Coffee Dripper and Fusion Hammer each close one of the two
// standing doors for good, so the menu is built from what is actually available.
//
// Only an action that actually happens ends the visit: backing out of the
// smith's card list or Peace Pipe's, or digging up nothing, returns here — so
// opening a menu to read it is not a decision.
func (g *Game) runRestSite() {
	for {
		fmt.Println("\n  ── Rest Site ──")
		canRest := !core.HasRelic(g.player.Relics, "Coffee Dripper")
		canSmith := !core.HasRelic(g.player.Relics, "Fusion Hammer")
		lifts, giryaMax, hasGirya := g.player.RelicCounter("Girya")

		options := make([]int, 0, 6)
		label := func(action int, text string) {
			options = append(options, action)
			fmt.Printf("    %d. %s\n", len(options), text)
		}
		if canRest {
			label(restActionRest, "Rest  — Heal 30% of your max HP")
		} else {
			fmt.Println("    -  Rest  — Coffee Dripper has cost you your sleep")
		}
		if canSmith {
			label(restActionSmith, "Smith — Upgrade a card")
		} else {
			fmt.Println("    -  Smith — Fusion Hammer cannot be set down")
		}
		if hasGirya {
			if lifts < giryaMax {
				label(restActionLift, fmt.Sprintf("Lift  — Gain 1 Strength permanently (Girya %d/%d)", lifts, giryaMax))
			} else {
				fmt.Printf("    -  Lift  — the Girya has nothing left to teach you (%d/%d)\n", lifts, giryaMax)
			}
		}
		if core.HasRelic(g.player.Relics, "Peace Pipe") {
			label(restActionToke, "Toke  — Remove a card from your deck (Peace Pipe)")
		}
		if core.HasRelic(g.player.Relics, "Shovel") {
			label(restActionDig, "Dig   — Dig up a relic (Shovel)")
		}
		if !g.keys.Ruby {
			label(restActionRecall, fmt.Sprintf("Recall — Take the %s Key (instead of resting)", keyName("Ruby")))
		}
		label(restActionLeave, "Leave")

		choice := options[g.Read(uint8(len(options)))-1]
		switch choice {
		case restActionRest:
			heal := g.player.MAX_HP * 30 / 100
			if heal == 0 {
				heal = 1
			}
			if core.HasRelic(g.player.Relics, "Regal Pillow") {
				heal += 15
			}
			g.restoreHP(int(heal))
			fmt.Printf("  You rest and recover. %v\n", g.player)
			if core.HasRelic(g.player.Relics, "Dream Catcher") && g.player.Pool != nil {
				rewards := g.rollCardReward(3, false)
				if len(rewards) > 0 {
					g.chooseCardReward(rewards, "\n  Dream Catcher offers a card reward:")
				}
			}
			return
		case restActionSmith:
			if !g.runSmith() {
				continue // cancelled — back to the rest site menu
			}
			return
		case restActionLift:
			g.runLift()
			return
		case restActionToke:
			if !g.runToke() {
				continue // cancelled — back to the rest site menu
			}
			return
		case restActionDig:
			if !g.runDig() {
				continue // nothing left to dig up — the site is still unspent
			}
			return
		case restActionRecall:
			// The site is spent on the key: no heal, no upgrade. That is the
			// whole price of the first of the three.
			g.keys.Ruby = true
			fmt.Printf("  You sit with the fire until it shows you what it is. The %s Key is yours.\n", keyName("Ruby"))
			return
		case restActionLeave:
			fmt.Println("  You leave the rest site.")
			return
		}
	}
}

// runLift is Girya's option: one more lift of the weight, worth 1 Strength at the
// start of every combat from here on. The menu only offers it below the third
// lift, so the counter always has room.
func (g *Game) runLift() {
	lifts, maxLifts, ok := g.player.RaiseRelicCounter("Girya")
	if !ok {
		return
	}
	fmt.Printf("  You lift the Girya. Every combat now opens with %d Strength. (%d/%d)\n",
		lifts, lifts, maxLifts)
}

// runToke is Peace Pipe's option: smoke a card out of the deck for good. It
// reports whether a card was actually removed — backing out spends nothing.
func (g *Game) runToke() bool {
	if !g.hasRemovableCard() {
		fmt.Println("  Nothing in your deck can be removed.")
		return false
	}
	idx := g.chooseDeckCard("\n  Choose a card to remove from your deck:", "Back", removableDeckCards)
	if idx < 0 || !g.removeDeckCardAt(idx) {
		fmt.Println("  You put the pipe down.")
		return false
	}
	return true
}

// runDig is Shovel's option: turn up one relic from the same table a combat
// rewards from. It reports whether anything was found — with every pool
// exhausted there is nothing to dig, and the rest site is still unspent.
func (g *Game) runDig() bool {
	relic, ok := g.randomCombatRelic()
	if !ok {
		fmt.Println("  You dig, and turn up nothing but rubble.")
		return false
	}
	fmt.Printf("  You dig up %v\n", relic)
	g.obtainRelic(relic)
	return true
}

// runSmith offers the deck for upgrading and reports whether the forge was
// actually used. A false return (nothing upgradeable, or Skip) is a cancel: the
// rest site is still unspent and its menu comes back.
func (g *Game) runSmith() bool {
	upgradeable := make([]int, 0, len(g.player.Deck))
	listed := make([]*core.Card, 0, len(g.player.Deck))
	for i, c := range g.player.Deck {
		if !canUpgrade(c) {
			continue
		}
		upgradeable = append(upgradeable, i)
		listed = append(listed, c)
	}
	if len(upgradeable) == 0 {
		fmt.Println("  No cards can be upgraded.")
		return false
	}
	fmt.Println("  Choose a card to upgrade:")
	printCardMenu(listed, true)
	fmt.Printf("    %2d. Back\n", len(upgradeable)+1)
	idx := int(g.Read(uint8(len(upgradeable)+1))) - 1
	if idx < 0 || idx >= len(upgradeable) {
		fmt.Println("  You leave the forge untouched.")
		return false
	}
	// UpgradeDeckCard upgrades and reports what the card became.
	g.UpgradeDeckCard(upgradeable[idx])
	return true
}

// runTreasure presents a Small/Medium/Large chest and lets the player decide
// whether to open it. Opening yields a size-scaled gold pile (by chance) and a
// relic whose rarity odds scale with the chest size; leaving takes nothing.
// Mirrors the Treasure Room wiki.
func (g *Game) runTreasure() {
	fmt.Println("\n  ── Treasure ──")
	spec := chestSpecForRoll(g.rng.Intn(100))
	fmt.Printf("  A %s chest sits before you.\n", spec.name)
	fmt.Println("    1. Open the chest")
	fmt.Println("    2. Leave it")
	if g.Read(2) != 1 {
		fmt.Println("  You leave the chest undisturbed.")
		return
	}

	// The face got here first, and it eats the whole chest — gold included. It is
	// spent by being removed, the way Maw Bank leaves when it stops paying.
	if core.HasRelic(g.player.Relics, "N'Loth's Hungry Face") {
		g.player.Relics = core.RemoveRelic(g.player.Relics, "N'Loth's Hungry Face")
		fmt.Println("  The chest is empty. N'Loth's Hungry Face licks its lips and crumbles away.")
		return
	}

	if g.rng.Intn(100) < spec.goldChance {
		gold := spec.goldMin + g.rng.Intn(spec.goldMax-spec.goldMin+1)
		g.GainGold(gold)
	}

	if core.HasRelic(g.player.Relics, "Cursed Key") {
		fmt.Println("  Cursed Key turns in the lock.")
		AddCurse{name: g.randomCurseName()}.Apply(g)
	}

	first, ok := g.chestRelic(spec.relicWts)
	if !ok {
		fmt.Println("  The chest holds no relic.")
		return
	}
	// The chest is opened before the key is offered, because the doll opens with
	// it: what the key is weighed against is one relic of what the chest turned
	// out to hold, not the chest.
	relics := g.matryoshkaChest(first)

	// The Sapphire Key lies under the bottom-most relic, and only one of those
	// two comes out — the key costs that relic, which is the price the base game
	// charges for it. A second relic the doll put in the chest is not part of the
	// trade and is still there afterwards. The gold is already banked either way.
	if !g.keys.Sapphire {
		if len(relics) > 1 {
			fmt.Printf("  The %s Key lies beneath the bottom-most relic. Only one of those two is leaving with you.\n", keyName("Sapphire"))
		} else {
			fmt.Printf("  The %s Key lies beside the relic. Only one of them is leaving with you.\n", keyName("Sapphire"))
		}
		// Both rows say what they are: the relic through its own String, the way
		// every other menu shows one, since a trade cannot be weighed against a
		// name alone.
		fmt.Printf("    1. Take %s — %s\n", g.paintedRelicName(relics[0].Name), core.NormalizeEnergy(relics[0].Desc))
		fmt.Printf("    2. Take the %s Key — one of the three that open the way past the Spire\n", keyName("Sapphire"))
		taken := relics[0]
		relics = relics[1:]
		if g.Read(2) == 2 {
			g.keys.Sapphire = true
			fmt.Printf("  You take the %s Key and leave %s where it lay.\n", keyName("Sapphire"), taken.Name)
		} else {
			// The relic was weighed against a key that opens the way past the
			// Spire and won. That was the decision; offering it again underneath
			// is asking the same question twice.
			fmt.Printf("  You obtain %s.\n", taken.Name)
			g.obtainRelic(taken)
		}
	}
	g.claimChestRelics(relics)
}

// matryoshkaRelicWeights are the doll's own odds, not the chest's: "each extra
// relic has a 25% chance of being Uncommon and 75% chance of being Common" —
// never a Rare, however large the chest it splits open.
var matryoshkaRelicWeights = []int{75, 25, 0}

// matryoshkaChest is the doll's doubling: the first two non-Boss chests of the
// run hold a second relic, rolled on the doll's own table rather than the
// chest's.
//
// The roll comes before the charge is spent, so a chest that could not produce a
// second relic (every pool already drawn from) does not cost the doll one of its
// two — the same charge is still there for the next chest. The Boss chest never
// gets here: it is its own room, and its relics are the Boss pool's.
func (g *Game) matryoshkaChest(first core.Relic) []core.Relic {
	relics := []core.Relic{first}
	if cur, _, ok := g.player.RelicCounter("Matryoshka"); !ok || cur <= 0 {
		return relics
	}
	second, ok := g.chestRelic(matryoshkaRelicWeights)
	if !ok {
		return relics
	}
	g.player.SpendRelicCharge("Matryoshka")
	left, _, _ := g.player.RelicCounter("Matryoshka")
	fmt.Printf("  Matryoshka splits open: a second relic lies inside. (%d left)\n", left)
	return append(relics, second)
}

// claimChestRelics offers the chest's contents as a menu: each relic is its own
// choice, with Leave last. Taking one re-offers whatever is left, so a chest
// holding two relics lets the player take both, take one, or take neither —
// nothing is forced into the inventory.
func (g *Game) claimChestRelics(relics []core.Relic) {
	for len(relics) > 0 {
		fmt.Println("  The chest holds:")
		for i, r := range relics {
			fmt.Printf("    %d. %s — %s\n", i+1, g.paintedRelicName(r.Name), core.NormalizeEnergy(r.Desc))
		}
		fmt.Printf("    %d. Leave\n", len(relics)+1)

		choice := int(g.Read(uint8(len(relics) + 1)))
		if choice < 1 || choice > len(relics) {
			names := make([]string, len(relics))
			for i, r := range relics {
				names[i] = r.Name
			}
			fmt.Printf("  You leave %s in the chest.\n", strings.Join(names, " and "))
			return
		}

		taken := relics[choice-1]
		relics = append(relics[:choice-1], relics[choice:]...)
		// Name only — the menu above just showed the description.
		fmt.Printf("  You obtain %s.\n", taken.Name)
		g.obtainRelic(taken)
	}
}

// randomCurseName picks a curse from the catalog for effects that inflict one
// (Cursed Key). It falls back to Regret when no catalog is loaded.
func (g *Game) randomCurseName() string {
	if g == nil || g.catalog == nil || len(g.catalog.Curses) == 0 {
		return "Regret"
	}
	return g.catalog.Curses[g.rng.Intn(len(g.catalog.Curses))].Name
}

// spawnBossEncounter constructs the boss the map committed to at generation
// time — one from each act's pool of three. It returns a slice because the
// Beyond's bosses do not come alone: the Awakened One arrives with the two
// Cultists that raised it, and Donu and Deca are a pair. If the map has no boss
// recorded (e.g. an older save), it falls back to a random Act 1 pick.
func (g *Game) spawnBossEncounter() []*en.Enemy {
	name := ""
	if g.actMap != nil {
		name = g.actMap.Boss
	}
	switch name {
	case "Hexaghost":
		return []*en.Enemy{en.NewHexaghost(g.rng)}
	case "The Guardian":
		return []*en.Enemy{en.NewGuardian(g.rng)}
	case "Slime Boss":
		return []*en.Enemy{en.NewSlimeBoss(g.rng)}
	case "The Champ":
		return []*en.Enemy{en.NewChamp(g.rng)}
	case "Bronze Automaton":
		return []*en.Enemy{en.NewBronzeAutomaton(g.rng)}
	case "The Collector":
		return []*en.Enemy{en.NewCollector(g.rng)}
	case "The Awakened One":
		return en.NewAwakenedOneEncounter(g.rng)
	case "Donu and Deca":
		return en.NewDonuAndDecaEncounter(g.rng)
	case "Time Eater":
		return []*en.Enemy{en.NewTimeEater(g.rng)}
	case "Corrupt Heart":
		return []*en.Enemy{en.NewCorruptHeart(g.rng)}
	default:
		switch g.rng.Intn(3) {
		case 0:
			return []*en.Enemy{en.NewSlimeBoss(g.rng)}
		case 1:
			return []*en.Enemy{en.NewHexaghost(g.rng)}
		default:
			return []*en.Enemy{en.NewGuardian(g.rng)}
		}
	}
}

func (g *Game) runBoss() {
	// The boss sits one floor past the last playable row (16 in the Exordium,
	// 33 in the City, 55 in the Ending), which is what the save summary reports.
	g.floor = uint8(actmap.FirstFloor(g.act) + actmap.FloorsIn(g.act))

	fmt.Println("\n═══ Boss Encounter ═══")
	if g.act < actmap.FinalAct {
		fmt.Printf("  A massive creature blocks the path to Act %d!\n", g.act+1)
	} else {
		fmt.Println("  A massive creature blocks the way to the Spire's summit!")
	}

	// The boss reward screen is not separately checkpointed; a restart during the
	// boss re-fights it (the phaseBoss checkpoint).
	g.rewardCheckpointNode = nil

	foes := g.spawnBossEncounter()
	if g.actMap != nil && g.actMap.Boss != "" {
		fmt.Printf("  Boss: %s\n", g.actMap.Boss)
	} else if len(foes) > 0 {
		fmt.Printf("  Boss: %s\n", foes[0].Name)
	}

	g.foes = foes
	// A boss that brings company needs the same ally wiring a normal encounter
	// gets, or Donu's Circle of Power reaches only Donu.
	if len(g.foes) > 1 {
		for _, foe := range g.foes {
			foe.Allies = &g.foes
		}
	}
	g.inBossCombat = true
	// The boss is not an elite, so the flag the last fight left behind must not
	// carry in — combat-start relics such as Sling of Courage read it.
	g.lastCombatWasElite = false
	g.initCombat()
	g.runCombat()
	g.inBossCombat = false
	g.foes = nil
}

// runBossChestRoom enters the boss chest as the room it is — floor 17 in the
// Exordium, 34 in the City, one past the boss it follows — rather than as a
// postscript to the boss fight on the boss's own floor.
//
// Only the two bosses that open the way into another act are followed by one.
// The Beyond's boss is followed by the door instead (floor 51, see
// runSpireGate), and the Heart by nothing at all: neither pays out (see
// grantCombatRewards).
func (g *Game) runBossChestRoom() {
	if actmap.BossEndsTheClimb(g.act) {
		return
	}
	g.floor = uint8(actmap.FirstFloor(g.act) + actmap.ActFloors + 1)
	// No checkpoint of its own: the boss's reward checkpoint stands until the act
	// is over, so a restart at an unopened chest goes back to the rewards and
	// walks forward again. It is the same rule a won combat follows, where the
	// reward checkpoint survives the map choice that follows it — the chest is
	// what follows a boss, and nothing is committed until it is opened.
	//
	// The rewards, the three relics and everything between are rolled from the
	// restored RNG position, so what comes back is what was there.
	fmt.Printf("\n  ── Floor %d: Boss Chest ──\n", g.floor)
	g.runBossChest()
}

// runBossChest is the act boss's own reward: one of three Boss relics, the tier
// of large upsides paired with real drawbacks. Taking none is allowed — several
// of them are a trap for the wrong deck.
func (g *Game) runBossChest() {
	// Opened like any other chest, and left the same way. Until it is opened
	// nothing here has happened, which is the state a quick restart drops back
	// out of and into the boss's rewards.
	fmt.Println("  The boss guarded a chest.")
	fmt.Println("    1. Open the chest")
	fmt.Println("    2. Leave it")
	if g.Read(2) != 1 {
		fmt.Println("  You leave the boss chest unopened.")
		return
	}

	offers := g.randomBossRelics(3)
	if len(offers) == 0 {
		return
	}

	fmt.Println("  It holds:")
	for i, relic := range offers {
		fmt.Printf("    %d. %s — %s\n", i+1, g.paintedRelicName(relic.Name), core.NormalizeEnergy(relic.Desc))
	}
	fmt.Printf("    %d. Leave\n", len(offers)+1)

	choice := int(g.Read(uint8(len(offers) + 1)))
	if choice < 1 || choice > len(offers) {
		fmt.Println("  You leave the boss chest untouched.")
		return
	}
	relic := offers[choice-1]
	fmt.Printf("  You obtain %s.\n", relic.Name)
	g.obtainRelic(relic)
}
