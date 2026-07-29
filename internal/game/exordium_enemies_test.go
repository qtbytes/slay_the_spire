package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The Exordium's fighters (exordium.go, exordium_elites.go). Its bosses are in
// exordium_bosses_test.go.

func TestLouseCurlUpTriggersAfterDamageIsTaken(t *testing.T) {
	g := newBossTestGame(t)
	louse := en.NewGreenLouse(core.NewRng(1))

	beforeHP := louse.HP
	beforeBlock := louse.Block
	beforeDesc := louse.InnateDesc

	if !strings.Contains(beforeDesc, "Curl Up") {
		t.Fatalf("expected louse to start with Curl Up, got %q", beforeDesc)
	}

	louse.BeginAttackSequence()
	g.player.DealDamage(&louse.Combatant, 6)
	louse.EndAttackSequence()

	if louse.HP >= beforeHP {
		t.Fatalf("expected louse to lose HP before Curl Up resolves, got HP %d -> %d", beforeHP, louse.HP)
	}
	if louse.HP != beforeHP-6 {
		t.Fatalf("expected first hit to deal full 6 HP damage before Curl Up block, got HP %d -> %d", beforeHP, louse.HP)
	}
	if louse.Block <= beforeBlock {
		t.Fatalf("expected Curl Up to grant block after taking damage, got block %d -> %d", beforeBlock, louse.Block)
	}
	if louse.InnateDesc != "" {
		t.Fatalf("expected Curl Up description cleared after triggering, got %q", louse.InnateDesc)
	}
}

func TestLouseCurlUpDoesNotTriggerFromRawDamage(t *testing.T) {
	louse := en.NewGreenLouse(core.NewRng(1))

	beforeHP := louse.HP
	beforeBlock := louse.Block
	beforeDesc := louse.InnateDesc

	louse.HP -= 3
	if louse.OnLoseHP != nil {
		louse.OnLoseHP(3)
	}

	if louse.HP != beforeHP-3 {
		t.Fatalf("expected raw damage to reduce HP by 3, got HP %d -> %d", beforeHP, louse.HP)
	}
	if louse.Block != beforeBlock {
		t.Fatalf("expected raw damage not to trigger Curl Up block, got block %d -> %d", beforeBlock, louse.Block)
	}
	if louse.InnateDesc != beforeDesc {
		t.Fatalf("expected Curl Up description unchanged after raw damage, got %q -> %q", beforeDesc, louse.InnateDesc)
	}
}

func TestLouseCurlUpTriggersAfterMultiHitAttackSequence(t *testing.T) {
	g := newBossTestGame(t)
	louse := en.NewGreenLouse(core.NewRng(1))
	louse.HP = 13
	louse.MAX_HP = 13

	louse.BeginAttackSequence()
	g.player.DealDamage(&louse.Combatant, 5)
	g.player.DealDamage(&louse.Combatant, 5)
	louse.EndAttackSequence()

	if louse.HP != 3 {
		t.Fatalf("expected 5x2 attack to leave louse at 3 HP before Curl Up block matters, got %d", louse.HP)
	}
	if louse.Block == 0 {
		t.Fatalf("expected Curl Up to grant block after the multi-hit attack sequence")
	}
	if louse.InnateDesc != "" {
		t.Fatalf("expected Curl Up description cleared after triggering, got %q", louse.InnateDesc)
	}
}

func TestLouseCurlUpDoesNotSaveItFromLethalMultiHitAttack(t *testing.T) {
	g := newBossTestGame(t)
	louse := en.NewGreenLouse(core.NewRng(1))
	louse.HP = 13
	louse.MAX_HP = 13

	louse.BeginAttackSequence()
	g.player.DealDamage(&louse.Combatant, 8)
	g.player.DealDamage(&louse.Combatant, 8)
	louse.EndAttackSequence()

	if louse.HP != 0 {
		t.Fatalf("expected 8x2 attack to kill 13 HP louse before Curl Up can help, got HP %d", louse.HP)
	}
	if louse.Block != 0 {
		t.Fatalf("expected dead louse not to gain Curl Up block, got %d", louse.Block)
	}
	if !strings.Contains(louse.InnateDesc, "Curl Up") {
		t.Fatalf("expected untriggered Curl Up description to remain on lethal sequence, got %q", louse.InnateDesc)
	}
}

