package game

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// printCombatState renders the enemies (with intents), then the hand.
// Cards that cost more than the current energy are marked with '!'.
func (g *Game) printCombatState() {
	// Vitals, not the full line: the statuses it would carry are printed below,
	// sorted into what is working for the player and what is working against.
	// Energy is painted only when there is none left, which is the reading the
	// header is asked for most: not "how much do I have" but "why can I not play
	// this". Anything above zero is left alone.
	energy := fmt.Sprintf("%d/%d", g.player.Energy, g.player.MaxEnergy)
	if g.player.Energy == 0 {
		energy = core.Paint(core.DebuffColor, energy)
	}
	fmt.Printf("\n═══ Turn %d │ %v │ Energy %s │ Gold %d │ Draw %d │ Discard %d │ Exhaust %d ═══\n",
		g.player.CombatTurnCount, g.player.Vitals(), energy, g.player.Gold, len(g.player.DrawPile), len(g.player.DiscardPile), len(g.player.ExhaustPile))

	// The two lines are already sorted into what is working for the player and
	// what is working against, so each is painted as a whole.
	if buffs := g.activeBuffSummary(); buffs != "" {
		fmt.Printf("  Buffs:   %s\n", core.Paint(core.BuffColor, buffs))
	}
	if debuffs := g.activeDebuffSummary(); debuffs != "" {
		fmt.Printf("  Debuffs: %s\n", core.Paint(core.DebuffColor, debuffs))
	}
	fmt.Printf("  Potions: %s\n", g.PotionSummary())
	if len(g.player.Relics) > 0 {
		names := make([]string, 0, len(g.player.Relics))
		for _, relic := range g.player.Relics {
			names = append(names, g.relicDisplayName(relic))
		}
		fmt.Printf("  Relics: %s\n", strings.Join(names, ", "))
	} else {
		fmt.Println("  Relics: none")
	}

	fmt.Println()
	g.printEnemyRoster()

	fmt.Println()
	for i, c := range g.player.Hand {
		// Priced and marked by the same two rules the play path uses, so a hand
		// under Corruption reads as what it will actually do: free Skills that
		// exhaust, rather than the printed cost and no warning.
		// Named and described through the same two renderers every other card
		// list uses, so the row agrees with itself: a Searing Blow upgraded
		// three times is a Searing Blow+3 dealing what it actually deals, rather
		// than a "Searing Blow+" quoting the text printed on the first upgrade.
		name, cost, desc := cardMenuName(c), g.playCost(c), cardMenuDesc(c)
		if g.willExhaustOnPlay(c) && !c.ExhaustsOnPlay() {
			desc += " Exhaust."
		}
		// A card a rule forbids this turn reads as unplayable rather than
		// showing a price: Entangle locks every Attack, and Clash locks itself
		// while the hand holds anything that is not an Attack.
		entangled := c.Type == core.TypeAttack && g.player.PowerAmount(core.PowerEntangle) > 0
		clashBlocked := c.Name == "Clash" && !g.canPlayClash()
		unlocked := g.relicUnlocksCard(c)
		blocked := (c.Unplayable && !unlocked) || entangled || clashBlocked
		costLabel := formatCost(cost)
		if blocked {
			costLabel = "U"
		}
		// A sentinel cost is negative, so an X card is affordable whatever the
		// pool holds — including nothing, which buys an X of 0. This mirrors the
		// play-time check, so a card marked playable always is.
		unaffordable := cost > g.player.Energy
		// The mark says one thing: this row cannot be played this turn. A Curse
		// is not marked for being a Curse — under a Blue Candle it is an option,
		// an unpleasant one, and the row already prints the price and the
		// Exhaust it will cost. Without the Candle it is unplayable and the mark
		// comes back through `blocked`, as it does for a Status with no Medical
		// Kit.
		affordable := " "
		if blocked || unaffordable {
			affordable = "!"
		}
		// The card itself is left plain. What is worth picking out of a hand is
		// the figure at the end of the row — what this will hit for, what it
		// will hold — and a row of coloured names competes with it.
		fmt.Printf("  %s%2s. [%s] %-20s %s%s\n", affordable, handSlotLabel(i), costLabel, name, desc, g.cardFigureTag(c))
	}

	fmt.Printf("\n  %s play card   [E] end turn   [V] potion   [M] show map   [D] deck   [L] relics   [P] draw   [I] discard   [X] exhaust\n", handKeyHint(len(g.player.Hand)))
}

