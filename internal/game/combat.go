package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// initCombat copies the deck into a freshly shuffled draw pile and
// resets all per-fight card state. Call once at the start of each combat.
func (g *Game) initCombat() {
	// The fight starts here, not at the first turn: everything from this point to
	// the victory line is "during combat", which is what lets the Magic Flower
	// boost a combat-start heal (Blood Vial, Pantograph) and lets the Red Skull
	// read the HP the fight opens on. runCombat lowers it again on the way out.
	g.inCombat = true

	clearCombatState := func(cards []*core.Card) {
		for _, c := range cards {
			if c == nil {
				continue
			}
			c.ClearCombatUpgrade()
			c.ClearCombatMisc()
		}
	}

	clearCombatState(g.player.Deck)
	clearCombatState(g.player.Hand)
	clearCombatState(g.player.DiscardPile)
	clearCombatState(g.player.ExhaustPile)

	g.player.DrawPile = make([]*core.Card, 0, len(g.player.Deck))
	for _, c := range g.player.Deck {
		if c == nil {
			g.player.DrawPile = append(g.player.DrawPile, nil)
			continue
		}
		cp := c.Clone()
		cp.ClearCombatUpgrade()
		cp.ClearCombatMisc()
		g.player.DrawPile = append(g.player.DrawPile, cp)
	}
	core.Shuffle(g.rng, g.player.DrawPile)
	// After the shuffle, or the shuffle would bury them again.
	g.placeBottledCardsOnTop()
	g.player.Hand = nil
	g.player.DiscardPile = nil
	g.player.ExhaustPile = nil
	g.player.PlayedAttackThisTurn = false
	g.player.PlayedSkillThisTurn = false
	g.player.PlayedPowerThisTurn = false
	g.player.ToolboxPending = false
	g.player.GamblingChipPending = false
	g.player.LastAttackFatal = false
	g.player.LastAttackUnblockedDamage = 0
	g.player.LastPlayedCard = nil
	g.player.LastCardExhausted = nil
	g.currentEnemyAttacker = nil
	g.player.Energy = 0
	g.player.MagnetismCount = 0
	g.player.SadisticNature = 0
	g.player.MayhemActive = false
	g.player.CombatTurnCount = 0
	g.player.ArtOfWarReady = false
	g.player.CombatStartBlock = 0
	g.player.CombatStartStrength = 0
	g.player.CombatStartDexterity = 0
	g.player.CombatStartVulnerable = 0
	g.player.CombatStartHeal = 0
	g.player.CombatStartThorns = 0
	g.player.CombatStartEnergy = 0
	g.player.ExtraDrawNextTurn = 0
	g.player.CardInFlight = nil
	g.player.CardDamageDoubled = false
	g.player.AkabekoReady = false
	// The Skull is re-derived from this combat's opening HP below, once the
	// combat-start relics have had their say.
	g.player.RedSkullActive = false
	g.attackCards = g.attackCards[:0]
	for _, c := range g.player.Pool.Common {
		if c.Type == core.TypeAttack {
			g.attackCards = append(g.attackCards, c)
		}
	}
	for _, c := range g.player.Pool.Uncommon {
		if c.Type == core.TypeAttack {
			g.attackCards = append(g.attackCards, c)
		}
	}
	for _, c := range g.player.Pool.Rare {
		if c.Type == core.TypeAttack {
			g.attackCards = append(g.attackCards, c)
		}
	}

	g.player.Block = 0
	g.player.Strength = 0
	g.player.Dexterity = 0
	g.player.Focus = 0
	g.player.CannotDrawThisTurn = false
	g.player.HPLossesThisCombat = 0
	g.player.ArmamentsAllThisCombat = false
	g.player.NecronomiconReady = false
	g.player.Barricade = false
	g.player.Corruption = false
	g.player.TurnActive = false
	g.player.Powers = nil
	g.player.NoBlockFromCardsTurns = 0

	g.player.OnCardExhausted = nil
	g.player.OnCardDrawn = nil
	g.player.OnGainBlock = nil
	g.player.OnCardBlockGained = nil
	g.player.OnLoseHP = nil
	g.player.OnAttackSequenceLoseHP = nil
	g.player.OnAttacked = nil

	g.fireRelicHook(func(b core.RelicBehavior) { b.OnCombatStart(g) })

	if healed := g.restoreHP(g.player.CombatStartHeal); healed > 0 {
		fmt.Printf("  Combat-start healing restores %d HP. (%d/%d)\n", healed, g.player.HP, g.player.MAX_HP)
	}
	if g.player.CombatStartBlock > 0 {
		g.player.GainRawBlock(uint(g.player.CombatStartBlock))
	}
	if g.player.CombatStartStrength > 0 {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffStrength, g.player.CombatStartStrength)
	}
	if g.player.CombatStartDexterity > 0 {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffDexterity, g.player.CombatStartDexterity)
	}
	if g.player.CombatStartThorns > 0 {
		g.player.AddPower(core.PowerThorns, g.player.CombatStartThorns)
	}
	if g.player.CombatStartVulnerable > 0 {
		for _, foe := range g.foes {
			g.player.ApplyBuff(&foe.Combatant, core.BuffVulnerable, g.player.CombatStartVulnerable)
		}
	}
	// After the combat-start Strength has landed, so the Skull's 3 is added on top
	// of it rather than folded into it.
	g.reconcileRedSkull()

	g.installCombatHooks()

	// Boss-relic combat openers. Each is a one-off at the start of the fight,
	// so they read here rather than as behaviors on the relic bus.
	if core.HasRelic(g.player.Relics, "Mark of Pain") {
		for range 2 {
			g.ShuffleCardIntoDraw("Mark of Pain", core.MakeWound())
		}
	}
	if core.HasRelic(g.player.Relics, "Philosopher's Stone") {
		for _, foe := range g.foes {
			if foe != nil && foe.HP > 0 {
				g.player.ApplyBuff(&foe.Combatant, core.BuffStrength, 1)
			}
		}
		fmt.Println("  Philosopher's Stone grants every enemy 1 Strength.")
	}
	if core.HasRelic(g.player.Relics, "Snecko Eye") {
		// Self-applied, so Artifact leaves it alone — the charge is there for
		// what enemies do to you, not for your own relic.
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
		fmt.Println("  Snecko Eye confuses you: card costs are randomized.")
	}

	// Innate last of all, so nothing shuffled in above them — a Mark of Pain's
	// Wounds — can push them out of the opening deal.
	g.dealInnateCards()

	// Enemies with an opening of their own get it last, once every relic and
	// potion opener has resolved — the Giant Head's Slow lands on a player who
	// is otherwise ready to take their first turn.
	for _, foe := range g.foes {
		if foe != nil && foe.OnCombatStart != nil {
			foe.OnCombatStart(foe, g.player)
		}
	}

	if g.player.ToolboxPending {
		g.resolveToolbox()
	}
}

// openingHandSize is how many cards the first turn deals before anything adds
// to it. It is the size an Innate card is promising to fit inside.
const openingHandSize = 5

// dealInnateCards makes good on "Innate": every such card is lifted to the top
// of the draw pile, so the opening deal picks them all up. A hand's worth is the
// most that fits, so more innate cards than that buy the extra draws they need —
// the promise is that they are in the first hand, not that they are the hand.
//
// Lifted rather than handed straight to the hand, for the reason the bottles are
// (see placeBottledCardsOnTop): a card put there behind the deal's back is never
// drawn, and everything that answers a draw would miss it.
func (g *Game) dealInnateCards() {
	if g == nil || g.player == nil {
		return
	}
	kept := g.player.DrawPile[:0]
	var innate []*core.Card
	for _, c := range g.player.DrawPile {
		if c != nil && c.IsInnate() {
			innate = append(innate, c)
			continue
		}
		kept = append(kept, c)
	}
	if len(innate) == 0 {
		return
	}
	// The draw takes from the end of the pile, so the end is the top.
	g.player.DrawPile = append(kept, innate...)
	if extra := len(innate) - openingHandSize; extra > 0 {
		g.player.ExtraDrawNextTurn += extra
	}
}

// installCombatHooks wires player-side combat hooks used by Ironclad cards.
func (g *Game) installCombatHooks() {
	// Let core-fired power hooks (e.g. Juggernaut's OnGainBlock) reach combat ops.
	g.player.SetPowerContext(g)
	// Enemies get one too, from the first player turn rather than from their own:
	// a trait that answers the player's cards (Time Warp) fires long before the
	// enemy phase re-installs it.
	for _, foe := range g.foes {
		foe.SetPowerContext(g)
	}
	g.forcedTurnEnd = false

	// The Fairy in a Bottle empties itself instead of letting the player die.
	// Installed here because the belt is the driver's: core asks through the hook.
	g.player.SurviveLethal = g.fairyInABottleRevive

	// Block a card grants says so as it lands, with the Dexterity already in the
	// figure. Everything else that hands the player Block — Metallicize, Feel No
	// Pain, a relic, a potion — announces itself under its own name and does not
	// come through here.
	g.player.OnCardBlockGained = func(amount, total int) {
		fmt.Printf("  %s gains %d Block. (%d)\n", g.player.Name, amount, total)
	}

	// Hand Drill: when the player's attack breaks an enemy's Block, apply 2
	// Vulnerable. Lives here as a relic hook rather than in core.DealDamage.
	g.player.OnBrokeBlock = func(target *core.Combatant) {
		if core.HasRelic(g.player.Relics, "Hand Drill") {
			g.player.ApplyBuff(target, core.BuffVulnerable, 2)
			fmt.Printf("  Hand Drill applies 2 Vulnerable to %s.\n", target.Name)
		}
	}

	// Reactive powers broadcast to every Power instead of being hand-checked in
	// a single closure: Dark Embrace / Feel No Pain (exhaust), Fire Breathing /
	// Evolve (draw), Juggernaut (gain Block).

	// Rupture is a Power now: it reacts to card-caused HP loss via
	// TriggerLoseHPFromCard in RecordLoseHPFromCard, not to every HP loss (the
	// old OnLoseHP closure fired on enemy attacks too, and double-fired).

	g.player.OnDebuffApplied = func(source, target *core.Combatant, buff core.BuffType, stacks int) {
		if source != &g.player.Combatant || target == nil || g.player.SadisticNature <= 0 {
			return
		}
		// Named before it lands, for the same reason the Hourglass is.
		fmt.Printf("  Sadistic Nature deals %d damage to all enemies.\n", g.player.SadisticNature)
		g.DealRawDamageToAllEnemies(g.player.SadisticNature)
	}

	// Every relic that answers HP loss, on one hook. OnLoseHP covers single hits,
	// reflected damage and card costs; OnAttackSequenceLoseHP covers multi-hit
	// attacks, which defer their HP-loss hook to the end of the sequence, so a
	// relic answers the whole attack once rather than once per hit.
	onLoseHP := func(hpLost int) {
		// In a fight only. The closure stays installed between rooms, so an
		// event's HP cost arrives here too — and a Runic Cube drawing cards on
		// the map, or a Self-Forming Clay promising Block for a turn that will
		// never come, is not what any of them say.
		if hpLost <= 0 || !g.inCombat {
			return
		}
		g.fireRelicHook(func(b core.RelicBehavior) { b.OnPlayerLoseHP(g, hpLost) })
		// Not relics reacting but rules being re-derived from the new HP: the Red
		// Skull's rage, and what Blood for Blood asks now that it has cost you
		// once more. Every way the player loses HP arrives here — an enemy's
		// attack, a Burn, a Thorns, an Offering — which is the point: the card
		// counts them all.
		g.reconcileRedSkull()
		g.repriceBloodForBlood()
	}
	g.player.OnLoseHP = onLoseHP
	g.player.OnAttackSequenceLoseHP = onLoseHP

	// Flame Barrier and Thorns are Powers now; they reflect via TriggerAttacked
	// (broadcast from core DealDamage), so they correctly fire during the enemy
	// turn instead of being reset beforehand.
}

// velvetChokerLimit is the number of cards Velvet Choker allows per turn.
const velvetChokerLimit = 6

// velvetChokerBlocksPlay reports whether the turn's card allowance is spent.
func (g *Game) velvetChokerBlocksPlay() bool {
	return core.HasRelic(g.player.Relics, "Velvet Choker") &&
		g.player.CardsPlayedThisTurn >= velvetChokerLimit
}

// normalityLimit is the number of cards Normality allows per turn while it sits
// in hand. Unlike Velvet Choker's, this cap can be shed by drawing the Curse
// away or exhausting it.
const normalityLimit = 3

// normalityBlocksPlay reports whether a Normality in hand has closed the turn
// down. Mind Bloom's "I am Rich" hands out two of them.
func (g *Game) normalityBlocksPlay() bool {
	if g.player.CardsPlayedThisTurn < normalityLimit {
		return false
	}
	for _, c := range g.player.Hand {
		if c != nil && c.Name == "Normality" {
			return true
		}
	}
	return false
}

