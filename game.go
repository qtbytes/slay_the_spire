package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

func (g *Game) CurrentPotions() []core.Potion {
	if g == nil || g.player == nil {
		return nil
	}
	return g.player.Potions
}

func (g *Game) PotionSummary() string {
	potions := g.CurrentPotions()
	if len(potions) == 0 {
		return "0/3"
	}

	parts := make([]string, 0, len(potions))
	for _, potion := range potions {
		if potion.Name == "" {
			continue
		}
		parts = append(parts, potion.Name)
	}
	if len(parts) == 0 {
		return "0/3"
	}
	return fmt.Sprintf("%d/3 [%s]", len(potions), strings.Join(parts, ", "))
}

func (g *Game) AddPotion(potion core.Potion) bool {
	if g == nil || g.player == nil || potion.Name == "" {
		return false
	}
	if len(g.player.Potions) >= 3 {
		fmt.Printf("  Potion belt is full. Could not obtain %s.\n", potion.Name)
		return false
	}
	g.player.Potions = append(g.player.Potions, potion)
	fmt.Printf("  Obtained potion: %s.\n", potion.Name)
	return true
}

func (g *Game) RemovePotionAt(idx int) bool {
	if g == nil || g.player == nil {
		return false
	}
	next, ok := core.RemovePotionAt(g.player.Potions, idx)
	if !ok {
		return false
	}
	removed := g.player.Potions[idx]
	g.player.Potions = next
	fmt.Printf("  Removed potion: %s.\n", removed.Name)
	return true
}

func (g *Game) randomPotion() core.Potion {
	if g == nil || g.rng == nil {
		return core.Potion{}
	}
	return core.RandomPotion(g.rng)
}

func (g *Game) usePotion(idx int) bool {
	if g == nil || g.player == nil || idx < 0 || idx >= len(g.player.Potions) {
		return false
	}

	potion := g.player.Potions[idx]
	used := false

	switch potion.Name {
	case "Block Potion":
		g.player.GainBlock(12)
		used = true
	case "Blood Potion":
		g.Heal(int(g.player.MAX_HP) / 5)
		used = true
	case "Dexterity Potion":
		g.player.ApplyBuff(g.player, core.BuffDexterity, 2)
		used = true
	case "Energy Potion":
		g.GainEnergy(2)
		used = true
	case "Explosive Potion":
		for _, foe := range g.foes {
			g.dealRawDamageToEnemy(&foe.Role, 10)
		}
		g.checkSplits()
		g.removeDead()
		used = true
	case "Fear Potion":
		target := g.chooseTarget()
		if target == nil {
			return false
		}
		g.player.ApplyBuff(target, core.BuffVulnerable, 3)
		used = true
	case "Fire Potion":
		target := g.chooseTarget()
		if target == nil {
			return false
		}
		g.dealRawDamageToEnemy(target, 20)
		g.checkSplits()
		g.removeDead()
		used = true
	case "Flex Potion":
		g.player.ApplyBuff(g.player, core.BuffStrength, 5)
		g.player.TempStrengthLoss += 5
		used = true
	case "Power Potion":
		offers := make([]*core.Card, 0, 3)
		for len(offers) < 3 {
			card := g.RandomPowerCard()
			if card == nil {
				break
			}
			card.SetTempCost(0)
			offers = append(offers, card)
		}
		if len(offers) == 0 {
			return false
		}
		fmt.Println("  Choose 1 of 3 random Power cards to add into your hand:")
		for i, card := range offers {
			name := card.Name
			desc := card.Desc
			if card.Upgraded {
				name += "+"
				desc = card.DescPlus
			}
			fmt.Printf("    %d. [%d] %-20s %s\n", i+1, card.EffectiveCost(), name, desc)
		}
		fmt.Printf("    %d. Skip\n", len(offers)+1)
		choice := g.Read(uint8(len(offers) + 1))
		if choice >= 1 && choice <= uint(len(offers)) {
			g.AddCardToHand(offers[choice-1])
			used = true
		}
	case "Skill Potion":
		offers := make([]*core.Card, 0, 3)
		for len(offers) < 3 {
			card := g.RandomSkillCard()
			if card == nil {
				break
			}
			card.SetTempCost(0)
			offers = append(offers, card)
		}
		if len(offers) == 0 {
			return false
		}
		fmt.Println("  Choose 1 of 3 random Skill cards to add into your hand:")
		for i, card := range offers {
			name := card.Name
			desc := card.Desc
			if card.Upgraded {
				name += "+"
				desc = card.DescPlus
			}
			fmt.Printf("    %d. [%d] %-20s %s\n", i+1, card.EffectiveCost(), name, desc)
		}
		fmt.Printf("    %d. Skip\n", len(offers)+1)
		choice := g.Read(uint8(len(offers) + 1))
		if choice >= 1 && choice <= uint(len(offers)) {
			g.AddCardToHand(offers[choice-1])
			used = true
		}
	case "Strength Potion":
		g.player.ApplyBuff(g.player, core.BuffStrength, 2)
		used = true
	case "Swift Potion":
		g.drawCards(3)
		used = true
	case "Weak Potion":
		target := g.chooseTarget()
		if target == nil {
			return false
		}
		g.player.ApplyBuff(target, core.BuffWeak, 3)
		used = true
	default:
		return false
	}

	if !used {
		return false
	}
	g.RemovePotionAt(idx)
	fmt.Printf("  Used potion: %s.\n", potion.Name)
	return true
}

