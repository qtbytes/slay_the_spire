package core

import "fmt"

// The Ending (Act 4) adds no player debuffs of its own — the Corrupt Heart
// hands out the ones the earlier acts already taught. What is new are the two
// traits the Heart itself carries, and both change how the fight is scored
// rather than what lands on the player:
//
//   - Invincible rations how much of the Heart may be destroyed in one turn, so
//     the deck that wins is the one that keeps hitting the cap every turn rather
//     than the one that lands a single enormous hit.
//   - Beat of Death charges the player per card played, so the turns spent
//     cycling a deck are paid for in HP.

// ── Invincible ────────────────────────────────────────────────────────────────

// Invincible: the owner loses at most Stacks HP per turn, however much damage
// is thrown at it. The allowance refills at the start of the owner's turn, so
// everything the player does in one round shares one budget.
//
// The cap is spent where damage is calculated rather than where HP is lost —
// every path that can cost a combatant HP runs it through CapForInvincible, the
// same way they all run through ReduceForIntangible. Damage a Block absorbs
// still spends the allowance; nothing that carries Invincible in this game
// gains Block, so the distinction has never come up.
type invinciblePower struct {
	BasePower
	remaining int
}

func (p *invinciblePower) Describe() string {
	return fmt.Sprintf("Invincible %d (%d damage left this turn)", p.Stacks, p.remaining)
}

// OnStartOfTurn refills the allowance for the round to come.
func (p *invinciblePower) OnStartOfTurn(*Combatant, PowerContext) { p.remaining = p.Stacks }

// spend clamps dmg to what is left of this turn's allowance and deducts it.
func (p *invinciblePower) spend(dmg int) int {
	if dmg > p.remaining {
		dmg = max(p.remaining, 0)
	}
	p.remaining -= dmg
	return dmg
}

// invincibleCap is how CapForInvincible spends the allowance without knowing the
// concrete power type.
type invincibleCap interface{ spend(dmg int) int }

// CapForInvincible clamps dmg to what the owner's Invincible still allows this
// turn, spending that much of the allowance. Damage from a combatant without
// Invincible passes through untouched.
func (r *Combatant) CapForInvincible(dmg int) int {
	if dmg <= 0 {
		return dmg
	}
	p, ok := r.GetPower(PowerInvincible).(invincibleCap)
	if !ok {
		return dmg
	}
	capped := p.spend(dmg)
	if capped < dmg {
		fmt.Printf("  %v is Invincible: only %d of the %d damage lands.\n", r.Name, capped, dmg)
	}
	return capped
}

// ── Beat of Death ─────────────────────────────────────────────────────────────

// Beat of Death: every card the player plays costs them Stacks HP. A marker
// power on the enemy side — the owning enemy fires it from its player-card-
// played hook, the same way the Awakened One drives Curiosity — but it names
// and explains itself on the enemy's status line, which is the point of it
// being a power at all.
type beatOfDeathPower struct{ BasePower }

func (p *beatOfDeathPower) Describe() string {
	return fmt.Sprintf("Beat of Death %d (every card you play costs %d HP)", p.Stacks, p.Stacks)
}

// ── Surrounded and Back ───────────────────────────────────────────────────────
//
// The Spire's two guards take a side each, so one of them is always behind you.
// The rule is written twice, once from each side, because each half is visible
// to a different party:
//
//   - Surrounded sits on the player and says there is a behind to be hit from.
//   - Back sits on whichever guard is currently in it.
//
// Neither does anything alone, and CalcDamage asks for both. Which guard wears
// the Back is the driver's business — the player turns to face whatever they aim
// at, and it moves to the other (see Game.faceEnemy).

// BackAttackPercent is the extra damage a hit from behind lands for.
const BackAttackPercent = 50

// Surrounded: there is a side of you that is not facing the fight, and what
// comes from it hits half again as hard. It is a buff and not a debuff on
// purpose — an Artifact charge is no answer to being outnumbered, and neither is
// a cleanse. Nothing stacks it: you are surrounded or you are not.
type surroundedPower struct{ BasePower }

func (p *surroundedPower) Describe() string {
	return fmt.Sprintf("Surrounded (attacks from behind land %d%% harder)", BackAttackPercent)
}

// AddAmount is a no-op: a second guard does not surround you twice.
func (p *surroundedPower) AddAmount(int) {}

// Back: the owner is the one standing behind a Surrounded player. It is a
// marker rather than a counter — it either has your back or it does not — and it
// moves from guard to guard as the player turns, so it is added and removed
// rather than stacked.
type backAttackPower struct{ BasePower }

func (p *backAttackPower) Describe() string {
	return fmt.Sprintf("Back (behind you: hits %d%% harder)", BackAttackPercent)
}

// AddAmount is a no-op: standing behind you twice is standing behind you.
func (p *backAttackPower) AddAmount(int) {}
