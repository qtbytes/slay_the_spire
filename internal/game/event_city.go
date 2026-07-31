package game

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The City's own events (data/act2.md). The shrines it shares with the Exordium
// live in event.go; these are the ones only Act 2 offers.

// isBasicStrikeOrDefend reports whether a card is one of the starting Strikes or
// Defends — what Ancient Writing sharpens or sweeps away.
func isBasicStrikeOrDefend(c *core.Card) bool {
	return c != nil && c.Rarity == core.RarityBasic && (c.Name == "Strike" || c.Name == "Defend")
}

// UpgradeBasicStrikesAndDefends upgrades every Strike and Defend in the deck.
type UpgradeBasicStrikesAndDefends struct{}

func (UpgradeBasicStrikesAndDefends) String() string {
	return "Upgrade all your Strikes and Defends."
}

func (UpgradeBasicStrikesAndDefends) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	upgraded := 0
	for _, c := range g.player.Deck {
		if !isBasicStrikeOrDefend(c) || c.Upgraded {
			continue
		}
		c.Upgrade()
		upgraded++
	}
	fmt.Printf("  The writing sharpens %d card(s).\n", upgraded)
}

// TradeRelic swaps one relic for another — the Forgotten Altar's offer.
type TradeRelic struct {
	give string
	take core.Relic
}

func (t TradeRelic) String() string {
	return fmt.Sprintf("Lose %s. Obtain %s.", t.give, t.take.Name)
}

func (t TradeRelic) Apply(g *Game) {
	if g == nil || g.player == nil || !core.HasRelic(g.player.Relics, t.give) {
		return
	}
	g.player.Relics = core.RemoveRelic(g.player.Relics, t.give)
	fmt.Printf("  You place %s on the altar.\n", t.give)
	g.grantRelic(t.take)
}

// hasRelicPrereq gates a choice on holding a particular relic.
func hasRelicPrereq(name string) EventPrereq {
	return func(g *Game) bool {
		return g != nil && g.player != nil && core.HasRelic(g.player.Relics, name)
	}
}

// bloodyIdol is what the Forgotten Altar trades for the Golden Idol, and the
// only thing it will trade for: blood buys Max HP, not the idol.
var bloodyIdol = core.Relic{Name: "Bloody Idol", Desc: "Whenever you gain Gold, heal 5 HP."}

// NewAncientWritingEvent — Back to Basics. Sharpen the basics, or be rid of them.
func NewAncientWritingEvent() EventDef {
	return EventDef{
		Name:    "Ancient Writing",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:   "Elegance",
				Actions: []EventAction{RemoveChosenDeckCard{}},
			},
			{
				Label:   "Simplicity",
				Actions: []EventAction{UpgradeBasicStrikesAndDefends{}},
			},
		},
	}
}

// NewForgottenAltarEvent — feed the altar an idol, your blood, or your respect.
func NewForgottenAltarEvent() EventDef {
	return EventDef{
		Name:    "Forgotten Altar",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Offer the Golden Idol",
				Description: "The altar drinks gold as happily as blood.",
				Prereq:      hasRelicPrereq("Golden Idol"),
				Actions:     []EventAction{TradeRelic{give: "Golden Idol", take: bloodyIdol}},
			},
			{
				Label:       "Sacrifice",
				Description: "Take 25% of your Max HP as damage. Gain 5 Max HP.",
				Actions:     []EventAction{LoseHP{percent: 25}, AddMaxHP{amount: 5}},
			},
			{
				Label:       "Desecrate",
				Description: "Smash the altar and take the consequences.",
				Actions:     []EventAction{AddCurse{name: "Decay"}},
			},
		},
	}
}

// NewLibraryEvent — read one of many books, or sleep among them.
func NewLibraryEvent() EventDef {
	return EventDef{
		Name:    "The Library",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:   "Read",
				Actions: []EventAction{DraftCardReward{count: 20, prompt: "  Choose a book to take with you:"}},
			},
			{
				Label:   "Sleep",
				Actions: []EventAction{Heal{percent: 33}},
			},
		},
	}
}

// ─── Shared building blocks ──────────────────────────────────────────────────

