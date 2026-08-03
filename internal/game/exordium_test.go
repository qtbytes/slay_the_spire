package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The Exordium (Act 1): its fighters, its elites and its bosses, and the split
// the Slime Boss brings with it.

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
	if got := lagavulin.Intent(g.player); got != "Siphon Soul (Strong Debuff)" {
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

func TestSlimeBossSplitCreatesLargeSlimesWithInheritedCurrentHP(t *testing.T) {
	rng := core.NewRng(1)
	boss := en.NewSlimeBoss(rng)

	boss.HP = 69
	children := boss.OnSplit(boss, rng)
	if len(children) != 2 {
		t.Fatalf("expected 2 split children, got %d", len(children))
	}

	if children[0].Name != "Spike Slime (L)" {
		t.Fatalf("expected first child Spike Slime (L), got %q", children[0].Name)
	}
	if children[1].Name != "Acid Slime (L)" {
		t.Fatalf("expected second child Acid Slime (L), got %q", children[1].Name)
	}

	wantHP := uint(69)
	if children[0].HP != wantHP || children[0].MAX_HP != wantHP {
		t.Fatalf("expected first child HP/MAX_HP %d/%d, got %d/%d",
			wantHP, wantHP, children[0].HP, children[0].MAX_HP)
	}
	if children[1].HP != wantHP || children[1].MAX_HP != wantHP {
		t.Fatalf("expected second child HP/MAX_HP %d/%d, got %d/%d",
			wantHP, wantHP, children[1].HP, children[1].MAX_HP)
	}
}

func TestHexaghostDividerUsesCurrentPlayerHP(t *testing.T) {
	g := newBossTestGame(t)
	boss := en.NewHexaghost(core.NewRng(1))

	g.player.HP = 60
	before := g.player.HP

	divider := boss.Intent(g.player)
	if divider != "Activate (Buff)" {
		t.Fatalf("expected opening intent Activate, got %q", divider)
	}

	boss.TakeTurn(g.player, g.rng) // Activate
	intent := boss.Intent(g.player)
	if intent != "Divider (Attack) — 6 * 6" {
		t.Fatalf("expected Divider intent '6 * 6', got %q", intent)
	}

	boss.TakeTurn(g.player, g.rng) // Divider
	gotLoss := int(before - g.player.HP)
	wantLoss := 6 * 6
	if gotLoss != wantLoss {
		t.Fatalf("expected Divider to deal %d total damage, got %d", wantLoss, gotLoss)
	}
}

// Splitting is a turn the parent spends, not a reaction to the hit that crossed
// the threshold: the intent flips to Split and the children arrive on the
// enemy's turn, so the player never has them dropped on them unannounced.
func TestSlimeSplitIsDeferredToTheEnemyTurn(t *testing.T) {
	g := newBossTestGame(t)
	parent := en.NewSpikeSlimeL(g.rng)
	parent.HP = parent.SplitHP
	g.foes = []*en.Enemy{parent}

	captureStdout(t, func() { g.queueSplits() })

	if len(g.foes) != 1 || g.foes[0] != parent {
		t.Fatalf("expected the parent to still stand after crossing the threshold, got %d foe(s)", len(g.foes))
	}
	if got := parent.Intent(g.player); got != "Split" {
		t.Fatalf("expected the intent to switch to Split, got %q", got)
	}
	if parent.IntendsToAttack() {
		t.Fatal("a turn spent splitting must not read as an attack")
	}

	beforeHP := g.player.HP
	beforeDiscard := len(g.player.DiscardPile)
	captureStdout(t, func() { g.runEnemyTurns() })

	if len(g.foes) != 2 {
		t.Fatalf("expected the split to resolve into 2 children, got %d foe(s)", len(g.foes))
	}
	for i, child := range g.foes {
		if child.Name != "Spike Slime (M)" {
			t.Fatalf("child %d: expected Spike Slime (M), got %q", i, child.Name)
		}
	}
	if g.player.HP != beforeHP || len(g.player.DiscardPile) != beforeDiscard {
		t.Fatalf("newborn children must not also act on the turn the parent split (HP %d→%d)", beforeHP, g.player.HP)
	}
}

func TestSplitChildrenActFromTheFollowingTurn(t *testing.T) {
	g := newBossTestGame(t)
	parent := en.NewSpikeSlimeL(g.rng)
	parent.HP = parent.SplitHP
	g.foes = []*en.Enemy{parent}

	captureStdout(t, func() {
		g.queueSplits()
		g.runEnemyTurns() // the split itself
	})

	out := captureStdout(t, func() { g.runEnemyTurns() })

	if n := strings.Count(out, "Spike Slime (M) uses"); n != 2 {
		t.Fatalf("expected both children to act on the next turn, saw %d action(s) in:\n%s", n, out)
	}
}

// A parent killed while the split is queued dies instead of splitting.
func TestQueuedSplitDiesWithTheParent(t *testing.T) {
	g := newBossTestGame(t)
	parent := en.NewSpikeSlimeL(g.rng)
	parent.HP = parent.SplitHP
	g.foes = []*en.Enemy{parent}

	captureStdout(t, func() {
		g.queueSplits()
		parent.HP = 0
		g.removeDead()
		g.runEnemyTurns()
	})

	if len(g.foes) != 0 {
		t.Fatalf("expected no foes left, got %d", len(g.foes))
	}
}

func TestHexaghostInfernoAddsBurnsAndEmpowersFutureSearBurns(t *testing.T) {
	g := newBossTestGame(t)
	boss := en.NewHexaghost(core.NewRng(1))

	// Advance:
	// Activate -> Divider -> Sear -> Tackle -> Sear -> Inflame -> Tackle -> Sear -> Inferno
	for range 8 {
		boss.TakeTurn(g.player, g.rng)
		g.player.DiscardPile = nil
	}

	if got := boss.Intent(g.player); got != "Inferno (Attack) — 4 * 6" {
		t.Fatalf("expected Inferno intent, got %q", got)
	}

	boss.TakeTurn(g.player, g.rng) // Inferno
	if len(g.player.DiscardPile) != 3 {
		t.Fatalf("expected Inferno to add 3 Burns to discard pile, got %d", len(g.player.DiscardPile))
	}
	for i, c := range g.player.DiscardPile {
		if c.Name != "Burn" {
			t.Fatalf("expected Burn at index %d, got %q", i, c.Name)
		}
		// Inferno upgrades ALL Burns, including the 3 it just added.
		if !c.Upgraded {
			t.Fatalf("expected Inferno-added Burn to be upgraded (Burn+) at index %d", i)
		}
	}
	g.player.DiscardPile = nil

	if got := boss.Intent(g.player); got != "Sear (Attack) — 8 dmg" {
		t.Fatalf("expected next intent Sear with Strength scaling, got %q", got)
	}

	boss.TakeTurn(g.player, g.rng) // Sear after Inferno
	if len(g.player.DiscardPile) != 1 {
		t.Fatalf("expected Sear to add 1 Burn to discard pile, got %d", len(g.player.DiscardPile))
	}
	if !g.player.DiscardPile[0].Upgraded {
		t.Fatalf("expected Sear after Inferno to add Burn+")
	}
}

// Block an enemy gains during its own turn (Hexaghost's Inflame) must survive
// into the player's turn, and be shed only at the START of the enemy's next
// turn — not wiped at the end of the turn it was gained.
func TestEnemyTurn_DefensiveBlockPersistsThenShedsNextTurn(t *testing.T) {
	g := newBossTestGame(t)
	boss := en.NewHexaghost(core.NewRng(1))
	g.foes = []*en.Enemy{boss}

	// Advance until Inflame is the queued action (its intent shows it next).
	for i := 0; i < 20 && !strings.Contains(boss.Intent(g.player), "Inflame"); i++ {
		captureStdout(t, func() { boss.TakeTurn(g.player, g.rng) })
		g.player.DiscardPile = nil
	}
	if !strings.Contains(boss.Intent(g.player), "Inflame") {
		t.Fatal("failed to advance Hexaghost to its Inflame action")
	}

	// Run the enemy phase that executes Inflame: 12 Block gained this turn must
	// remain afterward (previously it was cleared at end of turn).
	captureStdout(t, func() { g.runEnemyTurns() })
	if got := boss.Block; got != 12 {
		t.Fatalf("expected Inflame's 12 Block to persist after the enemy turn, got %d", got)
	}

	// The next enemy phase (Tackle, no Block) sheds the carried Block at its
	// start, leaving none.
	captureStdout(t, func() { g.runEnemyTurns() })
	if got := boss.Block; got != 0 {
		t.Fatalf("expected carried Block to be shed at the start of the next enemy turn, got %d", got)
	}
}

// TestGuardianShiftsFromAttackSequence covers the real combat path: a player
// attack wraps the target in an attack sequence, so HP loss is accumulated and
// OnLoseHP fires once at EndAttackSequence. Without that the Guardian would
// never shift from your attacks at all.
func TestGuardianShiftsFromAttackSequence(t *testing.T) {
	boss := en.NewGuardian(core.NewRng(1))
	player := &core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}

	boss.BeginAttackSequence()
	player.DealDamage(&boss.Combatant, 30) // 30 unblocked damage == shift threshold
	boss.EndAttackSequence()

	if got := boss.Intent(&core.Role{}); got != "Defensive Mode (Buff/Defend)" {
		t.Fatalf("expected Guardian queued into Defensive Mode after attack-sequence damage, got %q", got)
	}
}

