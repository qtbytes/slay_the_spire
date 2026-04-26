package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"golang.org/x/term"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

// the floor you meet boss

const keyEndTurn = 'e'
const keyQuit = 'q'
const keyMap = 'm'
const keyDeck = 'd'
const keyDrawPile = 'p'
const keyDiscardPile = 'i'
const keyExhaustPile = 'x'

type Game struct {
	// you have climbed to which floor
	floor uint8
	// you can choose from 4 roles
	role *core.Role
	foes []*en.Enemy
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
	drawPile    []*core.Card
	hand        []*core.Card
	discardPile []*core.Card
	exhaustPile []*core.Card
	energy      int
	maxEnergy   int

	// combat bookkeeping
	lastAttackFatal           bool
	lastAttackUnblockedDamage int
	lastPlayedCard            *core.Card
	lastCardExhausted         *core.Card
	currentEnemyAttacker      *en.Enemy
	attackCards               []core.CardData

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

// ReadKey puts stdin into raw mode, reads exactly one byte, restores the terminal,
// and returns the byte. Uppercase letters are normalised to lowercase.
func (g *Game) ReadKey() byte {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "term.MakeRaw: %v\n", err)
		os.Exit(1)
	}
	defer term.Restore(fd, old)

	b := make([]byte, 1)
	if _, err := os.Stdin.Read(b); err != nil {
		fmt.Fprintf(os.Stderr, "stdin read: %v\n", err)
		os.Exit(1)
	}
	// normalise uppercase → lowercase so callers only check one case
	if b[0] >= 'A' && b[0] <= 'Z' {
		b[0] += 'a' - 'A'
	}
	return b[0]
}

// Read waits for a numeric choice in [1..limit] and returns its value.
// Supports multi-digit input for menus with more than 9 options.
// Global keys are handled inline while waiting:
//   - 'm' shows the act map (if available)
//   - 'q' sets player HP to 0 (quit signal) and returns 1
func (g *Game) Read(limit uint8) uint {
	if len(g.queuedInputs) > 0 {
		choice := g.queuedInputs[0]
		g.queuedInputs = g.queuedInputs[1:]
		if choice >= 1 && choice <= uint(limit) {
			return choice
		}
		fmt.Fprintf(os.Stderr, "(queued choice %d out of range 1–%d)\n", choice, limit)
		return 1
	}

	for {
		key := g.ReadKey()
		switch {
		case key == keyMap && g.actMap != nil:
			g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)
			continue
		case key == keyDeck:
			g.printDeckView()
			continue
		case key == keyDrawPile:
			g.printPileView("Draw Pile", g.drawPile, core.HasRelic(g.role.Relics, "Frozen Eye"))
			continue
		case key == keyDiscardPile:
			g.printPileView("Discard Pile", g.discardPile, true)
			continue
		case key == keyExhaustPile:
			g.printPileView("Exhaust Pile", g.exhaustPile, true)
			continue
		case key == keyQuit:
			g.role.HP = 0
			return 1 // sentinel; callers must check g.role.HP
		case key < '0' || key > '9':
			fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
			continue
		}

		choice := uint(key - '0')
		if choice == 0 {
			fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
			continue
		}

		if limit >= 10 {
			for {
				next := g.ReadKey()
				switch {
				case next == keyMap && g.actMap != nil:
					g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)
					continue
				case next == keyDeck:
					g.printDeckView()
					continue
				case next == keyDrawPile:
					g.printPileView("Draw Pile", g.drawPile, core.HasRelic(g.role.Relics, "Frozen Eye"))
					continue
				case next == keyDiscardPile:
					g.printPileView("Discard Pile", g.discardPile, true)
					continue
				case next == keyExhaustPile:
					g.printPileView("Exhaust Pile", g.exhaustPile, true)
					continue
				case next == keyQuit:
					g.role.HP = 0
					return 1
				case next >= '0' && next <= '9':
					candidate := choice*10 + uint(next-'0')
					if candidate <= uint(limit) {
						choice = candidate
					}
					return choice
				default:
					return choice
				}
			}
		}

		if choice <= uint(limit) {
			return choice
		}
		fmt.Fprintf(os.Stderr, "(press 1–%d)\n", limit)
	}
}

// initCombat copies the deck into a freshly shuffled draw pile and
// resets all per-fight card state. Call once at the start of each combat.
func (g *Game) initCombat() {
	g.drawPile = make([]*core.Card, len(g.role.Deck))
	copy(g.drawPile, g.role.Deck)
	core.Shuffle(g.rng, g.drawPile)
	g.hand = nil
	g.discardPile = nil
	g.exhaustPile = nil
	g.role.DrawPile = &g.drawPile
	g.role.Hand = &g.hand
	g.role.DiscardPile = &g.discardPile
	g.role.ExhaustPile = &g.exhaustPile
	g.playedAttackThisTurn = false
	g.playedSkillThisTurn = false
	g.playedPowerThisTurn = false
	g.toolboxPending = core.HasRelic(g.role.Relics, "Toolbox")
	g.lastAttackFatal = false
	g.lastAttackUnblockedDamage = 0
	g.lastPlayedCard = nil
	g.lastCardExhausted = nil
	g.currentEnemyAttacker = nil
	g.attackCards = g.attackCards[:0]
	for _, c := range g.role.Pool.Common {
		if c.Type == core.TypeAttack {
			g.attackCards = append(g.attackCards, c)
		}
	}
	for _, c := range g.role.Pool.Uncommon {
		if c.Type == core.TypeAttack {
			g.attackCards = append(g.attackCards, c)
		}
	}
	for _, c := range g.role.Pool.Rare {
		if c.Type == core.TypeAttack {
			g.attackCards = append(g.attackCards, c)
		}
	}

	g.role.Block = 0
	g.role.FrailCount = 0
	g.role.WeakCount = 0
	g.role.VulnerableCount = 0
	g.role.Ritual = 0
	g.role.EntangleCount = 0
	g.role.ArtifactCount = 0
	g.role.Strength = 0
	g.role.Dexterity = 0
	g.role.Focus = 0
	g.role.TempStrengthLoss = 0
	g.role.CannotDrawThisTurn = false
	g.role.HPDamageTakenThisCombat = 0
	g.role.ArmamentsAllThisCombat = false
	g.role.DarkEmbrace = 0
	g.role.CombustDamage = 0
	g.role.Metallicize = 0
	g.role.FeelNoPain = 0
	g.role.FireBreathing = 0
	g.role.FlameBarrier = 0
	g.role.Rage = 0
	g.role.Rupture = 0
	g.role.Evolve = 0
	g.role.Juggernaut = 0
	g.role.DemonForm = 0
	g.role.Berserk = 0
	g.role.DoubleTapCharges = 0
	g.role.Barricade = false
	g.role.Brutality = false
	g.role.Corruption = false

	g.role.OnCardExhausted = nil
	g.role.OnCardDrawn = nil
	g.role.OnGainBlock = nil
	g.role.OnLoseHP = nil
	g.role.OnAttacked = nil

	if core.HasRelic(g.role.Relics, "Clockwork Souvenir") {
		g.role.ApplyBuff(core.BuffArtifact, 1)
	}
	if core.HasRelic(g.role.Relics, "Sling of Courage") && g.lastCombatWasElite {
		g.role.ApplyBuff(core.BuffStrength, 2)
	}

	g.installCombatHooks()

	if g.toolboxPending {
		g.resolveToolbox()
	}
}