func (g *Game) randomPotionOffers(count int) []core.Potion {
	if g == nil || g.rng == nil || count <= 0 {
		return nil
	}
	pool := core.BasicPotionPool()
	if len(pool) == 0 {
		return nil
	}

	offers := make([]core.Potion, 0, count)
	used := make(map[string]bool, count)
	for len(offers) < count && len(used) < len(pool) {
		potion := pool[g.rng.Intn(len(pool))]
		if used[potion.Name] {
			continue
		}
		used[potion.Name] = true
		offers = append(offers, potion)
	}
	return offers
}

func (g *Game) choosePotionOffer(prompt string, offers []core.Potion, allowSkip bool) int {
	if len(offers) == 0 {
		return -1
	}
	fmt.Println(prompt)
	for i, potion := range offers {
		fmt.Printf("    %d. %s\n", i+1, potion)
	}
	limit := len(offers)
	if allowSkip {
		limit++
		fmt.Printf("    %d. Skip\n", limit)
	}
	choice := int(g.Read(uint8(limit))) - 1
	if allowSkip && choice == len(offers) {
		return -1
	}
	return choice
}

func (g *Game) choosePotionFromInventory(prompt string, allowSkip bool) int {
	if g == nil || g.player == nil || len(g.player.Potions) == 0 {
		return -1
	}
	fmt.Println(prompt)
	for i, potion := range g.player.Potions {
		fmt.Printf("    %d. %s\n", i+1, potion)
	}
	limit := len(g.player.Potions)
	if allowSkip {
		limit++
		fmt.Printf("    %d. Skip\n", limit)
	}
	choice := int(g.Read(uint8(limit))) - 1
	if allowSkip && choice == len(g.player.Potions) {
		return -1
	}
	return choice
}

func (g *Game) randomShopRelic() (core.Relic, bool) {
	pool := g.shopRelicPool()
	if len(pool) == 0 {
		return core.Relic{}, false
	}

	available := make([]core.Relic, 0, len(pool))
	for _, relic := range pool {
		if !core.HasRelic(g.player.Relics, relic.Name) {
			available = append(available, relic)
		}
	}
	if len(available) == 0 {
		return core.Relic{}, false
	}
	return available[g.rng.Intn(len(available))], true
}

func (g *Game) randomFaceRelic() core.Relic {
	faces := []core.Relic{
		{Name: "Cultist Headpiece", Desc: "You feel more talkative."},
		{Name: "Face of Cleric", Desc: "The face smiles benevolently."},
		{Name: "Gremlin Visage", Desc: "Start each combat with 1 Weak."},
		{Name: "N'Loth's Hungry Face", Desc: "The face looks hungry."},
		{Name: "Ssserpent Head", Desc: "Whenever you enter a ? room, gain 50 Gold."},
	}
	return faces[g.rng.Intn(len(faces))]
}

func (g *Game) availableAct1Events() []Act1EventDef {
	all := EasyAct1Events()
	available := make([]Act1EventDef, 0, len(all))
	for _, event := range all {
		if event.CanShow == nil || event.CanShow(g) {
			available = append(available, event)
		}
	}
	return available
}

func (g *Game) randomAct1Event() Act1EventDef {
	events := g.availableAct1Events()
	if len(events) == 0 {
		return Act1EventDef{}
	}
	return events[g.rng.Intn(len(events))]
}