// handSlotLabel numbers a hand row the way the keyboard reads: 1–9, then 0 for
// the tenth. A hand never holds more than maxHandSize, so every card in it is
// one keypress — the tenth used to be "10", two keys with a wait on the first.
func handSlotLabel(i int) string {
	if i == maxHandSize-1 {
		return "0"
	}
	return strconv.Itoa(i + 1)
}

// cardMenuSlotLabel numbers a row of a card menu the same way: 1–9, then 0 for
// the tenth, so a card offered by a prompt answers to the key it would answer
// to in hand. Only while the digits reach — a menu of eleven rows or more keeps
// plain numbers, and the two-digit read that goes with them.
func cardMenuSlotLabel(i, rows int) string {
	if rows <= 10 && i == 9 {
		return "0"
	}
	return strconv.Itoa(i + 1)
}

// handKeyHint is the same numbering said once, for the prompt under the hand.
func handKeyHint(cards int) string {
	switch {
	case cards <= 0:
		return "[—]"
	case cards == 1:
		return "[1]"
	case cards < maxHandSize:
		return fmt.Sprintf("[1-%d]", cards)
	default:
		return "[1-9,0]"
	}
}

// printEnemyRoster renders one line per living enemy: name, HP, Block, statuses,
// the bracketed detail, and the intent. It is its own function because a hand
// choice made before the combat screen appears — Gambling Chip's opening
// discard — has to be made against the same information.
func (g *Game) printEnemyRoster() {
	for i, e := range g.foes {
		// Bracketed detail: the enemy's innate trait, then whatever powers it
		// carries (Mode Shift, Sharp Hide, …), then per-enemy extras.
		details := make([]string, 0, 4)
		if e.InnateDesc != "" {
			details = append(details, e.InnateDesc)
		}
		if e.Name == "Gremlin Nob" && e.OnPlayerCardPlayed != nil {
			details = append(details, "Anger 2 (gains 2 Str per Skill)")
		}
		details = append(details, e.PowerSummaries()...)
		if e.Name == "Looter" && e.GoldStolen > 0 {
			details = append(details, fmt.Sprintf("Stolen Gold %d", e.GoldStolen))
		}
		// Which orb is holding which card is the decision the roster is read for
		// — break that one and the card comes back — and the line that announced
		// the theft is turns above by the time it is being made.
		if e.StolenCard != nil {
			details = append(details, fmt.Sprintf("Stasis: %s", cardMenuName(e.StolenCard)))
		}
		extra := ""
		for _, detail := range details {
			extra += fmt.Sprintf(" [%s]", detail)
		}
		intent := "??? (Runic Dome hides its intent)"
		if !core.HasRelic(g.player.Relics, "Runic Dome") {
			intent = e.Intent(g.player)
		}
		fmt.Printf("  Enemy %d: %v%s — %v\n", i+1, e, extra, intent)
	}
}

// attackDamageTag renders an attack card's live damage on its own, arrow and
// all. It is what the hand row used to end with, and what the tests read.
func (g *Game) attackDamageTag(c *core.Card) string {
	figure := g.attackDamageFigure(c)
	if figure == "" {
		return ""
	}
	return "  " + core.Paint(core.DamageColor, "→ "+figure)
}

// attackDamageFigure is an attack card's live damage, after the player's
// Strength and Weak and after the target has had its say — the reading without
// the arrow, so a card that also holds Block can put both under one.
// Non-attacks have none. Examples: "9 dmg", "5×2 dmg", "8 dmg to all".
func (g *Game) attackDamageFigure(c *core.Card) string {
	info, ok := core.AttackPreview(g.player, c)
	if !ok {
		return ""
	}
	low, high := g.previewDamage(c, info.PerHit)
	figure := strconv.Itoa(low)
	if high != low {
		// More than one enemy and they do not answer alike — a Vulnerable one
		// beside an untouched one. Both ends, rather than a number that is right
		// for one of them.
		figure = fmt.Sprintf("%d–%d", low, high)
	}
	// Any count but one is worth spelling out, ×0 above all: a Whirlwind with no
	// energy behind it is playable, and the hand has to say that it will land
	// nothing rather than imply the single hit the bare figure reads as.
	if info.Hits != 1 {
		figure += fmt.Sprintf("×%d", info.Hits)
	}
	figure += " dmg"
	if info.AOE {
		figure += " to all"
	}
	return figure
}

