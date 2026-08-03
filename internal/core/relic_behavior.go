package core

import "fmt"

// RelicContext is the surface a relic behavior may act on during a run.
// *Game satisfies it. It extends PowerContext (the shared combat operations
// already used by powers) with direct player access for buffs and block.
type RelicContext interface {
	PowerContext
	Player() *Role
	// ApplyBuffToAllEnemies applies a buff/debuff to every living enemy.
	ApplyBuffToAllEnemies(buff BuffType, amount int)
	// LastCombatWasElite reports whether the previous combat was an elite.
	LastCombatWasElite() bool
	// InBossCombat reports whether the fight under way is an act boss. The
	// Pantograph pays out for those alone.
	InBossCombat() bool
	// AddRandomPowerCardToHand puts a random Power card into hand, free for the
	// turn — Enchiridion's gift at the start of each combat.
	AddRandomPowerCardToHand()
	// OfferCardToShuffleIntoDraw shows count random cards under prompt and
	// shuffles the chosen one into the draw pile, or none. Nilry's Codex offers
	// this at the end of every turn.
	OfferCardToShuffleIntoDraw(prompt string, count int)
	// Heal comes from PowerContext, which relics share with the powers:
	// Bird-Faced Urn's 2 HP per Power is routed the same way as the player's
	// Regeneration.
	// MakeRandomCardInHandFree prices one random card in hand at 0 for the rest
	// of the turn, and reports the card it picked (nil for an empty hand).
	// Mummified Hand's answer to a Power being played.
	MakeRandomCardInHandFree() *Card
	// AddRandomClassCardToHand puts one random card of the player's own colour
	// into hand at its printed cost, and reports it. Dead Branch's growth.
	AddRandomClassCardToHand() *Card
}

// RelicBehavior is the reactive logic behind a relic. The plain Relic struct
// stays the data (name, desc, pools, display); behavior lives here so adding a
// relic is one struct plus one RegisterRelicBehavior call, touching no game
// loop code. Every hook has a no-op default via BaseRelicBehavior, so a
// concrete relic overrides only the moments it reacts to.
type RelicBehavior interface {
	OnCombatStart(ctx RelicContext)
	OnPlayerTurnStart(ctx RelicContext)
	OnPlayerTurnEnd(ctx RelicContext)
	// OnCardPlayed fires as the play is committed, before the card resolves. It
	// is for the relics that shape the swing about to be thrown — the Pen Nib
	// doubling its tenth Attack — and nothing else belongs here: a relic that
	// pays the player for the play must not pay them in time to change it.
	OnCardPlayed(ctx RelicContext, cardType CardType)
	// OnCardResolved fires once the card has finished. This is where a play is
	// paid for: Shuriken's Strength, Kunai's Dexterity, the Ornamental Fan's
	// Block, Nunchaku's energy. The swing that earned them is already thrown, so
	// the third Attack does not swing with the Strength it just won, and Body
	// Slam is not thrown for the Fan's Block.
	//
	// Like OnCardPlayed it fires once per *play*, so a card a Double Tap or a
	// Duplication Potion throws twice pays out twice — the relics that count
	// Attacks count both of them.
	OnCardResolved(ctx RelicContext, cardType CardType)
	// OnDrawPileShuffled fires each time the discard pile is shuffled back into
	// the draw pile — The Abacus and the Sundial both count those.
	OnDrawPileShuffled(ctx RelicContext)
	// OnCardExhausted fires whenever the player exhausts a card, alongside the
	// powers that answer the same moment (Dark Embrace, Feel No Pain).
	OnCardExhausted(ctx RelicContext)
	// OnPlayerLoseHP fires once for each HP loss the player takes, whatever cost
	// it: an attack, a card's own price, reflected damage. A multi-hit attack
	// fires it once for the whole attack, with the total.
	OnPlayerLoseHP(ctx RelicContext, amount int)
	// OnEnemyKilled fires once for each enemy slain (not for escapes).
	OnEnemyKilled(ctx RelicContext)
	// OnCombatEnd fires once as combat is won, during reward granting.
	OnCombatEnd(ctx RelicContext)
}

// BaseRelicBehavior supplies no-op defaults. Embed it in every concrete
// behavior and override only the hooks that matter.
type BaseRelicBehavior struct{}

func (BaseRelicBehavior) OnCombatStart(RelicContext)            {}
func (BaseRelicBehavior) OnPlayerTurnStart(RelicContext)        {}
func (BaseRelicBehavior) OnPlayerTurnEnd(RelicContext)          {}
func (BaseRelicBehavior) OnCardPlayed(RelicContext, CardType)   {}
func (BaseRelicBehavior) OnCardResolved(RelicContext, CardType) {}
func (BaseRelicBehavior) OnDrawPileShuffled(RelicContext)       {}
func (BaseRelicBehavior) OnCardExhausted(RelicContext)          {}
func (BaseRelicBehavior) OnPlayerLoseHP(RelicContext, int)      {}
func (BaseRelicBehavior) OnEnemyKilled(RelicContext)            {}
func (BaseRelicBehavior) OnCombatEnd(RelicContext)              {}

// relicBehaviorCtors maps a relic name to a constructor for its behavior.
// Behaviors self-register from init(); see RegisterRelicBehavior.
var relicBehaviorCtors = map[string]func() RelicBehavior{}