// installCombatHooks wires player-side combat hooks used by Ironclad cards.
func (g *Game) installCombatHooks() {
	g.role.OnCardExhausted = func() {
		if g.role.FeelNoPain > 0 {
			g.role.GainBlock(uint(g.role.FeelNoPain))
			fmt.Printf("  Feel No Pain grants %d Block.\n", g.role.FeelNoPain)
		}
		if g.role.DarkEmbrace > 0 {
			g.drawCards(g.role.DarkEmbrace)
			fmt.Printf("  Dark Embrace draws %d card(s).\n", g.role.DarkEmbrace)
		}
	}

	g.role.OnCardDrawn = func(c *core.Card) {
		if c == nil {
			return
		}
		if c.Type == core.TypeStatus && g.role.Evolve > 0 {
			g.drawCards(g.role.Evolve)
			fmt.Printf("  Evolve draws %d card(s).\n", g.role.Evolve)
		}
		if (c.Type == core.TypeStatus || c.Type == core.TypeCurse) && g.role.FireBreathing > 0 {
			for _, foe := range g.foes {
				g.dealRawDamageToEnemy(&foe.Role, g.role.FireBreathing)
			}
			fmt.Printf("  Fire Breathing deals %d damage to all enemies.\n", g.role.FireBreathing)
			g.checkSplits()
			g.removeDead()
		}
	}

	g.role.OnGainBlock = func(amount uint) {
		if g.role.Juggernaut > 0 {
			target := g.RandomEnemy()
			if target != nil {
				g.dealRawDamageToEnemy(target, g.role.Juggernaut)
				fmt.Printf("  Juggernaut deals %d damage.\n", g.role.Juggernaut)
				g.checkSplits()
				g.removeDead()
			}
		}
	}

	g.role.OnLoseHP = func(amount int) {
		if g.lastPlayedCard != nil && g.role.Rupture > 0 {
			g.role.ApplyBuff(core.BuffStrength, g.role.Rupture)
			fmt.Printf("  Rupture grants %d Strength.\n", g.role.Rupture)
		}
	}

	g.role.OnAttacked = func(damage int) {
		if g.role.FlameBarrier > 0 && g.currentEnemyAttacker != nil {
			g.currentEnemyAttacker.HP = uint(max(0, int(g.currentEnemyAttacker.HP)-g.role.FlameBarrier))
			fmt.Printf("  Flame Barrier deals %d damage back to %s.\n", g.role.FlameBarrier, g.currentEnemyAttacker.Name)
		}
	}
}

// drawCards draws up to n cards from the draw pile into the hand.
// When the draw pile is empty it reshuffles the discard pile into it first.
func (g *Game) drawCards(n int) {
	if g.role.CannotDrawThisTurn {
		fmt.Println("  You cannot draw additional cards this turn.")
		return
	}
	for range n {
		if len(g.drawPile) == 0 {
			if len(g.discardPile) == 0 {
				return // truly out of cards
			}
			g.drawPile = g.discardPile
			g.discardPile = nil
			core.Shuffle(g.rng, g.drawPile)
			fmt.Println("(Reshuffled discard pile into draw pile.)")
			if core.HasRelic(g.role.Relics, "The Abacus") {
				g.role.GainBlock(6)
				fmt.Println("  The Abacus grants 6 Block.")
			}
		}
		top := len(g.drawPile) - 1
		card := g.drawPile[top]
		g.hand = append(g.hand, card)
		g.drawPile = g.drawPile[:top]
		if g.role.OnCardDrawn != nil {
			g.role.OnCardDrawn(card)
		}
	}
}

// printCombatState renders the enemies (with intents), then the hand.
// Cards that cost more than the current energy are marked with '!'.
func (g *Game) printCombatState() {
	fmt.Printf("\n═══ %v │ Energy %d/%d │ Gold %d │ Draw %d │ Discard %d │ Exhaust %d ═══\n",
		g.role, g.energy, g.maxEnergy, g.Gold, len(g.drawPile), len(g.discardPile), len(g.exhaustPile))

	if powers := g.activePowerSummary(); powers != "" {
		fmt.Printf("  Powers: %s\n", powers)
	}

	fmt.Println()
	for i, e := range g.foes {
		extra := ""
		if e.InnateDesc != "" {
			extra = fmt.Sprintf(" [%s]", e.InnateDesc)
		}
		if e.Name == "Gremlin Nob" && e.OnPlayerCardPlayed != nil {
			extra = " [Anger 2 (gains 2 Str per Skill)]"
		}
		fmt.Printf("  Enemy %d: %v%s — %v\n", i+1, e, extra, e.Intent(g.role))
	}

	fmt.Println()
	for i, c := range g.hand {
		name, cost, desc := c.Name, c.EffectiveCost(), c.Desc
		if c.Upgraded {
			name += "+"
			desc = c.DescPlus
		}
		affordable := " "
		if cost > g.energy {
			affordable = "!"
		}
		fmt.Printf("  %s%d. [%d] %-20s %s\n", affordable, i+1, cost, name, desc)
	}

	fmt.Printf("\n  [1-%d] play card   [E] end turn   [M] show map   [D] deck   [P] draw   [I] discard   [X] exhaust\n", len(g.hand))
}

func (g *Game) activePowerSummary() string {
	var parts []string
	if g.role.CombustDamage > 0 {
		parts = append(parts, fmt.Sprintf("Combust %d", g.role.CombustDamage))
	}
	if g.role.DarkEmbrace > 0 {
		parts = append(parts, fmt.Sprintf("Dark Embrace %d", g.role.DarkEmbrace))
	}
	if g.role.Metallicize > 0 {
		parts = append(parts, fmt.Sprintf("Metallicize %d", g.role.Metallicize))
	}
	if g.role.FeelNoPain > 0 {
		parts = append(parts, fmt.Sprintf("Feel No Pain %d", g.role.FeelNoPain))
	}
	if g.role.FireBreathing > 0 {
		parts = append(parts, fmt.Sprintf("Fire Breathing %d", g.role.FireBreathing))
	}
	if g.role.Rage > 0 {
		parts = append(parts, fmt.Sprintf("Rage %d", g.role.Rage))
	}
	if g.role.Rupture > 0 {
		parts = append(parts, fmt.Sprintf("Rupture %d", g.role.Rupture))
	}
	if g.role.Evolve > 0 {
		parts = append(parts, fmt.Sprintf("Evolve %d", g.role.Evolve))
	}
	if g.role.Juggernaut > 0 {
		parts = append(parts, fmt.Sprintf("Juggernaut %d", g.role.Juggernaut))
	}
	if g.role.DemonForm > 0 {
		parts = append(parts, fmt.Sprintf("Demon Form %d", g.role.DemonForm))
	}
	if g.role.Berserk > 0 {
		parts = append(parts, fmt.Sprintf("Berserk %d", g.role.Berserk))
	}
	if g.role.DoubleTapCharges > 0 {
		parts = append(parts, fmt.Sprintf("Double Tap %d", g.role.DoubleTapCharges))
	}
	if g.role.Barricade {
		parts = append(parts, "Barricade")
	}
	if g.role.Brutality {
		parts = append(parts, "Brutality")
	}
	if g.role.Corruption {
		parts = append(parts, "Corruption")
	}
	return strings.Join(parts, " │ ")
}

func (g *Game) printDeckView() {
	fmt.Println("  [Shortcut] Showing deck.")
	g.role.PrintDeck()
}

