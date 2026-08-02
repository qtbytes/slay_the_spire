package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// markOfTheBloom is the Beyond's price for a fully upgraded deck: Mind Bloom's
// "I am Awake" hands it over, and from then on nothing heals — see
// Game.restoreHP, the single point every heal in the game passes through. It is
// in no random pool; the event is the only way to it.
var markOfTheBloom = core.Relic{Name: "Mark of the Bloom", Desc: "You can no longer heal."}

// ── Relics that answer a card entering the deck ───────────────────────────────
//
// Five relics share that one moment, so they live together here rather than
// inline in addCardToDeck, which calls them in the order below: Omamori refuses
// the card outright, an egg upgrades it on the way in, and Darkstone Periapt and
// Ceramic Fish pay out for it once it has landed.

// omamoriNegates reports whether Omamori swallows an obtained Curse, spending
// one of its two charges to do it. A negated Curse never reaches the deck, so
// none of the other obtain relics see it either.
//
// Every Curse counts, the unremovable ones included: a charm that stops a Curse
// from arriving is never asked whether the deck could have shed it later, so the
// Necronomicurse is turned away at the door like any other — the relic that
// charges it keeps its upside and loses its price.
func (g *Game) omamoriNegates(card *core.Card) bool {
	if card.Type != core.TypeCurse {
		return false
	}
	if !g.player.SpendRelicCharge("Omamori") {
		return false
	}
	left, _, _ := g.player.RelicCounter("Omamori")
	fmt.Printf("  Omamori negates %s. (%d left)\n", card.Name, left)
	return true
}

// eggRelics pairs each card type with the egg that upgrades it. An
// already-upgraded card is nothing to an egg.
var eggRelics = map[core.CardType]string{
	core.TypeAttack: "Molten Egg",
	core.TypeSkill:  "Toxic Egg",
	core.TypePower:  "Frozen Egg",
}

// eggUpgradedOffer hands a card over the way the egg holding it will: an offer of
// the egg's type is upgraded before it is shown, so a card reward, the
// merchant's shelf and an event's list all name, cost and read as the card the
// player is actually going to get. Upgrading it after the choice was made left
// the decision blind.
//
// Searing Blow is the exception, and has to be: its upgrade is a level counted
// on the card, not the flag an offer carries, so there is no upgraded form for
// CardData to hold. It is offered as printed and hatchEggRelic levels it as it
// lands.
func (g *Game) eggUpgradedOffer(card core.CardData) core.CardData {
	if g == nil || g.player == nil {
		return card
	}
	egg, ok := eggRelics[card.Type]
	if !ok || card.Upgraded || card.Name == "Searing Blow" {
		return card
	}
	if !core.HasRelic(g.player.Relics, egg) {
		return card
	}
	card.Upgraded = true
	return card
}

// eggUpgradedOffers is eggUpgradedOffer over a whole reward screen's worth.
func (g *Game) eggUpgradedOffers(cards []core.CardData) []core.CardData {
	for i := range cards {
		cards[i] = g.eggUpgradedOffer(cards[i])
	}
	return cards
}

// hatchEggRelic upgrades the deck card at idx if the egg for its type is held.
// It is the rule behind the relic, and what covers every card that reaches the
// deck with no offer screen to preview it: an event's gift, a duplicated card,
// the Match and Keep shrine's face-down pairs. A card that arrived upgraded —
// including one an egg upgraded as an offer — is already what the egg would
// make of it, so it is left alone.
func (g *Game) hatchEggRelic(idx int) {
	if idx < 0 || idx >= len(g.player.Deck) {
		return
	}
	card := g.player.Deck[idx]
	egg, ok := eggRelics[card.Type]
	if !ok || card.Upgraded || !core.HasRelic(g.player.Relics, egg) {
		return
	}
	fmt.Printf("  %s hatches over %s.\n", egg, card.Name)
	g.UpgradeDeckCard(idx)
}