// RegisterRelicBehavior wires a relic name to its behavior constructor. Call
// it from an init(). Panics on a duplicate name to catch copy-paste mistakes
// at startup rather than silently shadowing a relic.
func RegisterRelicBehavior(name string, ctor func() RelicBehavior) {
	if _, dup := relicBehaviorCtors[name]; dup {
		panic("duplicate relic behavior registered: " + name)
	}
	relicBehaviorCtors[name] = ctor
}

// Scope of the relic behavior system
//
// This bus owns the combat lifecycle, where relics react to events and where
// new-class relics will attach: OnCombatStart, OnPlayerTurnStart/End,
// OnCardPlayed, OnCardResolved, OnDrawPileShuffled, OnCardExhausted, OnPlayerLoseHP,
// OnEnemyKilled, OnCombatEnd. Adding such a relic is one behavior struct plus one
// RegisterRelicBehavior call.
//
// A relic that answers a moment the powers already answer belongs here rather
// than inline beside them: Dead Branch and Charon's Ashes ride the same exhaust
// as Dark Embrace and Feel No Pain, and the Sundial the same shuffle as The
// Abacus. If a moment has no hook yet, add the hook.
//
// Some relics deliberately stay as inline HasRelic checks in the game loop
// because a fire-and-forget hook is the wrong shape for them:
//
//   - Passive queries read at a decision point, not reactions to an event:
//     Frozen Eye (pile view), Question Card / Prismatic Shard / Prayer Wheel /
//     Golden Idol / White Beast Statue (reward shaping), Medical Kit /
//     Strange Spoon / Chemical X / Hand Drill (card handling), shop pricing
//     (Membership Card, Smiling Mask, The Courier), room shaping (Tiny Chest,
//     Juzu Bracelet), enemy-HP scaling (Preserved Insect, Neow's Lament),
//     potion heal (Toy Ornithopter). A relic that bends a rule of the combat
//     math belongs here too, asked via Combatant.HasRelic where the rule is
//     applied — Odd Mushroom on the Vulnerable multiplier, and Ginger and
//     Turnip refusing Weak and Frail in ApplyBuff when they land. Modelling one
//     as a Power, or as a field a hook has to set at combat start, duplicates
//     state that the relic list already holds.
//   - Order-coupled effects: Burning Blood + Meat on the Bone (Meat's <=50%
//     test is snapshotted before Burning Blood heals); Mercury Hourglass /
//     Warped Tongs need hand access and turn control-flow.
//   - Scattered map/rest/shop economy relics that each fire at a distinct
//     one-off moment (Bloody Idol on gold gain, Regal Pillow / Dream Catcher on
//     rest, Meal Ticket on shop entry, Maw Bank on floor entry, Ssserpent Head
//     on ? rooms, Girya / Peace Pipe / Shovel on the Rest Site menu they each
//     add an option to). These live inline next to the flow they modify; promote
//     one to a hook only when a second relic wants the same moment.
//
//     Five of them now want the deck-add moment (Omamori, the three eggs,
//     Darkstone Periapt, Ceramic Fish), but that moment is out of combat and
//     Omamori's veto is not a broadcast, so they are collected in the driver
//     beside AddCardToDeck — see game/relics.go — not promoted to this bus.

// newRelicBehavior builds the behavior for a relic name, or nil if the relic
// has no reactive behavior (pure-data relics, or the inline relics described
// above).
func newRelicBehavior(name string) RelicBehavior {
	if ctor := relicBehaviorCtors[name]; ctor != nil {
		return ctor()
	}
	return nil
}

// --- Counter relics ------------------------------------------------------
//
// These fire an effect on every Nth qualifying event. Three reset cadences:
// per-turn relics reset each turn (OnPlayerTurnStart); combat-scoped relics
// reset at combat start (OnCombatStart); and run-scoped relics never reset, so
// their progress carries from one fight into the next. Happy Flower is the only
// run-scoped one so far — it is also the only counter that has to be saved.

// CounterRelic is an optional interface for behaviors that accumulate toward a
// threshold. The UI reads it to display progress, e.g. "Shuriken 0/3".
type CounterRelic interface {
	Counter() (cur, threshold int)
}

// PersistentCounterRelic is a CounterRelic whose progress spans combats and so
// must survive a save. Combat-scoped counters deliberately do not implement it:
// a save is only ever written between rooms, where their value is already about
// to be reset and carries no meaning.
type PersistentCounterRelic interface {
	CounterRelic
	SetCounter(cur int)
}

// --- Charge relics -------------------------------------------------------
//
// A charge relic carries a fixed number of uses the run spends outside combat:
// Omamori's two negated Curses, Matryoshka's two doubled chests, Wing Boots'
// three ignored paths. There is no combat moment to hang them on — the driver
// spends a charge at the deck-add, the chest and the map choice that consume
// one — but the count still has to survive a save, so each is a
// PersistentCounterRelic like Happy Flower's turn count and rides along in the
// same map. The counter is uses *left*, so the relic view reads "Omamori 2/2"
// while both charges are still in hand.
type chargeRelicBehavior struct {
	BaseRelicBehavior
	left int
	max  int
}

// newChargeRelic is the constructor every charge relic registers with: the
// charges start full, and a save restores whatever is left of them.
func newChargeRelic(charges int) func() RelicBehavior {
	return func() RelicBehavior { return &chargeRelicBehavior{left: charges, max: charges} }
}