func (g *Game) removeDeckCardAt(idx int) bool {
	if idx < 0 || idx >= len(g.player.Deck) {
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
	g.player.Deck[idx] = newCard
	fmt.Printf("  Transformed %s into %s.\n", oldCard.Name, newCard.Name)
	return true
}

func (g *Game) chooseDeckCard(prompt string, allowSkip bool, requireUpgradeable bool) int {
	if len(g.player.Deck) == 0 {
		return -1
	}

	options := make([]int, 0, len(g.player.Deck))
	fmt.Println(prompt)
	for i, c := range g.player.Deck {
		if requireUpgradeable && c.Upgraded {
			continue
		}
		options = append(options, i)
		name := c.Name
		desc := c.Desc
		cost := c.EffectiveCost()
		if c.Upgraded {
			name += "+"
			desc = c.DescPlus
		}
		fmt.Printf("    %d. [%d] %-20s %s\n", len(options), cost, name, desc)
	}

	if len(options) == 0 {
		return -1
	}

	limit := len(options)
	if allowSkip {
		limit++
		fmt.Printf("    %d. Skip\n", limit)
	}

	choice := int(g.Read(uint8(limit))) - 1
	if allowSkip && choice == len(options) {
		return -1
	}
	return options[choice]
}

func (g *Game) runAct1Event() {
	event := g.randomAct1Event()
	if len(event.Choices) == 0 {
		fmt.Println("  You encounter a mysterious shrine. (Events not yet implemented)")
		return
	}

	choices := event.Choices
	if event.Name == "We Meet Again" {
		filtered := make([]Act1EventChoice, 0, len(event.Choices))
		for _, choice := range event.Choices {
			switch choice.Label {
			case "Give Potion":
				if len(g.CurrentPotions()) > 0 {
					filtered = append(filtered, choice)
				}
			case "Give Gold":
				if g.Gold >= 50 {
					filtered = append(filtered, choice)
				}
			case "Give Card":
				hasValidCard := false
				for _, c := range g.player.Deck {
					if c.Rarity != core.RarityBasic && c.Type != core.TypeCurse {
						hasValidCard = true
						break
					}
				}
				if hasValidCard {
					filtered = append(filtered, choice)
				}
			default:
				filtered = append(filtered, choice)
			}
		}
		choices = filtered
	}

	if len(choices) == 0 {
		fmt.Println("  Nothing here seems available right now.")
		return
	}

	fmt.Printf("  Event: %s\n", event.Name)
	if len(g.CurrentPotions()) > 0 {
		fmt.Printf("  Potions: %s\n", g.PotionSummary())
	}
	for i, choice := range choices {
		desc := choice.Description
		if desc == "" {
			desc = "Nothing happens."
		}
		fmt.Printf("    %d. %s — %s\n", i+1, choice.Label, desc)
	}

	choiceIdx := int(g.Read(uint8(len(choices)))) - 1
	choice := choices[choiceIdx]
	desc := choice.Description
	if desc == "" {
		desc = "Nothing happens."
	}
	fmt.Printf("  Chose: %s — %s\n", choice.Label, desc)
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
	catalog *CardCatalog

	// per-turn / per-combat relic bookkeeping
	playedAttackThisTurn bool
	playedSkillThisTurn  bool
	playedPowerThisTurn  bool
	toolboxPending       bool
	queuedInputs         []uint
	strangeSpoonOverride *bool

	// per-combat card state
	energy    int
	maxEnergy int

	// combat bookkeeping
	lastAttackFatal           bool
	lastAttackUnblockedDamage int
	lastPlayedCard            *core.Card
	lastCardExhausted         *core.Card
	currentEnemyAttacker      *en.Enemy
	attackCards               []core.CardData

	// previous-turn player debuff snapshots
	prevPlayerWeakCount       uint
	prevPlayerVulnerableCount uint
	prevPlayerFrailCount      uint
	prevPlayerEntangleCount   uint

	// act map state
	actMap       *ActMap
	mapVisited   map[[2]int]bool
	mapNextFloor int
	mapNextCols  []int
	eventRamp    *EventRampState

	// gold carried by the player
	Gold int

	// shop state
	shopRemoveCost int

	// combat reward / relic state
	lastCombatWasElite bool
	neowsLamentCharges int
}

func (g *Game) SetDrawPile(cards []*core.Card) {
	g.player.DrawPile = cards
}

func (g *Game) GainGold(amount int) {
	if amount <= 0 {
		return
	}
	g.Gold += amount
	fmt.Printf("  Gained %d gold. (Gold: %d)\n", amount, g.Gold)
}

func (g *Game) select_role() {
	fmt.Println("Select a role:\n  1. Ironclad  2. Silent  3. Defect  4. Watcher")
	roleID := g.Read(4)
	switch roleID {
	case 1:
		ic := NewIronclad(g.catalog)
		g.player = &ic.Role
	default:
		fmt.Println("Only Ironclad is currently supported.")
		ic := NewIronclad(g.catalog)
		g.player = &ic.Role
	}
	fmt.Printf("You selected %v\n", g.player)
}

// https://slay-the-spire.fandom.com/wiki/Neow
func (g *Game) start_event() {
	fmt.Println("Select a start option:")
	var startEvent []Event
	if !g.successd {
		startEvent = append(startEvent, Event{Actions: []EventAction{AddMaxHP{}}})
		startEvent = append(startEvent, Event{Actions: []EventAction{NeowsBlessing{}}})
	}
	for i, event := range startEvent {
		if len(event.Actions) == 1 {
			switch event.Actions[0].(type) {
			case AddMaxHP:
				amt := 0
				switch g.player.Name {
				case "Ironclad":
					amt = 7
				case "Silent":
					amt = 6
				case "Defect":
					amt = 5
				case "Watcher":
					amt = 6
				}
				if amt > 0 {
					fmt.Printf("  %d. Increase Max HP by %d.\n", i+1, amt)
					continue
				}
			}
		}
		fmt.Printf("  %d. %v\n", i+1, event)
	}
	option := g.Read(uint8(len(startEvent))) - 1
	startEvent[option].Apply(g)
}

// ─── Act navigation ───────────────────────────────────────────────────────────

// runAct1 generates the Act 1 map and walks the player through it room by room.
func (g *Game) runAct1() {
	fmt.Println("\n═══ Act 1: The Exordium ═══")
	g.Gold = 99 // starting gold
	if core.HasRelic(g.player.Relics, "Neow's Lament") && g.neowsLamentCharges == 0 {
		g.neowsLamentCharges = 3
	}

	g.mapVisited = make(map[[2]int]bool)
	g.eventRamp = NewEventRampState()
	g.actMap = GenerateAct1(g.rng)

	// Show initial map with starting columns highlighted as {X}.
	startCols := g.actMap.StartingCols()
	g.mapNextFloor = 0
	g.mapNextCols = startCols
	g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)

	current := g.chooseNextRoom(0, startCols)
	if g.player.HP <= 0 {
		return
	}

	for {
		g.floor = uint8(current.Floor + 1)

		// Mark current room as visited; pre-compute exits for mid-combat map view.
		g.mapVisited[[2]int{current.Floor, current.Col}] = true
		nextCols := append([]int(nil), current.Next...)
		sort.Ints(nextCols)
		g.mapNextFloor = current.Floor + 1
		g.mapNextCols = nextCols

		g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)
		fmt.Printf("  ── Floor %d: %s ──\n", g.floor, current.Type)
		g.enterRoom(current)

		if g.player.HP <= 0 {
			fmt.Println("\nYou have been defeated.")
			return
		}

		// After the last playable floor, fight the boss.
		if current.Floor+1 >= g.actMap.Floors {
			g.runBoss()
			if g.player.HP <= 0 {
				fmt.Println("\nYou have been defeated.")
			} else {
				fmt.Println("\nAct 1 complete!")
			}
			return
		}

		// Show updated map then let the player explicitly choose next room.
		g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)
		current = g.chooseNextRoom(current.Floor+1, nextCols)
		if g.player.HP <= 0 {
			return
		}
	}
}