// GainNamedCards adds count copies of a card, looked up across the whole
// catalog rather than one class pool — the City hands out colorless cards
// (Apparition, Bite, J.A.X.) that no class list contains.
type GainNamedCards struct {
	name  string
	count int
}

func (c GainNamedCards) String() string {
	if c.count == 1 {
		return fmt.Sprintf("Obtain %s.", c.name)
	}
	return fmt.Sprintf("Obtain %d copies of %s.", c.count, c.name)
}

func (c GainNamedCards) Apply(g *Game) {
	if g == nil || g.catalog == nil || c.count <= 0 {
		return
	}
	data, ok := g.catalog.FindCardData(c.name)
	if !ok {
		return
	}
	// Announced before the cards go in, so what the choice gave you reads above
	// what answers it. Adding a card pays out per card — a Ceramic Fish nine gold
	// each time — and five Apparitions used to arrive underneath ten lines of it.
	fmt.Printf("  Added %d × %s\n", c.count, cardNameAndDesc(data))

	added := 0
	for range c.count {
		if g.addCardToDeck(core.NewCard(data, core.ResolveCardEffect(data.Name))) {
			added++
		}
	}
	// Fewer than asked for when the card is a Curse and Omamori is holding, which
	// the line above cannot know in advance.
	if added < c.count {
		fmt.Printf("  %d of them made it into your deck.\n", added)
	}
}

func (c GainNamedCards) grantedCards(g *Game) []core.CardData {
	if g == nil || g.catalog == nil || c.count <= 0 {
		return nil
	}
	data, ok := g.catalog.FindCardData(c.name)
	if !ok {
		return nil
	}
	return []core.CardData{data}
}

// RemoveAllCardsNamed strips every copy of a card from the deck, upgraded ones
// included — the Vampires take your Strikes whatever state they are in.
type RemoveAllCardsNamed struct{ name string }

func (r RemoveAllCardsNamed) String() string {
	return fmt.Sprintf("Remove all your %s cards.", r.name)
}

func (r RemoveAllCardsNamed) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	kept := make([]*core.Card, 0, len(g.player.Deck))
	removed := 0
	for _, c := range g.player.Deck {
		if c != nil && c.Name == r.name {
			removed++
			continue
		}
		kept = append(kept, c)
	}
	g.player.Deck = kept
	fmt.Printf("  %d × %s taken from your deck.\n", removed, r.name)
}

// LoseNamedRelic gives up a relic by name — the Vampires' alternative price.
type LoseNamedRelic struct{ name string }

func (l LoseNamedRelic) String() string { return fmt.Sprintf("Lose %s.", l.name) }

func (l LoseNamedRelic) Apply(g *Game) {
	if g == nil || g.player == nil || !core.HasRelic(g.player.Relics, l.name) {
		return
	}
	g.player.Relics = core.RemoveRelic(g.player.Relics, l.name)
	fmt.Printf("  You give up %s.\n", l.name)
}

// ─── Augmenter ───────────────────────────────────────────────────────────────

var mutagenicStrength = core.Relic{
	Name: "Mutagenic Strength",
	Desc: "Start each combat with 3 Strength. At the end of your first turn, lose 3 Strength.",
}

// minDeckSize gates a choice on having enough cards to pay with.
func minDeckSize(n int) EventPrereq {
	return func(g *Game) bool {
		return g != nil && g.player != nil && len(g.player.Deck) >= n
	}
}

// NewAugmenterEvent — the drug dealer's three wares.
func NewAugmenterEvent() EventDef {
	return EventDef{
		Name:    "Augmenter",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:   "Test J.A.X.",
				Actions: []EventAction{GainNamedCards{name: "J.A.X.", count: 1}},
			},
			{
				Label:   "Become Test Subject",
				Prereq:  minDeckSize(2),
				Actions: []EventAction{TransformChosenDeckCard{}, TransformChosenDeckCard{}},
			},
			{
				Label:   "Ingest Mutagens",
				Actions: []EventAction{GainSpecificRelic{relic: mutagenicStrength}},
			},
		},
	}
}

// ─── Council of Ghosts ───────────────────────────────────────────────────────