// previewDamage prices one hit of a card against the enemies actually standing
// there: the figure the swing will land for once the target has had its say —
// its Vulnerable, its Slow, its Flying, its Intangible. A hand that priced its
// cards against nobody read 6 for a Strike into a Giant Head that would take 9,
// and 6 for one into an Intangible that would take 1.
//
// Two ends, because the answer can differ per enemy and the target is not chosen
// yet. They are the same number whenever the enemies answer alike, which is most
// fights and every fight against one enemy.
//
// The Pen Nib's double is set on the player rather than multiplied afterwards,
// so it lands where the swing lands it: after Strength and Weak, before the
// Intangible cap that answers whatever finally arrives.
func (g *Game) previewDamage(c *core.Card, perHit int) (low, high int) {
	restore := g.player.CardDamageDoubled
	g.player.CardDamageDoubled = g.penNibPrimed(c)
	defer func() { g.player.CardDamageDoubled = restore }()

	// Nobody to price against — the opening discard a Gambling Chip asks for,
	// before the roster is up — is the card against nobody in particular.
	bare := func() (int, int) {
		d := g.player.CalcDamage(&core.Combatant{}, perHit)
		return d, d
	}
	if len(g.foes) == 0 {
		return bare()
	}

	low, high = -1, -1
	for _, foe := range g.foes {
		if foe == nil {
			continue
		}
		d := g.player.CalcDamage(&foe.Combatant, perHit)
		if low < 0 || d < low {
			low = d
		}
		if d > high {
			high = d
		}
	}
	if low < 0 {
		return bare()
	}
	return low, high
}

// penNibPrimed reports whether this card is the Attack the Pen Nib has been
// counting towards — the tenth, the one it doubles. The relic itself fires as
// the card is played, so the counter still reads one short while the card sits
// in hand: 9/10 is the warning that the next Attack is the one.
func (g *Game) penNibPrimed(c *core.Card) bool {
	if c == nil || c.Type != core.TypeAttack || g.player == nil {
		return false
	}
	cur, threshold, ok := g.player.RelicCounter("Pen Nib")
	return ok && threshold > 0 && cur+1 >= threshold
}

// blockGainTag renders a block card's live Block on its own, arrow and all —
// blockGainFigure's half of a row that has nothing else to say.
func (g *Game) blockGainTag(c *core.Card) string {
	figure := g.blockGainFigure(c)
	if figure == "" {
		return ""
	}
	return "  " + core.Paint(core.BlockColor, "→ "+figure)
}

// blockGainFigure is a block card's live Block, after the player's Dexterity and
// Frail. Non-block cards have none. Example: "7 block".
func (g *Game) blockGainFigure(c *core.Card) string {
	info, ok := core.BlockPreview(g.player, c)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%d block", g.player.CalcBlock(info.Amount))
}

// cardFigureTag is what a hand row ends with: everything the card promises,
// under one arrow. An Iron Wave both hits and holds, and two arrows fighting for
// the end of the line read as two cards — "→ 5 dmg, 5 block" is one card saying
// what it does. Each figure keeps its own colour; the arrow belongs to neither,
// and the two spaces stay outside the paint so the row lines up with no colour
// at all.
func (g *Game) cardFigureTag(c *core.Card) string {
	figures := make([]string, 0, 2)
	if dmg := g.attackDamageFigure(c); dmg != "" {
		figures = append(figures, core.Paint(core.DamageColor, dmg))
	}
	if block := g.blockGainFigure(c); block != "" {
		figures = append(figures, core.Paint(core.BlockColor, block))
	}
	if len(figures) == 0 {
		return ""
	}
	return "  → " + strings.Join(figures, ", ")
}