// chooseNextRoom shows the player the available nodes at `floor` limited to
// `cols` and returns the chosen one. Always prompts — never auto-selects.
func (g *Game) chooseNextRoom(floor int, cols []int) *MapNode {
	var options []*MapNode
	for _, col := range cols {
		if n := g.actMap.NodeAt(floor, col); n != nil {
			options = append(options, n)
		}
	}

	fmt.Printf("\n  Choose your path to Floor %d:\n", floor+1)
	for i, n := range options {
		fmt.Printf("    %d. %s\n", i+1, n.Type)
	}
	choice := g.Read(uint8(len(options)))
	return options[choice-1]
}

// enterRoom dispatches to the correct handler for the node's room type.
// Unknown (Event) rooms are resolved first, then the resolved type is run.
func (g *Game) enterRoom(node *MapNode) {
	roomType := node.Type
	if roomType == RoomEvent {
		if core.HasRelic(g.player.Relics, "Ssserpent Head") {
			g.Gold += 50
			fmt.Printf("  Ssserpent Head grants 50 Gold. (Gold: %d)\n", g.Gold)
		}
		if g.eventRamp != nil {
			resolved := g.eventRamp.Resolve(g.rng)
			fmt.Printf("  The unknown room reveals: %s!\n", resolved)
			roomType = resolved
		}
	}

	switch roomType {
	case RoomMonster:
		g.runMonsterRoom(false)
	case RoomElite:
		g.runMonsterRoom(true)
	case RoomRest:
		g.runRestSite()
	case RoomShop:
		g.runShop()
	case RoomTreasure:
		g.runTreasure()
	case RoomEvent:
		g.runAct1Event()
	}
}

