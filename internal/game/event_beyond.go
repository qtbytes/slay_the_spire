package game

import (
	"fmt"
	"time"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The Beyond's events (act3.md). They deal in bigger stakes than the earlier
// acts': a fully upgraded deck bought with the ability to heal, 999 gold bought
// with two Curses, a boss fought early for a Rare relic, and a portal that
// skips the rest of the act entirely.

// ─── Falling ─────────────────────────────────────────────────────────────────

// hasCardOfTypePrereq gates a choice on owning a card of the given type that is
// the hole can actually take — anything of that type that is not bottled.
func hasCardOfTypePrereq(cardType core.CardType) EventPrereq {
	return func(g *Game) bool {
		return g != nil && g.player != nil && len(deckCardsOfType(g, cardType)) > 0
	}
}

// deckCardsOfType returns the indices of the deck cards Falling may claim: any
// card of the given type that is not in a bottle. A basic Strike is as losable
// as anything else — the hole is not fussy, and being rid of one is half the
// reason to reach for it. What a Bottled Flame, Lightning or Tornado is holding
// is the one thing it cannot take.
func deckCardsOfType(g *Game, cardType core.CardType) []int {
	if g == nil || g.player == nil {
		return nil
	}
	idxs := make([]int, 0, len(g.player.Deck))
	for i, c := range g.player.Deck {
		if c != nil && c.Type == cardType && !c.Bottled {
			idxs = append(idxs, i)
		}
	}
	return idxs
}

// LoseRandomCardOfType takes one card of a given type out of the deck — what
// the hole in the floor swallows on the way down.
type LoseRandomCardOfType struct{ cardType core.CardType }

func (l LoseRandomCardOfType) String() string {
	return fmt.Sprintf("Lose a %s from your deck.", l.cardType)
}

func (l LoseRandomCardOfType) Apply(g *Game) {
	idxs := deckCardsOfType(g, l.cardType)
	if len(idxs) == 0 {
		fmt.Printf("  You have no %s to lose.\n", l.cardType)
		return
	}
	idx := idxs[g.rng.Intn(len(idxs))]
	lost := g.player.Deck[idx]
	g.player.Deck = append(g.player.Deck[:idx], g.player.Deck[idx+1:]...)
	fmt.Printf("  %s slips from your grasp and is gone.\n", lost.Name)
}

// NewFallingEvent — the floor gives way. Whatever you reach for on the way down
// is what you lose.
func NewFallingEvent() EventDef {
	return EventDef{
		Name:    "Falling",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Land",
				Description: "Lose a Skill from your deck.",
				Prereq:      hasCardOfTypePrereq(core.TypeSkill),
				Actions:     []EventAction{LoseRandomCardOfType{cardType: core.TypeSkill}},
			},
			{
				Label:       "Channel",
				Description: "Lose a Power from your deck.",
				Prereq:      hasCardOfTypePrereq(core.TypePower),
				Actions:     []EventAction{LoseRandomCardOfType{cardType: core.TypePower}},
			},
			{
				Label:       "Strike",
				Description: "Lose an Attack from your deck.",
				Prereq:      hasCardOfTypePrereq(core.TypeAttack),
				Actions:     []EventAction{LoseRandomCardOfType{cardType: core.TypeAttack}},
			},
			{
				// The landing everyone gets when there is nothing worth losing.
				Label:       "Land",
				Description: "Nothing happens.",
				Prereq: func(g *Game) bool {
					return !hasCardOfTypePrereq(core.TypeSkill)(g) &&
						!hasCardOfTypePrereq(core.TypePower)(g) &&
						!hasCardOfTypePrereq(core.TypeAttack)(g)
				},
			},
		},
	}
}

// ─── Mind Bloom ───────────────────────────────────────────────────────────────

// UpgradeAllDeckCards sharpens every card that can still be sharpened.
type UpgradeAllDeckCards struct{}

func (UpgradeAllDeckCards) String() string { return "Upgrade every card in your deck." }

func (UpgradeAllDeckCards) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	upgraded := 0
	for i, c := range g.player.Deck {
		if c == nil || c.Upgraded {
			continue
		}
		g.UpgradeDeckCard(i)
		upgraded++
	}
	fmt.Printf("  %d card(s) upgraded.\n", upgraded)
}

// spawnRandomExordiumBoss picks one of the Exordium's three bosses — the fight
// Mind Bloom's "I am War" drags back out of Act 1.
func spawnRandomExordiumBoss(g *Game) []*en.Enemy {
	switch g.rng.Intn(3) {
	case 0:
		return []*en.Enemy{en.NewSlimeBoss(g.rng)}
	case 1:
		return []*en.Enemy{en.NewHexaghost(g.rng)}
	default:
		return []*en.Enemy{en.NewGuardian(g.rng)}
	}
}

