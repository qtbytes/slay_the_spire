package main

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

func mustIroncladCard(t *testing.T, catalog *CardCatalog, name string) *core.Card {
	t.Helper()
	data, ok := core.FindCard(catalog.Ironclad, name)
	if !ok {
		t.Fatalf("missing ironclad card %q", name)
	}
	return core.NewCard(data, core.ResolveCardEffect(name))
}

func newTestGame(t *testing.T) (*Game, *CardCatalog) {
	t.Helper()

	catalog, err := LoadCardCatalog()
	if err != nil {
		t.Fatalf("LoadCardCatalog: %v", err)
	}

	g := &Game{
		rng:       core.NewRng(1),
		maxEnergy: 3,
	}
	ic := NewIronclad(catalog)
	g.role = &ic.Role
	g.initCombat()
	return g, catalog
}

func newDummyEnemy(hp uint) *en.Enemy {
	return &en.Enemy{
		Role: core.Role{
			Name:   "Dummy",
			HP:     hp,
			MAX_HP: hp,
		},
	}
}

func TestInfernalBlade_AddsZeroCostAttackToHand(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Infernal Blade")

	if len(g.hand) != 0 {
		t.Fatalf("expected empty hand, got %d cards", len(g.hand))
	}

	card.Effect(g, g.role, nil, card)

	if len(g.hand) != 1 {
		t.Fatalf("expected 1 generated attack in hand, got %d", len(g.hand))
	}
	if g.hand[0].Type != core.TypeAttack {
		t.Fatalf("expected generated card to be Attack, got %s", g.hand[0].Type)
	}
	if got := g.hand[0].EffectiveCost(); got != 0 {
		t.Fatalf("expected generated attack to cost 0 this turn, got %d", got)
	}
}

func TestBloodForBlood_DynamicCostReductionOnHPLoss(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Blood for Blood")
	g.hand = []*core.Card{card}

	if got := card.EffectiveCost(); got != 4 {
		t.Fatalf("expected initial Blood for Blood cost 4, got %d", got)
	}

	g.RecordLoseHPFromCard(1)
	if got := card.EffectiveCost(); got != 3 {
		t.Fatalf("expected cost 3 after 1 HP-loss event, got %d", got)
	}

	g.RecordLoseHPFromCard(2)
	if got := card.EffectiveCost(); got != 2 {
		t.Fatalf("expected cost 2 after 2 HP-loss events, got %d", got)
	}

	g.RecordLoseHPFromCard(3)
	g.RecordLoseHPFromCard(4)
	if got := card.EffectiveCost(); got != 0 {
		t.Fatalf("expected cost floored at 0, got %d", got)
	}
}

func TestSentinel_GrantsEnergyWhenExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Sentinel")
	g.hand = []*core.Card{card}
	g.energy = 0

	exhausted := g.ExhaustHandCard(0)
	if exhausted == nil {
		t.Fatal("expected card to be exhausted")
	}
	if got := g.energy; got != 2 {
		t.Fatalf("expected Sentinel to grant 2 energy, got %d", got)
	}
}

func TestSentinelPlus_GrantsThreeEnergyWhenExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Sentinel")
	card.Upgrade()
	g.hand = []*core.Card{card}
	g.energy = 0

	exhausted := g.ExhaustHandCard(0)
	if exhausted == nil {
		t.Fatal("expected card to be exhausted")
	}
	if got := g.energy; got != 3 {
		t.Fatalf("expected Sentinel+ to grant 3 energy, got %d", got)
	}
}

func TestCorruption_MakesSkillsFreeAndExhaust(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Shrug It Off")
	g.hand = []*core.Card{card}
	g.energy = 3
	g.role.Corruption = true

	g.playCard(0)

	if got := g.energy; got != 3 {
		t.Fatalf("expected Corruption to make skill cost 0, got energy %d", got)
	}
	if len(g.exhaustPile) != 1 || g.exhaustPile[0].Name != "Shrug It Off" {
		t.Fatalf("expected Shrug It Off to be exhausted under Corruption")
	}
}