// payPainForPlaying charges the Pain curses in hand for the card just played:
// 1 HP each, so two copies cost 2 HP a card. Like Normality's cap it is read off
// the hand at the moment it matters rather than being tracked as a power — the
// curse can be drawn away or exhausted mid-turn, and then it stops charging.
//
// The card that was played left the hand before it resolved, so a Pain played
// through a Blue Candle never charges for itself. The loss goes through LoseHP,
// which is what lets Intangible and a Tungsten Rod blunt it.
func (g *Game) payPainForPlaying() {
	pain := 0
	for _, c := range g.player.Hand {
		if c != nil && c.Name == "Pain" {
			pain++
		}
	}
	if pain == 0 {
		return
	}
	fmt.Printf("  Pain costs you %d HP.\n", pain)
	g.loseHPFromCard(pain)
}

// maxHandSize caps the hand at 10 cards, matching Slay the Spire. Drawing stops
// once the hand is full (undrawn cards stay in the draw pile); cards generated
// into a full hand go to the discard pile instead (see AddCardToHand).
const maxHandSize = 10

// drawCards draws up to n cards from the draw pile into the hand.
// When the draw pile is empty it reshuffles the discard pile into it first.
func (g *Game) drawCards(n int) {
	if g.player.CannotDrawThisTurn {
		fmt.Println("  You cannot draw additional cards this turn.")
		return
	}
	for range n {
		if len(g.player.Hand) >= maxHandSize {
			fmt.Println("  Your hand is full (10 cards); no more cards can be drawn.")
			return
		}
		if len(g.player.DrawPile) == 0 {
			if len(g.player.DiscardPile) == 0 {
				return // truly out of cards
			}
			g.player.DrawPile = g.player.DiscardPile
			g.player.DiscardPile = nil
			g.ShuffleDraw()
		}
		top := len(g.player.DrawPile) - 1
		card := g.player.DrawPile[top]
		g.player.Hand = append(g.player.Hand, card)
		g.player.DrawPile = g.player.DrawPile[:top]
		if card != nil && g.player.HasPower(core.PowerConfused) {
			// Snecko Eye prices each card as it is drawn, for the rest of the
			// combat. SetCombatCost leaves X and Unplayable costs alone.
			card.RandomizeCostForCombat(g.rng.Intn(4))
		}
		// The Void's whole effect happens on the way into the hand.
		if card != nil && card.Name == "Void" && g.player.Energy > 0 {
			g.player.Energy--
			fmt.Printf("  The Void drains 1 Energy. (%d/%d)\n", g.player.Energy, g.player.MaxEnergy)
		}
		if g.player.OnCardDrawn != nil {
			g.player.OnCardDrawn(card)
		}
		g.player.TriggerCardDrawn(g, card)
	}
}

func (g *Game) DrawCards(n int) {
	g.drawCards(n)
}

// EndPlayerTurn asks the combat loop to close the player's turn once the card
// in flight has finished resolving. Time Warp is the only caller.
func (g *Game) EndPlayerTurn() { g.forcedTurnEnd = true }

func (g *Game) GainEnergy(n int) {
	g.player.Energy += n
	fmt.Printf("  Gained %d Energy. (%d/%d)\n", n, g.player.Energy, g.player.MaxEnergy)
}

// Player exposes the player Role to relic behaviors via RelicContext.
func (g *Game) Player() *core.Role { return g.player }

// ApplyBuffToAllEnemies applies a buff/debuff to every living enemy. Used by
// combat-start relics such as Red Mask.
func (g *Game) ApplyBuffToAllEnemies(buff core.BuffType, amount int) {
	for _, foe := range g.foes {
		if foe != nil && foe.HP > 0 {
			g.player.ApplyBuff(&foe.Combatant, buff, amount)
		}
	}
}

// LastCombatWasElite reports whether the previous combat was an elite fight,
// for relics like Sling of Courage.
func (g *Game) LastCombatWasElite() bool { return g.lastCombatWasElite }

// InBossCombat satisfies core.RelicContext for the Pantograph.
func (g *Game) InBossCombat() bool { return g.inBossCombat }

// fireRelicHook invokes fn for every owned relic's behavior, in relic order.
// This is the single dispatch point that replaces the scattered inline
// HasRelic("...") reaction checks throughout the combat and map loops.
func (g *Game) fireRelicHook(fn func(core.RelicBehavior)) {
	for _, b := range g.player.RelicBehaviors() {
		fn(b)
	}
}

func (g *Game) LoseHP(amount int) {
	if amount <= 0 {
		return
	}
	amount = g.player.ReduceForIntangible(amount)
	amount = g.player.ReduceForTungstenRod(amount)
	if amount <= 0 {
		return
	}
	// Block never applies to direct HP loss (Regret, Brutality, Offering), but
	// Buffer does — it prevents the loss outright. A Burn is not one of these:
	// it deals damage, which Block answers — see takeCardDamage.
	if g.player.ConsumeBuffer(amount) {
		return
	}
	old := g.player.HP
	g.player.HP = uint(max(0, int(g.player.HP)-amount))
	lost := int(old - g.player.HP)
	if lost > 0 {
		// One more time HP has come off, whatever took it. Only in a fight: this
		// is also the door an event's HP cost comes through, and a Shining Light
		// on the map is not a time you lost HP this combat.
		if g.inCombat {
			g.player.HPLossesThisCombat++
		}
		// What the loss was, not what the HP bar had left to give it: a
		// Bloodletting at 2 HP costs 3, and "You lose 2 HP" reads as a card that
		// stopped short of killing you rather than one that did. The figures
		// either side of the slash say the rest. Intangible and the Tungsten Rod
		// are already in this number — they make the loss genuinely smaller,
		// where the floor at zero only runs out of HP to take.
		//
		// Said before anything answers it, so a Centennial Puzzle's draw reads as
		// the reply to the HP it cost rather than as something that happened
		// first.
		fmt.Printf("  You lose %d HP. (%d/%d)\n", amount, g.player.HP, g.player.MAX_HP)
		if g.player.OnLoseHP != nil {
			g.player.OnLoseHP(lost)
		}
	}
	// Last, so the loss is reported at the HP it actually took the player to
	// before the tail stands them back up.
	g.player.SurviveLethalDamage()
}

// takeCardDamage applies damage a card inflicts on its owner at end of turn
// (Burn, Decay). It is damage, not HP loss: Block absorbs it first and only
// what gets through costs HP — which is why it cannot go through LoseHP. The
// "deals N damage" line mirrors how an attack reads in the log, with the HP
// line below it when any lands.
func (g *Game) takeCardDamage(source string, amount int) {
	if amount <= 0 {
		return
	}
	fmt.Printf("  %s deals %d damage.\n", source, amount)
	before := g.player.HP
	g.player.TakeRawDamage(amount)
	// Damage, so Block can eat it whole — but whatever gets through is HP a card
	// took off, and Rupture counts it. TakeRawDamage has already put it on the
	// combat's tally, so only the answering is owed.
	if g.player.HP < before {
		g.noteHPLostToACard()
	}
}

// restoreHP raises the player's HP by amount, capped at Max HP. Every heal
// funnels through here, which is what makes "You can no longer heal" (Mark of
// the Bloom) impossible to dodge by adding one more relic or potion. Raising Max
// HP is not healing and does not.
//
// What it reports is what the heal was worth — the amount after the Magic
// Flower, which is the figure every line reporting a heal prints — rather than
// how much room the HP bar had for it: a Burning Blood at 75/80 heals 6, and
// "heals 5 HP" reads as a weaker relic than the one being held. Zero means
// nothing was restored at all, so a heal into full HP still says nothing.
func (g *Game) restoreHP(amount int) uint {
	if amount <= 0 || g.player == nil {
		return 0
	}
	if g.player.RefusesHealing() {
		fmt.Println("  Mark of the Bloom refuses the healing.")
		return 0
	}
	// The Magic Flower is worth half again as much, in a fight only: it makes a
	// Reaper or a Bite go further, and does nothing for a Rest Site. "During
	// combat" reaches from the opening bell to the victory line, so the healing
	// Blood Vial and the Pantograph do at the start of a fight counts, and so
	// does Burning Blood's at the end of one — initCombat is where inCombat is
	// raised, and finishCombat lowers it only after those heals have landed.
	if g.inCombat {
		amount = g.player.ScaleCombatHealing(amount)
	}
	before := g.player.HP
	g.player.HP = min(g.player.HP+uint(amount), g.player.MAX_HP)
	// Healing past half takes the Red Skull's rage with it — in a fight, where
	// Strength means anything. A combat-start heal is reconciled by initCombat.
	if g.inCombat {
		g.reconcileRedSkull()
	}
	if g.player.HP == before {
		return 0
	}
	return uint(amount)
}

func (g *Game) Heal(amount int) {
	if healed := g.restoreHP(amount); healed > 0 {
		fmt.Printf("  Healed %d HP. (%d/%d)\n", healed, g.player.HP, g.player.MAX_HP)
	}
}

func (g *Game) AddCardToHand(card *core.Card) {
	if card == nil {
		return
	}
	if len(g.player.Hand) >= maxHandSize {
		g.player.DiscardPile = append(g.player.DiscardPile, card)
		fmt.Printf("  Your hand is full; %s goes to the discard pile.\n", cardMenuName(card))
		return
	}
	g.player.Hand = append(g.player.Hand, card)
	fmt.Printf("  %s added to your hand.\n", cardMenuName(card))
}

func (g *Game) AddCardToDiscard(card *core.Card) {
	if card == nil {
		return
	}
	g.player.DiscardPile = append(g.player.DiscardPile, card)
	fmt.Printf("  %s added to your discard pile.\n", cardMenuName(card))
}

// discardHandCards moves the given hand positions to the discard pile as a
// deliberate, mid-turn discard (Gambling Chip today; a discard card or Silent
// relic later). It is the single place a card leaves the hand by choice rather
// than by being played or swept up at end of turn, so anything that reacts to
// "discard a card during your turn" belongs here.
//
// idxs may be in any order; they are applied high-to-low so earlier removals do
// not shift the positions still to come.
func (g *Game) discardHandCards(idxs []int) []*core.Card {
	ordered := append([]int(nil), idxs...)
	slices.SortFunc(ordered, func(a, b int) int { return b - a })

	discarded := make([]*core.Card, 0, len(ordered))
	for _, idx := range ordered {
		if idx < 0 || idx >= len(g.player.Hand) {
			continue
		}
		card := g.player.Hand[idx]
		g.player.Hand = append(g.player.Hand[:idx], g.player.Hand[idx+1:]...)
		if card == nil {
			continue
		}
		// A "costs 0 this turn" price is bought for the hand, not the card; it
		// expires the moment the card leaves, exactly as it does at end of turn.
		card.ClearTempCost()
		g.player.DiscardPile = append(g.player.DiscardPile, card)
		discarded = append(discarded, card)
	}
	return discarded
}

func (g *Game) AddCardToDrawTop(card *core.Card) {
	if card == nil {
		return
	}
	g.player.DrawPile = append(g.player.DrawPile, card)
	fmt.Printf("  %s placed on top of your draw pile.\n", cardMenuName(card))
}

func (g *Game) AddCardToDrawBottom(card *core.Card) {
	if card == nil {
		return
	}
	g.player.DrawPile = append([]*core.Card{card}, g.player.DrawPile...)
	fmt.Printf("  %s placed on bottom of your draw pile.\n", cardMenuName(card))
}

// ShuffleCardIntoDraw slips a card into the draw pile at a random position,
// which is what "shuffle into your draw pile" means. The pile itself is not
// shuffled: everything already in it keeps its order, so a card planted on top
// (Headbutt, Pride) stays on top and a Frozen Eye's reading survives a Wound
// arriving. Nor is it the discard pile coming back, which is the shuffle The
// Abacus and the Sundial count — one card arriving is not a reshuffle, and it
// used to fire both relics.
//
// source names what put the card there when there is something to name, so a
// Hex or a Mark of Pain says so on the line the card arrives on instead of
// repeating itself underneath.
func (g *Game) ShuffleCardIntoDraw(source string, card *core.Card) {
	if card == nil {
		return
	}
	// len+1 positions: the bottom, anywhere between, or on top.
	at := g.rng.Intn(len(g.player.DrawPile) + 1)
	g.player.DrawPile = slices.Insert(g.player.DrawPile, at, card)
	if source != "" {
		fmt.Printf("  %s shuffles %s into your draw pile.\n", source, cardMenuName(card))
		return
	}
	fmt.Printf("  %s is shuffled into your draw pile.\n", cardMenuName(card))
}

// conjurableClassCards is every card of the player's own colour a random-card
// effect may produce. The Pool holds only Common/Uncommon/Rare, so the Basic
// starters and the Special event cards are out by construction; the healing rule
// is applied by core.ConjurableCards.
func (g *Game) conjurableClassCards() []core.CardData {
	if g.player == nil || g.player.Pool == nil {
		return nil
	}
	all := make([]core.CardData, 0,
		len(g.player.Pool.Common)+len(g.player.Pool.Uncommon)+len(g.player.Pool.Rare))
	all = append(all, g.player.Pool.Common...)
	all = append(all, g.player.Pool.Uncommon...)
	all = append(all, g.player.Pool.Rare...)
	return core.ConjurableCards(all)
}