// TestMadGremlinAngryFromAttackSequence verifies Mad Gremlin's Angry gains
// Strength when hit through the real attack-sequence path.
func TestMadGremlinAngryFromAttackSequence(t *testing.T) {
	mad := en.NewMadGremlin(core.NewRng(1))
	player := &core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}
	beforeStr := mad.Strength

	mad.BeginAttackSequence()
	player.DealDamage(&mad.Combatant, 3)
	mad.EndAttackSequence()

	if mad.Strength != beforeStr+1 {
		t.Fatalf("expected Mad Gremlin to gain 1 Strength from attack-sequence damage, got %d -> %d", beforeStr, mad.Strength)
	}
}

func TestMadGremlingGainStrengthWhenHit(t *testing.T) {
	madGremlin := en.NewMadGremlin(core.NewRng(1))
	player := &core.Combatant{Name: "Ironclad", HP: 50, MAX_HP: 50}
	beforeHP := madGremlin.HP
	beforeStr := madGremlin.Strength
	player.DealDamage(&madGremlin.Combatant, 3)

	if madGremlin.HP != beforeHP-3 {
		t.Fatalf("expected raw damage to reduce HP by 3, got HP %d -> %d", beforeHP, madGremlin.HP)
	}
	if madGremlin.Strength != beforeStr+1 {
		t.Fatalf("expected strength increase 1, got Str %d -> %d", beforeStr, madGremlin.Strength)
	}
}

// Angry counts hits, not attacks: Pummel lands 4 separate hits, so it angers
// a Mad Gremlin four times.
func TestMadGremlinAngryTriggersPerHit(t *testing.T) {
	g, catalog := newTestGame(t)
	madGremlin := en.NewMadGremlin(core.NewRng(1))
	g.foes = []*en.Enemy{madGremlin}
	pummel := mustIroncladCard(t, catalog, "Pummel")
	beforeStr := madGremlin.Strength

	captureStdout(t, func() {
		madGremlin.BeginAttackSequence()
		pummel.Effect(g, g.player, &madGremlin.Combatant, pummel)
		madGremlin.EndAttackSequence()
	})

	if got := madGremlin.Strength; got != beforeStr+4 {
		t.Fatalf("expected Pummel's 4 hits to grant 4 Strength, got Str %d -> %d", beforeStr, got)
	}
}

// Angry reacts to being attacked, so damage from other sources — an Explosive
// Potion, a power, reflected damage — hurts it without angering it.
func TestMadGremlinAngryIgnoresNonAttackDamage(t *testing.T) {
	g, _ := newTestGame(t)
	madGremlin := en.NewMadGremlin(core.NewRng(1))
	g.foes = []*en.Enemy{madGremlin}
	g.player.Potions = []core.Potion{{Name: "Explosive Potion", Desc: "Deal 10 damage to ALL enemies."}}
	beforeHP, beforeStr := madGremlin.HP, madGremlin.Strength

	out := captureStdout(t, func() { g.usePotion(0, true) })

	if madGremlin.HP != beforeHP-10 {
		t.Fatalf("expected the potion to deal 10 damage, got HP %d -> %d", beforeHP, madGremlin.HP)
	}
	if madGremlin.Strength != beforeStr {
		t.Fatalf("expected potion damage not to anger Mad Gremlin, got Str %d -> %d", beforeStr, madGremlin.Strength)
	}
	if strings.Contains(out, "gets angry") {
		t.Fatalf("expected no anger message from potion damage, got:\n%s", out)
	}
	// The potion announces itself before the damage it deals.
	announce := strings.Index(out, "Explosive Potion deals 10 damage to all enemies.")
	damage := strings.Index(out, "Mad Gremlin loses 10 HP.")
	if announce < 0 || damage < 0 {
		t.Fatalf("expected both potion lines, got:\n%s", out)
	}
	if announce > damage {
		t.Fatalf("expected the potion line before the damage it deals, got:\n%s", out)
	}
}