// guardianAttacker is a stand-in player for driving damage through the real
// DealDamage path, which is where Mode Shift counts from.
func guardianAttacker() *core.Combatant {
	return &core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}
}

func TestGuardianShiftsToDefensiveModeAtThreshold(t *testing.T) {
	boss := en.NewGuardian(core.NewRng(1))
	player := guardianAttacker()

	if got := boss.Intent(&core.Role{}); got != "Charging Up (Buff/Defend)" {
		t.Fatalf("expected opening intent Charging Up, got %q", got)
	}
	if got := boss.PowerAmount(core.PowerModeShift); got != 30 {
		t.Fatalf("expected Guardian to open with Mode Shift 30, got %d", got)
	}

	player.DealDamage(&boss.Combatant, 12)
	if got := boss.PowerAmount(core.PowerModeShift); got != 18 {
		t.Fatalf("expected Mode Shift to count down to 18, got %d", got)
	}
	if boss.HasPower(core.PowerSharpHide) {
		t.Fatal("expected Guardian to stay in offensive mode below the threshold")
	}

	beforeBlock := boss.Block
	player.DealDamage(&boss.Combatant, 18)

	// Hitting 0 only redirects the intent. The Guardian is not curled up yet.
	if got := boss.Intent(&core.Role{}); got != "Defensive Mode (Buff/Defend)" {
		t.Fatalf("expected the shift to interrupt Fierce Bash with Defensive Mode, got %q", got)
	}
	if boss.HasPower(core.PowerModeShift) {
		t.Fatalf("expected Mode Shift dropped once spent, got %d", boss.PowerAmount(core.PowerModeShift))
	}
	if boss.Block != beforeBlock {
		t.Fatalf("expected no Block until the Defensive Mode turn is taken, got %d -> %d", beforeBlock, boss.Block)
	}
	if boss.HasPower(core.PowerSharpHide) {
		t.Fatal("expected no Sharp Hide until the Defensive Mode turn is taken")
	}
	if boss.OnPlayerCardPlayed != nil {
		t.Fatal("expected no Sharp Hide hook until the Defensive Mode turn is taken")
	}

	// Taking that turn is what curls it up.
	boss.TakeTurn(&core.Role{Combatant: core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}}, core.NewRng(1))

	if boss.Block != beforeBlock+20 {
		t.Fatalf("expected Defensive Mode to grant 20 Block, got %d -> %d", beforeBlock, boss.Block)
	}
	if got := boss.PowerAmount(core.PowerSharpHide); got != 3 {
		t.Fatalf("expected Defensive Mode to grant Sharp Hide 3, got %d", got)
	}
	if boss.OnPlayerCardPlayed == nil {
		t.Fatalf("expected Defensive Mode to install the Sharp Hide hook")
	}
}