// activeBuffSummary is what is working for the player and activeDebuffSummary
// what is working against, as two lists rather than the one mixed line they used
// to share — a Hex reads as an emergency, and it was being filed between a Demon
// Form and a Metallicize as though it were one more thing going right.
//
// Barricade and Corruption are Role fields rather than powers (both are
// permanent for the fight and nothing stacks them), so they join the buffs here.
func (g *Game) activeBuffSummary() string {
	parts := g.player.BuffSummaries()
	if g.player.Barricade {
		parts = append(parts, "Barricade")
	}
	if g.player.Corruption {
		parts = append(parts, "Corruption")
	}
	return strings.Join(parts, " │ ")
}

func (g *Game) activeDebuffSummary() string {
	parts := g.player.DebuffSummaries()
	// A turn that cannot draw is a Role field rather than a power — Battle
	// Trance sets it and the turn's end clears it — but it is something done to
	// the player and belongs on the line that says what those are, the way
	// Barricade and Corruption join the buffs above.
	if g.player.CannotDrawThisTurn {
		parts = append(parts, "No Draw (you cannot draw cards this turn)")
	}
	return strings.Join(parts, " │ ")
}

func (g *Game) printPileView(name string, pile []*core.Card, ordered bool) {
	fmt.Printf("  %s — %d cards\n", name, len(pile))
	if len(pile) == 0 {
		fmt.Println("  (empty)")
		return
	}

	view := pile
	if name == "Draw Pile" && !ordered {
		fmt.Printf("  Order hidden without Frozen Eye. Showing cards sorted by rarity.\n")
		view = make([]*core.Card, 0, len(pile))
		for _, c := range pile {
			if c != nil {
				view = append(view, c)
			}
		}
		slices.SortStableFunc(view, func(a, b *core.Card) int {
			if diff := rarityRank(a.Rarity) - rarityRank(b.Rarity); diff != 0 {
				return diff
			}
			if a.Name < b.Name {
				return -1
			}
			if a.Name > b.Name {
				return 1
			}
			return 0
		})
	} else if name == "Draw Pile" && ordered {
		view = make([]*core.Card, len(pile))
		for i := range pile {
			view[i] = pile[len(pile)-1-i]
		}
	}

	for i, c := range view {
		if c == nil {
			continue
		}
		cardName := c.Name
		desc := c.Desc
		cost := c.EffectiveCost()
		if c.IsUpgraded() {
			cardName += "+"
			desc = c.DescPlus
		}
		fmt.Printf("  %2d. [%s] %-20s %s\n", i+1, formatCost(cost), cardName, desc)
	}
}

// chooseTarget asks the player to pick one of the living enemies and returns a
// pointer to its embedded Role. Skipped when only one can be aimed at. Press ESC
// to cancel target selection.
//
// A half-dead enemy — a Darkling its Life Link is holding up, the Awakened One's
// fallen first form — is on the field but not a target: it is at 0 HP, which is
// what every other enemy-facing effect in the game already reads. The rows keep
// their number from the enemy roster, so the one that cannot be hit leaves a gap
// rather than shifting the others.
func (g *Game) chooseTarget() *core.Combatant {
	targetable := make([]int, 0, len(g.foes))
	for i, e := range g.foes {
		if e != nil && e.HP > 0 {
			targetable = append(targetable, i)
		}
	}
	switch len(targetable) {
	case 0:
		return nil
	case 1:
		// Still an aimed shot, even with nothing to choose between: the player
		// turns to whatever they are pointing at (see Game.faceEnemy).
		only := &g.foes[targetable[0]].Combatant
		g.faceEnemy(only)
		return only
	}

	// A headless game has no keys left to give: ReadKey answers 'q' forever, and
	// the loop below leaves only on a row or on Esc, so it would spin on that one
	// key and print a line per read. Aim at the first enemy standing instead —
	// what the single-target case above already does — so a test that forgot to
	// script its keys aims wrong rather than hanging. Every other read loop in
	// the game has the same escape (see Game.read, and the combat prompt's
	// keyQuit case).
	if g.testNoInput && len(g.queuedKeys) == 0 {
		first := &g.foes[targetable[0]].Combatant
		g.faceEnemy(first)
		return first
	}

	fmt.Println("  Choose target:")
	keys := make([]string, 0, len(targetable))
	for _, i := range targetable {
		fmt.Printf("    %d. %v\n", i+1, g.foes[i])
		keys = append(keys, strconv.Itoa(i+1))
	}

	for {
		key := g.ReadKey()
		if g.handleGlobalKey(key) {
			continue
		}
		if key == keyEsc {
			return nil
		}
		idx := int(key) - '1'
		if idx < 0 || idx >= len(g.foes) || g.foes[idx] == nil || g.foes[idx].HP == 0 {
			fmt.Fprintf(os.Stderr, "(press %s, or ESC to cancel)\n", strings.Join(keys, "/"))
			continue
		}
		chosen := &g.foes[idx].Combatant
		g.faceEnemy(chosen)
		return chosen
	}
}