// payForObtainedCard is the pair of relics that pay out for a card obtained:
// Ceramic Fish's gold for any card at all, and Darkstone Periapt's Max HP for
// the Curses nobody else wants.
func (g *Game) payForObtainedCard(card *core.Card) {
	if core.HasRelic(g.player.Relics, "Ceramic Fish") {
		fmt.Println("  Ceramic Fish grants 9 Gold.")
		g.GainGold(9)
	}
	if card.Type == core.TypeCurse && core.HasRelic(g.player.Relics, "Darkstone Periapt") {
		g.raiseMaxHP(6)
		fmt.Printf("  Darkstone Periapt draws vitality from the curse. (Max HP %d)\n", g.player.MAX_HP)
	}
}

// relicRewardCardCount is how many cards a card reward shows: the base it was
// asked for, one more for a Question Card, two fewer for a Busted Crown, and
// never fewer than one — a reward with nothing on it is not a reward.
//
// Every card reward answers to these two, the boss's rares included. What does
// not is anything that is not a card reward: the merchant's shelf, the Library's
// twenty, and cards conjured mid-fight. The roll sites in this file are what
// keep that line — see rollCardReward.
func (g *Game) relicRewardCardCount(base int) int {
	if g == nil || g.player == nil {
		return base
	}
	if core.HasRelic(g.player.Relics, "Question Card") {
		base++
	}
	if core.HasRelic(g.player.Relics, "Busted Crown") {
		base -= 2
	}
	return max(1, base)
}

// ── The card rarity offset ────────────────────────────────────────────────────
//
// A run that has not been shown a Rare in a while is shown one sooner, and a run
// that has just been shown one is turned away from the next. The Card Rewards
// wiki calls it the rarity offset: it starts at -5%, every Common rolled in a
// card reward moves it 1% towards Rare, any Rare rolled resets it, and it stops
// climbing at +40%.
//
// The -5% start is the reason a Rare cannot turn up in the first card reward of
// a run: it is more than the 3% a normal fight offers, so there is no Rare
// chance left at all. That is the rule, not an accident of it.
//
// It is held as the count of Commons since the last Rare rather than as the
// offset itself, so the zero value is exactly the state a run starts in — a new
// game, a test's game, and a save written before any of this existed all begin
// where they should without anybody having to remember to set them.
const (
	cardOffsetStart = -5 // where a run begins, and where a Rare sends it back to
	cardOffsetMax   = 40 // and no further, however long the drought
)

// cardRarityOffset is the run's current offset.
func (g *Game) cardRarityOffset() int {
	return min(cardOffsetStart+g.commonCardsSinceRare, cardOffsetMax)
}

// cardRewardOdds is the table a card reward rolls against: the encounter's own
// base, widened at the Rare end by N'loth's Gift, then shifted by the offset.
//
// The relic goes first because it replaces the run's base chance rather than
// scaling whatever the drought has made of it — a tripled 3% is 9%, which the
// offset then moves like any other base.
func (g *Game) cardRewardOdds(elite bool) core.RarityOdds {
	odds := core.NormalCardOdds
	if elite {
		odds = core.EliteCardOdds
	}
	if g.player != nil && core.HasRelic(g.player.Relics, "N'loth's Gift") {
		odds.Rare *= 3
	}
	return odds.WithOffset(g.cardRarityOffset())
}

// noteCardReward moves the offset by what a reward rolled and hands the cards
// straight back, so a roll site cannot take its cards and forget to. Only card
// rewards move it: the merchant reads the offset without touching it, and a
// card conjured mid-combat is not a reward at all.
func (g *Game) noteCardReward(rewards []core.CardData) []core.CardData {
	for _, card := range rewards {
		switch card.Rarity {
		case core.RarityCommon:
			g.commonCardsSinceRare++
		case core.RarityRare:
			g.commonCardsSinceRare = 0
		}
	}
	return rewards
}