// Mode Shift falls by HP actually lost, so damage the Guardian's own Block eats
// does not bring the shift any closer.
func TestGuardianModeShiftIgnoresDamageAbsorbedByBlock(t *testing.T) {
	boss := en.NewGuardian(core.NewRng(1))
	player := guardianAttacker()
	boss.GainBlock(9) // Charging Up

	player.DealDamage(&boss.Combatant, 9)

	if boss.HP != boss.MAX_HP {
		t.Fatalf("expected Block to absorb the hit entirely, got HP %d/%d", boss.HP, boss.MAX_HP)
	}
	if got := boss.PowerAmount(core.PowerModeShift); got != 30 {
		t.Fatalf("expected fully blocked damage not to count toward Mode Shift, got %d", got)
	}

	// A hit that partly lands only counts the part that reaches HP.
	boss.GainBlock(5)
	player.DealDamage(&boss.Combatant, 12)
	if got := boss.PowerAmount(core.PowerModeShift); got != 23 {
		t.Fatalf("expected only the 7 unblocked damage to count, leaving 23, got %d", got)
	}
}

// The card that triggers the shift must not be retaliated against: Sharp Hide
// only exists once the Guardian has actually taken its Defensive Mode turn.
func TestGuardianSharpHideDoesNotRetaliateOnTheTriggeringHit(t *testing.T) {
	boss := en.NewGuardian(core.NewRng(1))
	player := &core.Role{Combatant: core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}}

	player.DealDamage(&boss.Combatant, 30)

	if boss.OnPlayerCardPlayed != nil {
		t.Fatal("expected no Sharp Hide hook installed by the triggering hit")
	}
	if got := player.HP; got != 80 {
		t.Fatalf("expected the player untouched by the shift, got HP %d", got)
	}
}