func (g *Game) printPileView(name string, pile []*core.Card, ordered bool) {
	fmt.Printf("  [Shortcut] Showing %s.\n", name)
	fmt.Printf("=== %s (%d cards) ===\n", name, len(pile))
	if len(pile) == 0 {
		fmt.Println("  (empty)")
		return
	}

	if name == "Draw Pile" && !ordered {
		counts := map[core.Rarity]int{}
		for _, c := range pile {
			if c == nil {
				continue
			}
			counts[c.Rarity]++
		}
		fmt.Printf("  Order hidden without Frozen Eye.\n")
		fmt.Printf("  Common: %d\n", counts[core.RarityCommon])
		fmt.Printf("  Uncommon: %d\n", counts[core.RarityUncommon])
		fmt.Printf("  Rare: %d\n", counts[core.RarityRare])
		fmt.Printf("  Basic: %d\n", counts[core.RarityBasic])
		return
	}

	view := pile
	if name == "Draw Pile" && ordered {
		view = make([]*core.Card, len(pile))
		for i := range pile {
			view[i] = pile[len(pile)-1-i]
		}
	}

	for i, c := range view {
		if c == nil {
			continue
		}
		name := c.Name
		desc := c.Desc
		cost := c.EffectiveCost()
		if c.Upgraded {
			name += "+"
			desc = c.DescPlus
		}
		fmt.Printf("  %2d. [%d] %-20s %s\n", i+1, cost, name, desc)
	}
}

// chooseTarget asks the player to pick one of the living enemies and
// returns a pointer to its embedded Role. Skipped when only one enemy remains.
func (g *Game) chooseTarget() *core.Role {
	if len(g.foes) == 1 {
		return &g.foes[0].Role
	}
	fmt.Println("  Choose target:")
	for i, e := range g.foes {
		fmt.Printf("    %d. %v\n", i+1, e)
	}
	n := g.Read(uint8(len(g.foes)))
	return &g.foes[n-1].Role
}

// ChooseTarget implements the card engine interface.
func (g *Game) ChooseTarget() *core.Role {
	return g.chooseTarget()
}

func (g *Game) chooseCardFromSlice(prompt string, cards []*core.Card, allowSkip bool) int {
	if len(cards) == 0 {
		return -1
	}
	fmt.Println("  " + prompt)
	for i, c := range cards {
		name := c.Name
		desc := c.Desc
		cost := c.EffectiveCost()
		if c.Upgraded {
			name += "+"
			desc = c.DescPlus
		}
		fmt.Printf("    %d. [%d] %-20s %s\n", i+1, cost, name, desc)
	}
	limit := len(cards)
	if allowSkip {
		limit++
		fmt.Printf("    %d. Skip\n", limit)
	}
	choice := int(g.Read(uint8(limit))) - 1
	if allowSkip && choice == len(cards) {
		return -1
	}
	return choice
}

func (g *Game) ChooseHandCard(prompt string, allowSkip bool) int {
	return g.chooseCardFromSlice(prompt, g.hand, allowSkip)
}

func (g *Game) ChooseDiscardCard(prompt string, allowSkip bool) int {
	return g.chooseCardFromSlice(prompt, g.discardPile, allowSkip)
}

func (g *Game) ChooseExhaustCard(prompt string, allowSkip bool) int {
	return g.chooseCardFromSlice(prompt, g.exhaustPile, allowSkip)
}

func (g *Game) ChooseDrawPileCard(prompt string, allowSkip bool) int {
	return g.chooseCardFromSlice(prompt, g.drawPile, allowSkip)
}

func (g *Game) DrawCards(n int) {
	g.drawCards(n)
}

func (g *Game) GainEnergy(n int) {
	g.energy += n
	fmt.Printf("  Gained %d Energy. (%d/%d)\n", n, g.energy, g.maxEnergy)
}

func (g *Game) LoseHP(amount int) {
	if amount <= 0 {
		return
	}
	old := g.role.HP
	g.role.HP = uint(max(0, int(g.role.HP)-amount))
	lost := int(old - g.role.HP)
	if lost > 0 {
		g.role.HPDamageTakenThisCombat += lost
		if g.role.OnLoseHP != nil {
			g.role.OnLoseHP(lost)
		}
		fmt.Printf("  You lose %d HP. (%d/%d)\n", lost, g.role.HP, g.role.MAX_HP)
	}
}

func (g *Game) Heal(amount int) {
	if amount <= 0 {
		return
	}
	old := g.role.HP
	g.role.HP = min(g.role.HP+uint(amount), g.role.MAX_HP)
	fmt.Printf("  Healed %d HP. (%d/%d)\n", g.role.HP-old, g.role.HP, g.role.MAX_HP)
}

func (g *Game) AddCardToHand(card *core.Card) {
	if card == nil {
		return
	}
	g.hand = append(g.hand, card)
	fmt.Printf("  %s added to your hand.\n", card.Name)
}

func (g *Game) AddCardToDiscard(card *core.Card) {
	if card == nil {
		return
	}
	g.discardPile = append(g.discardPile, card)
	fmt.Printf("  %s added to your discard pile.\n", card.Name)
}

func (g *Game) AddCardToDrawTop(card *core.Card) {
	if card == nil {
		return
	}
	g.drawPile = append(g.drawPile, card)
	fmt.Printf("  %s placed on top of your draw pile.\n", card.Name)
}

func (g *Game) ShuffleCardIntoDraw(card *core.Card) {
	if card == nil {
		return
	}
	g.drawPile = append(g.drawPile, card)
	core.Shuffle(g.rng, g.drawPile)
	fmt.Printf("  %s shuffled into your draw pile.\n", card.Name)
}

func (g *Game) recordExhaust(card *core.Card) {
	if card == nil {
		return
	}
	g.exhaustPile = append(g.exhaustPile, card)
	g.RecordCardExhausted(card)
	fmt.Printf("  (%v exhausted.)\n", card.Name)
}

func (g *Game) ExhaustHandCard(idx int) *core.Card {
	if idx < 0 || idx >= len(g.hand) {
		return nil
	}
	card := g.hand[idx]
	g.hand = append(g.hand[:idx], g.hand[idx+1:]...)
	g.recordExhaust(card)
	return card
}

func (g *Game) ExhaustRandomHandCard() *core.Card {
	if len(g.hand) == 0 {
		return nil
	}
	idx := g.rng.Intn(len(g.hand))
	return g.ExhaustHandCard(idx)
}

func (g *Game) MoveDiscardToDrawTop(idx int) *core.Card {
	if idx < 0 || idx >= len(g.discardPile) {
		return nil
	}
	card := g.discardPile[idx]
	g.discardPile = append(g.discardPile[:idx], g.discardPile[idx+1:]...)
	g.AddCardToDrawTop(card)
	return card
}

func (g *Game) MoveHandToDrawTop(idx int) *core.Card {
	if idx < 0 || idx >= len(g.hand) {
		return nil
	}
	card := g.hand[idx]
	g.hand = append(g.hand[:idx], g.hand[idx+1:]...)
	g.AddCardToDrawTop(card)
	return card
}

func (g *Game) MoveExhaustToHand(idx int) *core.Card {
	if idx < 0 || idx >= len(g.exhaustPile) {
		return nil
	}
	card := g.exhaustPile[idx]
	g.exhaustPile = append(g.exhaustPile[:idx], g.exhaustPile[idx+1:]...)
	g.AddCardToHand(card)
	return card
}

func (g *Game) MoveDrawTopToHand() *core.Card {
	if len(g.drawPile) == 0 {
		return nil
	}
	top := len(g.drawPile) - 1
	card := g.drawPile[top]
	g.drawPile = g.drawPile[:top]
	g.AddCardToHand(card)
	return card
}

func (g *Game) UpgradeHandCard(idx int) {
	if idx < 0 || idx >= len(g.hand) {
		return
	}
	g.hand[idx].Upgrade()
	fmt.Printf("  Upgraded %s.\n", g.hand[idx].Name)
}