func (b *chargeRelicBehavior) Counter() (int, int) { return b.left, b.max }
func (b *chargeRelicBehavior) SetCounter(cur int)  { b.left = cur }

// giryaMaxLifts is how many times the weight can be lifted in one run.
const giryaMaxLifts = 3

// giryaBehavior is the campfire's weight: each lift taken at a Rest Site is
// worth 1 Strength at the start of every combat that follows, up to three.
//
// The counter counts lifts *taken* rather than lifts left — it is the Strength
// the relic is now worth, which is what the relic view shows ("Girya 2/3") and
// what each combat reads.
type giryaBehavior struct {
	BaseRelicBehavior
	lifts int
}

func (b *giryaBehavior) Counter() (int, int) { return b.lifts, giryaMaxLifts }
func (b *giryaBehavior) SetCounter(cur int)  { b.lifts = cur }
func (b *giryaBehavior) OnCombatStart(ctx RelicContext) {
	if b.lifts <= 0 {
		return
	}
	fmt.Printf("  Girya's training holds: %d Strength.\n", b.lifts)
	ctx.Player().CombatStartStrength += b.lifts
}

// happyFlowerBehavior grants 1 Energy on every 3rd turn start (cumulative).
//
// The counter deliberately does NOT reset between combats: it counts turns for
// the whole run, so a fight won in 2 turns leaves the flower one turn from
// firing and the next fight opens with the extra Energy on turn 1. Adding an
// OnCombatStart reset here would silently make the relic weaker than it is in
// the real game.
type happyFlowerBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *happyFlowerBehavior) Counter() (int, int) { return b.count, 3 }
func (b *happyFlowerBehavior) SetCounter(cur int)  { b.count = cur }
func (b *happyFlowerBehavior) OnPlayerTurnStart(ctx RelicContext) {
	b.count++
	if b.count >= 3 {
		b.count = 0
		p := ctx.Player()
		p.Energy++
		fmt.Printf("  Happy Flower grants 1 Energy. (%d/%d)\n", p.Energy, p.MaxEnergy)
	}
}

// incenseBurnerBehavior grants 1 Intangible on every 6th turn start.
//
// Run-scoped like Happy Flower: the count carries from one fight into the next,
// so six turns spread across two combats still pay out. It is therefore a
// PersistentCounterRelic and rides along in the save.
type incenseBurnerBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *incenseBurnerBehavior) Counter() (int, int) { return b.count, 6 }
func (b *incenseBurnerBehavior) SetCounter(cur int)  { b.count = cur }
func (b *incenseBurnerBehavior) OnPlayerTurnStart(ctx RelicContext) {
	b.count++
	if b.count >= 6 {
		b.count = 0
		ctx.Player().GainIntangible(1)
		fmt.Println("  Incense Burner grants 1 Intangible.")
	}
}

// mutagenicStrengthBehavior (Augmenter) opens every combat with 3 Strength and
// takes it back at the end of the first turn — a burst for the opening round,
// not a permanent buff.
type mutagenicStrengthBehavior struct {
	BaseRelicBehavior
	spent bool
}

func (b *mutagenicStrengthBehavior) OnCombatStart(ctx RelicContext) {
	b.spent = false
	ctx.Player().CombatStartStrength += 3
}

func (b *mutagenicStrengthBehavior) OnPlayerTurnEnd(ctx RelicContext) {
	if b.spent {
		return
	}
	b.spent = true
	p := ctx.Player()
	// The relic lends its Strength on the same terms Flex does, so the loss is a
	// debuff like any other: an Artifact charge answers it and the 3 Strength
	// stays for the rest of the fight.
	if p.ApplyBuff(&p.Combatant, BuffStrength, -3) {
		fmt.Println("  Mutagenic Strength wears off. (-3 Strength)")
	}
}

// enchiridionBehavior (Cursed Tome) opens every combat by conjuring a Power
// card into hand, free for that first turn.
type enchiridionBehavior struct{ BaseRelicBehavior }

func (enchiridionBehavior) OnCombatStart(ctx RelicContext) {
	fmt.Println("  Enchiridion falls open at a page of power.")
	ctx.AddRandomPowerCardToHand()
}

// nilrysCodexBehavior (Cursed Tome) offers three cards at the end of each turn,
// one of which may be shuffled into the draw pile. Taking none is always
// allowed — the relic reads "you may".
type nilrysCodexBehavior struct{ BaseRelicBehavior }

func (nilrysCodexBehavior) OnPlayerTurnEnd(ctx RelicContext) {
	ctx.OfferCardToShuffleIntoDraw("  Nilry's Codex offers three cards:", 3)
}

// necronomiconBehavior (Cursed Tome) arms the replay at the start of every
// turn. Spending it is order-coupled with card resolution — the card has to be
// played once before it can be played again — so playCard consumes the flag
// inline, next to the Double Tap replay it shares the machinery with.
type necronomiconBehavior struct{ BaseRelicBehavior }

func (necronomiconBehavior) OnCombatStart(ctx RelicContext) {
	ctx.Player().NecronomiconReady = true
}

func (necronomiconBehavior) OnPlayerTurnStart(ctx RelicContext) {
	ctx.Player().NecronomiconReady = true
}