// NewCouncilOfGhostsEvent — become one of them, at half your body.
func NewCouncilOfGhostsEvent() EventDef {
	return EventDef{
		Name:    "Council of Ghosts",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Accept",
				Description: "Lose 50% of your Max HP. Obtain 5 Apparitions.",
				Actions: []EventAction{
					LoseMaxHP{percent: 50},
					GainNamedCards{name: "Apparition", count: 5},
				},
			},
			{
				Label:       "Refuse",
				Description: "Nothing happens.",
			},
		},
	}
}

// ─── Vampires ────────────────────────────────────────────────────────────────

// NewVampiresEvent — trade your Strikes for Bites, paid in blood or in a vial.
func NewVampiresEvent() EventDef {
	return EventDef{
		Name:    "Vampires(?)",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Accept",
				Description: "Lose 30% of your Max HP. Your Strikes become 5 Bites.",
				Actions: []EventAction{
					LoseMaxHP{percent: 30},
					RemoveAllCardsNamed{name: "Strike"},
					GainNamedCards{name: "Bite", count: 5},
				},
			},
			{
				Label:       "Offer the Blood Vial",
				Description: "They would rather have the vial than your veins.",
				Prereq:      hasRelicPrereq("Blood Vial"),
				Actions: []EventAction{
					LoseNamedRelic{name: "Blood Vial"},
					RemoveAllCardsNamed{name: "Strike"},
					GainNamedCards{name: "Bite", count: 5},
				},
			},
			{
				Label:       "Refuse",
				Description: "Nothing happens.",
			},
		},
	}
}

// ─── Cursed Tome ─────────────────────────────────────────────────────────────

// cursedTomeRelics are the three books the tome can turn out to be. None of
// them has a behavior yet, so they are inert until one is written.
var cursedTomeRelics = []core.Relic{
	{Name: "Necronomicon", Desc: "The first Attack played each turn that costs 2 or more is played twice."},
	{Name: "Nilry's Codex", Desc: "At the end of your turn, you may shuffle 1 of 3 random cards into your draw pile."},
	{Name: "Enchiridion", Desc: "At the start of each combat, add a random Power card into your hand. It costs 0 for that turn."},
}

// cursedTomeReading runs the whole book: three pages at 1, 2 and 3 HP, then the
// choice of closing it (3 more HP, 9 in total) or taking it (10 more, 16 in
// total, and one of the three books). There is no way out once you start
// reading — "Leave" is only offered before the first page.
type cursedTomeReading struct{}

func (cursedTomeReading) String() string {
	return "Read all three pages (1, 2 then 3 HP), then choose to stop or take the book."
}

func (cursedTomeReading) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	for page, cost := range []uint{1, 2, 3} {
		fmt.Printf("  You turn to page %d. The words bite.\n", page+1)
		LoseHP{amount: cost}.Apply(g)
		if g.player.HP <= 0 {
			return
		}
	}

	fmt.Println("  The book lies open, waiting.")
	fmt.Println("    1. Stop — Lose 3 HP.")
	fmt.Println("    2. Take — Lose 10 HP. Obtain the book.")
	if g.Read(2) == 1 {
		LoseHP{amount: 3}.Apply(g)
		return
	}

	LoseHP{amount: 10}.Apply(g)
	if g.player.HP <= 0 {
		return
	}
	relic := cursedTomeRelics[g.rng.Intn(len(cursedTomeRelics))]
	GainSpecificRelic{relic: relic}.Apply(g)
}