// Sharp Hide is retaliation damage, so it must not feed the Guardian's own
// Mode Shift counter when it goes back off.
func TestGuardianDamageWhileDefensiveDoesNotCountTowardModeShift(t *testing.T) {
	boss := en.NewGuardian(core.NewRng(1))
	player := &core.Role{Combatant: core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}}

	player.DealDamage(&boss.Combatant, 30)
	boss.TakeTurn(player, core.NewRng(1)) // Defensive Mode
	if !boss.HasPower(core.PowerSharpHide) {
		t.Fatal("expected Guardian to be in defensive mode")
	}

	player.DealDamage(&boss.Combatant, 60)

	if boss.HasPower(core.PowerModeShift) {
		t.Fatalf("expected no Mode Shift counter while defensive, got %d", boss.PowerAmount(core.PowerModeShift))
	}
}

func TestGuardianTwinSlamReturnsToOffensiveMode(t *testing.T) {
	g := newBossTestGame(t)
	boss := en.NewGuardian(core.NewRng(1))

	// Force defensive mode.
	guardianAttacker().DealDamage(&boss.Combatant, 30)

	if got := boss.Intent(g.player); got != "Defensive Mode (Buff/Defend)" {
		t.Fatalf("expected Defensive Mode after defensive shift, got %q", got)
	}

	boss.TakeTurn(g.player, g.rng) // Defensive Mode
	if got := boss.PowerAmount(core.PowerSharpHide); got != 3 {
		t.Fatalf("expected Defensive Mode to grant Sharp Hide 3, got %d", got)
	}
	if got := boss.Intent(g.player); got != "Roll Attack (Attack) — 9 dmg" {
		t.Fatalf("expected Roll Attack next, got %q", got)
	}

	boss.TakeTurn(g.player, g.rng) // Roll Attack
	if got := boss.Intent(g.player); got != "Twin Slam (Attack) — 8 * 2" {
		t.Fatalf("expected Twin Slam next, got %q", got)
	}

	boss.TakeTurn(g.player, g.rng) // Twin Slam

	if boss.HasPower(core.PowerSharpHide) {
		t.Fatalf("expected Sharp Hide removed after Twin Slam, got %d", boss.PowerAmount(core.PowerSharpHide))
	}
	if boss.OnPlayerCardPlayed != nil {
		t.Fatalf("expected Sharp Hide hook removed after Twin Slam")
	}
	// Mode Shift re-arms 10 higher than the threshold that was just spent.
	if got := boss.PowerAmount(core.PowerModeShift); got != 40 {
		t.Fatalf("expected Mode Shift to re-arm at 40 after the first shift, got %d", got)
	}
	if got := boss.Intent(g.player); got != "Whirlwind (Attack) — 5 * 4" {
		t.Fatalf("expected return to offensive mode with Whirlwind next, got %q", got)
	}
}

func TestGuardianSharpHideHookExistsOnlyInDefensiveMode(t *testing.T) {
	boss := en.NewGuardian(core.NewRng(1))

	if boss.OnPlayerCardPlayed != nil {
		t.Fatalf("expected no Sharp Hide hook in offensive mode")
	}

	player := &core.Role{Combatant: core.Combatant{Name: "Ironclad", HP: 50, MAX_HP: 50}}
	guardianAttacker().DealDamage(&boss.Combatant, 30)
	if boss.OnPlayerCardPlayed != nil {
		t.Fatalf("expected no Sharp Hide hook until the Defensive Mode turn is taken")
	}

	boss.TakeTurn(player, core.NewRng(1)) // Defensive Mode
	if boss.OnPlayerCardPlayed == nil {
		t.Fatalf("expected Sharp Hide hook in defensive mode")
	}

	before := player.HP
	boss.OnPlayerCardPlayed(boss, player, core.TypeSkill)
	if player.HP != before {
		t.Fatalf("expected Sharp Hide not to trigger on a Skill, HP %d -> %d", before, player.HP)
	}

	boss.OnPlayerCardPlayed(boss, player, core.TypeAttack)
	if player.HP != before-3 {
		t.Fatalf("expected Sharp Hide to deal 3 damage on an Attack, HP %d -> %d", before, player.HP)
	}
}