// nunchakuBehavior grants 1 Energy on every 10th Attack played (cumulative).
type nunchakuBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *nunchakuBehavior) Counter() (int, int)        { return b.count, 10 }
func (b *nunchakuBehavior) OnCombatStart(RelicContext) { b.count = 0 }
func (b *nunchakuBehavior) OnCardResolved(ctx RelicContext, cardType CardType) {
	if cardType != TypeAttack {
		return
	}
	b.count++
	if b.count >= 10 {
		b.count = 0
		fmt.Println("  Nunchaku grants 1 Energy.")
		ctx.GainEnergy(1)
	}
}

// theAbacusBehavior grants 6 Block on every shuffle.
type theAbacusBehavior struct{ BaseRelicBehavior }

func (theAbacusBehavior) OnDrawPileShuffled(ctx RelicContext) {
	// Raw, like the Ornamental Fan's: a relic's Block is not a card's, so no
	// Dexterity is paid on it.
	fmt.Println("  The Abacus grants 6 Block.")
	ctx.Player().GainRawBlock(6)
}

// sundialBehavior grants 2 Energy on every 3rd shuffle.
//
// The counter spans the run rather than resetting each combat, for the reason
// Happy Flower's does: three shuffles inside one fight is rare, and a counter
// wiped at every combat start would leave the relic all but dead.
type sundialBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *sundialBehavior) Counter() (int, int) { return b.count, 3 }
func (b *sundialBehavior) SetCounter(cur int)  { b.count = cur }
func (b *sundialBehavior) OnDrawPileShuffled(ctx RelicContext) {
	b.count++
	if b.count >= 3 {
		b.count = 0
		fmt.Println("  Sundial grants 2 Energy.")
		ctx.GainEnergy(2)
	}
}

// penNibAttacks is how many Attacks the nib drinks before the tenth is doubled.
const penNibAttacks = 10

// penNibBehavior doubles every 10th Attack. The count carries across combats,
// like Happy Flower's turns: it is a tally of Attacks played in the run, and
// wiping it at each combat start would mean a fight that ends at nine Attacks
// throws the progress away.
//
// The doubling is set on the player as the Attack is played — OnCardPlayed fires
// before the card's effect resolves — and the driver clears it once the card is
// done, so it lands on that Attack and no other.
type penNibBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *penNibBehavior) Counter() (int, int) { return b.count, penNibAttacks }
func (b *penNibBehavior) SetCounter(cur int)  { b.count = cur }
func (b *penNibBehavior) OnCardPlayed(ctx RelicContext, cardType CardType) {
	if cardType != TypeAttack {
		return
	}
	b.count++
	if b.count >= penNibAttacks {
		b.count = 0
		fmt.Println("  Pen Nib doubles this Attack.")
		ctx.Player().CardDamageDoubled = true
	}
}

// selfFormingClayBlock is the Block the clay promises for the turn after a hit.
const selfFormingClayBlock = 3

// runicCubeBehavior draws a card on every HP loss.
type runicCubeBehavior struct{ BaseRelicBehavior }

func (runicCubeBehavior) OnPlayerLoseHP(ctx RelicContext, _ int) {
	fmt.Println("  Runic Cube draws a card.")
	ctx.DrawCards(1)
}

// selfFormingClayBehavior promises Block for the turn after a hit, not the turn
// of it.
type selfFormingClayBehavior struct{ BaseRelicBehavior }

func (selfFormingClayBehavior) OnPlayerLoseHP(ctx RelicContext, _ int) {
	ctx.Player().NextTurnBlock += selfFormingClayBlock
	fmt.Printf("  Self-Forming Clay promises %d Block next turn.\n", selfFormingClayBlock)
}

// centennialPuzzleBehavior draws 3 on the first HP loss of each combat and no
// more. The "already fired" mark is the behavior's own state, held for the
// combat and reset at the start of the next one, the way the counter relics hold
// theirs.
type centennialPuzzleBehavior struct {
	BaseRelicBehavior
	fired bool
}

func (b *centennialPuzzleBehavior) OnCombatStart(RelicContext) { b.fired = false }
func (b *centennialPuzzleBehavior) OnPlayerLoseHP(ctx RelicContext, _ int) {
	if b.fired {
		return
	}
	b.fired = true
	fmt.Println("  Centennial Puzzle draws 3 cards.")
	ctx.DrawCards(3)
}

// charonsAshesDamage is what the ashes burn every enemy for on each exhaust.
const charonsAshesDamage = 3

// charonsAshesBehavior burns every enemy whenever a card is exhausted.
type charonsAshesBehavior struct{ BaseRelicBehavior }

func (charonsAshesBehavior) OnCardExhausted(ctx RelicContext) {
	fmt.Printf("  Charon's Ashes burn ALL enemies for %d.\n", charonsAshesDamage)
	ctx.DealRawDamageToAllEnemies(charonsAshesDamage)
}

// deadBranchBehavior grows a replacement card for every card exhausted.
type deadBranchBehavior struct{ BaseRelicBehavior }

func (deadBranchBehavior) OnCardExhausted(ctx RelicContext) {
	ctx.AddRandomClassCardToHand()
}

// akabekoBehavior arms the combat's first Attack with 8 extra damage.
type akabekoBehavior struct{ BaseRelicBehavior }

func (akabekoBehavior) OnCombatStart(ctx RelicContext) { ctx.Player().AkabekoReady = true }