// NewMindBloomEvent — four ways to get something you badly want at a price you
// will be paying for the rest of the run. The last two are the same slot: the
// deeper you are, the less gold is worth and the more health is.
func NewMindBloomEvent() EventDef {
	return EventDef{
		Name:    "Mind Bloom",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "I am War",
				Description: "Fight a random Act 1 boss. Obtain a random Rare relic and 50 gold.",
				Actions: []EventAction{
					EnterEventCombat{
						label: "Fight a boss from the Exordium.",
						spawn: spawnRandomExordiumBoss,
					},
					GainRandomRelicOfTier{tier: "rare"},
					GainGold{amount: 50},
				},
			},
			{
				Label:       "I am Awake",
				Description: "Upgrade all cards. Obtain Mark of the Bloom.",
				Actions: []EventAction{
					UpgradeAllDeckCards{},
					GainSpecificRelic{relic: markOfTheBloom},
				},
			},
			{
				Label:       "I am Rich",
				Description: "Gain 999 gold. Become Cursed: 2 Normality.",
				// Only in the act's first six rows; deeper, health is the prize.
				Prereq: func(g *Game) bool { return g != nil && g.actFloor() <= 6 },
				Actions: []EventAction{
					GainGold{amount: 999},
					AddCurse{name: "Normality"},
					AddCurse{name: "Normality"},
				},
			},
			{
				Label:       "I am Healthy",
				Description: "Heal to full HP. Become Cursed: Doubt.",
				Prereq:      minFloor(7),
				Actions: []EventAction{
					Heal{percent: 100},
					AddCurse{name: "Doubt"},
				},
			},
		},
	}
}

// ─── The Moai Head ────────────────────────────────────────────────────────────

// LoseSpecificRelic hands a named relic over with nothing in return — the Moai
// Head's price for its gold.
type LoseSpecificRelic struct{ name string }

func (l LoseSpecificRelic) String() string { return fmt.Sprintf("Lose %s.", l.name) }

func (l LoseSpecificRelic) Apply(g *Game) {
	if g == nil || g.player == nil || !core.HasRelic(g.player.Relics, l.name) {
		return
	}
	g.player.Relics = core.RemoveRelic(g.player.Relics, l.name)
	fmt.Printf("  You feed %s to the Moai Head.\n", l.name)
}