// AddRandomPowerCardToHand satisfies core.RelicContext for Enchiridion. The
// card comes in at zero cost for the turn, which RandomPowerCard already sets.
func (g *Game) AddRandomPowerCardToHand() {
	card := g.RandomPowerCard()
	if card == nil {
		return
	}
	g.AddCardToHand(card)
	fmt.Printf("  %s joins your hand, free this turn.\n", cardMenuName(card))
}

// OfferCardToShuffleIntoDraw satisfies core.RelicContext for Nilry's Codex:
// count random cards, one of which may go into the draw pile. Declining is
// always an option, so the last entry takes nothing.
func (g *Game) OfferCardToShuffleIntoDraw(prompt string, count int) {
	if g.player == nil || g.rng == nil || count <= 0 {
		return
	}
	// Conjured, not rewarded: an even pick across the player's own colour,
	// unweighted by rarity and untouched by the relics that shape reward rolls.
	//
	// The colour is the whole of the pool — the Codex conjures out of the class
	// the player is playing, not out of everything a shop could sell them, which
	// is the same bar Dead Branch and the Enchiridion conjure behind. Colorless
	// mattered more than it looked: it carries no commons at all, so folding it
	// in lifted the share of the offers that were Rare from a fifth to well over
	// a quarter.
	offers := core.PickRandomCards(g.rng, g.conjurableClassCards(), count)
	if len(offers) == 0 {
		return
	}

	fmt.Println(prompt)
	for i, cd := range offers {
		// Painted by rarity, like every other row that offers a card. Nothing
		// measures these rows, so the name is painted where it is built.
		fmt.Printf("    %d. %s [%s] %s\n",
			i+1, paintedOfferName(cd), core.FormatCost(cardOfferCost(cd)), cardOfferDesc(cd))
	}
	fmt.Printf("    %d. Take none.\n", len(offers)+1)

	choice := g.Read(uint8(len(offers) + 1))
	if int(choice) < 1 || int(choice) > len(offers) {
		return
	}
	cd := offers[choice-1]
	g.ShuffleCardIntoDraw("", core.NewCard(cd, core.ResolveCardEffect(cd.Name)))
}

func (g *Game) recordExhaust(card *core.Card) {
	if card == nil {
		return
	}
	g.player.ExhaustPile = append(g.player.ExhaustPile, card)
	// Announced before anything answers it, so what Dark Embrace or Feel No Pain
	// prints reads as the reply to the card named just above it.
	fmt.Printf("  (%v exhausted.)\n", cardMenuName(card))
	g.RecordCardExhausted(card)
	// A few cards answer back on the way out (Necronomicurse conjures a fresh
	// copy into hand). Fired last, so the card is already in the exhaust pile.
	if effect := core.ResolveCardExhaustEffect(card.Name); effect != nil {
		effect(g, g.player, card)
	}
}

func (g *Game) ExhaustHandCard(idx int) *core.Card {
	if idx < 0 || idx >= len(g.player.Hand) {
		return nil
	}
	card := g.player.Hand[idx]
	g.player.Hand = append(g.player.Hand[:idx], g.player.Hand[idx+1:]...)
	g.recordExhaust(card)
	return card
}

func (g *Game) ExhaustRandomHandCard() *core.Card {
	if len(g.player.Hand) == 0 {
		return nil
	}
	idx := g.rng.Intn(len(g.player.Hand))
	return g.ExhaustHandCard(idx)
}

func (g *Game) MoveDiscardToDrawTop(idx int) *core.Card {
	if idx < 0 || idx >= len(g.player.DiscardPile) {
		return nil
	}
	card := g.player.DiscardPile[idx]
	g.player.DiscardPile = append(g.player.DiscardPile[:idx], g.player.DiscardPile[idx+1:]...)
	g.AddCardToDrawTop(card)
	return card
}

func (g *Game) MoveDiscardToDraw() {
	g.player.DrawPile = append(g.player.DrawPile, g.player.DiscardPile...)
	g.player.DiscardPile = nil
}

func (g *Game) ShuffleDraw() {
	core.Shuffle(g.rng, g.player.DrawPile)
	g.fireRelicHook(func(b core.RelicBehavior) { b.OnDrawPileShuffled(g) })
	fmt.Println("  (Reshuffled discard pile into draw pile.)")
}