// kunaiBehavior grants 1 Dexterity on every 3rd Attack played in a turn.
type kunaiBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *kunaiBehavior) Counter() (int, int)            { return b.count, 3 }
func (b *kunaiBehavior) OnCombatStart(RelicContext)     { b.count = 0 }
func (b *kunaiBehavior) OnPlayerTurnStart(RelicContext) { b.count = 0 }
func (b *kunaiBehavior) OnCardResolved(ctx RelicContext, cardType CardType) {
	if cardType != TypeAttack {
		return
	}
	b.count++
	if b.count >= 3 {
		b.count = 0
		p := ctx.Player()
		p.ApplyBuff(&p.Combatant, BuffDexterity, 1)
		fmt.Println("  Kunai grants 1 Dexterity.")
	}
}

// shurikenBehavior grants 1 Strength on every 3rd Attack played in a turn.
type shurikenBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *shurikenBehavior) Counter() (int, int)            { return b.count, 3 }
func (b *shurikenBehavior) OnCombatStart(RelicContext)     { b.count = 0 }
func (b *shurikenBehavior) OnPlayerTurnStart(RelicContext) { b.count = 0 }
func (b *shurikenBehavior) OnCardResolved(ctx RelicContext, cardType CardType) {
	if cardType != TypeAttack {
		return
	}
	b.count++
	if b.count >= 3 {
		b.count = 0
		p := ctx.Player()
		p.ApplyBuff(&p.Combatant, BuffStrength, 1)
		fmt.Println("  Shuriken grants 1 Strength.")
	}
}

// ornamentalFanBehavior grants 4 Block on every 3rd Attack played in a turn.
type ornamentalFanBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *ornamentalFanBehavior) Counter() (int, int)            { return b.count, 3 }
func (b *ornamentalFanBehavior) OnCombatStart(RelicContext)     { b.count = 0 }
func (b *ornamentalFanBehavior) OnPlayerTurnStart(RelicContext) { b.count = 0 }
func (b *ornamentalFanBehavior) OnCardResolved(ctx RelicContext, cardType CardType) {
	if cardType != TypeAttack {
		return
	}
	b.count++
	if b.count >= 3 {
		b.count = 0
		fmt.Println("  Ornamental Fan grants 4 Block.")
		ctx.Player().GainRawBlock(4)
	}
}

// letterOpenerBehavior deals 5 damage to all enemies on every 3rd Skill in a turn.
type letterOpenerBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *letterOpenerBehavior) Counter() (int, int)            { return b.count, 3 }
func (b *letterOpenerBehavior) OnCombatStart(RelicContext)     { b.count = 0 }
func (b *letterOpenerBehavior) OnPlayerTurnStart(RelicContext) { b.count = 0 }
func (b *letterOpenerBehavior) OnCardResolved(ctx RelicContext, cardType CardType) {
	if cardType != TypeSkill {
		return
	}
	b.count++
	if b.count >= 3 {
		b.count = 0
		fmt.Println("  Letter Opener deals 5 damage to all enemies.")
		ctx.DealRawDamageToAllEnemies(5)
	}
}

// inkBottleBehavior draws 1 card on every 10th card played (cumulative, any type).
type inkBottleBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *inkBottleBehavior) Counter() (int, int)        { return b.count, 10 }
func (b *inkBottleBehavior) OnCombatStart(RelicContext) { b.count = 0 }
func (b *inkBottleBehavior) OnCardResolved(ctx RelicContext, _ CardType) {
	b.count++
	if b.count >= 10 {
		b.count = 0
		fmt.Println("  Ink Bottle draws 1 card.")
		ctx.DrawCards(1)
	}
}

// --- Combat-start relics -------------------------------------------------
//
// These fire once as combat begins. Most feed the CombatStart* accumulators
// on the player, which the combat driver consumes right after; a few apply a
// buff directly to the player or to the enemies.

// clockworkSouvenirBehavior starts combat with 1 Artifact.
type clockworkSouvenirBehavior struct{ BaseRelicBehavior }

func (clockworkSouvenirBehavior) OnCombatStart(ctx RelicContext) {
	ctx.Player().ApplyBuff(&ctx.Player().Combatant, BuffArtifact, 1)
}

// birdFacedUrnBehavior heals 2 HP on every Power played.
type birdFacedUrnBehavior struct{ BaseRelicBehavior }

func (birdFacedUrnBehavior) OnCardResolved(ctx RelicContext, cardType CardType) {
	if cardType != TypePower {
		return
	}
	fmt.Println("  Bird-Faced Urn heals 2 HP.")
	ctx.Heal(2)
}

// mummifiedHandBehavior discounts a random card in hand to 0 for the turn on
// every Power played.
type mummifiedHandBehavior struct{ BaseRelicBehavior }

func (mummifiedHandBehavior) OnCardResolved(ctx RelicContext, cardType CardType) {
	if cardType != TypePower {
		return
	}
	if card := ctx.MakeRandomCardInHandFree(); card != nil {
		fmt.Printf("  Mummified Hand makes %s free this turn.\n", card.Name)
	}
}

// bagOfPreparationBehavior deals 2 extra cards on the opening turn.
type bagOfPreparationBehavior struct{ BaseRelicBehavior }

func (bagOfPreparationBehavior) OnCombatStart(ctx RelicContext) { ctx.Player().ExtraDrawNextTurn += 2 }

// pantographBehavior heals 25 HP at the start of a boss fight, and only a boss
// fight.
type pantographBehavior struct{ BaseRelicBehavior }

func (pantographBehavior) OnCombatStart(ctx RelicContext) {
	if !ctx.InBossCombat() {
		return
	}
	fmt.Println("  Pantograph heals 25 HP for the boss fight.")
	ctx.Heal(25)
}