// prismaticRewardPool is what a card reward draws from while Prismatic Shard is
// held: every class's cards and the colorless ones, bucketed by rarity like any
// other pool. It returns nil when the relic is not held, which is how the roll
// sites below ask whether the Shard is in play at all.
//
// The Shard widens what a reward may contain and changes nothing about how it is
// rolled. The rarity table is still the encounter's, still shifted by the run's
// offset, still tripled at the top by N'loth's Gift — a reward is simply drawn
// from a larger deck of possibilities.
//
// Unplayable cards are dropped on the way in: another class's Status is not a
// reward, whatever colour it is.
func (g *Game) prismaticRewardPool() *core.CardPool {
	if g == nil || g.catalog == nil || g.player == nil {
		return nil
	}
	if !core.HasRelic(g.player.Relics, "Prismatic Shard") {
		return nil
	}
	every := [][]core.CardData{
		g.catalog.ColorlessRewards(),
		g.catalog.Ironclad,
		g.catalog.Silent,
		g.catalog.Defect,
		g.catalog.Watcher,
	}
	cards := make([]core.CardData, 0, 512)
	for _, group := range every {
		for _, cd := range group {
			if !cd.Unplayable {
				cards = append(cards, cd)
			}
		}
	}
	return core.NewCardPool(cards)
}

// rollCardReward is one card reward's worth of cards, from the player's own pool
// or from every colour at once if the run is carrying a Prismatic Shard.
//
// Every card reward the run hands out is rolled here or in its sibling below,
// which is what keeps both rules honest: the offset moves for all of them, and
// the Shard reaches all of them. That is the relic as the wiki describes it
// rather than as its own text does — a Dream Catcher, a Tiny House and an Orrery
// are card rewards that name no colour, so the Shard colours them too. The
// Sensory Stone and the merchant's colorless shelf ask for colorless cards by
// name and do not come through here; the Library's twenty is not a reward.
// base is how many cards the reward would show on its own; how many it actually
// shows is relicRewardCardCount's answer, applied here rather than by the
// caller. A card reward that worked its own count out was how the Dream Catcher
// came to honour a Question Card and ignore a Busted Crown, and how the Orrery
// came to ignore both.
func (g *Game) rollCardReward(base int, elite bool) []core.CardData {
	if g.player == nil {
		return nil
	}
	n := g.relicRewardCardCount(base)
	odds := g.cardRewardOdds(elite)
	if pool := g.prismaticRewardPool(); pool != nil {
		return g.noteCardReward(g.player.GenRewardFromPool(g.rng, pool, n, odds))
	}
	return g.noteCardReward(g.player.GenCardReward(g.rng, n, odds))
}

// rollBossCardReward is the act boss's: rare all through, so it asks the offset
// nothing — but the Rares it hands over reset it like any others, and the Shard
// widens which class's Rares they may be.
func (g *Game) rollBossCardReward(base int) []core.CardData {
	if g.player == nil {
		return nil
	}
	n := g.relicRewardCardCount(base)
	if pool := g.prismaticRewardPool(); pool != nil {
		return g.noteCardReward(pool.RollRareCards(g.rng, n))
	}
	return g.noteCardReward(g.player.GenBossCardReward(g.rng, n))
}

// colorlessCardReward deals n different colorless cards — a reward never lists
// the same card twice — rolled on the same rarity table a class card reward
// uses, which is what puts a colorless reward within reach of N'loth's Gift and
// of the offset alike.
//
// n is the caller's, not relicRewardCardCount's, because the two callers are not
// the same kind of thing: the Sensory Stone is a card reward and asks for the
// relics itself, while the Toolbox conjures cards into a hand mid-fight, which
// no reward relic has any business widening.
func (g *Game) colorlessCardReward(n int) []core.CardData {
	if g.player == nil {
		return nil
	}
	pool := core.NewCardPool(g.catalog.ColorlessRewards())
	return g.noteCardReward(g.player.GenRewardFromPool(g.rng, pool, n, g.cardRewardOdds(false)))
}

