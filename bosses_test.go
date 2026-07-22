package main

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

func newBossTestGame(t *testing.T) *Game {
	t.Helper()

	catalog, err := LoadCardCatalog()
	if err != nil {
		t.Fatalf("LoadCardCatalog: %v", err)
	}

	g := &Game{
		rng: core.NewRng(1),
	}
	g.player = NewIronclad(catalog)
	g.initCombat()
	return g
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

func TestLargeSpikeSlimeSplitChildrenHaveNoIntentOnBirthTurn(t *testing.T) {
	rng := core.NewRng(1)
	parent := en.NewSpikeSlimeL(rng)
	parent.HP = parent.SplitHP

	children := parent.OnSplit(parent, rng)
	if len(children) != 2 {
		t.Fatalf("expected 2 split children, got %d", len(children))
	}

	for i, child := range children {
		if got := child.Intent(&core.Role{Combatant: core.Combatant{Name: "Ironclad"}}); got != "No Intent" {
			t.Fatalf("expected child %d to have no intent on birth turn, got %q", i, got)
		}
	}
}

func TestLargeSpikeSlimeSplitChildrenSkipBirthTurnAction(t *testing.T) {
	g := newBossTestGame(t)
	parent := en.NewSpikeSlimeL(g.rng)
	parent.HP = parent.SplitHP

	children := parent.OnSplit(parent, g.rng)
	if len(children) != 2 {
		t.Fatalf("expected 2 split children, got %d", len(children))
	}

	beforeHP := g.player.HP
	beforeDiscard := len(g.player.DiscardPile)

	for _, child := range children {
		child.TakeTurn(g.player, g.rng)
	}

	if got := g.player.HP; got != beforeHP {
		t.Fatalf("expected newborn split children not to act on birth turn, player HP changed from %d to %d", beforeHP, got)
	}
	if got := len(g.player.DiscardPile); got != beforeDiscard {
		t.Fatalf("expected newborn split children not to add Slimed on birth turn, discard size changed from %d to %d", beforeDiscard, got)
	}

	for i, child := range children {
		if got := child.Intent(g.player); got == "No Intent" {
			t.Fatalf("expected child %d to gain a real intent after skipping birth turn", i)
		}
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
// OnLoseHP must fire at EndAttackSequence. Previously it never fired here, so
// the Guardian never entered Defensive Mode from your attacks.
func TestGuardianShiftsFromAttackSequence(t *testing.T) {
	boss := en.NewGuardian(core.NewRng(1))
	player := &core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}

	beforeBlock := boss.Block
	boss.BeginAttackSequence()
	player.DealDamage(&boss.Combatant, 30) // 30 unblocked damage == shift threshold
	boss.EndAttackSequence()

	if boss.Block != beforeBlock+20 {
		t.Fatalf("expected Guardian to shift and gain 20 Block via attack sequence, got %d -> %d", beforeBlock, boss.Block)
	}
	if got := boss.Intent(&core.Role{}); got != "Close Up (Buff)" {
		t.Fatalf("expected Guardian in Defensive Mode after attack-sequence damage, got %q", got)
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

func TestGuardianShiftsToDefensiveModeAtThreshold(t *testing.T) {
	boss := en.NewGuardian(core.NewRng(1))

	if got := boss.Intent(&core.Role{}); got != "Charge Up (Buff/Defend)" {
		t.Fatalf("expected opening intent Charge Up, got %q", got)
	}

	beforeBlock := boss.Block
	boss.OnLoseHP(30)

	if boss.Block != beforeBlock+20 {
		t.Fatalf("expected Guardian to gain 20 Block on mode shift, got %d -> %d", beforeBlock, boss.Block)
	}
	if got := boss.Intent(&core.Role{}); got != "Close Up (Buff)" {
		t.Fatalf("expected Guardian to switch to Close Up, got %q", got)
	}
	if boss.InnateDesc == "" {
		t.Fatalf("expected Guardian to gain Sharp Hide description in defensive mode")
	}
	if boss.OnPlayerCardPlayed == nil {
		t.Fatalf("expected Guardian to install Sharp Hide hook in defensive mode")
	}
}

func TestGuardianTwinSlamReturnsToOffensiveMode(t *testing.T) {
	g := newBossTestGame(t)
	boss := en.NewGuardian(core.NewRng(1))

	// Force defensive mode.
	boss.OnLoseHP(30)

	if got := boss.Intent(g.player); got != "Close Up (Buff)" {
		t.Fatalf("expected Close Up after defensive shift, got %q", got)
	}

	boss.TakeTurn(g.player, g.rng) // Close Up
	if got := boss.Intent(g.player); got != "Roll Attack (Attack) — 9 dmg" {
		t.Fatalf("expected Roll Attack next, got %q", got)
	}

	boss.TakeTurn(g.player, g.rng) // Roll Attack
	if got := boss.Intent(g.player); got != "Twin Slam (Attack) — 8 * 2" {
		t.Fatalf("expected Twin Slam next, got %q", got)
	}

	boss.TakeTurn(g.player, g.rng) // Twin Slam

	if boss.InnateDesc != "" {
		t.Fatalf("expected Guardian innate description cleared after Twin Slam, got %q", boss.InnateDesc)
	}
	if boss.OnPlayerCardPlayed != nil {
		t.Fatalf("expected Sharp Hide hook removed after Twin Slam")
	}
	if got := boss.Intent(g.player); got != "Whirlwind (Attack) — 5 * 4" {
		t.Fatalf("expected return to offensive mode with Whirlwind next, got %q", got)
	}
}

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

func TestGuardianSharpHideHookExistsOnlyInDefensiveMode(t *testing.T) {
	boss := en.NewGuardian(core.NewRng(1))

	if boss.OnPlayerCardPlayed != nil {
		t.Fatalf("expected no Sharp Hide hook in offensive mode")
	}

	boss.OnLoseHP(30)
	if boss.OnPlayerCardPlayed == nil {
		t.Fatalf("expected Sharp Hide hook in defensive mode")
	}

	player := &core.Role{Combatant: core.Combatant{Name: "Ironclad", HP: 50, MAX_HP: 50}}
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