// duVuDollBehavior turns the curses in the deck into opening Strength.
type duVuDollBehavior struct{ BaseRelicBehavior }

func (duVuDollBehavior) OnCombatStart(ctx RelicContext) {
	p := ctx.Player()
	curses := 0
	for _, c := range p.Deck {
		if c != nil && c.Type == TypeCurse {
			curses++
		}
	}
	if curses == 0 {
		return
	}
	fmt.Printf("  Du-Vu Doll draws %d Strength from the curses in your deck.\n", curses)
	p.CombatStartStrength += curses
}

// threadAndNeedleBehavior starts combat with 4 Plated Armor.
type threadAndNeedleBehavior struct{ BaseRelicBehavior }

func (threadAndNeedleBehavior) OnCombatStart(ctx RelicContext) {
	p := ctx.Player()
	p.AddPower(PowerPlatedArmor, 4)
	fmt.Println("  Thread and Needle plates you with 4 Armor.")
}

// stoneCalendarDamage and stoneCalendarTurn are the blow the calendar counts
// down to, and the turn it lands on.
const (
	stoneCalendarTurn   = 7
	stoneCalendarDamage = 52
)

// stoneCalendarBehavior is a countdown to one enormous hit at the end of turn 7.
type stoneCalendarBehavior struct{ BaseRelicBehavior }

// Counter shows the wait on the relic screen, which is the whole tension of it.
func (stoneCalendarBehavior) Counter() (int, int) { return 0, stoneCalendarTurn }

func (stoneCalendarBehavior) OnPlayerTurnEnd(ctx RelicContext) {
	if ctx.Player().CombatTurnCount != stoneCalendarTurn {
		return
	}
	fmt.Printf("  The Stone Calendar comes due: %d damage to ALL enemies.\n", stoneCalendarDamage)
	ctx.DealRawDamageToAllEnemies(stoneCalendarDamage)
}

// pocketwatchDraw is the extra hand a quiet turn buys, and pocketwatchMaxCards
// the most cards that still counts as quiet.
const (
	pocketwatchMaxCards = 3
	pocketwatchDraw     = 3
)

// pocketwatchBehavior rewards a turn spent playing almost nothing with a bigger
// hand on the next one.
type pocketwatchBehavior struct{ BaseRelicBehavior }

func (pocketwatchBehavior) OnPlayerTurnEnd(ctx RelicContext) {
	p := ctx.Player()
	if p.CardsPlayedThisTurn > pocketwatchMaxCards {
		return
	}
	fmt.Printf("  Pocketwatch readies %d extra cards for next turn.\n", pocketwatchDraw)
	p.ExtraDrawNextTurn += pocketwatchDraw
}

// gremlinVisageBehavior starts combat with 1 Weak.

// gremlinVisageBehavior starts combat with 1 Weak.
type gremlinVisageBehavior struct{ BaseRelicBehavior }

func (gremlinVisageBehavior) OnCombatStart(ctx RelicContext) {
	ctx.Player().ApplyBuff(&ctx.Player().Combatant, BuffWeak, 1)
}

// slingOfCourageBehavior grants 2 Strength at the start of elite combats.
type slingOfCourageBehavior struct{ BaseRelicBehavior }

func (slingOfCourageBehavior) OnCombatStart(ctx RelicContext) {
	if ctx.LastCombatWasElite() {
		ctx.Player().ApplyBuff(&ctx.Player().Combatant, BuffStrength, 2)
	}
}

// anchorBehavior starts combat with 10 Block.
type anchorBehavior struct{ BaseRelicBehavior }

func (anchorBehavior) OnCombatStart(ctx RelicContext) { ctx.Player().CombatStartBlock += 10 }

// bagOfMarblesBehavior applies 1 Vulnerable to all enemies at combat start.
type bagOfMarblesBehavior struct{ BaseRelicBehavior }

func (bagOfMarblesBehavior) OnCombatStart(ctx RelicContext) { ctx.Player().CombatStartVulnerable += 1 }

// bloodVialBehavior heals 2 HP at combat start.
type bloodVialBehavior struct{ BaseRelicBehavior }

func (bloodVialBehavior) OnCombatStart(ctx RelicContext) { ctx.Player().CombatStartHeal += 2 }

// bronzeScalesBehavior starts combat with 3 Thorns.
type bronzeScalesBehavior struct{ BaseRelicBehavior }

func (bronzeScalesBehavior) OnCombatStart(ctx RelicContext) { ctx.Player().CombatStartThorns += 3 }

// lanternBehavior grants 1 extra Energy on the first turn.
type lanternBehavior struct{ BaseRelicBehavior }

func (lanternBehavior) OnCombatStart(ctx RelicContext) { ctx.Player().CombatStartEnergy += 1 }

// oddlySmoothStoneBehavior starts combat with 1 Dexterity.
type oddlySmoothStoneBehavior struct{ BaseRelicBehavior }

func (oddlySmoothStoneBehavior) OnCombatStart(ctx RelicContext) {
	ctx.Player().CombatStartDexterity += 1
}

// vajraBehavior starts combat with 1 Strength.
type vajraBehavior struct{ BaseRelicBehavior }

func (vajraBehavior) OnCombatStart(ctx RelicContext) { ctx.Player().CombatStartStrength += 1 }