func (g *Game) UpgradeAllHandCards() {
	for _, c := range g.hand {
		c.Upgrade()
	}
	fmt.Println("  Upgraded all cards in hand.")
}

func (g *Game) UpgradeDeckCard(idx int) {
	if idx < 0 || idx >= len(g.role.Deck) {
		return
	}
	g.role.Deck[idx].Upgrade()
	fmt.Printf("  Upgraded %s in your deck.\n", g.role.Deck[idx].Name)
}

func (g *Game) ForEachEnemy(fn func(*core.Role)) {
	for _, foe := range g.foes {
		if foe.HP > 0 {
			fn(&foe.Role)
		}
	}
}

func (g *Game) RandomEnemy() *core.Role {
	living := make([]*core.Role, 0, len(g.foes))
	for _, foe := range g.foes {
		if foe.HP > 0 {
			living = append(living, &foe.Role)
		}
	}
	if len(living) == 0 {
		return nil
	}
	return living[g.rng.Intn(len(living))]
}

func (g *Game) EnemyCount() int {
	count := 0
	for _, foe := range g.foes {
		if foe.HP > 0 {
			count++
		}
	}
	return count
}

func (g *Game) EnemyIntendsToAttack(target *core.Role) bool {
	for _, foe := range g.foes {
		if &foe.Role == target {
			intent := foe.Intent(g.role)
			return len(intent) >= 6 && intent[len(intent)-3:] == "dmg"
		}
	}
	return false
}

func (g *Game) CurrentEnergy() int {
	return g.energy
}

func (g *Game) SetCurrentEnergy(n int) {
	g.energy = max(0, n)
}

func (g *Game) CurrentHand() []*core.Card {
	return g.hand
}

func (g *Game) CurrentDiscard() []*core.Card {
	return g.discardPile
}

func (g *Game) CurrentExhaust() []*core.Card {
	return g.exhaustPile
}

func (g *Game) CurrentDrawPile() []*core.Card {
	return g.drawPile
}

func (g *Game) RecordCardPlayed(card *core.Card) {
	g.lastPlayedCard = card
}

func (g *Game) RecordCardExhausted(card *core.Card) {
	g.lastCardExhausted = card
	if g.lastCardExhausted != nil && g.lastCardExhausted.Name == "Sentinel" {
		energy := 2
		if g.lastCardExhausted.Upgraded {
			energy = 3
		}
		g.GainEnergy(energy)
		fmt.Printf("  Sentinel grants %d Energy.\n", energy)
	}
	if g.role.OnCardExhausted != nil {
		g.role.OnCardExhausted()
	}
}

func (g *Game) RecordLoseHPFromCard(amount int) {
	if amount <= 0 {
		return
	}
	if g.role.Rupture > 0 {
		g.role.ApplyBuff(core.BuffStrength, g.role.Rupture)
		fmt.Printf("  Rupture grants %d Strength.\n", g.role.Rupture)
	}
	for _, c := range g.hand {
		if c.Name == "Blood for Blood" {
			next := max(0, c.EffectiveCost()-1)
			c.SetCombatCost(next)
		}
	}
	for _, c := range g.drawPile {
		if c.Name == "Blood for Blood" {
			next := max(0, c.EffectiveCost()-1)
			c.SetCombatCost(next)
		}
	}
	for _, c := range g.discardPile {
		if c.Name == "Blood for Blood" {
			next := max(0, c.EffectiveCost()-1)
			c.SetCombatCost(next)
		}
	}
	for _, c := range g.exhaustPile {
		if c.Name == "Blood for Blood" {
			next := max(0, c.EffectiveCost()-1)
			c.SetCombatCost(next)
		}
	}
}

func (g *Game) LastAttackWasFatal() bool {
	return g.lastAttackFatal
}

func (g *Game) LastAttackUnblockedDamage() int {
	return g.lastAttackUnblockedDamage
}

func (g *Game) RecordAttackResult(target *core.Role, hpBefore, hpAfter, blockBefore uint) {
	if target == nil {
		g.lastAttackFatal = false
		g.lastAttackUnblockedDamage = 0
		return
	}
	g.lastAttackUnblockedDamage = max(int(hpBefore-hpAfter), 0)
	g.lastAttackFatal = hpBefore > 0 && hpAfter == 0
}

func (g *Game) RandomAttackCard() *core.Card {
	if len(g.attackCards) == 0 {
		return nil
	}
	data := g.attackCards[g.rng.Intn(len(g.attackCards))]
	card := core.NewCard(data, core.ResolveCardEffect(data.Name))
	card.SetTempCost(0)
	return card
}

func (g *Game) dealRawDamageToEnemy(target *core.Role, dmg int) {
	if target == nil {
		return
	}
	g.role.DealDamage(target, uint(dmg))
}

// playCard plays the card at handIdx: deducts energy, resolves targeting,
// runs the card effect, then moves the card to the discard or exhaust pile.
func (g *Game) playCard(handIdx int) {
	card := g.hand[handIdx]
	g.hand = append(g.hand[:handIdx], g.hand[handIdx+1:]...)

	cost := card.EffectiveCost()
	if g.role.Corruption && card.Type == core.TypeSkill {
		cost = 0
	}
	if cost == CostX {
		cost = g.energy
	}
	g.energy -= cost
	g.RecordCardPlayed(card)

	switch card.Type {
	case core.TypeAttack:
		g.playedAttackThisTurn = true
		if g.role.Rage > 0 {
			g.role.GainBlock(uint(g.role.Rage))
		}
	case core.TypeSkill:
		g.playedSkillThisTurn = true
	case core.TypePower:
		g.playedPowerThisTurn = true
	}

	if core.HasRelic(g.role.Relics, "Orange Pellets") &&
		g.playedAttackThisTurn && g.playedSkillThisTurn && g.playedPowerThisTurn {
		g.role.FrailCount = 0
		g.role.WeakCount = 0
		g.role.VulnerableCount = 0
		g.role.EntangleCount = 0
		fmt.Println("  Orange Pellets removes your debuffs.")
		g.playedAttackThisTurn = false
		g.playedSkillThisTurn = false
		g.playedPowerThisTurn = false
	}

	resolve := func() {
		if card.Type == core.TypeAttack {
			if !card.AOE && !card.Random {
				target := g.chooseTarget()
				card.Effect(g, g.role, target, card)
			} else {
				card.Effect(g, g.role, nil, card)
			}
		} else {
			card.Effect(g, g.role, nil, card)
		}
	}

	resolve()
	if card.Type == core.TypeAttack && g.role.DoubleTapCharges > 0 {
		g.role.DoubleTapCharges--
		fmt.Printf("  Double Tap replays %v.\n", card.Name)
		resolve()
	}

	fmt.Printf("  Played %v.\n", card.Name)

	shouldExhaust := card.Exhaust
	if g.role.Corruption && card.Type == core.TypeSkill {
		shouldExhaust = true
	}
	if core.HasRelic(g.role.Relics, "Medical Kit") && card.Type == core.TypeStatus {
		shouldExhaust = true
	}

	if shouldExhaust {
		preventExhaust := false
		if core.HasRelic(g.role.Relics, "Strange Spoon") {
			if g.strangeSpoonOverride != nil {
				preventExhaust = *g.strangeSpoonOverride
			} else {
				preventExhaust = g.rng.Intn(2) == 0
			}
		}
		if preventExhaust {
			g.discardPile = append(g.discardPile, card)
			fmt.Printf("  Strange Spoon prevents %v from exhausting.\n", card.Name)
		} else {
			g.recordExhaust(card)
		}
	} else {
		g.discardPile = append(g.discardPile, card)
	}

	card.ClearTempCost()

	g.checkSplits()
	g.removeDead()
}

