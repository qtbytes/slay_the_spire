package game

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The Exordium's own events (Act 1, data/act1.md) — the ones no later act
// draws from. The shrines every act shares live in event_shrines.go, and the
// pools themselves at the bottom of event.go.

type ScrapOozeSearch struct {
	startChancePercent int
	startDamage        int
	chanceStep         int
	damageStep         int
}

func (s ScrapOozeSearch) String() string {
	return "Repeatedly lose HP for increasing relic odds until you stop or find a relic."
}

func (s ScrapOozeSearch) Apply(g *Game) {
	if g == nil || g.player == nil || g.rng == nil {
		return
	}

	chance := s.startChancePercent
	damage := s.startDamage
	if chance <= 0 {
		chance = 25
	}
	if damage <= 0 {
		damage = 3
	}
	chanceStep := s.chanceStep
	if chanceStep <= 0 {
		chanceStep = 10
	}
	damageStep := s.damageStep
	if damageStep <= 0 {
		damageStep = 1
	}

	for {
		fmt.Printf("  Reach inside? %d%% chance for a relic. Take %d HP damage.\n", chance, damage)
		fmt.Println("    1. Reach Inside")
		fmt.Println("    2. Leave")
		choice := g.Read(2)
		if choice == 2 {
			fmt.Println("  You leave the Scrap Ooze alone.")
			return
		}

		LoseHP{amount: uint(damage)}.Apply(g)
		if g.player.HP == 0 {
			return
		}

		if g.rng.Intn(100) < chance {
			GainRandomRelic{}.Apply(g)
			return
		}

		chance += chanceStep
		damage += damageStep
	}
}

func NewBigFishEvent() EventDef {
	return EventDef{
		Name:    "Big Fish",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Banana",
				Description: "Heal 1/3 of your Max HP.",
				Actions:     []EventAction{Heal{frac: hpFraction{1, 3}}},
			},
			{
				Label:       "Donut",
				Description: "Gain 5 Max HP.",
				Actions:     []EventAction{AddMaxHP{amount: 5}},
			},
			{
				Label:       "Box",
				Description: "Become Cursed: Regret. Obtain a random relic.",
				Actions: []EventAction{
					AddCurse{name: "Regret"},
					GainRandomRelic{},
				},
			},
		},
	}
}

func NewSsssserpentEvent() EventDef {
	return EventDef{
		Name:    "The Ssssserpent",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Agree",
				Description: "Gain 175 gold. Become Cursed: Doubt.",
				Actions: []EventAction{
					GainGold{amount: 175},
					AddCurse{name: "Doubt"},
				},
			},
			{
				Label:       "Disagree",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewLivingWallEvent() EventDef {
	return EventDef{
		Name:    "Living Wall",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Forget",
				Description: "Remove a card from your deck.",
				Actions:     []EventAction{RemoveChosenDeckCard{}},
			},
			{
				Label:       "Change",
				Description: "Transform a card in your deck.",
				Actions:     []EventAction{TransformChosenDeckCard{}},
			},
			{
				Label:       "Grow",
				Description: "Upgrade a card in your deck.",
				Prereq:      hasUpgradeableCard,
				Actions:     []EventAction{UpgradeChosenDeckCard{}},
			},
		},
	}
}