// redMaskBehavior applies 1 Weak to all enemies at combat start.
type redMaskBehavior struct{ BaseRelicBehavior }

func (redMaskBehavior) OnCombatStart(ctx RelicContext) { ctx.ApplyBuffToAllEnemies(BuffWeak, 1) }

// fossilizedHelixBehavior grants 1 Buffer at combat start, which prevents the
// first HP loss of the fight. Combat start has already cleared the player's
// powers by the time this fires, so the charge never carries between fights.
type fossilizedHelixBehavior struct{ BaseRelicBehavior }

func (fossilizedHelixBehavior) OnCombatStart(ctx RelicContext) {
	ctx.Player().AddPower(PowerBuffer, 1)
}

// gamblingChipBehavior lets the player trade in any part of the opening hand.
// Like Toolbox it only arms a flag here: the hand does not exist yet at combat
// start, so the driver resolves it once the first hand has been dealt.
type gamblingChipBehavior struct{ BaseRelicBehavior }

func (gamblingChipBehavior) OnCombatStart(ctx RelicContext) {
	ctx.Player().GamblingChipPending = true
}

// toolboxBehavior lets the player pick a colorless card on the first turn.
type toolboxBehavior struct{ BaseRelicBehavior }

func (toolboxBehavior) OnCombatStart(ctx RelicContext) { ctx.Player().ToolboxPending = true }

// --- Turn-start relics ---------------------------------------------------

// hornCleatBehavior grants 14 Block at the start of the 2nd turn.
type hornCleatBehavior struct{ BaseRelicBehavior }

func (hornCleatBehavior) OnPlayerTurnStart(ctx RelicContext) {
	if ctx.Player().CombatTurnCount == 2 {
		fmt.Println("  Horn Cleat grants 14 Block.")
		ctx.Player().GainRawBlock(14)
	}
}

// captainsWheelBehavior grants 18 Block at the start of the 3rd turn.
type captainsWheelBehavior struct{ BaseRelicBehavior }

func (captainsWheelBehavior) OnPlayerTurnStart(ctx RelicContext) {
	if ctx.Player().CombatTurnCount == 3 {
		fmt.Println("  Captain's Wheel grants 18 Block.")
		ctx.Player().GainRawBlock(18)
	}
}

// brimstoneBehavior grants 2 Strength to the player and 1 Strength to every
// enemy at the start of each of the player's turns.
type brimstoneBehavior struct{ BaseRelicBehavior }

func (brimstoneBehavior) OnPlayerTurnStart(ctx RelicContext) {
	fmt.Println("  Brimstone grants you 2 Strength and ALL enemies 1 Strength.")
	p := ctx.Player()
	p.ApplyBuff(&p.Combatant, BuffStrength, 2)
	ctx.ApplyBuffToAllEnemies(BuffStrength, 1)
}

// --- Turn-end relics -----------------------------------------------------

// orichalcumBehavior grants 6 Block at end of turn if ending with no Block.
type orichalcumBehavior struct{ BaseRelicBehavior }

func (orichalcumBehavior) OnPlayerTurnEnd(ctx RelicContext) {
	if ctx.Player().Block == 0 {
		fmt.Println("  Orichalcum grants 6 Block.")
		ctx.Player().GainRawBlock(6)
	}
}

// artOfWarBehavior readies 1 extra Energy next turn if no Attack was played.
type artOfWarBehavior struct{ BaseRelicBehavior }

func (artOfWarBehavior) OnPlayerTurnEnd(ctx RelicContext) {
	if !ctx.Player().PlayedAttackThisTurn {
		ctx.Player().ArtOfWarReady = true
	}
}

// --- Enemy-killed relics -------------------------------------------------

// gremlinHornBehavior grants 1 Energy and draws 1 card whenever an enemy dies.
type gremlinHornBehavior struct{ BaseRelicBehavior }

func (gremlinHornBehavior) OnEnemyKilled(ctx RelicContext) {
	fmt.Println("  Gremlin Horn grants 1 Energy and draws 1 card.")
	ctx.GainEnergy(1)
	ctx.DrawCards(1)
}

// --- Combat-end relics ---------------------------------------------------

// faceOfClericBehavior raises Max HP by 1 each time combat is won.
type faceOfClericBehavior struct{ BaseRelicBehavior }

func (faceOfClericBehavior) OnCombatEnd(ctx RelicContext) {
	p := ctx.Player()
	p.MAX_HP++
	fmt.Printf("  Face Of Cleric raises your Max HP to %d.\n", p.MAX_HP)
	// The point of Max HP is the HP that comes with it. Routed through the driver
	// like Feed's, so a Magic Flower is worth 2 here and Mark of the Bloom stops
	// it at the Max HP.
	ctx.Heal(1)
}