func TestLagavulin_WakeUpClearsSleepMetallicizeState(t *testing.T) {
	g, _ := newTestGame(t)
	lagavulin := en.NewLagavulin(core.NewRng(1))
	g.foes = []*en.Enemy{lagavulin}

	if got := lagavulin.Block; got != 8 {
		t.Fatalf("expected Lagavulin innate have 8 Block, got %d", got)
	}
	lagavulin.PostTurn(lagavulin)
	if got := lagavulin.Block; got != 8 {
		t.Fatalf("expected sleeping Lagavulin to gain 8 Block, got %d", got)
	}

	g.player.DealDamage(&lagavulin.Combatant, 1)

	if got := lagavulin.Block; got != 7 {
		t.Fatalf("expected Lagavulin to take the triggering hit before sleep metallicize state is cleared, got %d", got)
	}

	g.player.DealDamage(&lagavulin.Combatant, 11)
	if got := lagavulin.InnateDesc; got != "" {
		t.Fatalf("expected Lagavulin wake-up to clear sleep metallicize text, got %q", got)
	}
	if got := lagavulin.Intent(g.player); got != "Stunned" {
		t.Fatalf("expected Lagavulin woken by damage to be stunned for a turn, got %q", got)
	}

	before := g.player.HP
	captureStdout(t, func() { lagavulin.TakeTurn(g.player, g.rng) })
	if g.player.HP != before {
		t.Fatalf("expected the stunned turn to cost Lagavulin its action, player took %d damage", before-g.player.HP)
	}
	if got := lagavulin.Block; got != 0 {
		t.Fatalf("expected Metallicize to stop once awake, got %d Block", got)
	}
	if got := lagavulin.Intent(g.player); got != "Attack (Attack) — 18 dmg" {
		t.Fatalf("expected the attack cycle to open the turn after the stun, got %q", got)
	}
}

func TestLagavulin_WakingOnItsOwnAttacksImmediately(t *testing.T) {
	g, _ := newTestGame(t)
	lagavulin := en.NewLagavulin(core.NewRng(1))
	g.foes = []*en.Enemy{lagavulin}

	// Three undisturbed sleep turns; the third ends with the enemy awake.
	for turn := 1; turn <= 3; turn++ {
		if got := lagavulin.Intent(g.player); got != "Sleep (Buff)" {
			t.Fatalf("turn %d: expected Lagavulin asleep, got %q", turn, got)
		}
		captureStdout(t, func() { lagavulin.TakeTurn(g.player, g.rng) })
	}

	// Turn 4 opens unstunned: waking on its own costs it nothing.
	if got := lagavulin.Intent(g.player); got != "Attack (Attack) — 18 dmg" {
		t.Fatalf("expected Lagavulin to attack on turn 4, got %q", got)
	}
	captureStdout(t, func() { lagavulin.TakeTurn(g.player, g.rng) })
	if got := lagavulin.Intent(g.player); got != "Attack (Attack) — 18 dmg" {
		t.Fatalf("expected a second Attack, got %q", got)
	}
	captureStdout(t, func() { lagavulin.TakeTurn(g.player, g.rng) })
	if got := lagavulin.Intent(g.player); got != "Siphon Soul (Debuff)" {
		t.Fatalf("expected Siphon Soul to close the cycle, got %q", got)
	}
}

func TestRemoveDead_LooterRefundsStolenGoldOnDeath(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 100
	looter := newDummyEnemy(0)
	looter.Name = "Looter"
	looter.GoldStolen = 30
	g.foes = []*en.Enemy{looter}

	g.removeDead()

	if got := g.player.Gold; got != 100 {
		t.Fatalf("expected looter refund to be deferred until combat rewards, got %d", got)
	}
	if got := g.pendingCombatGold; got != 30 {
		t.Fatalf("expected looter refund to be queued as 30 pending combat gold, got %d", got)
	}
	if looter.GoldStolen != 0 {
		t.Fatalf("expected looter stolen gold tracker reset to 0, got %d", looter.GoldStolen)
	}
}

func TestRemoveDead_LooterEscapeDoesNotPrintSlainLog(t *testing.T) {
	g, _ := newTestGame(t)
	looter := newDummyEnemy(0)
	looter.Name = "Looter"
	looter.InnateDesc = "Escaped"
	g.foes = []*en.Enemy{looter}

	out := captureStdout(t, func() {
		g.removeDead()
	})

	if strings.Contains(out, "Looter has been slain!") {
		t.Fatalf("expected escaped looter not to print slain log, got %q", out)
	}
}
