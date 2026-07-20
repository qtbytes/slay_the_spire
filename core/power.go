package core

import "fmt"

// PowerID identifies a stackable power/status effect on a Role.
type PowerID string

const (
	PowerDemonForm   PowerID = "Demon Form"
	PowerMetallicize PowerID = "Metallicize"
	PowerCombust     PowerID = "Combust"
	PowerBerserk     PowerID = "Berserk"
	PowerBrutality   PowerID = "Brutality"
)

// PowerContext exposes the combat operations a power's hooks may need. The
// combat driver (*Game) satisfies it; keeping the surface minimal keeps powers
// decoupled from the rest of the game.
type PowerContext interface {
	LoseHP(amount int)
	DrawCards(n int)
	GainEnergy(n int)
	DealRawDamageToAllEnemies(amount int)
}

// Power is a stackable status effect attached to a Role. Concrete powers embed
// BasePower for no-op hook defaults and override only the hooks they use.
//
// Adding a new mechanic — a new class's power, a relic effect, an enemy buff —
// means adding one Power implementation and a case in newPower. No new Role
// fields and no new special-cases in the combat turn loop.
type Power interface {
	ID() PowerID
	Amount() int
	AddAmount(delta int)
	// Describe renders the power for the combat status line.
	Describe() string
	// OnStartOfTurn fires at the very start of the owner's turn.
	OnStartOfTurn(owner *Role, ctx PowerContext)
	// OnEndOfTurn fires at the end of the owner's turn.
	OnEndOfTurn(owner *Role, ctx PowerContext)
}

// BasePower supplies amount storage and no-op hook defaults. Embed it in a
// concrete power and override only the hooks that matter.
type BasePower struct {
	PowerID PowerID
	Stacks  int
}

func (b *BasePower) ID() PowerID                       { return b.PowerID }
func (b *BasePower) Amount() int                       { return b.Stacks }
func (b *BasePower) AddAmount(delta int)               { b.Stacks += delta }
func (b *BasePower) Describe() string                  { return fmt.Sprintf("%s %d", b.PowerID, b.Stacks) }
func (b *BasePower) OnStartOfTurn(*Role, PowerContext) {}
func (b *BasePower) OnEndOfTurn(*Role, PowerContext)   {}

// ── Concrete powers ───────────────────────────────────────────────────────────

// Demon Form: at the start of each turn, gain Strength equal to the stack count.
type demonFormPower struct{ BasePower }

func (p *demonFormPower) OnStartOfTurn(owner *Role, _ PowerContext) {
	owner.ApplyBuff(owner, BuffStrength, p.Stacks)
}

// Metallicize: at the end of each turn, gain Block equal to the stack count.
type metallicizePower struct{ BasePower }

func (p *metallicizePower) OnEndOfTurn(owner *Role, _ PowerContext) {
	owner.GainBlock(uint(p.Stacks))
	fmt.Printf("  Metallicize grants %d Block.\n", p.Stacks)
}

// Berserk: at the start of each turn, gain Energy equal to the stack count.
type berserkPower struct{ BasePower }

func (p *berserkPower) OnStartOfTurn(owner *Role, _ PowerContext) {
	owner.Energy += p.Stacks
}

// Brutality: at the start of each turn, lose 1 HP and draw 1 card per stack.
type brutalityPower struct{ BasePower }

func (p *brutalityPower) Describe() string { return "Brutality" }
func (p *brutalityPower) OnStartOfTurn(_ *Role, ctx PowerContext) {
	ctx.LoseHP(p.Stacks)
	ctx.DrawCards(p.Stacks)
}

// Combust: at the end of each turn, lose 1 HP and deal Stacks damage to all
// enemies. Stacking multiple Combusts sums the damage (Stacks), fixing the old
// overwrite behavior.
type combustPower struct{ BasePower }

func (p *combustPower) OnEndOfTurn(_ *Role, ctx PowerContext) {
	ctx.LoseHP(1)
	fmt.Printf("  Combust deals %d damage to all enemies.\n", p.Stacks)
	ctx.DealRawDamageToAllEnemies(p.Stacks)
}

// newPower constructs a fresh power of the given ID seeded with amount stacks.
func newPower(id PowerID, amount int) Power {
	base := BasePower{PowerID: id, Stacks: amount}
	switch id {
	case PowerDemonForm:
		return &demonFormPower{base}
	case PowerMetallicize:
		return &metallicizePower{base}
	case PowerBerserk:
		return &berserkPower{base}
	case PowerBrutality:
		return &brutalityPower{base}
	case PowerCombust:
		return &combustPower{base}
	default:
		return &base
	}
}