func init() {
	RegisterRelicBehavior("Gremlin Horn", func() RelicBehavior { return gremlinHornBehavior{} })
	RegisterRelicBehavior("Face Of Cleric", func() RelicBehavior { return faceOfClericBehavior{} })

	RegisterRelicBehavior("Clockwork Souvenir", func() RelicBehavior { return clockworkSouvenirBehavior{} })
	RegisterRelicBehavior("Gremlin Visage", func() RelicBehavior { return gremlinVisageBehavior{} })
	RegisterRelicBehavior("Bag of Preparation", func() RelicBehavior { return bagOfPreparationBehavior{} })
	RegisterRelicBehavior("Du-Vu Doll", func() RelicBehavior { return duVuDollBehavior{} })
	RegisterRelicBehavior("Pantograph", func() RelicBehavior { return pantographBehavior{} })
	RegisterRelicBehavior("Pocketwatch", func() RelicBehavior { return pocketwatchBehavior{} })
	RegisterRelicBehavior("Stone Calendar", func() RelicBehavior { return stoneCalendarBehavior{} })
	RegisterRelicBehavior("Thread and Needle", func() RelicBehavior { return threadAndNeedleBehavior{} })
	RegisterRelicBehavior("Bird-Faced Urn", func() RelicBehavior { return birdFacedUrnBehavior{} })
	RegisterRelicBehavior("Mummified Hand", func() RelicBehavior { return mummifiedHandBehavior{} })
	RegisterRelicBehavior("The Abacus", func() RelicBehavior { return theAbacusBehavior{} })
	RegisterRelicBehavior("Sling of Courage", func() RelicBehavior { return slingOfCourageBehavior{} })
	RegisterRelicBehavior("Anchor", func() RelicBehavior { return anchorBehavior{} })
	RegisterRelicBehavior("Bag of Marbles", func() RelicBehavior { return bagOfMarblesBehavior{} })
	RegisterRelicBehavior("Blood Vial", func() RelicBehavior { return bloodVialBehavior{} })
	RegisterRelicBehavior("Bronze Scales", func() RelicBehavior { return bronzeScalesBehavior{} })
	RegisterRelicBehavior("Lantern", func() RelicBehavior { return lanternBehavior{} })
	RegisterRelicBehavior("Oddly Smooth Stone", func() RelicBehavior { return oddlySmoothStoneBehavior{} })
	RegisterRelicBehavior("Vajra", func() RelicBehavior { return vajraBehavior{} })
	RegisterRelicBehavior("Red Mask", func() RelicBehavior { return redMaskBehavior{} })
	RegisterRelicBehavior("Fossilized Helix", func() RelicBehavior { return fossilizedHelixBehavior{} })
	RegisterRelicBehavior("Toolbox", func() RelicBehavior { return toolboxBehavior{} })
	RegisterRelicBehavior("Gambling Chip", func() RelicBehavior { return gamblingChipBehavior{} })
	RegisterRelicBehavior("Horn Cleat", func() RelicBehavior { return hornCleatBehavior{} })
	RegisterRelicBehavior("Captain's Wheel", func() RelicBehavior { return captainsWheelBehavior{} })
	RegisterRelicBehavior("Brimstone", func() RelicBehavior { return brimstoneBehavior{} })
	RegisterRelicBehavior("Orichalcum", func() RelicBehavior { return orichalcumBehavior{} })
	RegisterRelicBehavior("Art of War", func() RelicBehavior { return artOfWarBehavior{} })

	RegisterRelicBehavior("Omamori", newChargeRelic(2))
	RegisterRelicBehavior("Matryoshka", newChargeRelic(2))
	RegisterRelicBehavior("Wing Boots", newChargeRelic(3))
	RegisterRelicBehavior("Girya", func() RelicBehavior { return &giryaBehavior{} })

	RegisterRelicBehavior("Happy Flower", func() RelicBehavior { return &happyFlowerBehavior{} })
	RegisterRelicBehavior("Sundial", func() RelicBehavior { return &sundialBehavior{} })
	RegisterRelicBehavior("Pen Nib", func() RelicBehavior { return &penNibBehavior{} })
	RegisterRelicBehavior("Akabeko", func() RelicBehavior { return akabekoBehavior{} })
	RegisterRelicBehavior("Charon's Ashes", func() RelicBehavior { return charonsAshesBehavior{} })
	RegisterRelicBehavior("Dead Branch", func() RelicBehavior { return deadBranchBehavior{} })
	RegisterRelicBehavior("Runic Cube", func() RelicBehavior { return runicCubeBehavior{} })
	RegisterRelicBehavior("Self-Forming Clay", func() RelicBehavior { return selfFormingClayBehavior{} })
	RegisterRelicBehavior("Centennial Puzzle", func() RelicBehavior { return &centennialPuzzleBehavior{} })
	RegisterRelicBehavior("Incense Burner", func() RelicBehavior { return &incenseBurnerBehavior{} })
	RegisterRelicBehavior("Mutagenic Strength", func() RelicBehavior { return &mutagenicStrengthBehavior{} })
	RegisterRelicBehavior("Enchiridion", func() RelicBehavior { return &enchiridionBehavior{} })
	RegisterRelicBehavior("Nilry's Codex", func() RelicBehavior { return &nilrysCodexBehavior{} })
	RegisterRelicBehavior("Necronomicon", func() RelicBehavior { return &necronomiconBehavior{} })
	RegisterRelicBehavior("Nunchaku", func() RelicBehavior { return &nunchakuBehavior{} })
	RegisterRelicBehavior("Kunai", func() RelicBehavior { return &kunaiBehavior{} })
	RegisterRelicBehavior("Shuriken", func() RelicBehavior { return &shurikenBehavior{} })
	RegisterRelicBehavior("Ornamental Fan", func() RelicBehavior { return &ornamentalFanBehavior{} })
	RegisterRelicBehavior("Letter Opener", func() RelicBehavior { return &letterOpenerBehavior{} })
	RegisterRelicBehavior("Ink Bottle", func() RelicBehavior { return &inkBottleBehavior{} })
}