// NewCursedTomeEvent — read it or leave it; there is no half-measure.
func NewCursedTomeEvent() EventDef {
	return EventDef{
		Name:    "Cursed Tome",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:   "Read",
				Actions: []EventAction{cursedTomeReading{}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

// ─── The Colosseum ───────────────────────────────────────────────────────────

// colosseumFight runs the two-stage arena: the slavers first, and only if they
// fall does the crowd offer the choice of walking away or facing the Taskmaster
// and the Gremlin Nob for the real prize.
type colosseumFight struct{}

func (colosseumFight) String() string {
	return "Fight the Blue and Red Slavers, then choose to flee or face the Taskmaster and Gremlin Nob."
}

func (colosseumFight) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	fmt.Println("  The gate rises. Two slavers step onto the sand.")
	g.runEventCombat([]*en.Enemy{en.NewBlueSlaver(g.rng), en.NewRedSlaver(g.rng)}, false)
	if g.player.HP <= 0 {
		return
	}

	fmt.Println("  The crowd bays for more.")
	fmt.Println("    1. COWARDICE — Nothing happens.")
	fmt.Println("    2. VICTORY — Fight the Taskmaster and a Gremlin Nob.")
	if g.Read(2) == 1 {
		fmt.Println("  You slip out through the gate you came in by.")
		return
	}

	// The second bout counts as an elite, so elite-triggered relics fire.
	g.runEventCombat([]*en.Enemy{en.NewTaskmaster(g.rng), en.NewGremlinNob(g.rng)}, true)
	if g.player.HP <= 0 {
		return
	}

	fmt.Println("  The crowd is yours, and so is the prize.")
	GainRandomRelicOfTier{tier: "rare"}.Apply(g)
	GainRandomRelicOfTier{tier: "uncommon"}.Apply(g)
	GainGold{amount: 100}.Apply(g)
}

// NewColosseumEvent — only above the guaranteed chest floor (row 9 of the act).
func NewColosseumEvent() EventDef {
	return EventDef{
		Name:    "The Colosseum",
		CanShow: minFloor(10),
		Choices: []EventChoice{
			{
				Label:   "Continue",
				Actions: []EventAction{colosseumFight{}},
			},
		},
	}
}

// ─── Masked Bandits ──────────────────────────────────────────────────────────

// redMask is a Special relic, so it is in no random pool: the bandit leader
// wearing it and the Tomb of Lord Red Mask are the only two ways to it.
var redMask = core.Relic{
	Name: "Red Mask",
	Desc: "At the start of each combat, apply 1 Weak to ALL enemies.",
}

// maskedBanditsFight is the fight itself plus its bespoke loot: the leader's
// mask and the purse they were going to take off you.
type maskedBanditsFight struct{}

func (maskedBanditsFight) String() string {
	return "Enter combat with Pointy, Romeo and Bear."
}

func (maskedBanditsFight) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	g.runEventCombat([]*en.Enemy{en.NewPointy(g.rng), en.NewRomeo(g.rng), en.NewBear(g.rng)}, false)
	if g.player.HP <= 0 {
		return
	}
	GainSpecificRelic{relic: redMask}.Apply(g)
	GainRandomGold{min: 25, max: 35}.Apply(g)
}

// NewMaskedBanditsEvent — hand over the purse, or keep it and fight for it.
func NewMaskedBanditsEvent() EventDef {
	return EventDef{
		Name:    "Masked Bandits",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Pay",
				Description: "Lose all your gold.",
				Actions:     []EventAction{LoseAllGold{}},
			},
			{
				Label:   "Fight",
				Actions: []EventAction{maskedBanditsFight{}},
			},
		},
	}
}

// LoseAllGold empties the purse — the bandits' price for letting you pass, and
// the Tomb of Lord Red Mask's price for the mask.
type LoseAllGold struct{}

func (LoseAllGold) String() string { return "Lose all your gold." }

func (LoseAllGold) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	lost := g.player.Gold
	g.player.Gold = 0
	fmt.Printf("  You part with all %d of your gold. (Gold: 0)\n", lost)
}

// GainRandomRelicOfTier grants a random relic from one rarity tier. The
// Colosseum's prize is stated as one rare and one uncommon, so it cannot use
// the usual weighted roll across all three tiers.
type GainRandomRelicOfTier struct{ tier string }

func (r GainRandomRelicOfTier) String() string {
	return fmt.Sprintf("Obtain a random %s relic.", r.tier)
}

func (r GainRandomRelicOfTier) Apply(g *Game) {
	if g == nil {
		return
	}
	var pool []core.Relic
	switch r.tier {
	case "rare":
		pool = g.rareCombatRelicPool()
	case "uncommon":
		pool = g.uncommonCombatRelicPool()
	default:
		pool = g.commonCombatRelicPool()
	}
	relic, ok := g.randomRelicFromPool("combat-"+r.tier, pool)
	if !ok {
		return
	}
	g.grantRelic(relic)
}