// singingBowlMaxHP is what the Bowl trades a card reward for.
const singingBowlMaxHP = 2

// printCardRewardRows lists a card reward and the rows below it, and returns the
// Singing Bowl row's number (0 when the relic is not held) and the Skip row's.
// Every card reward in the game — combat, event, relic pickup — is laid out by
// this, so the Bowl is offered wherever a card is being added to the deck.
func (g *Game) printCardRewardRows(rewards []core.CardData) (bowl, skip int) {
	for i, c := range rewards {
		fmt.Printf("    %d. %s\n", i+1, cardOfferLabel(c))
	}
	skip = len(rewards) + 1
	if core.HasRelic(g.player.Relics, "Singing Bowl") {
		bowl = skip
		skip++
		fmt.Printf("    %d. Raise your Max HP by %d instead (Singing Bowl)\n", bowl, singingBowlMaxHP)
	}
	fmt.Printf("    %d. Skip\n", skip)
	return bowl, skip
}

// takeSingingBowl trades the card reward for Max HP. Like every other Max HP
// gain in the run it brings current HP up with it — see raiseMaxHP.
func (g *Game) takeSingingBowl() {
	g.raiseMaxHP(singingBowlMaxHP)
	fmt.Printf("  Singing Bowl raises your Max HP to %d.\n", g.player.MAX_HP)
}

// raiseMaxHP is every Max HP gain in the run: the ceiling goes up, and the HP
// that comes with it is healing.
//
// The two halves are separate on purpose. Mark of the Bloom refuses healing and
// nothing else, so under it the ceiling still rises and the HP does not — you
// get the room, not the blood. Raised before the heal, so the heal is not capped
// by the old maximum.
func (g *Game) raiseMaxHP(amount int) {
	if g == nil || g.player == nil || amount <= 0 {
		return
	}
	g.player.MAX_HP += uint(amount)
	g.restoreHP(amount)
}

// chooseCardReward offers one card reward and reports whether a card was taken.
// Trading it to the Singing Bowl is not taking a card.
func (g *Game) chooseCardReward(rewards []core.CardData, title string) bool {
	if len(rewards) == 0 {
		return false
	}
	rewards = g.eggUpgradedOffers(rewards)

	fmt.Println(title)
	bowl, skip := g.printCardRewardRows(rewards)

	choice := int(g.Read(uint8(skip)))
	switch {
	case choice >= 1 && choice <= len(rewards):
		card := rewards[choice-1]
		g.addCardToDeck(core.NewCard(card, core.ResolveCardEffect(card.Name)),
			fmt.Sprintf("  Added %s to your deck.", cardOfferName(card)))
		return true
	case bowl > 0 && choice == bowl:
		g.takeSingingBowl()
		return false
	}

	fmt.Println("  Skipped card reward.")
	return false
}