// ChooseTarget implements the card engine interface.
func (g *Game) ChooseTarget() *core.Combatant {
	return g.chooseTarget()
}

// formatCost renders a card cost for display. X-cost and unplayable cards hold
// negative sentinels that must not reach the screen as "[-1]".
func formatCost(cost int) string { return core.FormatCost(cost) }

// cardMenuName is a card's display name with its upgrade marker. Searing Blow
// carries its level, since it can hold more than one upgrade.
//
// Every line that names a specific card in play goes through it — menus, and
// the combat log alike. "Played Armaments." after Armaments+ was played reads
// as the wrong card, and a rest-of-combat upgrade counts here just as a
// permanent one does.
// cardOfferName is cardMenuName for a card that is still an offer rather than a
// card in play. The act's upgrade roll sets Upgraded on the offer itself (25 %
// in the City, 50 % in the Beyond), and an offer that reads exactly like the
// plain card is an upgrade the player never knows they were given.
func cardOfferName(cd core.CardData) string {
	if cd.Upgraded {
		return cd.Name + "+"
	}
	return cd.Name
}

// cardOfferCost and cardOfferDesc are the cost and the text an offer carries —
// the upgraded ones when the offer arrived upgraded, whether the act's upgrade
// roll or an egg is what upgraded it. Every surface that shows an offer reads it
// through these, so none of them can name an upgraded card and then describe the
// printed one.
func cardOfferCost(cd core.CardData) int {
	if cd.Upgraded {
		return cd.CostPlus
	}
	return cd.Cost
}

func cardOfferDesc(cd core.CardData) string {
	if cd.Upgraded && cd.DescPlus != "" {
		return cd.DescPlus
	}
	return cd.Desc
}

// paintedOfferName and paintedMenuName are a card's name in its rarity's
// colour, for a row that shows one. cardOfferName and cardMenuName stay plain:
// they are what a column's width is measured on, and painting is the last thing
// done to what goes in the column.
func paintedOfferName(cd core.CardData) string {
	return core.Paint(cd.Rarity.Color(), cardOfferName(cd))
}

func paintedMenuName(c *core.Card) string {
	if c == nil {
		return ""
	}
	return core.Paint(c.Rarity.Color(), cardMenuName(c))
}

// cardOfferLabel renders a whole offer row: name, type, cost and text, all of
// them the upgraded ones when the offer arrived upgraded. Nothing measures it,
// so the name in it is painted.
func cardOfferLabel(cd core.CardData) string {
	return fmt.Sprintf("%s (%s) [%s] %s",
		paintedOfferName(cd), cd.Type, core.FormatCost(cardOfferCost(cd)), cardOfferDesc(cd))
}

// cardNameAndDesc is the sentence form of cardOfferLabel: "Name — what it does".
// It is for the cards that arrive without a menu to read them from — an event's
// curse, the copies a shrine deals out — where the name alone says nothing. A
// card with no text of its own renders as just its name.
func cardNameAndDesc(cd core.CardData) string {
	if desc := cardOfferDesc(cd); desc != "" {
		return fmt.Sprintf("%s — %s", cardOfferName(cd), desc)
	}
	return cardOfferName(cd)
}