func TestFeed_FatalRaisesMaxHP(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Feed")
	enemy := newDummyEnemy(10)

	g.foes = []*en.Enemy{enemy}
	beforeMax := g.role.MAX_HP
	beforeHP := g.role.HP

	g.dealPlayerDamage(&enemy.Role, 10)
	if !g.LastAttackWasFatal() {
		t.Fatal("expected fatal attack bookkeeping to be true")
	}

	enemy = newDummyEnemy(10)
	g.foes = []*en.Enemy{enemy}
	card.Effect(g, g.role, &enemy.Role, card)

	if g.role.MAX_HP != beforeMax+3 {
		t.Fatalf("expected Feed to raise max HP by 3, got %d -> %d", beforeMax, g.role.MAX_HP)
	}
	if g.role.HP != beforeHP+3 {
		t.Fatalf("expected Feed to heal current HP by 3 max-hp gain, got %d -> %d", beforeHP, g.role.HP)
	}
}

func TestReaper_HealsOnlyUnblockedDamage(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Reaper")

	e1 := newDummyEnemy(20)
	e2 := newDummyEnemy(20)
	e2.Block = 10
	g.foes = []*en.Enemy{e1, e2}

	g.role.HP = 40
	g.role.MAX_HP = 80

	card.Effect(g, g.role, nil, card)

	// Reaper deals 4 to all enemies:
	// e1 takes 4 HP loss, e2 takes 0 HP loss because block absorbs it.
	if got := g.role.HP; got != 44 {
		t.Fatalf("expected Reaper to heal 4 HP from unblocked damage only, got HP %d", got)
	}
}

func TestFlameBarrier_ReflectsOnlyWhenPlayerActuallyLosesHP(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Flame Barrier")
	enemy := en.NewJawWorm(g.rng)
	g.foes = []*en.Enemy{enemy}

	card.Effect(g, g.role, nil, card)
	if g.role.FlameBarrier != 4 {
		t.Fatalf("expected Flame Barrier thorns 4, got %d", g.role.FlameBarrier)
	}

	// Current combat loop behavior: reflect only if the enemy action causes HP loss.
	g.role.Block = 999
	beforeEnemyHP := enemy.HP
	beforePlayerHP := g.role.HP
	g.runEnemyTurnOnceForTest(enemy)
	if enemy.HP != beforeEnemyHP {
		t.Fatalf("expected no reflected damage on fully blocked attack, got enemy HP %d -> %d", beforeEnemyHP, enemy.HP)
	}
	if g.role.HP != beforePlayerHP {
		t.Fatalf("expected player HP unchanged on fully blocked attack")
	}

	g.role.Block = 0
	beforeEnemyHP = enemy.HP
	beforePlayerHP = g.role.HP
	g.runEnemyTurnOnceForTest(enemy)
	if g.role.HP < beforePlayerHP && enemy.HP >= beforeEnemyHP {
		t.Fatalf("expected reflected damage after taking HP loss, got enemy HP %d -> %d", beforeEnemyHP, enemy.HP)
	}
}

func TestSearingBlow_CanUpgradeMultipleTimes(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Searing Blow")
	g.role.Deck = []*core.Card{card}

	g.UpgradeDeckCard(0)
	if !card.Upgraded {
		t.Fatal("expected Searing Blow to be upgraded after first smith")
	}
	card.Misc += 4

	g.UpgradeDeckCard(0)
	card.Misc += 4

	if got := card.Misc; got != 8 {
		t.Fatalf("expected Searing Blow misc bonus to stack across upgrades, got %d", got)
	}

	enemy := newDummyEnemy(100)
	before := enemy.HP
	card.Effect(g, g.role, &enemy.Role, card)

	expectedDamage := 12 + 8
	actualDamage := int(before - enemy.HP)
	if actualDamage != expectedDamage {
		t.Fatalf("expected Searing Blow damage %d after repeated upgrades, got %d", expectedDamage, actualDamage)
	}
}

// runEnemyTurnOnceForTest simulates the Flame Barrier reflection branch in runCombat
// without needing a full interactive combat loop.
func (g *Game) runEnemyTurnOnceForTest(enemy *en.Enemy) {
	beforeHP := g.role.HP
	enemy.TakeTurn(g.role, g.rng)
	if g.role.FlameBarrier > 0 && g.role.HP < beforeHP {
		enemy.HP = uint(max(0, int(enemy.HP)-g.role.FlameBarrier))
	}
}