func (g *Game) applyRelicPickupEffects(relic core.Relic) {
	if bossEnergyRelics[relic.Name] {
		g.player.MaxEnergy++
		fmt.Printf("  %s grants 1 Energy at the start of your turn. (Energy %d)\n", relic.Name, g.player.MaxEnergy)
	}

	switch relic.Name {
	case "Astrolabe":
		g.resolveAstrolabe()
	case "Bottled Flame":
		g.resolveBottle(relic.Name, core.TypeAttack)
	case "Bottled Lightning":
		g.resolveBottle(relic.Name, core.TypeSkill)
	case "Bottled Tornado":
		g.resolveBottle(relic.Name, core.TypePower)
	case "Black Blood":
		// Black Blood is an upgrade of the starter, not a second relic.
		g.player.Relics = core.RemoveRelic(g.player.Relics, "Burning Blood")
		fmt.Println("  Black Blood replaces Burning Blood.")
	case "Calling Bell":
		g.resolveCallingBell()
	case "Empty Cage":
		g.resolveEmptyCage()
	case "Necronomicon":
		// The book's price. Taken from the catalog, which is the card's source
		// of truth — the inline core.MakeNecronomicurse is held to the same
		// data, flag for flag, but the catalog is where it comes from.
		fmt.Println("  The Necronomicon writes itself into your deck.")
		GainNamedCards{name: "Necronomicurse", count: 1}.Apply(g)
	case "Pandora's Box":
		g.resolvePandorasBox()
	case "Tiny House":
		g.resolveTinyHouse()
	}

	switch relic.Name {
	case "Lee's Waffle":
		g.player.MAX_HP += 7
		g.restoreHP(int(g.player.MAX_HP))
		fmt.Printf("  Lee's Waffle raises your Max HP to %d and fully heals you.\n", g.player.MAX_HP)
	case "Strawberry":
		g.raiseMaxHP(7)
		fmt.Printf("  Strawberry raises your Max HP to %d.\n", g.player.MAX_HP)
	case "Pear":
		g.raiseMaxHP(10)
		fmt.Printf("  Pear raises your Max HP to %d.\n", g.player.MAX_HP)
	case "Mango":
		g.raiseMaxHP(14)
		fmt.Printf("  Mango raises your Max HP to %d.\n", g.player.MAX_HP)
	case "Old Coin":
		fmt.Println("  Old Coin grants 300 gold.")
		g.GainGold(300)
	case "War Paint":
		skills := make([]int, 0, len(g.player.Deck))
		for i, c := range g.player.Deck {
			if c != nil && c.Type == core.TypeSkill && !c.Upgraded {
				skills = append(skills, i)
			}
		}
		for upgraded := 0; upgraded < 2 && len(skills) > 0; upgraded++ {
			choice := g.rng.Intn(len(skills))
			idx := skills[choice]
			g.UpgradeDeckCard(idx)
			skills = append(skills[:choice], skills[choice+1:]...)
		}
	case "Whetstone":
		attacks := make([]int, 0, len(g.player.Deck))
		for i, c := range g.player.Deck {
			if c != nil && c.Type == core.TypeAttack && !c.Upgraded {
				attacks = append(attacks, i)
			}
		}
		for upgraded := 0; upgraded < 2 && len(attacks) > 0; upgraded++ {
			choice := g.rng.Intn(len(attacks))
			idx := attacks[choice]
			g.UpgradeDeckCard(idx)
			attacks = append(attacks[:choice], attacks[choice+1:]...)
		}
	case "Cauldron":
		g.resolveCauldron()
	case "Dolly's Mirror":
		g.resolveDollysMirror()
	case "Orrery":
		g.resolveOrrery()
	}
}

// resolveAstrolabe transforms 3 chosen cards and upgrades what they become.
// transformDeckCard appends the replacement at the end of the deck, so that is
// where the upgrade lands.
//
// All three are chosen at one prompt, off the deck as it stood when the relic
// was picked up, and only then does any of it happen. Asked one at a time, the
// second prompt listed the card the first transform had just made — a deck could
// be re-transformed through the relic's own output, which is not what the three
// picks of a single screen do.
func (g *Game) resolveAstrolabe() {
	picks := g.chooseDeckCards("  Astrolabe: choose 3 cards to Transform, then Upgrade:", 3, transformableDeckCards)
	if len(picks) == 0 {
		return
	}

	// Held as cards rather than as the indices they were picked at: each
	// transform takes a card out of the deck and puts the replacement on the end,
	// which moves every index after it.
	chosen := make([]*core.Card, 0, len(picks))
	for _, idx := range picks {
		if idx >= 0 && idx < len(g.player.Deck) && g.player.Deck[idx] != nil {
			chosen = append(chosen, g.player.Deck[idx])
		}
	}
	for _, card := range chosen {
		idx := slices.Index(g.player.Deck, card)
		if idx < 0 || !g.transformDeckCard(idx) {
			continue
		}
		g.UpgradeDeckCard(len(g.player.Deck) - 1)
	}
}