// MakeRandomCardInHandFree prices one random card in hand at 0 for the rest of
// the turn and returns it, or nil when the hand holds nothing worth discounting.
// Mummified Hand's.
//
// Only a card with a price on it is eligible, so the discount is never spent on
// one that cannot use it: a Skill already free under Corruption, one this relic
// freed earlier in the turn, or a card that can never be played at all — a
// Status, a Curse, and the X cards, whose cost is a sentinel rather than a
// price. playCost is what decides, so it reads the same figure the hand is
// showing the player.
func (g *Game) MakeRandomCardInHandFree() *core.Card {
	if g == nil || g.player == nil {
		return nil
	}
	candidates := make([]*core.Card, 0, len(g.player.Hand))
	for _, card := range g.player.Hand {
		if card != nil && g.playCost(card) > 0 {
			candidates = append(candidates, card)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	card := candidates[g.rng.Intn(len(candidates))]
	card.SetTempCost(0)
	return card
}

func (g *Game) MoveHandToDrawTop(idx int) *core.Card {
	if idx < 0 || idx >= len(g.player.Hand) {
		return nil
	}
	card := g.player.Hand[idx]
	g.player.Hand = append(g.player.Hand[:idx], g.player.Hand[idx+1:]...)
	g.AddCardToDrawTop(card)
	return card
}

func (g *Game) MoveHandToDrawBottom(idx int) *core.Card {
	if idx < 0 || idx >= len(g.player.Hand) {
		return nil
	}
	card := g.player.Hand[idx]
	g.player.Hand = append(g.player.Hand[:idx], g.player.Hand[idx+1:]...)
	g.AddCardToDrawBottom(card)
	return card
}

func (g *Game) MoveExhaustToHand(idx int) *core.Card {
	if idx < 0 || idx >= len(g.player.ExhaustPile) {
		return nil
	}
	card := g.player.ExhaustPile[idx]
	g.player.ExhaustPile = append(g.player.ExhaustPile[:idx], g.player.ExhaustPile[idx+1:]...)
	g.AddCardToHand(card)
	return card
}

func (g *Game) MoveDrawTopToHand() *core.Card {
	if len(g.player.DrawPile) == 0 {
		return nil
	}
	top := len(g.player.DrawPile) - 1
	card := g.player.DrawPile[top]
	g.player.DrawPile = g.player.DrawPile[:top]
	g.AddCardToHand(card)
	return card
}

// PlayTopDrawCardDirect plays the top card of the draw pile, which is what a
// Havoc, a Mayhem and a Distilled Chaos all do. The play is free: the player did
// not choose the card and does not pay for it.
func (g *Game) PlayTopDrawCardDirect(exhaust bool) bool {
	if len(g.player.DrawPile) == 0 {
		return false
	}
	top := len(g.player.DrawPile) - 1
	card := g.player.DrawPile[top]
	g.player.DrawPile = g.player.DrawPile[:top]
	if card == nil {
		return false
	}
	if exhaust {
		card.ForceExhaust()
	}
	return g.playResolvedCard(card, true, true)
}

func (g *Game) UpgradeHandCard(idx int) {
	if idx < 0 || idx >= len(g.player.Hand) {
		return
	}
	g.player.Hand[idx].Upgrade()
	fmt.Printf("  Upgraded %s.\n", g.player.Hand[idx].Name)
}

func (g *Game) UpgradeAllHandCards() {
	for _, c := range g.player.Hand {
		c.Upgrade()
	}
	fmt.Println("  Upgraded all cards in hand.")
}

func (g *Game) UpgradeDeckCard(idx int) {
	if idx < 0 || idx >= len(g.player.Deck) {
		return
	}
	card := g.player.Deck[idx]
	if card.Name == "Searing Blow" {
		// Searing Blow upgrades any number of times, each one worth more damage
		// than the last, so report the level it reached rather than a flat line.
		core.UpgradeSearingBlow(card)
		fmt.Printf("  Upgraded Searing Blow to +%d. (Deal %d damage.)\n",
			core.SearingBlowLevel(card), core.SearingBlowDamage(card))
		return
	}
	card.Upgrade()
	fmt.Printf("  Upgraded %s in your deck.\n", card.Name)
}

func (g *Game) ForEachEnemy(fn func(*core.Combatant)) {
	for _, foe := range g.foes {
		if foe.HP > 0 {
			fn(&foe.Combatant)
		}
	}
}

// randomLivingEnemy rolls one living enemy and does nothing else. It is the pick
// on its own, for the effects that reach out and hit something without the
// player having aimed at it — Juggernaut throwing the Block it just gained.
func (g *Game) randomLivingEnemy() *core.Combatant {
	living := make([]*core.Combatant, 0, len(g.foes))
	for _, foe := range g.foes {
		if foe.HP > 0 {
			living = append(living, &foe.Combatant)
		}
	}
	if len(living) == 0 {
		return nil
	}
	return living[g.rng.Intn(len(living))]
}

// RandomEnemy is the pick a card makes when it rolls for its own target, which
// is an aimed shot with the aiming done for you: a random target is still a
// target, and a target is still where the player is looking, so they turn to
// face whatever the roll landed on.
//
// It is the card engine's method (core.GameState). An effect that reaches for an
// enemy without the player pointing at one wants randomLivingEnemy instead.
func (g *Game) RandomEnemy() *core.Combatant {
	picked := g.randomLivingEnemy()
	if picked != nil {
		g.faceEnemy(picked)
	}
	return picked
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

func (g *Game) EnemyIntendsToAttack(target *core.Combatant) bool {
	for _, foe := range g.foes {
		if &foe.Combatant == target {
			return foe.IntendsToAttack()
		}
	}
	return false
}

// XCostEnergy reports the X of the card being played: the energy it drained,
// plus Chemical X's 2 free points. It is 0 for every non-X card.
func (g *Game) XCostEnergy() int {
	return g.xCostEnergy
}

func (g *Game) CurrentHand() []*core.Card {
	return g.player.Hand
}

func (g *Game) CurrentDiscard() []*core.Card {
	return g.player.DiscardPile
}

func (g *Game) CurrentExhaust() []*core.Card {
	return g.player.ExhaustPile
}

func (g *Game) CurrentDrawPile() []*core.Card {
	return g.player.DrawPile
}

func (g *Game) RecordCardPlayed(card *core.Card) {
	g.player.LastPlayedCard = card
}

func (g *Game) RecordCardExhausted(card *core.Card) {
	g.player.LastCardExhausted = card
	if g.player.LastCardExhausted != nil && g.player.LastCardExhausted.Name == "Sentinel" {
		energy := 2
		if g.player.LastCardExhausted.IsUpgraded() {
			energy = 3
		}
		g.GainEnergy(energy)
		fmt.Printf("  Sentinel grants %d Energy.\n", energy)
	}
	if g.player.OnCardExhausted != nil {
		g.player.OnCardExhausted()
	}
	g.player.TriggerCardExhausted(g)
	// The powers that answer an exhaust (Dark Embrace, Feel No Pain), then the
	// relics that answer the same moment (Dead Branch, Charon's Ashes).
	g.fireRelicHook(func(b core.RelicBehavior) { b.OnCardExhausted(g) })
}

// AddRandomClassCardToHand satisfies core.RelicContext for Dead Branch: one
// random card of the player's own colour, added at its printed cost.
//
// Two things the relic's wording decides. It is one uniform draw over the whole
// class pool, not a card type picked first and a card second — that would hand
// out a Power on a third of exhausts where the pool says a fifth. And the card
// arrives at its printed cost: every relic that discounts what it conjures says
// so (Enchiridion "It costs 0 for that turn", Mummified Hand "costs 0 that
// turn"), and Dead Branch says only "add a random card into your hand".
// Colorless cards are another colour as far as the branch is concerned, so it
// draws from the class pool alone.
func (g *Game) AddRandomClassCardToHand() *core.Card {
	if g == nil || g.player == nil {
		return nil
	}
	candidates := g.conjurableClassCards()
	if len(candidates) == 0 {
		return nil
	}
	data := candidates[g.rng.Intn(len(candidates))]
	card := core.NewCard(data, core.ResolveCardEffect(data.Name))
	fmt.Printf("  Dead Branch grows %s.\n", cardMenuName(card))
	g.AddCardToHand(card)
	return card
}

// redSkullStrength is what the Skull is worth while the Ironclad is at half
// health or less.
const redSkullStrength = 3

// reconcileRedSkull adds or takes back the Skull's Strength as HP crosses half.
//
// It moves real Strength rather than quietly padding the damage, because "you
// have 3 additional Strength" is read by more than the damage math: Heavy Blade
// multiplies Strength, Limit Break doubles it, and the status line shows it.
// Every HP change in a fight calls this — the HP-loss closure for damage,
// restoreHP for healing — so the Skull is applied whenever the condition holds
// and never twice.
//
// Callers are responsible for only asking during a fight: Strength is combat
// state, and a Rest Site heal must not print a rage line at the campfire.
// initCombat asks directly, having just reset both Strength and the flag.
func (g *Game) reconcileRedSkull() {
	if g == nil || g.player == nil {
		return
	}
	held := core.HasRelic(g.player.Relics, "Red Skull")
	wounded := held && g.player.MAX_HP > 0 && g.player.HP*2 <= g.player.MAX_HP
	if wounded == g.player.RedSkullActive {
		return
	}
	g.player.RedSkullActive = wounded
	if wounded {
		g.player.Strength += redSkullStrength
		fmt.Printf("  Red Skull rages: %d Strength.\n", redSkullStrength)
		return
	}
	g.player.Strength -= redSkullStrength
	fmt.Printf("  Red Skull settles: %d Strength.\n", -redSkullStrength)
}

// unceasingTopDraw refills an empty hand mid-turn. It is asked once per turn of
// the combat loop rather than by the things that empty a hand, because there are
// too many of those to trust a list of them: playing the last card is only the
// most common one. It cannot spin, since the card it draws is what stops it —
// and a pile with nothing left to give simply gives nothing.
func (g *Game) unceasingTopDraw() {
	if g == nil || g.player == nil || !g.player.TurnActive {
		return
	}
	if len(g.player.Hand) > 0 || !core.HasRelic(g.player.Relics, "Unceasing Top") {
		return
	}
	fmt.Println("  Unceasing Top spins you a card.")
	g.drawCards(1)
}

// loseHPFromCard is HP a card took off: one played, one sitting in hand, or a
// power a card left behind. Rupture and the rest of that family count it, and
// what an enemy takes off does not — an attack, or a Thorns or a Beat of Death
// answering one, is the fight hitting you rather than your own deck.
//
// What is recorded is what was actually lost. An Intangible that cut the loss to
// nothing, or a Buffer that ate it, leaves nothing to have been lost.
// LoseHPFromCard is the PowerContext's door to the same thing, for the powers a
// card leaves behind: Brutality's opening cut and Combust's closing one.
func (g *Game) LoseHPFromCard(amount int) { g.loseHPFromCard(amount) }

func (g *Game) loseHPFromCard(amount int) {
	if g == nil || g.player == nil || amount <= 0 {
		return
	}
	before := g.player.HP
	g.LoseHP(amount)
	if lost := int(before) - int(g.player.HP); lost > 0 {
		g.RecordLoseHPFromCard(lost)
	}
}

func (g *Game) RecordLoseHPFromCard(amount int) {
	if amount <= 0 {
		return
	}
	g.noteHPLostToACard()
}

// noteHPLostToACard fires what answers HP a card took off — Rupture's Strength.
//
// Split from RecordLoseHPFromCard for the one source that is damage rather than
// HP loss: a Burn's, which the combat math has already counted by the time it
// reaches HP. Only the answering is still owed there.
//
// What is *not* here is Blood for Blood: it grows cheaper with every HP you
// lose, not with every HP your own deck takes off, so it is repriced from the
// hook every loss passes through instead — see repriceBloodForBlood.
func (g *Game) noteHPLostToACard() {
	g.player.TriggerLoseHPFromCard(g)
}

// repriceBloodForBlood takes 1 Energy off every Blood for Blood the fight is
// holding for each time the player has lost HP this combat, wherever the card is
// sitting — it can be drawn, discarded, or dug back out of the exhaust pile
// between the loss and the play.
//
// The discount is the running count rather than a step knocked off the card, so
// running this again costs nothing and no loss can be counted twice. It is a
// discount on whatever the card costs, which is what keeps it from arguing with
// the other things that price a card: a Snecko-Confused Blood for Blood rolled
// at 0 is still 0 after you bleed, rather than climbing back towards its printed
// 4 (see Card.DiscountCostForCombat).
func (g *Game) repriceBloodForBlood() {
	if g.player == nil {
		return
	}
	piles := [][]*core.Card{
		g.player.Hand, g.player.DrawPile, g.player.DiscardPile, g.player.ExhaustPile,
	}
	for _, pile := range piles {
		for _, c := range pile {
			if c != nil && c.Name == "Blood for Blood" {
				c.DiscountCostForCombat(g.player.HPLossesThisCombat)
			}
		}
	}
}

func (g *Game) LastAttackWasFatal() bool {
	return g.player.LastAttackFatal
}

func (g *Game) LastAttackUnblockedDamage() int {
	return g.player.LastAttackUnblockedDamage
}

func (g *Game) RecordAttackResult(target *core.Combatant, hpBefore, hpAfter, blockBefore uint) {
	if target == nil {
		g.player.LastAttackFatal = false
		g.player.LastAttackUnblockedDamage = 0
		return
	}
	g.player.LastAttackUnblockedDamage = max(int(hpBefore-hpAfter), 0)

	fatal := hpBefore > 0 && hpAfter == 0
	if foe := g.enemyFor(target); foe != nil {
		// Two kills that are not kills, and neither pays what a kill pays —
		// Feed's Max HP, the Ritual Dagger's damage, the Hand of Greed's gold.
		//
		// A minion was summoned rather than fought, so felling it is not felling
		// anything (https://slay-the-spire.fandom.com/wiki/Minion). And an enemy
		// its kin will haul back up has not died at all: a Darkling at 0 HP with
		// a Darkling still standing is Half-Dead, which is a state it is in and
		// not a body — the same question removeDead asks before it announces a
		// slaying.
		fatal = fatal && !foe.Minion && !(foe.Undying != nil && foe.Undying(foe))
	}
	g.player.LastAttackFatal = fatal
}

// enemyFor finds the enemy a combatant is the fighting half of, or nil when it
// belongs to nobody on the field — the player, or an enemy already removed.
func (g *Game) enemyFor(target *core.Combatant) *en.Enemy {
	for _, e := range g.foes {
		if e != nil && &e.Combatant == target {
			return e
		}
	}
	return nil
}

func (g *Game) RandomAttackCard() *core.Card {
	return g.randomCardFromPoolByType(g.attackCards, core.TypeAttack, true)
}

func (g *Game) RandomSkillCard() *core.Card {
	if g.player == nil || g.player.Pool == nil {
		return nil
	}
	pool := make([]core.CardData, 0, len(g.player.Pool.Common)+len(g.player.Pool.Uncommon)+len(g.player.Pool.Rare))
	pool = append(pool, g.player.Pool.Common...)
	pool = append(pool, g.player.Pool.Uncommon...)
	pool = append(pool, g.player.Pool.Rare...)
	return g.randomCardFromPoolByType(pool, core.TypeSkill, true)
}

func (g *Game) RandomPowerCard() *core.Card {
	if g.player == nil || g.player.Pool == nil {
		return nil
	}
	pool := make([]core.CardData, 0, len(g.player.Pool.Common)+len(g.player.Pool.Uncommon)+len(g.player.Pool.Rare))
	pool = append(pool, g.player.Pool.Common...)
	pool = append(pool, g.player.Pool.Uncommon...)
	pool = append(pool, g.player.Pool.Rare...)
	return g.randomCardFromPoolByType(pool, core.TypePower, true)
}

func (g *Game) RandomColorlessCard() *core.Card {
	pool := g.catalog.ColorlessRewards()
	if len(pool) == 0 {
		return nil
	}
	data := pool[g.rng.Intn(len(pool))]
	return core.NewCard(data, core.ResolveCardEffect(data.Name))
}

func (g *Game) RandomColorlessCards(n int) []*core.Card {
	if n <= 0 || len(g.catalog.ColorlessRewards()) == 0 {
		return nil
	}

	cards := make([]*core.Card, 0, n)
	for range n {
		card := g.RandomColorlessCard()
		if card != nil {
			cards = append(cards, card)
		}
	}
	return cards
}

func (g *Game) RandomColorlessCardsUpgraded(n int) []*core.Card {
	cards := g.RandomColorlessCards(n)
	for _, card := range cards {
		if card != nil {
			card.Upgrade()
		}
	}
	return cards
}

func (g *Game) RandomCardsByType(cardType core.CardType, n int) []*core.Card {
	if n <= 0 || g.player == nil || g.player.Pool == nil {
		return nil
	}
	pool := make([]core.CardData, 0, len(g.player.Pool.Common)+len(g.player.Pool.Uncommon)+len(g.player.Pool.Rare))
	pool = append(pool, g.player.Pool.Common...)
	pool = append(pool, g.player.Pool.Uncommon...)
	pool = append(pool, g.player.Pool.Rare...)

	cards := make([]*core.Card, 0, n)
	for range n {
		card := g.randomCardFromPoolByType(pool, cardType, false)
		if card != nil {
			cards = append(cards, card)
		}
	}
	return cards
}

func (g *Game) RandomIndex(n int) int {
	if n <= 0 {
		return 0
	}
	return g.rng.Intn(n)
}

func (g *Game) randomCardFromPoolByType(pool []core.CardData, cardType core.CardType, tempZero bool) *core.Card {
	if len(pool) == 0 {
		return nil
	}
	filtered := make([]core.CardData, 0, len(pool))
	for _, data := range pool {
		// The bar on conjuring healing / permanently-changing cards applies to
		// every random-card effect, not just Nilry's Codex.
		if data.Type == cardType && core.CanBeRandomlyGenerated(data) {
			filtered = append(filtered, data)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	data := filtered[g.rng.Intn(len(filtered))]
	card := core.NewCard(data, core.ResolveCardEffect(data.Name))
	if tempZero {
		card.SetTempCost(0)
	}
	return card
}

func (g *Game) dealRawDamageToEnemy(target *core.Combatant, dmg int) {
	if target == nil || dmg <= 0 {
		return
	}
	dmg = target.CapForInvincible(target.ReduceForIntangible(dmg))
	if remaining := target.AbsorbWithBlock(dmg); remaining > 0 {
		target.HP = uint(max(0, int(target.HP)-remaining))
		target.HPLossesThisCombat++
		fmt.Printf("  %v loses %d HP. (%d/%d)\n", target.Name, remaining, target.HP, target.MAX_HP)
		if target.OnLoseHP != nil {
			target.OnLoseHP(remaining)
		}
	}
}

// DealRawDamageToAllEnemies applies unblockable-by-Vulnerable, non-attack raw
// damage (block-absorbed) to every living enemy, then resolves splits/deaths.
// Satisfies core.PowerContext for powers like Combust.
func (g *Game) DealRawDamageToAllEnemies(amount int) {
	if amount <= 0 {
		return
	}
	for _, foe := range g.foes {
		if foe != nil && foe.HP > 0 {
			g.dealRawDamageToEnemy(&foe.Combatant, amount)
		}
	}
	g.queueSplits()
	g.removeDead()
}

// DealRawDamageToRandomEnemy applies raw (block-absorbed) damage to one random
// living enemy, then resolves splits/deaths. Satisfies core.PowerContext for
// powers like Juggernaut.
//
// The pick is the plain one: Juggernaut is the player's Block going off on its
// own account, not the player choosing where to look, so it leaves their facing
// where it was.
func (g *Game) DealRawDamageToRandomEnemy(amount int) {
	if amount <= 0 {
		return
	}
	target := g.randomLivingEnemy()
	if target == nil {
		return
	}
	g.dealRawDamageToEnemy(target, amount)
	g.queueSplits()
	g.removeDead()
}

// DealRawDamageToRole applies raw (block-absorbed) damage to a specific Role
// (e.g. thorns hitting the attacker), then resolves splits/deaths. Satisfies
// core.PowerContext for Thorns and Flame Barrier.
func (g *Game) DealRawDamageToRole(target *core.Combatant, amount int) {
	if target == nil || amount <= 0 {
		return
	}
	g.dealRawDamageToEnemy(target, amount)
	g.queueSplits()
	g.removeDead()
}

// playCard plays the card at handIdx: deducts energy, resolves targeting,
// runs the card effect, then moves the card to the discard or exhaust pile.
func (g *Game) playCard(handIdx int) {
	card := g.player.Hand[handIdx]
	g.player.Hand = append(g.player.Hand[:handIdx], g.player.Hand[handIdx+1:]...)
	if g.playResolvedCard(card, false, false) || card == nil {
		return
	}
	// The play was cancelled at the target prompt, so nothing was spent and the
	// card goes back where it came from rather than vanishing.
	g.player.Hand = append(g.player.Hand, nil)
	copy(g.player.Hand[handIdx+1:], g.player.Hand[handIdx:])
	g.player.Hand[handIdx] = card
}

// faceEnemy turns the player towards target: it comes out of the player's back
// and whatever else is still standing goes into it. A player who is not
// Surrounded has no back to speak of, so this does nothing to them.
//
// It is what "use targeting cards or potions to change your orientation" means
// in a fight with no left and right to speak of: aiming at something is turning
// to face it, so the one seam every aimed card and potion passes through
// (chooseTarget) is the one that turns the player.
func (g *Game) faceEnemy(target *core.Combatant) {
	if g == nil || g.player == nil || target == nil || !g.player.HasPower(core.PowerSurrounded) {
		return
	}
	freed := false
	turned := make([]string, 0, len(g.foes))
	for _, foe := range g.foes {
		if foe == nil || foe.HP == 0 {
			continue
		}
		if &foe.Combatant == target {
			if foe.HasPower(core.PowerBack) {
				foe.RemovePower(core.PowerBack)
				freed = true
			}
			continue
		}
		if !foe.HasPower(core.PowerBack) {
			foe.AddPower(core.PowerBack, 1)
			turned = append(turned, foe.Name)
		}
	}
	switch {
	case len(turned) > 0:
		fmt.Printf("  You turn to face %s. %s is at your back.\n", target.Name, strings.Join(turned, " and "))
	case freed:
		fmt.Printf("  You turn to face %s, and nothing is left at your back.\n", target.Name)
	}
}

// reorientAfterDeath turns the player towards whatever is left of the fight when
// the one they were facing dies. Without it the survivor of a pair keeps the
// Back it was given while it stood behind you and goes on hitting half again as
// hard at a player who is now looking straight at it.
//
// A fight where something is still faced is left alone: killing what was at your
// back does not turn you away from what is in front of you.
func (g *Game) reorientAfterDeath() {
	if g == nil || g.player == nil || !g.player.HasPower(core.PowerSurrounded) {
		return
	}
	var first *en.Enemy
	for _, foe := range g.foes {
		if foe == nil || foe.HP == 0 {
			continue
		}
		if !foe.HasPower(core.PowerBack) {
			return
		}
		if first == nil {
			first = foe
		}
	}
	if first != nil {
		g.faceEnemy(&first.Combatant)
	}
}

// selectCardTarget resolves which enemy a card is aimed at. ok is false only
// when the player cancels the prompt (ESC) or no enemy is left to aim at, and a
// nil target with ok is the normal case for cards that need none.
func (g *Game) selectCardTarget(card *core.Card, randomSingleTarget bool) (*core.Combatant, bool) {
	singleTargetAttack := card.Type == core.TypeAttack && !card.AOE && !card.Random
	targetedSkill := card.Type != core.TypeAttack && card.Targeted
	if !singleTargetAttack && !targetedSkill {
		return nil, true
	}
	if randomSingleTarget && len(g.foes) > 1 {
		target := g.RandomEnemy()
		return target, target != nil
	}
	target := g.chooseTarget()
	return target, target != nil
}

// playCost is what a card in hand actually costs to play right now. Corruption
// frees Skills, but never an X-cost one: X is defined by the energy actually
// spent, so a free X card would resolve as X = 0. The combat screen prices the
// hand with this, so what is shown is what is charged.
func (g *Game) playCost(card *core.Card) int {
	if card == nil {
		return 0
	}
	cost := card.EffectiveCost()
	if g.player == nil {
		return cost
	}
	if g.player.Corruption && card.Type == core.TypeSkill && cost != core.CostX {
		return 0
	}
	// Medical Kit and Blue Candle turn an unplayable card into something you may
	// play, for nothing.
	if card.Unplayable && g.relicUnlocksCard(card) {
		return 0
	}
	return cost
}

// relicUnlocksCard reports whether a relic makes this otherwise unplayable card
// playable: Medical Kit for a Status, Blue Candle for a Curse. Both exhaust what
// they unlock, and the Candle charges 1 HP for it.
func (g *Game) relicUnlocksCard(card *core.Card) bool {
	if card == nil || g == nil || g.player == nil {
		return false
	}
	switch card.Type {
	case core.TypeStatus:
		return core.HasRelic(g.player.Relics, "Medical Kit")
	case core.TypeCurse:
		return core.HasRelic(g.player.Relics, "Blue Candle")
	}
	return false
}

// willExhaustOnPlay reports whether playing this card sends it to the exhaust
// pile: its own Exhaust, or one imposed from outside — Corruption on any Skill,
// Medical Kit on a Status. Strange Spoon's coin flip is not folded in; it is
// decided as the card resolves and cannot be shown ahead of time.
func (g *Game) willExhaustOnPlay(card *core.Card) bool {
	if card == nil {
		return false
	}
	if card.ExhaustsOnPlay() {
		return true
	}
	if g.player == nil {
		return false
	}
	if g.player.Corruption && card.Type == core.TypeSkill {
		return true
	}
	return g.relicUnlocksCard(card)
}

// free marks a play the player is not paying for: the card was thrown by
// something else — Havoc, Mayhem, a Distilled Chaos — rather than chosen out of
// hand. Everything else about it is an ordinary play.
func (g *Game) playResolvedCard(card *core.Card, randomSingleTarget, free bool) bool {
	if card == nil {
		return false
	}

	// Targeting comes first, before a single side effect: cancelling the target
	// prompt has to leave the play as if it never happened — no energy spent, no
	// relic or power hooks fired, and the card back in the player's hand.
	target, ok := g.selectCardTarget(card, randomSingleTarget)
	if !ok {
		fmt.Printf("  Cancelled %v.\n", cardMenuName(card))
		return false
	}

	cost := g.playCost(card)
	// An X card drains the pool, and the effect needs to know how much it got.
	// The driver banks that here because it charges the card before the effect
	// runs — an effect reading the energy pool itself would always see 0.
	g.xCostEnergy = 0
	switch {
	case cost == core.CostX:
		// X spends the pool by its own text, whoever threw the card: a Whirlwind
		// a Havoc turns up still asks how much energy there is and still takes
		// it.
		cost = g.player.Energy
		g.xCostEnergy = cost
		if core.HasRelic(g.player.Relics, "Chemical X") {
			g.xCostEnergy += 2
		}
	case free:
		// Nothing was chosen, so nothing is charged. Three cards off the top of
		// the draw pile used to cost their printed price, which is how a turn
		// with 1 energy in the pool ended it at -2.
		cost = 0
	}
	// Any sentinel still left here is core.CostUnplayable — a Status played through
	// Medical Kit. It is free, not worth -2 energy back.
	if cost < 0 {
		cost = 0
	}
	g.player.Energy -= cost

	// The play is committed here — targeting is settled and the energy is spent —
	// so this is where it is announced. Everything the play sets off (relic and
	// power hooks, then the card's own effect) logs underneath the line that
	// caused it, rather than ahead of it.
	fmt.Printf("  Played %v.\n", cardMenuName(card))

	// The Blue Candle's price for letting a Curse be played at all. Paid before
	// the card resolves, and it can kill: burning the last HP off is the Candle's
	// own risk, not something the curse did. Charged once however many times the
	// card is played — the Candle buys the card its way out of the hand, not each
	// swing that follows.
	if card.Type == core.TypeCurse && core.HasRelic(g.player.Relics, "Blue Candle") {
		fmt.Println("  The Blue Candle burns 1 HP.")
		g.loseHPFromCard(1)
	}

	// The card is in flight from here until it has resolved, which is what lets
	// CalcDamage price its hits by the card that threw them (Strike Dummy,
	// Akabeko, Pen Nib). Cleared below, whatever the effect does.
	g.player.CardInFlight = card

	resolve := func(target *core.Combatant) {
		switch {
		case card.Type == core.TypeAttack && !card.AOE && !card.Random:
			target.BeginAttackSequence()
			defer target.EndAttackSequence()
			card.Effect(g, g.player, target, card)
		case card.Type == core.TypeAttack:
			for _, foe := range g.foes {
				if foe != nil && foe.HP > 0 {
					foe.BeginAttackSequence()
					defer foe.EndAttackSequence()
				}
			}
			card.Effect(g, g.player, nil, card)
		default:
			// target is nil unless the card is a targeted Skill/Power.
			card.Effect(g, g.player, target, card)
		}
	}

	// The Block the card grants announces itself as it is gained, through the
	// player's OnCardBlockGained hook (installCombatHooks): one line per gain, so
	// a card that pays in instalments reads as the instalments it paid and a
	// replayed card as the two plays it was. Nothing is totalled here.

	// playOnce is one play of the card: everything a play sets off, then the
	// card's own effect, then what the play pays out. A replay runs it a second
	// time, because a replay is a second play of the card and not a second half
	// of the first — Kunai counts it, Rage answers it, the Velvet Choker spends
	// an allowance on it. The one thing it does not do is charge for the card
	// again; the energy was paid above.
	playOnce := func(target *core.Combatant) {
		g.player.CardsPlayedThisTurn++
		g.RecordCardPlayed(card)
		g.fireRelicHook(func(b core.RelicBehavior) { b.OnCardPlayed(g, card.Type) })

		// Panache counts here, through the power like every other status — and so
		// does every power on the other side of the fight, because a card played is
		// something that happens to the room and not only to the player. The Giant
		// Head's Slow is the one that reads it: the cards are the player's, the
		// power counting them is the Head's own.
		g.player.TriggerCardPlayed(g, card.Type)
		for _, foe := range g.foes {
			foe.TriggerCardPlayed(g, card.Type)
		}
		g.queueSplits()
		g.removeDead()

		switch card.Type {
		case core.TypeAttack:
			g.player.PlayedAttackThisTurn = true
		case core.TypeSkill:
			g.player.PlayedSkillThisTurn = true
		case core.TypePower:
			g.player.PlayedPowerThisTurn = true
		}

		if core.HasRelic(g.player.Relics, "Orange Pellets") &&
			g.player.PlayedAttackThisTurn && g.player.PlayedSkillThisTurn && g.player.PlayedPowerThisTurn {
			g.player.ClearDebuffs()
			fmt.Println("  Orange Pellets removes your debuffs.")
			g.player.PlayedAttackThisTurn = false
			g.player.PlayedSkillThisTurn = false
			g.player.PlayedPowerThisTurn = false
		}

		resolve(target)

		// What the play earns the player: Shuriken's Strength, Kunai's Dexterity,
		// the Fan's Block, Nunchaku's energy. Paid after the card has swung so
		// none of it can reach back and change the swing that earned it.
		g.fireRelicHook(func(b core.RelicBehavior) { b.OnCardResolved(g, card.Type) })
	}

	playOnce(target)

	// Three sources can replay a card, and they stack: each one that answers is
	// another play of it, so an Attack thrown with a Double Tap charge and a
	// Duplication Potion is played three times. None of them is a substitute for
	// another — the potion doubles the card, the power doubles the card, and a
	// card doubled twice is played twice more. They are listed in the order they
	// announce themselves, which is also the order the game reads them out.
	replaySources := make([]string, 0, 3)
	if card.Type == core.TypeAttack && g.player.SpendPowerCharge(core.PowerDoubleTap) {
		replaySources = append(replaySources, "Double Tap")
	}
	if card.Type == core.TypeAttack && g.player.NecronomiconReady && card.EffectiveCost() >= 2 {
		// The first Attack of the turn costing 2 or more, and only the first.
		// A sentinel cost (X, Unplayable) is negative and so never qualifies.
		g.player.NecronomiconReady = false
		replaySources = append(replaySources, "Necronomicon")
	}
	if g.player.SpendPowerCharge(core.PowerDuplication) {
		replaySources = append(replaySources, "Duplication Potion")
	}
	for _, source := range replaySources {
		// The fight the card ended is not made to sit through the replays it had
		// coming — including the ones a replay of its own finished off.
		if g.EnemyCount() == 0 {
			break
		}
		fmt.Printf("  %s replays %v.\n", source, cardMenuName(card))
		// The replay is thrown where the first one was, and nowhere else. An
		// aimed card that killed what it was aimed at swings into a corpse and
		// does nothing — the same as the later hits of a multi-hit attack that
		// kills partway through. Re-aiming it would let one card kill two
		// enemies the player never pointed it at.
		playOnce(target)
	}
	// The card has finished, replays included, so its damage modifiers retire
	// with it: Akabeko is spent by the Attack it boosted, Pen Nib's double by the
	// Attack it doubled.
	if card.Type == core.TypeAttack {
		g.player.AkabekoReady = false
	}
	g.player.CardInFlight = nil
	g.player.CardDamageDoubled = false

	shouldExhaust := g.willExhaustOnPlay(card)

	if card.Type == core.TypePower {
		// Powers leave play after resolving and do not go to discard or exhaust.
	} else if shouldExhaust {
		preventExhaust := false
		if core.HasRelic(g.player.Relics, "Strange Spoon") {
			if g.strangeSpoonOverride != nil {
				preventExhaust = *g.strangeSpoonOverride
			} else {
				preventExhaust = g.rng.Intn(2) == 0
			}
		}
		if preventExhaust {
			g.player.DiscardPile = append(g.player.DiscardPile, card)
			fmt.Printf("  Strange Spoon prevents %v from exhausting.\n", cardMenuName(card))
		} else {
			g.recordExhaust(card)
		}
	} else {
		g.player.DiscardPile = append(g.player.DiscardPile, card)
	}

	card.ClearTempCost()

	// The card is filed away, so the hand this reads is the one the curse is
	// actually left sitting in.
	g.payPainForPlaying()

	g.queueSplits()
	g.removeDead()
	return true
}

// endPlayerTurn runs the three things that end a turn, in the order the Spire
// runs them: relics, then powers, then the cards still in hand.
//
// The order is the whole of the rule, and each step is where it is for a reason.
// Orichalcum asks whether the turn is ending with no Block, so it has to ask
// before Metallicize and Plated Armor grant theirs — asked after them it would
// never find a bare turn, and the relic would be dead in every deck that has
// one, where the two are supposed to stack. And they have to grant it before a
// Burn goes off, so that the Block they just gave is what the Burn lands on and
// the Plated Armor is not dented by damage its own Block absorbed.
func (g *Game) endPlayerTurn() {
	// The other side of the "── Your turn ──" marker: everything below is the
	// turn being put away — Orichalcum, Metallicize, the Burn still in hand —
	// and without the line it reads as a tail on the last card played.
	fmt.Println("\n  ── You end your turn ──")

	// End-of-turn effects are no longer "during your turn": a Weak that Doubt
	// inflicts here is meant for the turn to come, so it must not start armed.
	g.player.TurnActive = false

	g.fireRelicHook(func(b core.RelicBehavior) { b.OnPlayerTurnEnd(g) })

	g.player.TickPowersEndOfTurn(g)

	g.endOfTurnHandEffects()
	g.player.CannotDrawThisTurn = false
}

// endOfTurnHandEffects is the last of the three steps: what the cards left in
// hand do as the turn ends — a Burn's damage, the curses that go off here — and
// then the hand being put away, Ethereal cards exhausted and the rest discarded
// unless a Runic Pyramid is holding them. The cards that went off are discarded
// either way: see spent below.
func (g *Game) endOfTurnHandEffects() {
	keepHand := core.HasRelic(g.player.Relics, "Runic Pyramid")
	var kept []*core.Card
	// The hand as it stands when the turn ends. The range captures it, so a card
	// that arrives while the loop is running is not swept up by it, and swept
	// records which cards this pass has already dealt with.
	swept := make(map[*core.Card]bool, len(g.player.Hand))
	for _, c := range g.player.Hand {
		swept[c] = true
		// spent marks a card that goes off here and is done with: the five
		// unplayable ones that have nothing to do but wait for the end of the
		// turn. They spend themselves rather than being swept up with the hand,
		// so a Runic Pyramid does not hold on to them — a held Burn would go off
		// again every turn for the rest of the fight.
		//
		// Pride is not one of them: it is a card you play, and the copy it leaves
		// is a thing it does on its way past rather than the card being spent.
		spent := false
		if c.Name == "Burn" {
			burnDmg := 2
			if c.IsUpgraded() {
				burnDmg = 4
			}
			g.takeCardDamage(c.Name, burnDmg)
			spent = true
		}
		if c.Type == core.TypeCurse {
			switch c.Name {
			case "Decay":
				g.takeCardDamage(c.Name, 2)
				spent = true
			case "Doubt":
				g.player.ApplyBuff(&g.player.Combatant, core.BuffWeak, 1)
				spent = true
			case "Shame":
				g.player.ApplyBuff(&g.player.Combatant, core.BuffFrail, 1)
				spent = true
			case "Regret":
				g.loseHPFromCard(len(g.player.Hand))
				spent = true
			case "Pride":
				cpy := c.Clone()
				cpy.ClearTempCost()
				g.player.DrawPile = append([]*core.Card{cpy}, g.player.DrawPile...)
			}
		}
		if c.Ethereal {
			g.recordExhaust(c)
			continue
		}
		if keepHand && !spent {
			// Runic Pyramid: the card stays in hand, but its "this turn only"
			// price expires with the turn like everyone else's.
			c.ClearTempCost()
			kept = append(kept, c)
			continue
		}
		c.ClearTempCost()
		g.player.DiscardPile = append(g.player.DiscardPile, c)
	}
	// Whatever is left in hand arrived after the hand had been put away: the card
	// Dark Embrace draws off an Ethereal exhaust, the one Runic Cube draws off a
	// Burn, the Necronomicurse that conjures itself back. The sweep has already
	// passed it, so it stays where it is and is there next turn, on top of the
	// five drawn — which is the whole of Dark Embrace's trick with an Ethereal
	// card.
	//
	// It was not being discarded either: the hand was overwritten with the cards
	// the loop had gathered, so a card drawn here left the combat altogether.
	for _, c := range g.player.Hand {
		if !swept[c] {
			kept = append(kept, c)
		}
	}
	g.player.Hand = kept
}

// HandleUserTurn runs the player's full turn:
//  1. Reset block and refill energy.
//  2. Draw up to 5 cards.
//  3. Loop: render state, wait for a keypress, play a card or end the turn.
//  4. On end-turn: discard hand, tick statuses.
func (g *Game) canPlayClash() bool {
	for _, c := range g.player.Hand {
		if c == nil {
			continue
		}
		if c.Type != core.TypeAttack {
			return false
		}
	}
	return true
}

// calipersBlockLoss is all the Block Calipers lets the turn boundary take.
const calipersBlockLoss = 15

// blockKeptThroughTurnStart is the Block that survives the decay at the start of
// the player's turn: none, or everything past the first 15 with Calipers.
func (g *Game) blockKeptThroughTurnStart() uint {
	if g.player.Block == 0 || !core.HasRelic(g.player.Relics, "Calipers") {
		return 0
	}
	kept := uint(max(0, int(g.player.Block)-calipersBlockLoss))
	if kept > 0 {
		fmt.Printf("  Calipers keeps %d Block.\n", kept)
	}
	return kept
}

func (g *Game) HandleUserTurn() {
	g.player.PlayedAttackThisTurn = false
	g.player.PlayedSkillThisTurn = false
	g.player.PlayedPowerThisTurn = false
	g.player.CombatTurnCount++
	// Block decays at the start of each turn — except the first, whose only
	// Block came from a combat-start relic (Anchor). That Block is meant to
	// cover the opening turn and the enemy phase after it, so clearing it here
	// would make the relic do nothing at all.
	if !g.player.Barricade && g.player.CombatTurnCount > 1 {
		g.player.Block = g.blockKeptThroughTurnStart()
	}
	// Block promised by the last turn arrives after the decay, or the decay would
	// take it straight back off. Self-Forming Clay is what promises it.
	if g.player.NextTurnBlock > 0 {
		promised := g.player.NextTurnBlock
		g.player.NextTurnBlock = 0
		fmt.Printf("  Self-Forming Clay hardens into %d Block.\n", promised)
		g.player.GainRawBlock(uint(promised))
	}
	if g.player.NoBlockFromCardsTurns > 0 {
		g.player.NoBlockFromCardsTurns--
	}
	g.player.TickDebuffDurationsPlayer()
	// From here until end-of-turn processing it is the player's turn, which is
	// what tells ApplyBuff that a self-inflicted debuff has already had it.
	g.player.TurnActive = true
	// Ice Cream keeps what the last turn did not spend, so the refill adds to the
	// leftover rather than replacing it.
	refill := g.player.MaxEnergy + g.player.CombatStartEnergy
	if core.HasRelic(g.player.Relics, "Ice Cream") {
		g.player.Energy += refill
	} else {
		g.player.Energy = refill
	}
	g.player.CombatStartEnergy = 0
	// Slaver's Collar pays out only in the fights that matter.
	if core.HasRelic(g.player.Relics, "Slaver's Collar") && (g.lastCombatWasElite || g.inBossCombat) {
		g.player.Energy++
	}
	g.player.CardsPlayedThisTurn = 0
	// Mark the turn boundary before any start-of-turn effect logs. Everything
	// below — relic triggers, Brutality's HP loss, the opening draw — belongs to
	// this turn, and without the marker it reads as a tail on the enemy phase,
	// since the state banner is only printed further down once the hand is dealt.
	fmt.Println("\n  ── Your turn ──")
	if g.player.ArtOfWarReady {
		g.player.Energy++
		g.player.ArtOfWarReady = false
		fmt.Printf("  Art of War grants 1 Energy. (%d/%d)\n", g.player.Energy, g.player.MaxEnergy)
	}
	g.fireRelicHook(func(b core.RelicBehavior) { b.OnPlayerTurnStart(g) })
	g.player.TickPowersStartOfTurn(g)
	draw := openingHandSize
	if core.HasRelic(g.player.Relics, "Snecko Eye") {
		draw += 2
	}
	// Bag of Preparation deals its two extra cards once, on the opening hand.
	draw += g.player.ExtraDrawNextTurn
	g.player.ExtraDrawNextTurn = 0
	// Draw Reduction (the Time Eater's Head Slam) costs a card off the top of
	// every turn it lasts.
	if g.player.HasPower(core.PowerDrawReduction) {
		draw = max(0, draw-1)
		fmt.Println("  Draw Reduction costs you a card this turn.")
	}
	g.drawCards(draw)
	if g.player.GamblingChipPending {
		g.resolveGamblingChip()
	}
	if core.HasRelic(g.player.Relics, "Mercury Hourglass") {
		// Announced before it lands, so the relic's line reads above the HP it
		// takes off, like every other source of damage in the log.
		fmt.Println("  Mercury Hourglass deals 3 damage to all enemies.")
		g.DealRawDamageToAllEnemies(3)
		if len(g.foes) == 0 || g.player.HP == 0 || len(g.player.Hand) == 0 {
			return
		}
	}
	if core.HasRelic(g.player.Relics, "Warped Tongs") && len(g.player.Hand) > 0 {
		upgradeable := make([]*core.Card, 0, len(g.player.Hand))
		for _, c := range g.player.Hand {
			if core.CanUpgradeForCombat(c) {
				upgradeable = append(upgradeable, c)
			}
		}
		if len(upgradeable) > 0 {
			card := upgradeable[g.rng.Intn(len(upgradeable))]
			// Named before the upgrade: the tongs take a Bash and give you a
			// Bash+, so "upgrades Bash+" names the card that came out.
			name := cardMenuName(card)
			card.UpgradeForCombat()
			fmt.Printf("  Warped Tongs upgrades %s for combat.\n", name)
		}
	}
	if g.player.MagnetismCount > 0 {
		for range g.player.MagnetismCount {
			colorless := g.RandomColorlessCard()
			if colorless == nil {
				continue
			}
			g.AddCardToHand(colorless)
			fmt.Printf("  Magnetism adds %s to your hand.\n", colorless.Name)
		}
	}
	if g.player.MayhemActive && len(g.player.DrawPile) > 0 {
		top := g.player.DrawPile[len(g.player.DrawPile)-1]
		if top != nil {
			fmt.Printf("  Mayhem plays %s.\n", cardMenuName(top))
			g.PlayTopDrawCardDirect(true)
			if len(g.foes) == 0 || g.player.HP == 0 {
				return
			}
		}
	}

	for {
		if len(g.foes) == 0 {
			return
		}
		// HP you spent yourself kills you as readily as HP an enemy took: a
		// Bloodletting at 2 HP, an Offering at 5, a Brutality that opened the turn
		// on your last point. The turn ends there — the fight is over, and it is
		// runCombat that says so. Nothing here can bring the player back: every
		// way out of a lethal loss (Fairy in a Bottle, Lizard Tail) has already
		// had its say inside SurviveLethalDamage, which is what LoseHP ends on.
		if g.player.HP == 0 {
			return
		}
		// The Top asks only that the hand be empty while it is your turn, so it
		// is asked here rather than after any one thing that could have emptied
		// it. Whatever just happened — a card played, an Elixir that exhausted
		// the hand whole, an Ethereal card burning away, an enemy taking the
		// last of it — the turn is back to asking what you want to do, and that
		// is the moment the Top answers.
		g.unceasingTopDraw()
		g.printCombatState()

		key := g.ReadKey()
		switch {
		// The overlay shortcuts — restart, map, deck, the three piles, relics —
		// are defined once in handleGlobalKey, which every other prompt in the
		// game already routes through. Re-listing them here is how 'l' came to
		// work everywhere except the one screen that advertises it.
		case g.handleGlobalKey(key):

		case key == keyEndTurn:
			g.endPlayerTurn()
			return
		case key == keyQuit:
			if g.testNoInput {
				g.player.HP = 0
				return
			}
			// Quitting mid-combat saves and exits; the run resumes by
			// re-entering this room (the pre-room autosave), so this fight
			// restarts rather than continuing.
			g.quitAndSave()
		case key == keyPotion:
			if len(g.player.Potions) == 0 {
				fmt.Println("  You have no potions.")
				continue
			}
			fmt.Println("  Choose a potion to use:")
			for i, potion := range g.player.Potions {
				fmt.Printf("    %d. %s\n", i+1, potion)
			}
			// A potion can be poured out as well as drunk: a belt with no room
			// is the reason a fight's potion drop goes unclaimed, and drinking
			// something into a dead enemy to make room is not a decision worth
			// forcing.
			discardRow := len(g.player.Potions) + 1
			fmt.Printf("    %d. Pour one out — free a slot\n", discardRow)
			skipRow := discardRow + 1
			fmt.Printf("    %d. Skip\n", skipRow)
			choice := int(g.Read(uint8(skipRow)))
			if choice == discardRow {
				g.discardPotionFromBelt(g.Read)
				continue
			}
			if choice < 1 || choice > len(g.player.Potions) {
				continue
			}
			if g.usePotion(choice-1, true) && (len(g.foes) == 0 || g.player.HP == 0 || g.escapedCombat) {
				return
			}
		case key >= '0' && key <= '9':
			idx, ok := g.readHandSelection(key)
			if !ok {
				continue
			}
			card := g.player.Hand[idx]
			cost := g.playCost(card)
			// An X card is never refused for want of energy: it spends whatever
			// the pool holds, and an empty pool is a legal X of 0. That is not
			// always a wasted card — Chemical X pays 2 points into an X of its
			// own, and a card played is a card played to Shuriken, Sundial and
			// the rest, whatever it drained.
			if cost >= 0 && cost > g.player.Energy {
				fmt.Printf("  Need %d energy, have %d.\n", cost, g.player.Energy)
				continue
			}
			if card.Unplayable && !g.relicUnlocksCard(card) {
				fmt.Printf("  %v is unplayable.\n", cardMenuName(card))
				continue
			}
			if g.velvetChokerBlocksPlay() {
				fmt.Printf("  Velvet Choker allows only %d cards per turn.\n", velvetChokerLimit)
				continue
			}
			if g.normalityBlocksPlay() {
				fmt.Printf("  Normality allows only %d cards per turn while it is in your hand.\n", normalityLimit)
				continue
			}
			if card.Name == "Clash" && !g.canPlayClash() {
				fmt.Println("  Clash can only be played if every card in your hand is an Attack.")
				continue
			}
			if card.Type == core.TypeAttack && g.player.PowerAmount(core.PowerEntangle) > 0 {
				fmt.Println("  You are Entangled! Cannot play Attack cards.")
				continue
			}
			g.playCard(idx)
			for _, foe := range g.foes {
				if foe.OnPlayerCardPlayed != nil {
					foe.OnPlayerCardPlayed(foe, g.player, card.Type)
				}
			}
			g.queueSplits()
			g.removeDead()
			if len(g.foes) == 0 {
				return
			}
			// Time Warp cuts the turn off here rather than mid-card, so the card
			// that tripped it still resolves in full.
			if g.forcedTurnEnd {
				g.forcedTurnEnd = false
				g.endPlayerTurn()
				return
			}
		}
	}
}

// runCombat executes a full combat loop using whatever is in g.foes.
// Returns when the player or all enemies are dead.
func (g *Game) runCombat() {
	g.inCombat = true
	defer func() { g.inCombat = false }()

	// Wire the gold-steal callback so Looter's Thievery deducts from player gold.
	g.player.OnGoldStolen = func(amount int) {
		if amount > g.player.Gold {
			amount = g.player.Gold
		}
		g.player.Gold -= amount
		fmt.Printf("  An enemy steals %d gold! (Gold remaining: %d)\n", amount, g.player.Gold)
	}
	defer func() { g.player.OnGoldStolen = nil }()

	for {
		// ── Player turn ──────────────────────────────────────────────────
		g.HandleUserTurn()
		if g.player.HP <= 0 {
			return
		}
		// A Smoke Bomb leaves the enemies standing, so this is not a victory and
		// combatWon must not see it.
		if g.escapedCombat {
			g.escapeCombat()
			return
		}

		// Remove enemies that died during the player's turn (safety pass).
		g.removeDead()
		if g.combatWon() {
			return
		}

		// ── Enemy turn ───────────────────────────────────────────────────
		g.runEnemyTurns()

		if g.player.HP <= 0 {
			return
		}
		// An enemy can go on its own turn as readily as on yours — a Transient
		// fading, an Exploder consuming itself, the last Darkling falling — and
		// the fight is over there and then. Without this the loop dealt another
		// turn first, and the start-of-turn effects of a fight already won (a
		// Brutality's HP, a Berserk's energy) landed before the victory did.
		if g.combatWon() {
			return
		}
	}
}

// escapeCombat ends the fight the Smoke Bomb's way. The enemies are left
// standing, so nothing about it is a victory: no rewards, and none of the
// end-of-combat relics that pay out for one (Burning Blood among them). The
// combat state is still torn down, since the run walks straight on to the next
// room.
func (g *Game) escapeCombat() {
	g.escapedCombat = false
	g.foes = nil
	g.resetPlayerPostCombatState()
	fmt.Println("\n  You slip away. The fight is over, and there is nothing to show for it.")
}

// combatWon reports whether the field is clear, announcing the victory and
// handing out the rewards the first time it is.
func (g *Game) combatWon() bool {
	if len(g.foes) > 0 {
		return false
	}
	fmt.Println("\n  Victory!")
	g.grantCombatRewards()
	return true
}

// runEnemyTurns runs every living enemy's turn. Last round's Block is shed from
// all of them before any acts, so Block gained during the phase — by an enemy's
// own defensive intent, or granted to it by an ally — survives into the
// following player turn. Debuff durations tick at the end (the asymmetric enemy
// tick). Sleeping Lagavulin keeps its Metallicize shield.
func (g *Game) runEnemyTurns() {
	// The third marker, and the one the player reads fastest: what follows is
	// being done to them rather than by them.
	fmt.Println("\n  ── Enemy turn ──")

	// One pass before anyone acts. Shedding inside the action loop instead threw
	// away Block an ally had just granted: the Centurion protects the Mystic,
	// and the Mystic's own turn, moments later in the same phase, wiped it.
	for _, e := range g.foes {
		if e.Block > 0 && !e.HasPower(core.PowerBarricade) &&
			!(e.Name == "Lagavulin" && strings.Contains(e.InnateDesc, "Metallicize 8 (while asleep)")) {
			e.Block = 0
		}
	}

	// Ranging over the slice as it stood at the start of the phase: a split or a
	// summon replaces g.foes, and what it adds must not also act this turn.
	for _, e := range g.foes {
		if e.WillSplit() {
			g.resolveSplit(e)
			continue
		}
		e.SetPowerContext(g)
		e.TickPowersStartOfTurn(g)
		g.currentEnemyAttacker = e
		e.TakeTurn(g.player, g.rng)
		g.currentEnemyAttacker = nil
		e.TickPowersEndOfTurn(g)
		g.absorbSummons(e)
	}

	g.removeDead()

	// Retaliation (Thorns, Flame Barrier) can push an enemy past its split
	// threshold during its own turn, so re-check before handing the turn back.
	g.queueSplits()

	for _, e := range g.foes {
		e.TickDebuffDurationsEnemy()
	}
}

// removeDead removes all enemies with HP ≤ 0 from g.foes,
// firing each one's OnDeath hook (if set) before removal.
func (g *Game) removeDead() {
	alive := g.foes[:0]
	for _, e := range g.foes {
		// An Undying enemy at 0 HP is not dead, only down: it keeps its place in
		// the line-up and nothing announces a kill.
		if e.HP <= 0 && e.Undying != nil && e.Undying(e) {
			alive = append(alive, e)
			continue
		}
		if e.HP <= 0 {
			escaped := e.Name == "Looter" && e.InnateDesc == "Escaped"
			if !escaped {
				fmt.Printf("  %v has been slain!\n", e.Name)
			}
			if !escaped {
				g.fireRelicHook(func(b core.RelicBehavior) { b.OnEnemyKilled(g) })
			}
			if e.Name == "Looter" && e.GoldStolen > 0 {
				fmt.Printf("  You recover %d stolen gold from the Looter!\n", e.GoldStolen)
				g.pendingCombatGold += e.GoldStolen
				e.GoldStolen = 0
			}
			if e.OnDeath != nil {
				e.OnDeath(e, g.player)
			}
		} else {
			alive = append(alive, e)
		}
	}
	g.foes = alive
	g.reorientAfterDeath()
	g.dismissMinions()
}

// dismissMinions sends the summoned help home once every enemy that called it is
// dead. A minion left on its own flees rather than fighting on, which is what
// ends a Collector fight the moment the Collector falls with its Torch Heads
// still standing. Fleeing is not dying: no kill is announced, no on-kill relic
// fires. https://slay-the-spire.fandom.com/wiki/Minion
func (g *Game) dismissMinions() {
	if len(g.foes) == 0 {
		return
	}
	for _, e := range g.foes {
		if !e.Minion {
			return
		}
	}
	for _, e := range g.foes {
		fmt.Printf("  The %v flees!\n", e.Name)
	}
	g.foes = nil
}

// queueSplits flags every living enemy whose HP has fallen to or below its
// SplitHP threshold. Crossing the threshold does not split the enemy on the
// spot: it only switches its intent to Split, and the split is what it spends
// its next turn on (see resolveSplit). The player therefore always sees the
// children coming and gets the rest of the turn against the parent.
func (g *Game) queueSplits() {
	for _, e := range g.foes {
		if e.QueueSplit() {
			fmt.Printf("  %v is about to split!\n", e.Name)
		}
	}
}

// absorbSummons moves anything an enemy summoned during its turn (Gremlin
// Leader's Rally, the Collector's Spawn, the Automaton's orbs) into g.foes.
// Summons join at the back and, like split children, only act from the next
// enemy phase — the phase loop ranges over the slice as it was.
func (g *Game) absorbSummons(e *en.Enemy) {
	summons := e.TakeSummons()
	if len(summons) == 0 {
		return
	}
	// A summon joins in front of whatever called it, not at the end of the room:
	// the Gremlin Leader fights from behind its gremlins, and the two it starts
	// with are already listed ahead of it. Rallying more must not leave the
	// leader standing in the middle of its own reinforcements.
	at := len(g.foes)
	for i, foe := range g.foes {
		if foe == e {
			at = i
			break
		}
	}
	g.foes = append(g.foes[:at], append(append([]*en.Enemy{}, summons...), g.foes[at:]...)...)
	for _, foe := range g.foes {
		foe.Allies = &g.foes
	}
	for _, s := range summons {
		s.SetPowerContext(g)
	}
}

// resolveSplit spends the enemy's turn splitting: it is replaced in g.foes by
// the children OnSplit returns, which act from the following turn on.
func (g *Game) resolveSplit(parent *en.Enemy) {
	children := parent.OnSplit(parent, g.rng)
	if len(children) == 0 {
		parent.SplitPending = false
		return
	}
	newFoes := make([]*en.Enemy, 0, len(g.foes)+len(children)-1)
	for _, e := range g.foes {
		if e == parent {
			newFoes = append(newFoes, children...)
			continue
		}
		newFoes = append(newFoes, e)
	}
	g.foes = newFoes
	// Re-wire Allies so every enemy sees the updated slice.
	for _, e := range g.foes {
		e.Allies = &g.foes
	}
}

// actUpgradeChance is the chance an offered card arrives already upgraded: none
// in the Exordium, 25 % in the City, 50 % in the Beyond ("Chance for upgraded
// cards" in act1.md / act2.md / act3.md).
func (g *Game) actUpgradeChance() int {
	switch {
	case g.act >= 3:
		return 50
	case g.act == 2:
		return 25
	default:
		return 0
	}
}

// applyActUpgradeChance rolls each offered card against the act's upgrade chance.
// It runs inside reward generation so a restart from the reward checkpoint, which
// replays the same RNG, offers the same upgraded cards.
func (g *Game) applyActUpgradeChance(cards []core.CardData) []core.CardData {
	chance := g.actUpgradeChance()
	if chance <= 0 {
		return cards
	}
	for i := range cards {
		if cards[i].Upgraded {
			continue
		}
		if g.rng.Intn(100) < chance {
			cards[i].Upgraded = true
		}
	}
	return cards
}

// grantCombatRewards gives post-combat healing, then lets the player claim
// rewards in any order — unless the fight just won was one of the two the Spire
// pays nothing for. The Heart ends the climb outright, and the Beyond's boss
// ends it too unless the three keys open the door past it; neither leaves a
// floor to spend gold, a potion or a card on that the run is owed anything for.
func (g *Game) grantCombatRewards() {
	final := g.isUnrewardedBossFight()
	g.finishCombat()
	if final {
		return
	}
	g.presentCombatRewards()
}

// isUnrewardedBossFight reports whether the fight in progress is a boss the
// Spire pays nothing for: the Beyond's, which is followed by a locked door
// rather than by another act, and the Heart, which is followed by nothing.
func (g *Game) isUnrewardedBossFight() bool {
	return g.inBossCombat && actmap.BossEndsTheClimb(g.act)
}

// finishCombat applies end-of-combat HP effects and tears down combat-only
// state. It runs exactly once per victory — before the reward checkpoint — so a
// quick restart, which reloads that checkpoint, never re-applies these heals.
func (g *Game) finishCombat() {
	// Burning Blood and Meat on the Bone are a coupled pair kept inline: Meat's
	// "at or below 50% HP" test is snapshotted here, before Burning Blood heals,
	// so the two are order-dependent and do not fit independent OnCombatEnd
	// hooks. Order-independent combat-end relics (e.g. Face Of Cleric) run via
	// the OnCombatEnd hook fired just below.
	meatOnTheBoneActive := core.HasRelic(g.player.Relics, "Meat on the Bone") && g.player.HP*2 <= g.player.MAX_HP

	if core.HasRelic(g.player.Relics, "Burning Blood") {
		if healed := g.restoreHP(6); healed > 0 {
			fmt.Printf("  Burning Blood heals %d HP. (%d/%d)\n", healed, g.player.HP, g.player.MAX_HP)
		}
	}
	if core.HasRelic(g.player.Relics, "Black Blood") {
		if healed := g.restoreHP(12); healed > 0 {
			fmt.Printf("  Black Blood heals %d HP. (%d/%d)\n", healed, g.player.HP, g.player.MAX_HP)
		}
	}
	if meatOnTheBoneActive {
		if healed := g.restoreHP(12); healed > 0 {
			fmt.Printf("  Meat on the Bone heals %d HP. (%d/%d)\n", healed, g.player.HP, g.player.MAX_HP)
		}
	}
	g.fireRelicHook(func(b core.RelicBehavior) { b.OnCombatEnd(g) })
	g.resetPlayerPostCombatState()

	// The fight ends here, not when runCombat finally returns. Everything above
	// has had its say with the flag still raised — the end-of-combat heals a
	// Magic Flower is owed a share of, the OnCombatEnd relics — and what is left
	// after it is the reward screen, which is no more a fight than the map is.
	//
	// Lowering it here is what lets a potion be drunk on that screen: 'v' goes to
	// the map's potion menu (see handleGlobalKey), which is the one that belongs
	// there — the belt is listed, a combat-only potion is refused by name, and a
	// slot can be freed for the potion the screen is offering. A quick restart
	// into the reward phase already worked this way, being reached with no combat
	// around it at all; the live screen now agrees with it.
	g.inCombat = false
}

// presentCombatRewards rolls and offers the post-combat rewards. For combat
// rooms it first writes the reward-phase checkpoint, so a quick restart re-opens
// this screen rather than re-fighting; the rolls below are deterministic from
// the restored RNG position and persisted counters, so the same rewards reappear
// on a restart. Reward generation must therefore stay a pure function of the RNG
// and persisted state — it runs again verbatim after a reload.
func (g *Game) presentCombatRewards() {
	switch {
	case g.inBossCombat:
		// The boss has no map node to hang a checkpoint on, so its rewards get a
		// phase of their own. Without it a restart here re-fought the boss.
		g.autosave(phaseBossRewards, nil)
	case g.rewardCheckpointNode != nil:
		g.autosave(phaseRewards, g.rewardCheckpointNode)
		// Keep this checkpoint active through the following map choice so a quick
		// restart at the map re-opens rewards instead of the post-reward state.
		g.rewardsCheckpointActive = true
	}

	// What the burning elite was guarding. Claimed here rather than at the end of
	// the fight so a quick restart into this screen — which re-enters here and
	// not the room — still comes away with it. A boss fight is excluded because
	// it has no map node of its own: the one still on g.currentRoomNode is the
	// last room walked, and the boss did not earn what that room was holding.
	if !g.inBossCombat && g.currentRoomNode != nil && g.currentRoomNode.Burning && !g.keys.Emerald {
		g.keys.Emerald = true
		fmt.Printf("  The fire the elite was carrying goes out, and the %s Key is what is left of it.\n", keyName("Emerald"))
	}

	// The boss's reward screen is granted from inside runCombat, so inBossCombat
	// is still set here and is what separates a boss's rewards from a normal
	// fight's: 95–105 gold, rare cards, and no random relic (the Boss relic chest
	// is its own screen). A boss is never an elite, whatever the last fight left
	// in lastCombatWasElite. Gold figures: data/global_statistics.md.
	isBoss := g.inBossCombat
	isElite := g.lastCombatWasElite && !isBoss

	goldMin, goldMax := 10, 20
	switch {
	case isBoss:
		goldMin, goldMax = 95, 105
	case isElite:
		goldMin, goldMax = 25, 35
	}
	gold := goldMin + g.rng.Intn(goldMax-goldMin+1)
	looterRefund := g.pendingCombatGold
	g.pendingCombatGold = 0
	if core.HasRelic(g.player.Relics, "Golden Idol") {
		bonus := gold / 4
		gold += bonus
		fmt.Printf("  Golden Idol grants %d bonus gold.\n", bonus)
	}

	forcePotionReward := core.HasRelic(g.player.Relics, "White Beast Statue")
	potionReward, hasPotionReward := g.rollCombatPotionReward(forcePotionReward)
	// Elites drop a relic; Black Star makes that two. Rolling them here keeps
	// reward generation a pure function of the RNG, so a restart from the reward
	// checkpoint reproduces the same drops.
	var relicRewards []core.Relic
	if isElite && !g.suppressEliteRelicDrop {
		if relic, ok := g.randomCombatRelic(); ok {
			relicRewards = append(relicRewards, relic)
			// The Black Star's own relic is never Girya, Peace Pipe or Shovel —
			// notACampfireRelic says why the extra one is drawn differently from
			// the drop it comes on top of.
			if core.HasRelic(g.player.Relics, "Black Star") {
				if extra, ok := g.randomCombatRelicWhere(notACampfireRelic); ok {
					relicRewards = append(relicRewards, extra)
				}
			}
		}
	}

	// What a card reward is worth before the relics that reshape it — the roll
	// applies those, so both paths below ask for the same plain three.
	const rewardCards = 3
	cardRewards := make([][]core.CardData, 0, 2)
	generateCardReward := func() []core.CardData {
		// Which pool a reward is drawn from — the class's own or every colour at
		// once under a Prismatic Shard — is the roll's business, not this
		// screen's. All this decides is whether a boss is being paid.
		var rewards []core.CardData
		if isBoss {
			rewards = g.rollBossCardReward(rewardCards)
		} else {
			rewards = g.rollCardReward(rewardCards, isElite)
		}
		// The act's upgrade roll first, then the eggs, so a card the act already
		// upgraded is not counted twice and the rows show what will be taken.
		return g.eggUpgradedOffers(g.applyActUpgradeChance(rewards))
	}
	if rewards := generateCardReward(); len(rewards) > 0 {
		cardRewards = append(cardRewards, rewards)
	}
	// Prayer Wheel is a normal-enemy perk: neither elites nor the boss get it.
	if core.HasRelic(g.player.Relics, "Prayer Wheel") && !isElite && !isBoss {
		if rewards := generateCardReward(); len(rewards) > 0 {
			cardRewards = append(cardRewards, rewards)
		}
	}

	claimCardReward := func(rewards []core.CardData) {
		fmt.Println("\n  Card reward:")
		bowl, skip := g.printCardRewardRows(rewards)
		choice := skip
		if !g.testNoInput {
			choice = int(g.Read(uint8(skip)))
		}
		switch {
		case choice >= 1 && choice <= len(rewards):
			card := rewards[choice-1]
			g.addCardToDeck(core.NewCard(card, core.ResolveCardEffect(card.Name)),
				fmt.Sprintf("  Added %s to your deck.", cardOfferName(card)))
			return
		case bowl > 0 && choice == bowl:
			g.takeSingingBowl()
			return
		}
		fmt.Println("  Skipped card reward.")
	}

	autoResolveNonInteractiveRewards := func() {
		if gold > 0 {
			g.GainGold(gold)
			gold = 0
		}
		if looterRefund > 0 {
			g.GainGold(looterRefund)
			looterRefund = 0
		}
		if hasPotionReward {
			if forcePotionReward {
				fmt.Println("  White Beast Statue adds a potion reward.")
			}
			hasPotionReward = !g.claimPotionReward(potionReward)
		}
		for _, relic := range relicRewards {
			fmt.Printf("  You obtain %v.\n", relic)
			g.obtainRelic(relic)
		}
		relicRewards = nil
		for len(cardRewards) > 0 {
			claimCardReward(cardRewards[0])
			cardRewards = cardRewards[1:]
		}
	}
	if g.testNoInput {
		autoResolveNonInteractiveRewards()
		return
	}

	for {
		// Nothing left to offer: leave without printing a heading over an empty
		// list, which is what taking the last reward used to produce.
		if gold == 0 && looterRefund == 0 && !hasPotionReward &&
			len(relicRewards) == 0 && len(cardRewards) == 0 {
			return
		}

		options := make([]string, 0, 5)
		fmt.Println("\n  Combat rewards:")
		idx := uint8(1)
		goldOption, refundOption, potionOption := uint8(0), uint8(0), uint8(0)
		relicOptions := make(map[uint8]int)
		cardOptions := make(map[uint8]int)
		claimAllOption := uint8(0)
		skipCardsOption := uint8(0)
		if gold > 0 {
			goldOption = idx
			fmt.Printf("    %d. Claim gold (%d)\n", idx, gold)
			idx++
			options = append(options, "gold")
		}
		if looterRefund > 0 {
			refundOption = idx
			fmt.Printf("    %d. Claim recovered gold (%d)\n", idx, looterRefund)
			idx++
			options = append(options, "refund")
		}
		if hasPotionReward {
			potionOption = idx
			fmt.Printf("    %d. Claim potion (%s) — %s\n", idx, core.Paint(potionReward.Rarity.Color(), potionReward.Name), core.NormalizeEnergy(potionReward.Desc))
			idx++
			options = append(options, "potion")
		}
		for i, relic := range relicRewards {
			relicOptions[idx] = i
			fmt.Printf("    %d. Claim relic (%s) — %s\n", idx, g.paintedRelicName(relic.Name), core.NormalizeEnergy(relic.Desc))
			idx++
			options = append(options, "relic")
		}
		for i, rewards := range cardRewards {
			cardOptions[idx] = i
			fmt.Printf("    %d. Open card reward(%d choices)\n", idx, len(rewards))
			idx++
			options = append(options, "card")
		}
		if len(cardRewards) > 0 {
			skipCardsOption = idx
			fmt.Printf("    %d. Skip all card rewards\n", idx)
			idx++
		}
		if len(options) > 1 {
			claimAllOption = idx
			fmt.Printf("    %d. Claim all remaining non-card rewards\n", idx)
			idx++
		}
		if len(options) == 0 {
			return
		}
		// The screen can always be walked away from. A potion there is no room
		// for, a relic that would do more harm than good, a card reward already
		// decided against — all of them are reasons to leave what is left on the
		// floor, and without this the only way off the screen was to take it.
		leaveOption := idx
		fmt.Printf("    %d. Leave\n", leaveOption)
		idx++

		choice := uint8(g.Read(idx - 1))
		if choice == 0 || choice >= idx {
			choice = idx - 1
		}
		if choice == leaveOption {
			fmt.Println("  You leave the rest of the rewards behind.")
			return
		}
		if choice == claimAllOption && claimAllOption != 0 {
			if gold > 0 {
				g.GainGold(gold)
				gold = 0
			}
			if looterRefund > 0 {
				g.GainGold(looterRefund)
				looterRefund = 0
			}
			if hasPotionReward {
				if forcePotionReward {
					fmt.Println("  White Beast Statue adds a potion reward.")
				}
				hasPotionReward = !g.claimPotionReward(potionReward)
			}
			for _, relic := range relicRewards {
				fmt.Printf("  You obtain %v.\n", relic)
				g.obtainRelic(relic)
			}
			relicRewards = nil
			continue
		}
		if choice == skipCardsOption && skipCardsOption != 0 {
			for range len(cardRewards) {
				fmt.Println("  Skipped card reward.")
			}
			cardRewards = nil
			continue
		}
		if choice == goldOption {
			g.GainGold(gold)
			gold = 0
			continue
		}
		if choice == refundOption {
			g.GainGold(looterRefund)
			looterRefund = 0
			continue
		}
		if choice == potionOption {
			if forcePotionReward {
				fmt.Println("  White Beast Statue adds a potion reward.")
			}
			hasPotionReward = !g.claimPotionReward(potionReward)
			continue
		}
		if relicIdx, ok := relicOptions[choice]; ok {
			relic := relicRewards[relicIdx]
			fmt.Printf("  You obtain %v.\n", relic)
			relicRewards = append(relicRewards[:relicIdx], relicRewards[relicIdx+1:]...)
			g.obtainRelic(relic)
			continue
		}
		if cardIdx, ok := cardOptions[choice]; ok {
			claimCardReward(cardRewards[cardIdx])
			cardRewards = append(cardRewards[:cardIdx], cardRewards[cardIdx+1:]...)
		}
	}
}