func cardMenuName(c *core.Card) string {
	if c == nil {
		return ""
	}
	if c.Name == "Searing Blow" {
		if level := core.SearingBlowLevel(c); level > 0 {
			return fmt.Sprintf("%s+%d", c.Name, level)
		}
		return c.Name
	}
	if c.IsUpgraded() {
		return c.Name + "+"
	}
	return c.Name
}

// cardMenuDesc is a card's description as it stands right now. Most cards just
// swap to their upgraded text; the two that grow during a run (Ritual Dagger's
// banked damage, Searing Blow's upgrade level) report their live numbers.
func cardMenuDesc(c *core.Card) string {
	switch c.Name {
	case "Ritual Dagger":
		growth := 3
		if c.IsUpgraded() {
			growth = 5
		}
		return fmt.Sprintf("Deal %d damage. If Fatal, permanently increase this card's damage by %d. Exhaust.",
			15+c.TotalMisc(), growth)
	case "Searing Blow":
		return core.SearingBlowDesc(c, false)
	}
	if c.IsUpgraded() && c.DescPlus != "" {
		return c.DescPlus
	}
	return c.Desc
}

func (g *Game) ChooseCardFromSlice(prompt string, cards []*core.Card, allowSkip bool) int {
	if len(cards) == 0 {
		return -1
	}
	// A full hand fills every digit, so its Skip has no number left to take: it
	// answers to Esc, which every skippable prompt already accepts. Anything
	// shorter keeps the numbered row.
	rows := len(cards)
	escSkip := allowSkip && rows >= 10
	if allowSkip && !escSkip {
		rows++
	}
	fmt.Println("  " + prompt)
	for i, c := range cards {
		// Priced the way the hand prices it, through the same playCost the play
		// path asks: a menu that offered a Skill at 2 while the hand above it
		// showed the same card at 0 under a Corruption was quoting a price
		// nobody was going to be charged.
		fmt.Printf("    %s. [%s] %-20s %s\n", cardMenuSlotLabel(i, rows), formatCost(g.playCost(c)), cardMenuName(c), cardMenuDesc(c))
	}
	switch {
	case escSkip:
		fmt.Println("    [Esc] Skip")
	case allowSkip:
		fmt.Printf("    %s. Skip\n", cardMenuSlotLabel(rows-1, rows))
	}
	// Esc answers the Skip row where there is one. Where there is not — an
	// Armaments that has to upgrade something — it is not an answer at all.
	choice := int(g.ReadCardSlot(rows, allowSkip)) - 1
	if allowSkip && (choice == len(cards) || choice < 0) {
		return -1
	}
	return choice
}

func (g *Game) ChooseCardsFromHand(prompt string, max int) []int {
	if max <= 0 || len(g.player.Hand) == 0 {
		return nil
	}

	selected := make([]int, 0, min(max, len(g.player.Hand)))
	chosen := make(map[int]bool)

	for len(selected) < max && len(chosen) < len(g.player.Hand) {
		remaining := make([]*core.Card, 0, len(g.player.Hand)-len(chosen))
		indexMap := make([]int, 0, len(g.player.Hand)-len(chosen))
		for i, c := range g.player.Hand {
			if chosen[i] {
				continue
			}
			remaining = append(remaining, c)
			indexMap = append(indexMap, i)
		}
		if len(remaining) == 0 {
			break
		}

		choice := g.ChooseCardFromSlice(prompt, remaining, true)
		if choice < 0 {
			break
		}

		idx := indexMap[choice]
		chosen[idx] = true
		selected = append(selected, idx)
	}

	return selected
}

func (g *Game) ChooseHandCard(prompt string, allowSkip bool) int {
	return g.ChooseCardFromSlice(prompt, g.player.Hand, allowSkip)
}

func (g *Game) ChooseDiscardCard(prompt string, allowSkip bool) int {
	return g.ChooseCardFromSlice(prompt, g.player.DiscardPile, allowSkip)
}

func (g *Game) ChooseExhaustCard(prompt string, allowSkip bool) int {
	return g.ChooseCardFromSlice(prompt, g.player.ExhaustPile, allowSkip)
}

