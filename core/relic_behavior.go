package core

import "fmt"

// RelicContext is the surface a relic behavior may act on during a run.
// *Game satisfies it. It extends PowerContext (the shared combat operations
// already used by powers) with direct player access for buffs and block.
type RelicContext interface {
	PowerContext
	Player() *Role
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
	OnCardPlayed(ctx RelicContext, cardType CardType)
}

// BaseRelicBehavior supplies no-op defaults. Embed it in every concrete
// behavior and override only the hooks that matter.
type BaseRelicBehavior struct{}

func (BaseRelicBehavior) OnCombatStart(RelicContext)          {}
func (BaseRelicBehavior) OnPlayerTurnStart(RelicContext)      {}
func (BaseRelicBehavior) OnPlayerTurnEnd(RelicContext)        {}
func (BaseRelicBehavior) OnCardPlayed(RelicContext, CardType) {}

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

// newRelicBehavior builds the behavior for a relic name, or nil if the relic
// has no reactive behavior (pure-data relics, or passive-query relics whose
// effect is read at a decision point rather than fired on an event).
func newRelicBehavior(name string) RelicBehavior {
	if ctor := relicBehaviorCtors[name]; ctor != nil {
		return ctor()
	}
	return nil
}

// --- Counter relics ------------------------------------------------------
//
// These fire an effect on every Nth qualifying event. Two reset cadences:
// cumulative relics reset only at combat start (OnCombatStart); per-turn
// relics also reset each turn (OnPlayerTurnStart).

// happyFlowerBehavior grants 1 Energy on every 3rd turn start (cumulative).
type happyFlowerBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *happyFlowerBehavior) OnCombatStart(RelicContext) { b.count = 0 }
func (b *happyFlowerBehavior) OnPlayerTurnStart(ctx RelicContext) {
	b.count++
	if b.count >= 3 {
		b.count = 0
		p := ctx.Player()
		p.Energy++
		fmt.Printf("  Happy Flower grants 1 Energy. (%d/%d)\n", p.Energy, p.MaxEnergy)
	}
}

// nunchakuBehavior grants 1 Energy on every 10th Attack played (cumulative).
type nunchakuBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *nunchakuBehavior) OnCombatStart(RelicContext) { b.count = 0 }
func (b *nunchakuBehavior) OnCardPlayed(ctx RelicContext, cardType CardType) {
	if cardType != TypeAttack {
		return
	}
	b.count++
	if b.count >= 10 {
		b.count = 0
		ctx.GainEnergy(1)
		fmt.Println("  Nunchaku grants 1 Energy.")
	}
}

// kunaiBehavior grants 1 Dexterity on every 3rd Attack played in a turn.
type kunaiBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *kunaiBehavior) OnCombatStart(RelicContext)     { b.count = 0 }
func (b *kunaiBehavior) OnPlayerTurnStart(RelicContext) { b.count = 0 }
func (b *kunaiBehavior) OnCardPlayed(ctx RelicContext, cardType CardType) {
	if cardType != TypeAttack {
		return
	}
	b.count++
	if b.count >= 3 {
		b.count = 0
		p := ctx.Player()
		p.ApplyBuff(p, BuffDexterity, 1)
		fmt.Println("  Kunai grants 1 Dexterity.")
	}
}

// shurikenBehavior grants 1 Strength on every 3rd Attack played in a turn.
type shurikenBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *shurikenBehavior) OnCombatStart(RelicContext)     { b.count = 0 }
func (b *shurikenBehavior) OnPlayerTurnStart(RelicContext) { b.count = 0 }
func (b *shurikenBehavior) OnCardPlayed(ctx RelicContext, cardType CardType) {
	if cardType != TypeAttack {
		return
	}
	b.count++
	if b.count >= 3 {
		b.count = 0
		p := ctx.Player()
		p.ApplyBuff(p, BuffStrength, 1)
		fmt.Println("  Shuriken grants 1 Strength.")
	}
}

// ornamentalFanBehavior grants 4 Block on every 3rd Attack played in a turn.
type ornamentalFanBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *ornamentalFanBehavior) OnCombatStart(RelicContext)     { b.count = 0 }
func (b *ornamentalFanBehavior) OnPlayerTurnStart(RelicContext) { b.count = 0 }
func (b *ornamentalFanBehavior) OnCardPlayed(ctx RelicContext, cardType CardType) {
	if cardType != TypeAttack {
		return
	}
	b.count++
	if b.count >= 3 {
		b.count = 0
		ctx.Player().GainRawBlock(4)
		fmt.Println("  Ornamental Fan grants 4 Block.")
	}
}

// letterOpenerBehavior deals 5 damage to all enemies on every 3rd Skill in a turn.
type letterOpenerBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *letterOpenerBehavior) OnCombatStart(RelicContext)     { b.count = 0 }
func (b *letterOpenerBehavior) OnPlayerTurnStart(RelicContext) { b.count = 0 }
func (b *letterOpenerBehavior) OnCardPlayed(ctx RelicContext, cardType CardType) {
	if cardType != TypeSkill {
		return
	}
	b.count++
	if b.count >= 3 {
		b.count = 0
		ctx.DealRawDamageToAllEnemies(5)
		fmt.Println("  Letter Opener deals 5 damage to all enemies.")
	}
}

// inkBottleBehavior draws 1 card on every 10th card played (cumulative, any type).
type inkBottleBehavior struct {
	BaseRelicBehavior
	count int
}

func (b *inkBottleBehavior) OnCombatStart(RelicContext) { b.count = 0 }
func (b *inkBottleBehavior) OnCardPlayed(ctx RelicContext, _ CardType) {
	b.count++
	if b.count >= 10 {
		b.count = 0
		ctx.DrawCards(1)
		fmt.Println("  Ink Bottle draws 1 card.")
	}
}

func init() {
	RegisterRelicBehavior("Happy Flower", func() RelicBehavior { return &happyFlowerBehavior{} })
	RegisterRelicBehavior("Nunchaku", func() RelicBehavior { return &nunchakuBehavior{} })
	RegisterRelicBehavior("Kunai", func() RelicBehavior { return &kunaiBehavior{} })
	RegisterRelicBehavior("Shuriken", func() RelicBehavior { return &shurikenBehavior{} })
	RegisterRelicBehavior("Ornamental Fan", func() RelicBehavior { return &ornamentalFanBehavior{} })
	RegisterRelicBehavior("Letter Opener", func() RelicBehavior { return &letterOpenerBehavior{} })
	RegisterRelicBehavior("Ink Bottle", func() RelicBehavior { return &inkBottleBehavior{} })
}