// resolveCallingBell grants a Curse and one relic of each combat tier. The three
// are offered rather than handed over: the player takes them one at a time, in
// whatever order they like, and can leave behind any they would rather not have.
// Order is not cosmetic — a relic taken earlier is one a later pickup effect can
// see, and one more roll of the shop's or reward's dice has happened by then.
func (g *Game) resolveCallingBell() {
	// Curse of the Bell is the Bell's own Curse and the reason the relic's text
	// calls it unique: it is in no pool, nothing else hands it out, and once it
	// is in the deck no removal will take it. The Bell used to curse with a
	// Writhe, which is a card the Beyond gives away for free at a shrine.
	//
	// It comes from the catalog, like every other Curse an event or a relic
	// deals out — that is where its text lives, and the flags the loader reads
	// out of that text with it.
	data := g.curseCardData("Curse of the Bell")
	curse := core.NewCard(data, core.ResolveCardEffect(data.Name))
	g.addCardToDeck(curse, fmt.Sprintf("  Calling Bell curses your deck with %s.", curse.Name))

	var offers []core.Relic
	for _, tier := range combatRelicTiers {
		if relic, ok := g.drawRelic(tier, nil); ok {
			offers = append(offers, relic)
		}
	}

	for len(offers) > 0 {
		fmt.Println("  Calling Bell offers:")
		for i, relic := range offers {
			fmt.Printf("    %d. %s — %s\n", i+1, g.paintedRelicName(relic.Name), core.NormalizeEnergy(relic.Desc))
		}
		fmt.Printf("    %d. Leave the rest\n", len(offers)+1)

		choice := int(g.Read(uint8(len(offers) + 1)))
		if choice < 1 || choice > len(offers) {
			fmt.Println("  You leave the rest of the Bell's relics behind.")
			return
		}
		relic := offers[choice-1]
		offers = append(offers[:choice-1], offers[choice:]...)
		fmt.Printf("  Calling Bell yields %s.\n", relic.Name)
		g.obtainRelic(relic)
	}
}

// resolveEmptyCage removes 2 chosen cards from the deck.
func (g *Game) resolveEmptyCage() {
	for i := range 2 {
		if len(g.player.Deck) == 0 {
			return
		}
		idx := g.chooseDeckCard(fmt.Sprintf("  Empty Cage: choose a card to remove (%d of 2):", i+1), "", removableDeckCards)
		if idx < 0 || !g.removeDeckCardAt(idx) {
			return
		}
	}
}

// resolvePandorasBox transforms every Strike and Defend in the deck. It works by
// repeatedly transforming the first one it finds: transformDeckCard moves the
// replacement to the end of the deck, and the pool it draws from holds no
// starter cards, so the search always makes progress.
func (g *Game) resolvePandorasBox() {
	transformed := 0
	for {
		idx := -1
		for i, c := range g.player.Deck {
			if c != nil && (c.Name == "Strike" || c.Name == "Defend") {
				idx = i
				break
			}
		}
		if idx < 0 || !g.transformDeckCard(idx) {
			break
		}
		transformed++
	}
	fmt.Printf("  Pandora's Box transformed %d Strike and Defend cards.\n", transformed)
}