func (g *Game) ChooseDrawPileCard(prompt string, allowSkip bool) int {
	if core.HasRelic(g.player.Relics, "Frozen Eye") {
		ordered := make([]*core.Card, len(g.player.DrawPile))
		for i := range g.player.DrawPile {
			ordered[i] = g.player.DrawPile[len(g.player.DrawPile)-1-i]
		}
		choice := g.ChooseCardFromSlice(prompt, ordered, allowSkip)
		if choice < 0 {
			return -1
		}
		return len(g.player.DrawPile) - 1 - choice
	}
	return g.ChooseCardFromSlice(prompt, g.player.DrawPile, allowSkip)
}

// relicDisplayName is a relic's name, with its progress appended when it counts
// toward something ("Happy Flower 2/3"). Shared by the status line and the
// relic view so the two can never disagree.
func (g *Game) relicDisplayName(relic core.Relic) string {
	if cur, threshold, ok := g.player.RelicCounter(relic.Name); ok {
		return fmt.Sprintf("%s %d/%d", relic.Name, cur, threshold)
	}
	return relic.Name
}

// printRelicView lists every relic with what it actually does. The status line
// has room for names only, so without this the description is visible just once,
// at the moment the relic is picked up.
func (g *Game) printRelicView() {
	relics := g.player.Relics
	fmt.Printf("  %s's Relics — %d\n\n", g.player.Name, len(relics))
	if len(relics) == 0 {
		fmt.Println("  (none)")
	} else {
		names := make([]string, len(relics))
		width := 0
		for i, relic := range relics {
			names[i] = g.relicDisplayName(relic)
			width = max(width, len(names[i]))
		}
		// Painted by tier, laid out against the plain names — see core.PadTo.
		for i, relic := range relics {
			painted := core.Paint(g.relicColor(relic.Name), names[i])
			fmt.Printf("  %2d. %s  %s\n", i+1, core.PadTo(painted, names[i], width), relic.Desc)
		}
	}
	// The keys are not relics and are listed apart from them, but this is the
	// screen that answers "what is this run carrying", and on floor 51 the answer
	// is the only thing that matters.
	if held := g.keys.String(); held != "" {
		fmt.Printf("\n  Keys — %s\n", held)
	}
}

// Alternate-screen control sequences. Entering switches the terminal to a
// secondary buffer (as pagers like less do); leaving restores the primary buffer
// — including its scrollback — exactly as it was.
const (
	altScreenEnter = "\x1b[?1049h\x1b[H" // enable alt buffer + home the cursor
	altScreenLeave = "\x1b[?1049l"       // disable alt buffer, restoring the prior screen
	altScreenClear = "\x1b[2J\x1b[H"     // wipe it and home the cursor, between redraws
)

// showOverlay renders a transient view (the deck, a pile, the map) on the
// terminal's alternate screen buffer, waits for a keypress, then switches back.
// Because the terminal restores the previous screen verbatim, a shortcut view no
// longer buries the active prompt or leaves a dump in the scrollback — the player
// returns to exactly where they were.
func (g *Game) showOverlay(title string, body func()) {
	g.showLiveOverlay(title, "press any key to return", body, func(byte) bool { return false })
}

// showLiveOverlay is showOverlay for a view that answers keys of its own: render
// draws it, handle takes the keypress and reports whether the view should be
// drawn again. Returning false leaves, which is how the plain overlay above is
// the same function — a view that answers nothing.
//
// For headless test games it renders the body inline (no escape codes, no key
// wait, and no prompt — there is no key to press), so tests that call the
// underlying view functions are unaffected.
func (g *Game) showLiveOverlay(title, prompt string, render func(), handle func(key byte) bool) {
	if g == nil || g.testNoInput {
		render()
		return
	}
	fmt.Print(altScreenEnter)
	// Always return to the primary screen, even if the wait unwinds (e.g. the
	// player presses 'r' to quick-restart while the overlay is open).
	defer fmt.Print(altScreenLeave)

	for {
		fmt.Print(altScreenClear)
		if title != "" {
			fmt.Printf("  ── %s ──\n\n", title)
		}
		render()
		fmt.Printf("\n  ── %s ──", prompt)
		if !handle(g.ReadKey()) {
			return
		}
	}
}