func NewClericEvent() EventDef {
	return EventDef{
		Name:    "The Cleric",
		CanShow: minGold(35),
		Choices: []EventChoice{
			{
				Label:       "Heal",
				Description: "Pay 35 gold. Heal 25% of your Max HP.",
				Prereq:      minGold(35),
				Actions: []EventAction{
					LoseGold{amount: 35},
					Heal{percent: 25},
				},
			},
			{
				Label:       "Purify",
				Description: "Pay 50 gold. Remove a card from your deck.",
				Prereq:      minGold(50),
				Actions: []EventAction{
					LoseGold{amount: 50},
					RemoveChosenDeckCard{},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewShiningLightEvent() EventDef {
	return EventDef{
		Name:    "Shining Light",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Enter",
				Description: "Upgrade 2 random cards. Take 20% of your Max HP as damage.",
				Actions: []EventAction{
					UpgradeRandomDeckCards{count: 2},
					LoseHP{percent: 20},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewWorldOfGoopEvent() EventDef {
	return EventDef{
		Name:    "World of Goop",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Gather Gold",
				Description: "Gain 75 gold. Lose 11 HP.",
				Actions: []EventAction{
					GainGold{amount: 75},
					LoseHP{amount: 11},
				},
			},
			{
				Label:       "Leave It",
				Description: "Lose random gold.",
				Actions:     []EventAction{LoseRandomGold{min: 20, max: 50}},
			},
		},
	}
}

func NewWingStatueEvent() EventDef {
	return EventDef{
		Name:    "Wing Statue",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Pray",
				Description: "Remove a card from your deck. Lose 7 HP.",
				Actions: []EventAction{
					RemoveChosenDeckCard{},
					LoseHP{amount: 7},
				},
			},
			{
				Label:       "Destroy",
				Description: "Gain random gold between 50 and 80.",
				// It takes a real weapon to break a statue.
				Prereq:  hasPrintedAttack(10),
				Actions: []EventAction{GainRandomGold{min: 50, max: 80}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

var goldenIdol = core.Relic{Name: "Golden Idol", Desc: "Enemies drop 25% more Gold."}

// NewGoldenIdolEvent — the idol is free for the taking, but the room it sits in
// is not. Taking it means picking which way the trap gets you; the three ways
// are top-level choices rather than a Take submenu, with Leave beside them.
func NewGoldenIdolEvent() EventDef {
	return EventDef{
		Name:    "Golden Idol",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Outrun",
				Description: "Obtain Golden Idol. Become Cursed: Injury.",
				Actions: []EventAction{
					GainSpecificRelic{relic: goldenIdol},
					AddCurse{name: "Injury"},
				},
			},
			{
				Label:       "Smash",
				Description: "Obtain Golden Idol. Take 25% of your Max HP as damage.",
				Actions: []EventAction{
					GainSpecificRelic{relic: goldenIdol},
					LoseHP{percent: 25},
				},
			},
			{
				Label:       "Hide",
				Description: "Obtain Golden Idol. Lose 8% of your Max HP.",
				Actions: []EventAction{
					GainSpecificRelic{relic: goldenIdol},
					LoseMaxHP{percent: 8},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewScrapOozeEvent() EventDef {
	return EventDef{
		Name:    "Scrap Ooze",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Reach Inside",
				Description: "Repeatedly lose HP for increasing relic odds until you stop or find a relic.",
				Actions: []EventAction{
					ScrapOozeSearch{
						startChancePercent: 25,
						startDamage:        3,
						chanceStep:         10,
						damageStep:         1,
					},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

var oddMushroom = core.Relic{
	Name: "Odd Mushroom",
	Desc: "When Vulnerable, take 25% more attack damage rather than 50%.",
}

// mushroomsFight is the fight plus the loot the patch was hiding: one of the
// mushrooms was not a mushroom, and whoever it ate was carrying gold.
type mushroomsFight struct{}

func (mushroomsFight) String() string { return "Enter combat with 3 Fungi Beasts." }

func (mushroomsFight) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	g.runEventCombat([]*en.Enemy{en.NewFungiBeast(g.rng), en.NewFungiBeast(g.rng), en.NewFungiBeast(g.rng)}, false)
	if g.player.HP <= 0 {
		return
	}
	GainSpecificRelic{relic: oddMushroom}.Apply(g)
	GainRandomGold{min: 20, max: 30}.Apply(g)
}

// NewMushroomsEvent (floor 7+): stomp the mushrooms for a fight, or eat them.
func NewMushroomsEvent() EventDef {
	return EventDef{
		Name:    "Mushrooms",
		CanShow: minFloor(7),
		Choices: []EventChoice{
			{
				Label:       "Stomp",
				Description: "Fight 3 Fungi Beasts. Obtain Odd Mushroom and 20-30 gold.",
				Actions:     []EventAction{mushroomsFight{}},
			},
			{
				Label:       "Eat",
				Description: "Heal 25% of your Max HP. Become Cursed: Parasite.",
				Actions:     []EventAction{Heal{percent: 25}, AddCurse{name: "Parasite"}},
			},
		},
	}
}

// deadAdventurerSearch runs the escalating search-or-flee loop: each search has
// a growing chance the lurking elite ambushes you. A successful search grants a
// random remaining reward (30 gold / nothing / a relic); an ambush ends the
// search and drops you straight into the fight. You may leave once you have
// searched at least once, and three successful searches picks the body clean.
//
// Killing the ambusher is worth what any elite is worth — 25–35 gold, a card
// reward, a potion roll — plus everything the body still held. The one thing it
// does not drop is a relic of its own: "any rewards obtained before fighting an
// Elite are removed from that Elite's normal drops", and the corpse holds
// exactly one relic, whoever ends up handing it over.
// https://slaythespire.wiki.gg/wiki/Dead_Adventurer
type deadAdventurerSearch struct{}

func (deadAdventurerSearch) String() string {
	return "Search the body — escalating risk of an ambush."
}

func (deadAdventurerSearch) Apply(g *Game) {
	if g == nil || g.rng == nil {
		return
	}
	type encounter struct {
		desc  string
		spawn func(*Game) []*en.Enemy
	}
	encounters := []encounter{
		// Awake: the killer is already on its feet, so this Lagavulin opens on
		// Siphon Soul instead of sleeping behind 8 Block.
		{"Giant Claws mark the corpse.", func(g *Game) []*en.Enemy { return []*en.Enemy{en.NewLagavulinAwake(g.rng)} }},
		{"Scorch marks surround the corpse.", func(g *Game) []*en.Enemy { return en.NewThreeSentries(g.rng) }},
		{"A horned beast's tracks lead away.", func(g *Game) []*en.Enemy { return []*en.Enemy{en.NewGremlinNob(g.rng)} }},
	}
	// 25 %, then 50 %, then 75 %: the same climb whichever elite is waiting. The
	// 35/60/85 the table also lists is Ascension 15+, which this game has no
	// concept of, and it was being read as the Lagavulin's own odds.
	chances := []int{25, 50, 75}
	enc := encounters[g.rng.Intn(len(encounters))]
	fmt.Printf("  %s\n", enc.desc)

	rewards := []string{"gold", "nothing", "relic"}
	next := 0 // index into rewards, granted in a shuffled order
	core.Shuffle(g.rng, rewards)

	grantReward := func() {
		if next >= len(rewards) {
			return
		}
		switch rewards[next] {
		case "gold":
			GainGold{amount: 30}.Apply(g)
		case "relic":
			GainRandomRelic{}.Apply(g)
		default:
			fmt.Println("  You find nothing of use.")
		}
		next++
	}

	for search := 0; search < 3; search++ {
		if search > 0 {
			fmt.Println("\n  1. Keep searching  2. Leave")
			if g.Read(2) == 2 {
				return
			}
		}
		if g.rng.Intn(100) < chances[search] {
			// Ambushed: the killer strikes before you grab anything, so this
			// search yields no loot of its own. You go straight into the fight,
			// and what the body still held is on the killer.
			fmt.Println("  The adventurer's killer ambushes you!")
			g.runEventCombatNoRelic(enc.spawn(g))
			if g.player.HP == 0 {
				return
			}
			fmt.Println("  You search the killer, and the body it left behind.")
			for next < len(rewards) {
				grantReward()
			}
			return
		}
		grantReward()
	}
	fmt.Println("  You have picked the body clean.")
}

// NewDeadAdventurerEvent (floor 7+).
func NewDeadAdventurerEvent() EventDef {
	return EventDef{
		Name:    "Dead Adventurer",
		CanShow: minFloor(7),
		Choices: []EventChoice{
			{
				Label:       "Search",
				Description: "Search the corpse, risking an ambush by its killer for its loot.",
				Actions:     []EventAction{deadAdventurerSearch{}},
			},
			{
				Label:       "Leave",
				Description: "Move on without disturbing the body.",
			},
		},
	}
}