// resolveTinyHouse hands over its whole shopping list: a potion, gold, Max HP,
// a card, and one random upgrade.
func (g *Game) resolveTinyHouse() {
	if potion := g.rollUniformPotion(); potion.Name != "" {
		g.AddPotion(potion)
	}
	g.GainGold(50)
	g.raiseMaxHP(5)
	fmt.Printf("  Tiny House raises your Max HP to %d.\n", g.player.MAX_HP)

	if rewards := g.rollCardReward(3, false); len(rewards) > 0 {
		g.chooseCardReward(rewards, "  Tiny House offers a card:")
	}

	upgradeable := make([]int, 0, len(g.player.Deck))
	for i, c := range g.player.Deck {
		if canUpgrade(c) {
			upgradeable = append(upgradeable, i)
		}
	}
	if len(upgradeable) > 0 {
		g.UpgradeDeckCard(upgradeable[g.rng.Intn(len(upgradeable))])
	}
}

func (g *Game) obtainRelic(relic core.Relic) {
	g.player.Relics = append(g.player.Relics, relic)
	g.applyRelicPickupEffects(relic)
}

// resolveCauldron brews 5 random potions on pickup. AddPotion prompts to
// discard when the belt is full, so a full belt still lets the player keep the
// brews they want.
func (g *Game) resolveCauldron() {
	fmt.Println("  Cauldron brews 5 random potions.")
	for range 5 {
		potion := g.rollUniformPotion()
		if potion.Name == "" {
			return
		}
		g.AddPotion(potion)
	}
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
		fmt.Printf("    %d. %s [%s] %s\n", i+1, card.Name, core.FormatCost(card.Cost), card.Desc)
	}
	choice := g.Read(uint8(len(offers)))
	card := core.NewCard(offers[choice-1], core.ResolveCardEffect(offers[choice-1].Name))
	g.AddCardToHand(card)
	fmt.Printf("  Toolbox adds %s to your hand.\n", card.Name)
	g.player.ToolboxPending = false
}

// resolveGamblingChip trades in any part of the opening hand, card for card.
//
// It runs from the first player turn rather than from combat start because
// there is no hand to gamble with until one has been dealt — and because the
// discard is meant to happen "during your turn", which is what discard triggers
// key on. The replacement draw can reshuffle the pile it just fed, so a card
// thrown away here may come straight back.
func (g *Game) resolveGamblingChip() {
	g.player.GamblingChipPending = false
	if len(g.player.Hand) == 0 {
		return
	}

	// Which cards are worth keeping depends entirely on what is across the
	// table, and the combat screen has not been drawn yet at this point in the
	// turn — so the enemies and their intents lead the prompt.
	if len(g.foes) > 0 {
		fmt.Println()
		g.printEnemyRoster()
	}
	fmt.Println("\n  Gambling Chip: discard any number of cards, then draw that many.")
	picks := g.ChooseCardsFromHand("Choose a card to discard (Skip to keep the rest):", len(g.player.Hand))
	if len(picks) == 0 {
		fmt.Println("  Gambling Chip: you keep your hand.")
		return
	}

	discarded := g.discardHandCards(picks)
	if len(discarded) == 0 {
		return
	}
	names := make([]string, 0, len(discarded))
	for _, c := range discarded {
		names = append(names, c.Name)
	}
	fmt.Printf("  Gambling Chip discards %s.\n", strings.Join(names, ", "))
	g.drawCards(len(discarded))
}

func (g *Game) resolveDollysMirror() {
	if len(g.player.Deck) == 0 {
		fmt.Println("  Dolly's Mirror finds no card to copy.")
		return
	}

	fmt.Println("  Dolly's Mirror: choose a card to duplicate:")
	for i, c := range g.player.Deck {
		name := c.Name
		if c.Upgraded {
			name += "+"
		}
		fmt.Printf("    %d. %s\n", i+1, name)
	}
	choice := g.Read(uint8(len(g.player.Deck)))
	copyCard := duplicateDeckCard(g.player.Deck[choice-1])
	g.addCardToDeck(copyCard, fmt.Sprintf("  Dolly's Mirror duplicates %s.", copyCard.Name))
}