// ─── Room handlers ────────────────────────────────────────────────────────────

func (g *Game) runMonsterRoom(elite bool) {
	g.lastCombatWasElite = elite
	if elite {
		fmt.Println("\n  ⚠  An elite enemy blocks your path!")
		g.foes = g.spawnEliteEncounter()
	} else if g.floor <= 3 {
		g.foes = g.spawnFirstThreeEncounter()
	} else {
		g.foes = g.spawnRemainingEncounter()
	}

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
	g.runCombat()
}

// ── Encounter spawners ────────────────────────────────────────────────────────

// spawnFirstThreeEncounter picks from the First Three Encounters pool.
// Weights from act1.md: Cultist 2, Jaw Worm 2, 2 Louse 2, Small Slimes 2.
func (g *Game) spawnFirstThreeEncounter() []*en.Enemy {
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

// spawnEliteEncounter picks from the three Act 1 Elite encounters (equal weight).
func (g *Game) spawnEliteEncounter() []*en.Enemy {
	switch g.rng.Intn(3) {
	case 0:
		return []*en.Enemy{en.NewGremlinNob(g.rng)}
	case 1:
		return []*en.Enemy{en.NewLagavulin(g.rng)}
	default:
		return en.NewThreeSentries(g.rng)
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

// runRestSite lets the player rest (heal 30 % max HP) or smith (upgrade a card).
func (g *Game) runRestSite() {
	fmt.Println("\n  ── Rest Site ──")
	fmt.Println("    1. Rest  — Heal 30% of your max HP")
	fmt.Println("    2. Smith — Upgrade a card")

	choice := g.Read(2)
	switch choice {
	case 1:
		heal := g.player.MAX_HP * 30 / 100
		if heal == 0 {
			heal = 1
		}
		g.player.HP = min(g.player.HP+heal, g.player.MAX_HP)
		fmt.Printf("  You rest and recover. %v\n", g.player)
	case 2:
		if len(g.player.Deck) == 0 {
			fmt.Println("  No cards to upgrade.")
			return
		}
		fmt.Println("  Choose a card to upgrade:")
		for i, c := range g.player.Deck {
			name := c.Name
			desc := c.Desc
			cost := c.EffectiveCost()
			if c.Upgraded {
				name += "+"
				desc = c.DescPlus
			}
			fmt.Printf("    %d. [%d] %-20s %s\n", i+1, cost, name, desc)
		}
		idx := int(g.Read(uint8(len(g.player.Deck)))) - 1
		g.UpgradeDeckCard(idx)
		if g.player.Deck[idx].Name == "Searing Blow" {
			upgradeCount := 0
			if g.player.Deck[idx].Upgraded {
				upgradeCount = 1
			}
			if g.player.Deck[idx].Misc > 0 {
				upgradeCount = 1
				remaining := g.player.Deck[idx].Misc
				step := 4
				for remaining >= step {
					remaining -= step
					upgradeCount++
					step++
				}
			}
			g.player.Deck[idx].Misc += upgradeCount + 3
			fmt.Printf("  Searing Blow grows stronger. (+%d total bonus damage)\n", g.player.Deck[idx].Misc)
		}
	}
}

// runTreasure stubs the chest interaction.
func (g *Game) runTreasure() {
	fmt.Println("\n  ── Treasure ──")
	fmt.Println("  You pry open a chest.  (Relic rewards not yet implemented)")
}

// runBoss runs one of the three real Act 1 boss encounters:
// Slime Boss, Hexaghost, or The Guardian.
func (g *Game) runBoss() {
	fmt.Println("\n═══ Boss Encounter ═══")
	fmt.Println("  A massive creature blocks the path to Act 2!")

	var boss *en.Enemy
	switch g.rng.Intn(3) {
	case 0:
		boss = en.NewSlimeBoss(g.rng)
	case 1:
		boss = en.NewHexaghost(g.rng)
	default:
		boss = en.NewGuardian(g.rng)
	}

	fmt.Printf("  Boss: %s\n", boss.Name)

	g.foes = []*en.Enemy{boss}
	g.initCombat()
	g.runCombat()
	g.foes = nil
}