type ConditionalCurse struct {
	chancePercent int
	curseName     string
}

func (c ConditionalCurse) String() string {
	return fmt.Sprintf("%d%% chance to become Cursed: %s.", c.chancePercent, c.curseName)
}

func (c ConditionalCurse) Apply(g *Game) {
	if g == nil || g.rng == nil || c.curseName == "" || c.chancePercent <= 0 {
		return
	}
	if g.rng.Intn(100) < c.chancePercent {
		AddCurse{name: c.curseName}.Apply(g)
	}
}

func NewOldBeggarEvent() EventDef {
	return EventDef{
		Name:    "Old Beggar",
		CanShow: minGold(75),
		Choices: []EventChoice{
			{
				Label:       "Offer Gold",
				Description: "Pay 75 gold. Remove a card from your deck.",
				Actions: []EventAction{
					LoseGold{amount: 75},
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

func NewPleadingVagrantEvent() EventDef {
	return EventDef{
		Name:    "Pleading Vagrant",
		CanShow: minGold(75),
		Choices: []EventChoice{
			{
				Label:       "Offer Gold",
				Description: "Lose 85 gold. Obtain a random relic.",
				Prereq:      minGold(85),
				Actions: []EventAction{
					LoseGold{amount: 85},
					GainRandomRelic{},
				},
			},
			{
				Label:       "Rob",
				Description: "Obtain a random relic. Become Cursed: Shame.",
				Actions: []EventAction{
					GainRandomRelic{},
					AddCurse{name: "Shame"},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

func NewNestEvent() EventDef {
	return EventDef{
		Name:    "The Nest",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Smash and Grab",
				Description: "Gain 99 gold.",
				Actions:     []EventAction{GainGold{amount: 99}},
			},
			{
				Label:       "Stay in Line",
				Description: "Lose 6 HP. Obtain Ritual Dagger.",
				Actions: []EventAction{
					LoseHP{amount: 6},
					GainSpecificCard{card: core.CardData{
						Name:     "Ritual Dagger",
						Type:     core.TypeAttack,
						Rarity:   core.RarityRare,
						Cost:     1,
						CostPlus: 1,
						Desc:     "Deal 15 damage. If Fatal, permanently increase this card's damage by 3. Exhaust.",
						DescPlus: "Deal 15 damage. If Fatal, permanently increase this card's damage by 5. Exhaust.",
						Exhaust:  true,
					}},
				},
			},
		},
	}
}

func NewMausoleumEvent() EventDef {
	return EventDef{
		Name:    "The Mausoleum",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Open Coffin",
				Description: "50% chance to become Cursed: Writhe. Obtain a random relic.",
				Actions: []EventAction{
					ConditionalCurse{
						chancePercent: 50,
						curseName:     "Writhe",
					},
					GainRandomRelic{},
				},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}

// Shrines the City offers and the Exordium does not (data/act2.md). Match and
// Keep is listed by both acts, so it lives with the shared shrines instead.

// ─── Designer In-Spire ───────────────────────────────────────────────────────

// NewDesignerInSpireEvent — pay the designer to reshape the deck, or take a
// swing at them. Only shows with enough gold to afford the cheapest service.
//
// Each service does exactly one thing for a fixed price; the designer does not
// pick between two at random.
func NewDesignerInSpireEvent() EventDef {
	return EventDef{
		Name:    "Designer In-Spire",
		CanShow: minGold(75),
		Choices: []EventChoice{
			{
				Label:  "Adjustments",
				Prereq: minGold(40),
				Actions: []EventAction{
					LoseGold{amount: 40},
					UpgradeChosenDeckCard{},
				},
			},
			{
				Label:  "Clean Up",
				Prereq: minGold(60),
				Actions: []EventAction{
					LoseGold{amount: 60},
					RemoveChosenDeckCard{},
				},
			},
			{
				Label:  "Full Service",
				Prereq: minGold(90),
				Actions: []EventAction{
					LoseGold{amount: 90},
					RemoveChosenDeckCard{},
					UpgradeRandomDeckCards{count: 1},
				},
			},
			{
				Label:       "Punch",
				Description: "Take a swing at them.",
				Actions:     []EventAction{LoseHP{amount: 3}},
			},
		},
	}
}

// ─── Knowing Skull ───────────────────────────────────────────────────────────

// knowingSkullBaseHP is what one answer costs before the skull starts charging
// for repetition: a tenth of your Max HP, and never less than 6. The floor is
// the game's, and it is there so a Bloody Idol cannot turn "Riches?" into an
// infinite gold press at low Max HP.
func knowingSkullBaseHP(g *Game) uint {
	if g == nil || g.player == nil {
		return 6
	}
	return max(uint(6), g.player.MAX_HP/10)
}

// knowingSkullBargain runs the skull's whole conversation. Each answer costs HP,
// and asking the same question again costs 1 more than it did last time — each
// question keeps its own tally, so working through all three is cheaper than
// pressing any one of them. The event is a loop rather than a single choice: you
// keep asking until you leave or cannot afford to stay, and leaving costs the
// base price too.
type knowingSkullBargain struct{}

func (knowingSkullBargain) String() string {
	return "Trade HP for answers. Each answer costs 10% of your Max HP (at least 6), rising by 1 each time you ask it again."
}

func (knowingSkullBargain) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	base := knowingSkullBaseHP(g)
	asked := [3]uint{} // how often each question has been put to the skull
	for {
		cost := func(q int) uint { return base + asked[q] }

		fmt.Printf("  The skull grins. (Answers cost %d HP, and more the second time you ask.)\n", base)
		fmt.Printf("    1. Success?      — Lose %d HP. Obtain a random colorless card.\n", cost(0))
		fmt.Printf("    2. A Pick Me Up? — Lose %d HP. Obtain a random potion.\n", cost(1))
		fmt.Printf("    3. Riches?       — Lose %d HP. Gain 90 gold.\n", cost(2))
		fmt.Printf("    4. How do I leave? — Lose %d HP. The skull falls silent.\n", base)

		choice := g.Read(4)
		if choice == 4 {
			LoseHP{amount: base}.Apply(g)
			return
		}

		q := int(choice) - 1
		LoseHP{amount: cost(q)}.Apply(g)
		if g.player.HP <= 0 {
			return
		}
		// Asking again is what makes it dearer, so the tally is per question.
		asked[q]++

		switch choice {
		case 1:
			GainRandomColorlessCard{}.Apply(g)
		case 2:
			GainRandomPotions{count: 1}.Apply(g)
		case 3:
			GainGold{amount: 90}.Apply(g)
		}
	}
}

// GainRandomColorlessCard adds one random uncommon colorless card — the
// skull's answer to "Success?".
type GainRandomColorlessCard struct{}

func (GainRandomColorlessCard) String() string {
	return "Obtain a random colorless card."
}

func (GainRandomColorlessCard) Apply(g *Game) {
	if g == nil || g.catalog == nil || g.rng == nil {
		return
	}
	pool := make([]core.CardData, 0, len(g.catalog.Colorless))
	for _, cd := range g.catalog.Colorless {
		if cd.Rarity == core.RarityUncommon {
			pool = append(pool, cd)
		}
	}
	if len(pool) == 0 {
		return
	}
	data := pool[g.rng.Intn(len(pool))]
	g.AddCardToDeck(core.NewCard(data, core.ResolveCardEffect(data.Name)))
	fmt.Printf("  Added %s to your deck.\n", data.Name)
}

// NewKnowingSkullEvent — only worth approaching with the HP to pay for answers.
func NewKnowingSkullEvent() EventDef {
	return EventDef{
		Name: "Knowing Skull",
		CanShow: func(g *Game) bool {
			return g != nil && g.player != nil && g.player.HP > 12
		},
		Choices: []EventChoice{
			{
				Label:   "Ask",
				Actions: []EventAction{knowingSkullBargain{}},
			},
		},
	}
}

// ─── N'Loth ──────────────────────────────────────────────────────────────────

var nlothsGift = core.Relic{
	Name: "N'loth's Gift",
	Desc: "Triple the chance of finding Rare cards from combat rewards.",
}

// nlothOffer picks two of your relics at random and lets you feed one to
// N'loth for the Gift. The pair is chosen when the offer is made, so you
// cannot shop the whole collection.
type nlothOffer struct{}

func (nlothOffer) String() string {
	return "N'loth eyes two of your relics; give one up for N'loth's Gift."
}

func (nlothOffer) Apply(g *Game) {
	if g == nil || g.player == nil || g.rng == nil || len(g.player.Relics) < 2 {
		return
	}

	// Two distinct relics, drawn at random.
	i := g.rng.Intn(len(g.player.Relics))
	j := g.rng.Intn(len(g.player.Relics) - 1)
	if j >= i {
		j++
	}
	first, second := g.player.Relics[i], g.player.Relics[j]

	fmt.Println("  N'loth gestures at two of your relics.")
	fmt.Printf("    1. Offer %s.\n", first.Name)
	fmt.Printf("    2. Offer %s.\n", second.Name)
	fmt.Println("    3. Leave — Nothing happens.")

	choice := g.Read(3)
	if choice == 3 {
		return
	}

	give := first
	if choice == 2 {
		give = second
	}
	LoseNamedRelic{name: give.Name}.Apply(g)
	GainSpecificRelic{relic: nlothsGift}.Apply(g)
}

// NewNlothEvent — needs two relics to have anything to bargain with.
func NewNlothEvent() EventDef {
	return EventDef{
		Name: "N'loth",
		CanShow: func(g *Game) bool {
			return g != nil && g.player != nil && len(g.player.Relics) >= 2
		},
		Choices: []EventChoice{
			{
				Label:   "Approach",
				Actions: []EventAction{nlothOffer{}},
			},
		},
	}
}

type ConditionalGold struct {
	chancePercent int
	amount        int
}

func (c ConditionalGold) String() string {
	return fmt.Sprintf("%d%% chance to gain %d gold.", c.chancePercent, c.amount)
}

func (c ConditionalGold) Apply(g *Game) {
	if g == nil || g.rng == nil || c.amount <= 0 || c.chancePercent <= 0 {
		return
	}
	if g.rng.Intn(100) < c.chancePercent {
		GainGold{amount: c.amount}.Apply(g)
	}
}

type DuplicateChosenDeckCard struct{}

func (d DuplicateChosenDeckCard) String() string {
	return "Duplicate a card in your deck."
}

func (d DuplicateChosenDeckCard) Apply(g *Game) {
	if g == nil || g.player == nil || len(g.player.Deck) == 0 {
		return
	}
	idx := g.chooseDeckCard("  Choose a card to duplicate:", "", anyDeckCard)
	if idx < 0 || idx >= len(g.player.Deck) {
		return
	}
	copyCard := duplicateDeckCard(g.player.Deck[idx])
	if g.addCardToDeck(copyCard) {
		fmt.Printf("  Duplicated %s.\n", copyCard.Name)
	}
}

func NewJoustEvent() EventDef {
	return EventDef{
		Name:    "The Joust",
		CanShow: minGold(50),
		Choices: []EventChoice{
			{
				Label:       "Bet on Murderer",
				Description: "Lose 50 gold. 70% chance to gain 100 gold.",
				Actions: []EventAction{
					LoseGold{amount: 50},
					ConditionalGold{
						chancePercent: 70,
						amount:        100,
					},
				},
			},
			{
				Label:       "Bet on Owner",
				Description: "Lose 50 gold. 30% chance to gain 250 gold.",
				Actions: []EventAction{
					LoseGold{amount: 50},
					ConditionalGold{
						chancePercent: 30,
						amount:        250,
					},
				},
			},
		},
	}
}

func NewDuplicatorEvent() EventDef {
	return EventDef{
		Name:    "Duplicator",
		CanShow: alwaysAvailable,
		Choices: []EventChoice{
			{
				Label:       "Pray",
				Description: "Duplicate a card in your deck.",
				Actions:     []EventAction{DuplicateChosenDeckCard{}},
			},
			{
				Label:       "Leave",
				Description: "Nothing happens.",
			},
		},
	}
}