// duplicateDeckCard copies a card for a duplication effect. The copy is not
// bottled however bottled the original was: a bottle holds one card, and a copy
// of it is a different card — which is why duplicating a bottled card does not
// put the copy in your opening hand.
func duplicateDeckCard(c *core.Card) *core.Card {
	if c == nil {
		return nil
	}
	cp := c.Clone()
	cp.Bottled = false
	return cp
}

func (g *Game) resolveOrrery() {
	if g.player == nil || g.player.Pool == nil {
		return
	}

	const orreryPicks = 5
	fmt.Printf("  Orrery offers %d cards to add to your deck:\n", orreryPicks)
	for i := range orreryPicks {
		rewards := g.rollCardReward(3, false)
		if len(rewards) == 0 {
			return
		}
		// Each pick stands on its own. Skipping one forfeits that card only —
		// the remaining picks still come, so a single unwanted set of three
		// cannot cost the player the rest of the relic.
		g.chooseCardReward(rewards, fmt.Sprintf("  Choose a card to add to your deck (%d of %d):", i+1, orreryPicks))
	}
}

// ─── The bottles ─────────────────────────────────────────────────────────────

// bottleableCard reports whether a bottle may take this card: one of its own
// type, and not a Basic starter — a bottle that could hold a Strike would be
// holding nothing worth carrying, which is what relics.md's "non-basic attack in
// deck" condition says.
func bottleableCard(c *core.Card, cardType core.CardType) bool {
	return c != nil && c.Type == cardType &&
		c.Rarity != core.RarityBasic && !c.Bottled
}

// deckHasBottleableCard reports whether the deck holds anything the bottle for
// cardType could take. It gates the relic's appearance: an empty bottle is no
// relic at all.
func (g *Game) deckHasBottleableCard(cardType core.CardType) bool {
	if g == nil || g.player == nil {
		return false
	}
	for _, c := range g.player.Deck {
		if bottleableCard(c, cardType) {
			return true
		}
	}
	return false
}

// resolveBottle asks which card goes into the bottle and marks it. The mark
// travels with the card, so removing or transforming it later empties the
// bottle — the relic keeps its place on the shelf and stops doing anything,
// exactly as it would if the card had never been chosen.
func (g *Game) resolveBottle(relicName string, cardType core.CardType) {
	if !g.deckHasBottleableCard(cardType) {
		fmt.Printf("  %s has nothing to hold.\n", relicName)
		return
	}
	prompt := fmt.Sprintf("  %s: choose the %s it will hold:", relicName, strings.ToLower(string(cardType)))
	idx := g.chooseDeckCardWhere(prompt, "", func(c *core.Card) bool {
		return bottleableCard(c, cardType)
	}, false)
	if idx < 0 || idx >= len(g.player.Deck) || g.player.Deck[idx] == nil {
		return
	}
	g.player.Deck[idx].Bottled = true
	fmt.Printf("  %s now holds %s. It will open every combat in your hand.\n",
		relicName, cardMenuName(g.player.Deck[idx]))
}

// placeBottledCardsOnTop lifts every bottled card to the top of the freshly
// shuffled draw pile, so the opening deal picks it up.
//
// Putting it there rather than handing it straight to the hand is what makes the
// wiki's two sentences true at once: it takes the place of a drawn card, and it
// is still considered drawn. Everything the draw does happens to it — Snecko Eye
// randomises its cost, the Void drains its Energy, and every on-draw hook fires
// — none of which would if the card were slipped into the hand behind the
// deal's back.
func (g *Game) placeBottledCardsOnTop() {
	if g == nil || g.player == nil {
		return
	}
	kept := g.player.DrawPile[:0]
	var bottled []*core.Card
	for _, c := range g.player.DrawPile {
		if c != nil && c.Bottled {
			bottled = append(bottled, c)
			continue
		}
		kept = append(kept, c)
	}
	if len(bottled) == 0 {
		return
	}
	// The draw takes from the end of the pile, so the end is the top.
	g.player.DrawPile = append(kept, bottled...)
}