// NewMoaiHeadEvent — a stone mouth that will trade you a full heal for a slice
// of your Max HP, or gold for a Golden Idol. It only appears to someone who has
// one to feed it or is hurt enough to want the trade.
func NewMoaiHeadEvent() EventDef {
	return EventDef{
		Name: "The Moai Head",
		CanShow: func(g *Game) bool {
			if g == nil || g.player == nil {
				return false
			}
			return core.HasRelic(g.player.Relics, "Golden Idol") || g.player.HP*2 <= g.player.MAX_HP
		},
		Choices: []EventChoice{
			{
				Label:       "Jump Inside",
				Description: "Lose 12.5% of your Max HP. Heal to full HP.",
				Actions: []EventAction{
					LoseMaxHP{frac: hpFraction{1, 8}}, // 12.5 %
					Heal{percent: 100},
				},
			},
			{
				Label:       "Offer the Golden Idol",
				Description: "Lose Golden Idol. Gain 333 gold.",
				Prereq:      hasRelicPrereq("Golden Idol"),
				Actions: []EventAction{
					LoseSpecificRelic{name: "Golden Idol"},
					GainGold{amount: 333},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

// ─── Mysterious Sphere ────────────────────────────────────────────────────────

// NewMysteriousSphereEvent — a sealed sphere with two Orb Walkers inside and a
// Rare relic behind them.
func NewMysteriousSphereEvent() EventDef {
	return EventDef{
		Name:    "Mysterious Sphere",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Open Sphere",
				Description: "Fight 2 Orb Walkers. Obtain a random Rare relic and 45-55 gold.",
				Actions: []EventAction{
					EnterEventCombat{
						label: "Fight 2 Orb Walkers.",
						spawn: func(g *Game) []*en.Enemy {
							return []*en.Enemy{en.NewOrbWalker(g.rng), en.NewOrbWalker(g.rng)}
						},
					},
					GainRandomRelicOfTier{tier: "rare"},
					GainRandomGold{min: 45, max: 55},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

// ─── Sensory Stone ────────────────────────────────────────────────────────────

// sensoryStoneOffers is how many colorless cards a recollection shows before
// relics have their say.
const sensoryStoneOffers = 3

// RecallColorlessCards runs count recollections, each offering a handful of
// colorless cards to pick one from. Deeper recollections cost HP, which is
// charged by the choice rather than here.
//
// Each recollection is a card reward like any other, which is what the wiki's
// note about the Stone amounts to: it is sized by the relics that resize card
// rewards (Question Card, Busted Crown), it lists no card twice, and it can be
// turned down. https://slay-the-spire.fandom.com/wiki/Sensory_Stone
type RecallColorlessCards struct{ count int }

func (r RecallColorlessCards) String() string {
	return fmt.Sprintf("Choose %d colorless card(s) to add to your deck.", r.count)
}

func (r RecallColorlessCards) Apply(g *Game) {
	if g == nil || g.player == nil || g.catalog == nil || r.count <= 0 {
		return
	}
	for range r.count {
		offers := g.colorlessCardReward(g.relicRewardCardCount(sensoryStoneOffers))
		if len(offers) == 0 {
			return
		}
		g.chooseCardReward(offers, "  A memory surfaces. Choose a card to keep:")
	}
}

// NewSensoryStoneEvent — recollections, sold one at a time for a rising price
// in blood.
func NewSensoryStoneEvent() EventDef {
	return EventDef{
		Name:    "Sensory Stone",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Recall (1 card)",
				Description: "Choose 1 colorless card to add to your deck.",
				Actions:     []EventAction{RecallColorlessCards{count: 1}},
			},
			{
				Label:       "Recall (2 cards)",
				Description: "Choose 2 colorless cards to add to your deck. Lose 5 HP.",
				Actions: []EventAction{
					LoseHP{amount: 5},
					RecallColorlessCards{count: 2},
				},
			},
			{
				Label:       "Recall (3 cards)",
				Description: "Choose 3 colorless cards to add to your deck. Lose 10 HP.",
				Actions: []EventAction{
					LoseHP{amount: 10},
					RecallColorlessCards{count: 3},
				},
			},
		},
	}
}

// ─── Tomb of Lord Red Mask ────────────────────────────────────────────────────

// The tomb holds the same Red Mask the Masked Bandits wear, and empties your
// purse the same way they do (see event_city.go for both).

// NewTombOfLordRedMaskEvent — the tomb sells the mask for everything you have,
// and pays handsomely to anyone who turns up already wearing it.
func NewTombOfLordRedMaskEvent() EventDef {
	return EventDef{
		Name:    "Tomb of Lord Red Mask",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Offer Gold",
				Description: "Lose all your gold. Obtain Red Mask.",
				Prereq: func(g *Game) bool {
					return g != nil && g.player != nil && g.player.Gold > 0 &&
						!core.HasRelic(g.player.Relics, redMask.Name)
				},
				Actions: []EventAction{
					LoseAllGold{},
					GainSpecificRelic{relic: redMask},
				},
			},
			{
				Label:       "Don the Mask",
				Description: "Gain 222 gold.",
				Prereq:      hasRelicPrereq(redMask.Name),
				Actions:     []EventAction{GainGold{amount: 222}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

// ─── Secret Portal ────────────────────────────────────────────────────────────

// SkipToBoss sends the run straight to the act's boss, skipping every room in
// between — and every reward, relic and rest with them.
type SkipToBoss struct{}

func (SkipToBoss) String() string { return "Travel immediately to the boss." }

func (SkipToBoss) Apply(g *Game) {
	if g == nil {
		return
	}
	g.skipToBoss = true
	fmt.Println("  The portal closes behind you. The boss is waiting.")
}

// secretPortalDelay is how long a run must have been going before the portal
// will open for it: 800 seconds, the real game's condition. It is the one event
// gated on the clock rather than on what the player is carrying.
const secretPortalDelay = 800 * time.Second

// NewSecretPortalEvent — a shortcut to the end of the act for anyone who has
// had enough of it, offered only to a run that has taken its time.
func NewSecretPortalEvent() EventDef {
	return EventDef{
		Name:    "Secret Portal",
		CanShow: minRunTime(secretPortalDelay),
		Choices: []EventChoice{
			{
				Label:       "Enter the Portal",
				Description: "Travel immediately to the boss, skipping the rest of the act.",
				Actions:     []EventAction{SkipToBoss{}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewWindingHallsEvent() EventDef {
	return EventDef{
		Name:    "Winding Halls",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Embrace Madness",
				Description: "Obtain 2 copies of Madness. Take 12.5% of your Max HP as damage.",
				Actions: []EventAction{
					GainSpecificCard{card: core.CardData{
						Name:     "Madness",
						Type:     core.TypeSkill,
						Rarity:   core.RarityUncommon,
						Cost:     1,
						CostPlus: 0,
						Desc:     "A random card in your hand costs 0 for the rest of combat. Exhaust.",
						DescPlus: "A random card in your hand costs 0 for the rest of combat. Exhaust.",
						Exhaust:  true,
					}},
					GainSpecificCard{card: core.CardData{
						Name:     "Madness",
						Type:     core.TypeSkill,
						Rarity:   core.RarityUncommon,
						Cost:     1,
						CostPlus: 0,
						Desc:     "A random card in your hand costs 0 for the rest of combat. Exhaust.",
						DescPlus: "A random card in your hand costs 0 for the rest of combat. Exhaust.",
						Exhaust:  true,
					}},
					LoseHP{frac: hpFraction{1, 8}}, // 12.5 %
				},
			},
			{
				Label:       "Focus",
				Description: "Heal 25% of your Max HP. Become Cursed: Writhe.",
				Actions: []EventAction{
					Heal{percent: 25},
					AddCurse{name: "Writhe"},
				},
			},
			{
				Label:       "Retrace Your Steps",
				Description: "Lose 5% of your Max HP.",
				Actions:     []EventAction{LoseMaxHP{percent: 5}},
			},
		},
	}
}