// endPlayerTurn discards the remaining hand (Ethereal cards are exhausted instead)
// and decrements all status-effect durations by one.
func (g *Game) endPlayerTurn() {
	for _, c := range g.hand {
		if c.Name == "Burn" {
			burnDmg := 2
			if c.Upgraded {
				burnDmg = 4
			}
			g.LoseHP(burnDmg)
		}
		if c.Ethereal {
			g.recordExhaust(c)
		} else {
			c.ClearTempCost()
			g.discardPile = append(g.discardPile, c)
		}
	}
	g.hand = nil

	if g.role.TempStrengthLoss > 0 {
		g.role.ApplyBuff(core.BuffStrength, -g.role.TempStrengthLoss)
		g.role.TempStrengthLoss = 0
	}
	g.role.CannotDrawThisTurn = false
	g.role.Rage = 0
	g.role.FlameBarrier = 0

	if g.role.CombustDamage > 0 {
		g.LoseHP(1)
		for _, foe := range g.foes {
			g.dealRawDamageToEnemy(&foe.Role, g.role.CombustDamage)
		}
		fmt.Printf("  Combust deals %d damage to all enemies.\n", g.role.CombustDamage)
		g.checkSplits()
		g.removeDead()
	}
	if g.role.Metallicize > 0 {
		g.role.GainBlock(uint(g.role.Metallicize))
		fmt.Printf("  Metallicize grants %d Block.\n", g.role.Metallicize)
	}

	if g.role.WeakCount > 0 {
		g.role.WeakCount--
	}
	if g.role.VulnerableCount > 0 {
		g.role.VulnerableCount--
	}
	if g.role.FrailCount > 0 {
		g.role.FrailCount--
	}
}

// HandleUserTurn runs the player's full turn:
//  1. Reset block and refill energy.
//  2. Draw up to 5 cards.
//  3. Loop: render state, wait for a keypress, play a card or end the turn.
//  4. On end-turn: discard hand, tick statuses.
func (g *Game) HandleUserTurn() {
	g.playedAttackThisTurn = false
	g.playedSkillThisTurn = false
	g.playedPowerThisTurn = false
	if !g.role.Barricade {
		g.role.Block = 0
	}
	g.energy = g.maxEnergy
	if g.role.Berserk > 0 {
		g.energy += g.role.Berserk
	}
	if g.role.DemonForm > 0 {
		g.role.ApplyBuff(core.BuffStrength, g.role.DemonForm)
	}
	if g.role.Brutality {
		g.LoseHP(1)
		g.drawCards(1)
	}
	g.drawCards(5)

	for {
		if len(g.foes) == 0 {
			return
		}
		g.printCombatState()

		key := g.ReadKey()
		switch {
		case key == keyMap && g.actMap != nil:
			g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)

		case key == keyDeck:
			g.printDeckView()
		case key == keyDrawPile:
			g.printPileView("Draw Pile", g.drawPile, core.HasRelic(g.role.Relics, "Frozen Eye"))
		case key == keyDiscardPile:
			g.printPileView("Discard Pile", g.discardPile, true)
		case key == keyExhaustPile:
			g.printPileView("Exhaust Pile", g.exhaustPile, true)

		case key == keyEndTurn:
			g.endPlayerTurn()
			return
		case key == keyQuit:
			g.role.HP = 0
			return
		case key >= '1' && key <= '9':
			idx := int(key - '1')
			if idx >= len(g.hand) {
				fmt.Println("  No card at that position.")
				continue
			}
			card := g.hand[idx]
			cost := card.EffectiveCost()
			if g.role.Corruption && card.Type == core.TypeSkill {
				cost = 0
			}
			if cost == CostX && g.energy <= 0 {
				fmt.Println("  Need at least 1 energy for X-cost.")
				continue
			}
			if cost >= 0 && cost > g.energy {
				fmt.Printf("  Need %d energy, have %d.\n", cost, g.energy)
				continue
			}
			if card.Unplayable && !(core.HasRelic(g.role.Relics, "Medical Kit") && card.Type == core.TypeStatus) {
				fmt.Printf("  %v is unplayable.\n", card.Name)
				continue
			}
			if card.Name == "Clash" {
				ok := true
				for i, hc := range g.hand {
					if i == idx {
						continue
					}
					if hc.Type != core.TypeAttack {
						ok = false
						break
					}
				}
				if !ok {
					fmt.Println("  Clash can only be played if every card in your hand is an Attack.")
					continue
				}
			}
			if card.Type == core.TypeAttack && g.role.EntangleCount > 0 {
				fmt.Println("  You are Entangled! Cannot play Attack cards.")
				continue
			}
			g.playCard(idx)
			for _, foe := range g.foes {
				if foe.OnPlayerCardPlayed != nil {
					foe.OnPlayerCardPlayed(foe, card.Type)
				}
			}
			g.checkSplits()
			g.removeDead()
			if len(g.foes) == 0 {
				return
			}
		}
	}
}

func (g *Game) select_role() {
	fmt.Println("Select a role:\n  1. Ironclad  2. Silent  3. Defect  4. Watcher")
	roleID := g.Read(4)
	g.role.New(roleID)
	fmt.Printf("You selected %v\n", g.role)
}

// https://slay-the-spire.fandom.com/wiki/Neow
func (g *Game) start_event() {
	fmt.Println("Select a start option:")
	var startEvent []Event
	if !g.successd {
		startEvent = append(startEvent, Event{Buff: AddMaxHP{id: g.role.ID}})
		startEvent = append(startEvent, Event{Buff: NeowsBlessing{}})
	}
	for i, event := range startEvent {
		fmt.Printf("  %d. %v\n", i+1, event)
	}
	option := g.Read(uint8(len(startEvent))) - 1
	startEvent[option].Apply(g.role)
}

// ─── Act navigation ───────────────────────────────────────────────────────────

// runAct1 generates the Act 1 map and walks the player through it room by room.
func (g *Game) runAct1() {
	fmt.Println("\n═══ Act 1: The Exordium ═══")
	g.Gold = 99 // starting gold
	if core.HasRelic(g.role.Relics, "Neow's Lament") && g.neowsLamentCharges == 0 {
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
	if g.role.HP <= 0 {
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

		if g.role.HP <= 0 {
			fmt.Println("\nYou have been defeated.")
			return
		}

		// After the last playable floor, fight the boss.
		if current.Floor+1 >= g.actMap.Floors {
			g.runBoss()
			if g.role.HP <= 0 {
				fmt.Println("\nYou have been defeated.")
			} else {
				fmt.Println("\nAct 1 complete!")
			}
			return
		}

		// Show updated map then let the player explicitly choose next room.
		g.actMap.Print(g.mapVisited, g.mapNextFloor, g.mapNextCols)
		current = g.chooseNextRoom(current.Floor+1, nextCols)
		if g.role.HP <= 0 {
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
		resolved := g.eventRamp.Resolve(g.rng)
		fmt.Printf("  The unknown room reveals: %s!\n", resolved)
		roomType = resolved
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
		fmt.Println("  You encounter a mysterious shrine. (Events not yet implemented)")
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
			g.role.Relics = core.RemoveRelic(g.role.Relics, "Neow's Lament")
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

// runCombat executes a full combat loop using whatever is in g.foes.
// Returns when the player or all enemies are dead.
func (g *Game) runCombat() {
	// Wire the gold-steal callback so Looter's Thievery deducts from g.Gold.
	g.role.OnGoldStolen = func(amount int) {
		if amount > g.Gold {
			amount = g.Gold
		}
		g.Gold -= amount
		fmt.Printf("  An enemy steals %d gold! (Gold remaining: %d)\n", amount, g.Gold)
	}
	defer func() { g.role.OnGoldStolen = nil }()

	for {
		// ── Player turn ──────────────────────────────────────────────────
		g.HandleUserTurn()
		if g.role.HP <= 0 {
			return
		}

		// Remove enemies that died during the player's turn (safety pass).
		g.removeDead()

		if len(g.foes) == 0 {
			fmt.Println("\n  Victory!")
			g.grantCombatRewards()
			return
		}

		// ── Enemy turn ───────────────────────────────────────────────────
		for _, e := range g.foes {
			g.currentEnemyAttacker = e
			e.TakeTurn(g.role, g.rng)
			g.currentEnemyAttacker = nil
			// Drain any status cards the enemy added (e.g. Slimed, Daze).
			for _, sc := range g.role.StatusCards {
				g.discardPile = append(g.discardPile, sc)
				fmt.Printf("  %v added to your discard pile.\n", sc.Name)
			}
			g.role.StatusCards = nil
		}

		// Tick enemy status durations at end of their turn.
		for _, e := range g.foes {
			if e.WeakCount > 0 {
				e.WeakCount--
			}
			if e.VulnerableCount > 0 {
				e.VulnerableCount--
			}
			if e.FrailCount > 0 {
				e.FrailCount--
			}
		}

		g.removeDead()
		if g.role.HP <= 0 {
			return
		}
	}
}

// removeDead removes all enemies with HP ≤ 0 from g.foes,
// firing each one's OnDeath hook (if set) before removal.
func (g *Game) removeDead() {
	alive := g.foes[:0]
	for _, e := range g.foes {
		if e.HP <= 0 {
			fmt.Printf("\n  %v has been slain!\n", e.Name)
			if e.Name == "Looter" && e.GoldStolen > 0 {
				g.Gold += e.GoldStolen
				fmt.Printf("  You recover %d stolen gold from the Looter! (Gold: %d)\n", e.GoldStolen, g.Gold)
				e.GoldStolen = 0
			}
			if e.OnDeath != nil {
				e.OnDeath(e, g.role)
			}
		} else {
			alive = append(alive, e)
		}
	}
	g.foes = alive
}

// checkSplits inspects all living enemies and splits any whose HP has fallen
// to or below their SplitHP threshold, replacing them with the returned children.
func (g *Game) checkSplits() {
	changed := false
	newFoes := make([]*en.Enemy, 0, len(g.foes))
	for _, e := range g.foes {
		if e.OnSplit != nil && e.SplitHP > 0 && e.HP > 0 && e.HP <= e.SplitHP {
			children := e.OnSplit(e, g.rng)
			for _, c := range children {
				c.Allies = &g.foes
			}
			newFoes = append(newFoes, children...)
			changed = true
		} else {
			newFoes = append(newFoes, e)
		}
	}
	if changed {
		g.foes = newFoes
		// Re-wire Allies so every enemy sees the updated slice.
		for _, e := range g.foes {
			e.Allies = &g.foes
		}
	}
}

// runRestSite lets the player rest (heal 30 % max HP) or smith (upgrade a card).
func (g *Game) runRestSite() {
	fmt.Println("\n  ── Rest Site ──")
	fmt.Println("    1. Rest  — Heal 30% of your max HP")
	fmt.Println("    2. Smith — Upgrade a card")

	choice := g.Read(2)
	switch choice {
	case 1:
		heal := g.role.MAX_HP * 30 / 100
		if heal == 0 {
			heal = 1
		}
		g.role.HP = min(g.role.HP+heal, g.role.MAX_HP)
		fmt.Printf("  You rest and recover. %v\n", g.role)
	case 2:
		if len(g.role.Deck) == 0 {
			fmt.Println("  No cards to upgrade.")
			return
		}
		fmt.Println("  Choose a card to upgrade:")
		for i, c := range g.role.Deck {
			name := c.Name
			desc := c.Desc
			cost := c.EffectiveCost()
			if c.Upgraded {
				name += "+"
				desc = c.DescPlus
			}
			fmt.Printf("    %d. [%d] %-20s %s\n", i+1, cost, name, desc)
		}
		idx := int(g.Read(uint8(len(g.role.Deck)))) - 1
		g.UpgradeDeckCard(idx)
		if g.role.Deck[idx].Name == "Searing Blow" {
			upgradeCount := 0
			if g.role.Deck[idx].Upgraded {
				upgradeCount = 1
			}
			if g.role.Deck[idx].Misc > 0 {
				upgradeCount = 1
				remaining := g.role.Deck[idx].Misc
				step := 4
				for remaining >= step {
					remaining -= step
					upgradeCount++
					step++
				}
			}
			g.role.Deck[idx].Misc += upgradeCount + 3
			fmt.Printf("  Searing Blow grows stronger. (+%d total bonus damage)\n", g.role.Deck[idx].Misc)
		}
	}
}

// shopCardOffer is a purchasable card entry in the merchant inventory.
type shopCardOffer struct {
	card  core.CardData
	price int
}

// shopRelicOffer is a purchasable relic entry in the merchant inventory.
type shopRelicOffer struct {
	relic core.Relic
	price int
}

func (g *Game) shopCardBasePrice(card core.CardData, colorless bool) int {
	base := 50
	switch card.Rarity {
	case core.RarityUncommon:
		base = 75
	case core.RarityRare:
		base = 150
	}
	if colorless {
		base = base * 120 / 100
	}
	return base
}

func (g *Game) shopRelicBasePrice() int {
	return 150
}

func (g *Game) shopPriceWithVariance(base int, percent int) int {
	if base <= 0 {
		return 0
	}
	if core.HasRelic(g.role.Relics, "Membership Card") {
		base /= 2
	}
	span := base * percent / 100
	if span <= 0 {
		return base
	}
	return base - span + g.rng.Intn(span*2+1)
}

func (g *Game) shopCardPrice(card core.CardData, colorless bool) int {
	return g.shopPriceWithVariance(g.shopCardBasePrice(card, colorless), 10)
}

func (g *Game) shopRelicPrice() int {
	return g.shopPriceWithVariance(g.shopRelicBasePrice(), 5)
}

func (g *Game) shopRemovalCost() int {
	if core.HasRelic(g.role.Relics, "Smiling Mask") {
		return 50
	}
	if g.shopRemoveCost <= 0 {
		g.shopRemoveCost = 75
	}
	return g.shopRemoveCost
}

func (g *Game) shopCardPool() []core.CardData {
	if g.role == nil || g.role.Pool == nil {
		return nil
	}
	pool := make([]core.CardData, 0, len(g.role.Pool.Common)+len(g.role.Pool.Uncommon)+len(g.role.Pool.Rare))
	pool = append(pool, g.role.Pool.Common...)
	pool = append(pool, g.role.Pool.Uncommon...)
	pool = append(pool, g.role.Pool.Rare...)
	return pool
}

func (g *Game) shopRollCard(cards []core.CardData) (core.CardData, bool) {
	if len(cards) == 0 {
		return core.CardData{}, false
	}
	weights := []int{54, 37, 9}
	rarities := []core.Rarity{core.RarityCommon, core.RarityUncommon, core.RarityRare}
	target := rarities[core.WeightedIndex(g.rng, weights)]

	var filtered []core.CardData
	for _, c := range cards {
		if c.Rarity == target {
			filtered = append(filtered, c)
		}
	}
	if len(filtered) == 0 {
		filtered = cards
	}
	return filtered[g.rng.Intn(len(filtered))], true
}

func (g *Game) shopGenerateCardOffers(cards []core.CardData, count int, colorless bool) []shopCardOffer {
	offers := make([]shopCardOffer, 0, count)
	used := make(map[string]bool)
	for len(offers) < count && len(used) < len(cards) {
		card, ok := g.shopRollCard(cards)
		if !ok {
			break
		}
		if used[card.Name] {
			continue
		}
		used[card.Name] = true
		offers = append(offers, shopCardOffer{
			card:  card,
			price: g.shopCardPrice(card, colorless),
		})
	}
	return offers
}

func (g *Game) shopRelicPool() []core.Relic {
	return []core.Relic{
		{Name: "Chemical X", Desc: "The effects of your cost X cards are increased by 2."},
		{Name: "Clockwork Souvenir", Desc: "Start each combat with 1 Artifact."},
		{Name: "Dolly's Mirror", Desc: "Upon pickup, obtain an additional copy of a card in your deck."},
		{Name: "Frozen Eye", Desc: "When viewing your Draw Pile, the cards are now shown in order."},
		{Name: "Hand Drill", Desc: "Whenever you break an enemy's Block, apply 2 Vulnerable."},
		{Name: "Lee's Waffle", Desc: "Upon pickup, raise your Max HP by 7 and heal all of your HP."},
		{Name: "Medical Kit", Desc: "Unplayable Status cards can now be played. Whenever you play a Status card, Exhaust it."},
		{Name: "Membership Card", Desc: "50% discount on all products!"},
		{Name: "Orange Pellets", Desc: "Whenever you play a Power, Attack, and Skill in the same turn, remove all of your debuffs."},
		{Name: "Orrery", Desc: "Upon pickup, choose and add 5 cards to your deck."},
		{Name: "Prismatic Shard", Desc: "Combat reward screens now contain Colorless cards and cards from other colors."},
		{Name: "Sling of Courage", Desc: "Start each Elite combat with 2 Strength."},
		{Name: "Strange Spoon", Desc: "Cards which Exhaust when played will instead discard 50% of the time."},
		{Name: "The Abacus", Desc: "Whenever you shuffle your draw pile, gain 6 Block."},
		{Name: "Toolbox", Desc: "At the start of each combat, choose 1 of 3 random Colorless cards and add the chosen card into your hand."},
	}
}

func (g *Game) shopGenerateRelicOffer() (shopRelicOffer, bool) {
	pool := g.shopRelicPool()
	if len(pool) == 0 {
		return shopRelicOffer{}, false
	}
	available := make([]core.Relic, 0, len(pool))
	for _, relic := range pool {
		if !core.HasRelic(g.role.Relics, relic.Name) {
			available = append(available, relic)
		}
	}
	if len(available) == 0 {
		return shopRelicOffer{}, false
	}
	relic := available[g.rng.Intn(len(available))]
	return shopRelicOffer{relic: relic, price: g.shopRelicPrice()}, true
}

func (g *Game) shopApplyRelic(relic core.Relic) {
	g.role.Relics = append(g.role.Relics, relic)
	switch relic.Name {
	case "Lee's Waffle":
		g.role.MAX_HP += 7
		g.role.HP = g.role.MAX_HP
		fmt.Printf("  Lee's Waffle raises your Max HP to %d and fully heals you.\n", g.role.MAX_HP)
	case "Dolly's Mirror":
		g.resolveDollysMirror()
	case "Orrery":
		g.resolveOrrery()
	}
}

func (g *Game) shopBuyCard(card core.CardData, price int) bool {
	if g.Gold < price {
		fmt.Println("  You do not have enough gold.")
		return false
	}
	g.Gold -= price
	g.role.AddCard(core.NewCard(card, core.ResolveCardEffect(card.Name)))
	fmt.Printf("  Bought %s for %d gold. (Gold: %d)\n", card.Name, price, g.Gold)
	return true
}

func (g *Game) toolboxGenerateOffers(count int) []core.CardData {
	if g.catalog == nil || len(g.catalog.Colorless) == 0 || count <= 0 {
		return nil
	}

	offers := make([]core.CardData, 0, count)
	used := make(map[string]bool)
	for len(offers) < count && len(used) < len(g.catalog.Colorless) {
		card := g.catalog.Colorless[g.rng.Intn(len(g.catalog.Colorless))]
		if used[card.Name] {
			continue
		}
		used[card.Name] = true
		offers = append(offers, card)
	}
	return offers
}

func (g *Game) resolveToolbox() {
	if g.catalog == nil || len(g.catalog.Colorless) == 0 {
		return
	}

	offers := g.toolboxGenerateOffers(3)
	if len(offers) == 0 {
		return
	}

	fmt.Println("  Toolbox offers a Colorless card:")
	for i, card := range offers {
		fmt.Printf("    %d. %s [%d] %s\n", i+1, card.Name, card.Cost, card.Desc)
	}
	choice := g.Read(uint8(len(offers)))
	card := core.NewCard(offers[choice-1], core.ResolveCardEffect(offers[choice-1].Name))
	g.AddCardToHand(card)
	fmt.Printf("  Toolbox adds %s to your hand.\n", card.Name)
	g.toolboxPending = false
}

func (g *Game) resolveDollysMirror() {
	if len(g.role.Deck) == 0 {
		fmt.Println("  Dolly's Mirror finds no card to copy.")
		return
	}

	fmt.Println("  Dolly's Mirror: choose a card to duplicate:")
	for i, c := range g.role.Deck {
		name := c.Name
		if c.Upgraded {
			name += "+"
		}
		fmt.Printf("    %d. %s\n", i+1, name)
	}
	choice := g.Read(uint8(len(g.role.Deck)))
	copyCard := g.role.Deck[choice-1].Clone()
	g.role.AddCard(copyCard)
	fmt.Printf("  Dolly's Mirror duplicates %s.\n", copyCard.Name)
}

func (g *Game) resolveOrrery() {
	if g.role == nil || g.role.Pool == nil {
		return
	}

	fmt.Println("  Orrery reveals 5 cards to add to your deck:")
	for range 5 {
		rewards := g.role.GenCardReward(g.rng, 3)
		if len(rewards) == 0 {
			return
		}
		for i, c := range rewards {
			fmt.Printf("    %d. %s [%d] %s\n", i+1, c.Name, c.Cost, c.Desc)
		}
		choice := g.Read(uint8(len(rewards)))
		card := rewards[choice-1]
		g.role.AddCard(core.NewCard(card, core.ResolveCardEffect(card.Name)))
		fmt.Printf("  Orrery adds %s to your deck.\n", card.Name)
	}
}

func (g *Game) shopBuyRelic(relic core.Relic, price int) bool {
	if g.Gold < price {
		fmt.Println("  You do not have enough gold.")
		return false
	}
	g.Gold -= price
	g.shopApplyRelic(relic)
	fmt.Printf("  Bought %s for %d gold. (Gold: %d)\n", relic.Name, price, g.Gold)
	return true
}

func (g *Game) shopRemoveCard() bool {
	if len(g.role.Deck) == 0 {
		fmt.Println("  You have no cards to remove.")
		return false
	}
	cost := g.shopRemovalCost()
	if g.Gold < cost {
		fmt.Printf("  Card removal costs %d gold. You only have %d.\n", cost, g.Gold)
		return false
	}

	fmt.Printf("\n  Remove a card for %d gold:\n", cost)
	for i, c := range g.role.Deck {
		name := c.Name
		if c.Upgraded {
			name += "+"
		}
		fmt.Printf("    %d. %s\n", i+1, name)
	}
	choice := g.Read(uint8(len(g.role.Deck)))
	removed := g.role.Deck[choice-1]
	g.role.Deck = append(g.role.Deck[:choice-1], g.role.Deck[choice:]...)
	g.Gold -= cost
	if core.HasRelic(g.role.Relics, "Smiling Mask") {
		g.shopRemoveCost = 50
	} else {
		if g.shopRemoveCost <= 0 {
			g.shopRemoveCost = 75
		}
		g.shopRemoveCost += 25
	}
	fmt.Printf("  Removed %s for %d gold. (Gold: %d)\n", removed.Name, cost, g.Gold)
	return true
}

// runShop runs a minimal merchant with cards, colorless cards, one relic, and card removal.
func (g *Game) runShop() {
	fmt.Println("\n  ── Shop ──")
	fmt.Printf("  %v │ Gold %d\n", g.role, g.Gold)

	if g.catalog == nil {
		fmt.Println("  The merchant shrugs. (No catalog loaded.)")
		return
	}

	classOffers := g.shopGenerateCardOffers(g.shopCardPool(), 3, false)
	colorlessOffers := g.shopGenerateCardOffers(g.catalog.Colorless, 2, true)
	relicOffer, hasRelic := g.shopGenerateRelicOffer()

	for {
		fmt.Printf("\n  Gold: %d\n", g.Gold)
		option := uint(1)
		cardOptions := make(map[uint]shopCardOffer)
		relicOptions := make(map[uint]shopRelicOffer)
		removeOption := uint(0)

		fmt.Println("  Cards:")
		for _, offer := range classOffers {
			fmt.Printf("    %d. %-24s %3d gold\n", option, offer.card.Name, offer.price)
			cardOptions[option] = offer
			option++
		}

		fmt.Println("  Colorless:")
		for _, offer := range colorlessOffers {
			fmt.Printf("    %d. %-24s %3d gold\n", option, offer.card.Name, offer.price)
			cardOptions[option] = offer
			option++
		}

		if hasRelic {
			fmt.Println("  Relic:")
			fmt.Printf("    %d. %-24s %3d gold\n", option, relicOffer.relic.Name, relicOffer.price)
			relicOptions[option] = relicOffer
			option++
		}

		removeOption = option
		fmt.Printf("    %d. Remove a card            %3d gold\n", removeOption, g.shopRemovalCost())
		fmt.Printf("    %d. Leave\n", removeOption+1)

		choice := g.Read(uint8(removeOption + 1))
		if choice == removeOption+1 {
			fmt.Println("  You leave the shop.")
			return
		}

		if offer, ok := cardOptions[choice]; ok {
			if g.shopBuyCard(offer.card, offer.price) {
				next := classOffers[:0]
				for _, existing := range classOffers {
					if existing.card.Name != offer.card.Name {
						next = append(next, existing)
					}
				}
				classOffers = next

				nextColorless := colorlessOffers[:0]
				for _, existing := range colorlessOffers {
					if existing.card.Name != offer.card.Name {
						nextColorless = append(nextColorless, existing)
					}
				}
				colorlessOffers = nextColorless
			}
			continue
		}

		if offer, ok := relicOptions[choice]; ok {
			if g.shopBuyRelic(offer.relic, offer.price) {
				hasRelic = false
			}
			continue
		}

		if choice == removeOption {
			g.shopRemoveCard()
		}
	}
}

// runTreasure stubs the chest interaction.
func (g *Game) runTreasure() {
	fmt.Println("\n  ── Treasure ──")
	fmt.Println("  You pry open a chest.  (Relic rewards not yet implemented)")
}

// grantCombatRewards gives post-combat healing from relics, gold, and a card reward.
func (g *Game) grantCombatRewards() {
	if core.HasRelic(g.role.Relics, "Burning Blood") {
		oldHP := g.role.HP
		g.role.HP = min(g.role.HP+6, g.role.MAX_HP)
		fmt.Printf("  Burning Blood heals %d HP. (%d/%d)\n", g.role.HP-oldHP, g.role.HP, g.role.MAX_HP)
	}

	g.role.Block = 0
	g.role.FrailCount = 0
	g.role.WeakCount = 0
	g.role.VulnerableCount = 0
	g.role.Ritual = 0
	g.role.EntangleCount = 0
	g.role.ArtifactCount = 0
	g.role.Strength = 0
	g.role.Dexterity = 0
	g.role.Focus = 0
	g.role.TempStrengthLoss = 0
	g.role.CannotDrawThisTurn = false
	g.role.HPDamageTakenThisCombat = 0
	g.role.ArmamentsAllThisCombat = false
	g.role.DarkEmbrace = 0
	g.role.CombustDamage = 0
	g.role.Metallicize = 0
	g.role.FeelNoPain = 0
	g.role.FireBreathing = 0
	g.role.FlameBarrier = 0
	g.role.Rage = 0
	g.role.Rupture = 0
	g.role.Evolve = 0
	g.role.Juggernaut = 0
	g.role.DemonForm = 0
	g.role.Berserk = 0
	g.role.DoubleTapCharges = 0
	g.role.Barricade = false
	g.role.Brutality = false
	g.role.Corruption = false
	g.role.OnCardExhausted = nil
	g.role.OnCardDrawn = nil
	g.role.OnGainBlock = nil
	g.role.OnLoseHP = nil
	g.role.OnAttacked = nil
	g.playedAttackThisTurn = false
	g.playedSkillThisTurn = false
	g.playedPowerThisTurn = false

	goldMin, goldMax := 10, 20
	if g.lastCombatWasElite {
		goldMin, goldMax = 25, 35
	}
	gold := goldMin + g.rng.Intn(goldMax-goldMin+1)
	g.Gold += gold
	fmt.Printf("  You gain %d gold. (Gold: %d)\n", gold, g.Gold)

	rewardCount := 3

	var rewards []core.CardData
	if core.HasRelic(g.role.Relics, "Prismatic Shard") && g.catalog != nil {
		pool := make([]core.CardData, 0, len(g.catalog.Colorless)+len(g.catalog.Ironclad)+len(g.catalog.Silent)+len(g.catalog.Defect)+len(g.catalog.Watcher))
		pool = append(pool, g.catalog.Colorless...)
		pool = append(pool, g.catalog.Ironclad...)
		pool = append(pool, g.catalog.Silent...)
		pool = append(pool, g.catalog.Defect...)
		pool = append(pool, g.catalog.Watcher...)

		seen := make(map[string]bool, rewardCount)
		for len(rewards) < rewardCount && len(seen) < len(pool) {
			card := pool[g.rng.Intn(len(pool))]
			if card.Rarity == core.RarityBasic || card.Unplayable || seen[card.Name] {
				continue
			}
			seen[card.Name] = true
			rewards = append(rewards, card)
		}
	} else {
		rewards = g.role.GenCardReward(g.rng, rewardCount)
	}

	if len(rewards) == 0 {
		return
	}

	fmt.Println("\n  Card reward:")
	for i, c := range rewards {
		fmt.Printf("    %d. %s [%d] %s\n", i+1, c.Name, c.Cost, c.Desc)
	}
	fmt.Printf("    %d. Skip\n", len(rewards)+1)

	choice := g.Read(uint8(len(rewards) + 1))
	if choice >= 1 && choice <= uint(len(rewards)) {
		card := rewards[choice-1]
		g.role.AddCard(core.NewCard(card, core.ResolveCardEffect(card.Name)))
		fmt.Printf("  Added %s to your deck.\n", card.Name)
	} else {
		fmt.Println("  Skipped card reward.")
	}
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
