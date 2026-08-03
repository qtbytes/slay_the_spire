package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

func TestInitCombat_ResetsCombatOnlyBuffsAndDebuffs(t *testing.T) {
	g, _ := newTestGame(t)

	g.player.Block = 9
	g.player.AddPower(core.PowerFrail, 2)
	g.player.AddPower(core.PowerWeak, 3)
	g.player.AddPower(core.PowerVulnerable, 4)
	g.player.AddPower(core.PowerRitual, 5)
	g.player.AddPower(core.PowerEntangle, 1)
	g.player.Strength = 7
	g.player.Dexterity = 2
	g.player.Focus = 3
	g.player.AddPower(core.PowerLoseStrength, 2)
	g.player.CannotDrawThisTurn = true
	g.player.HPLossesThisCombat = 11
	g.player.ArmamentsAllThisCombat = true
	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.AddPower(core.PowerCombust, 5)
	g.player.AddPower(core.PowerMetallicize, 4)
	g.player.AddPower(core.PowerFeelNoPain, 3)
	g.player.AddPower(core.PowerFireBreathing, 6)
	g.player.AddPower(core.PowerFlameBarrier, 4)
	g.player.AddPower(core.PowerRage, 3)
	g.player.AddPower(core.PowerRupture, 2)
	g.player.AddPower(core.PowerEvolve, 1)
	g.player.AddPower(core.PowerJuggernaut, 7)
	g.player.AddPower(core.PowerDemonForm, 2)
	g.player.AddPower(core.PowerBerserk, 1)
	g.player.AddPower(core.PowerDoubleTap, 1)
	g.player.Barricade = true
	g.player.AddPower(core.PowerBrutality, 1)
	g.player.Corruption = true
	g.player.OnCardExhausted = func() {}
	g.player.OnCardDrawn = func(*core.Card) {}
	g.player.OnGainBlock = func(uint) {}
	g.player.OnLoseHP = func(int) {}
	g.player.OnAttacked = func(int) {}

	g.initCombat()

	if g.player.Block != 0 {
		t.Fatalf("expected Block reset to 0, got %d", g.player.Block)
	}
	if g.player.PowerAmount(core.PowerFrail) != 0 || g.player.PowerAmount(core.PowerWeak) != 0 || g.player.PowerAmount(core.PowerVulnerable) != 0 {
		t.Fatalf("expected Frail/Weak/Vulnerable reset, got frail=%d weak=%d vulnerable=%d", g.player.PowerAmount(core.PowerFrail), g.player.PowerAmount(core.PowerWeak), g.player.PowerAmount(core.PowerVulnerable))
	}
	if g.player.PowerAmount(core.PowerRitual) != 0 || g.player.PowerAmount(core.PowerEntangle) != 0 {
		t.Fatalf("expected Ritual/Entangle reset, got ritual=%d entangle=%d", g.player.PowerAmount(core.PowerRitual), g.player.PowerAmount(core.PowerEntangle))
	}
	if g.player.Strength != 0 || g.player.Dexterity != 0 || g.player.Focus != 0 {
		t.Fatalf("expected Strength/Dexterity/Focus reset, got str=%d dex=%d focus=%d", g.player.Strength, g.player.Dexterity, g.player.Focus)
	}
	if g.player.PowerAmount(core.PowerLoseStrength) != 0 || g.player.CannotDrawThisTurn {
		t.Fatalf("expected temp combat state reset, got loseStrength=%d cannotDraw=%v", g.player.PowerAmount(core.PowerLoseStrength), g.player.CannotDrawThisTurn)
	}
	if g.player.HPLossesThisCombat != 0 || g.player.ArmamentsAllThisCombat {
		t.Fatalf("expected combat bookkeeping reset, got hpTaken=%d armamentsAll=%v", g.player.HPLossesThisCombat, g.player.ArmamentsAllThisCombat)
	}
	if g.player.PowerAmount(core.PowerDarkEmbrace) != 0 || g.player.PowerAmount(core.PowerCombust) != 0 || g.player.PowerAmount(core.PowerMetallicize) != 0 {
		t.Fatalf("expected power counters reset, got darkEmbrace=%d combust=%d metallicize=%d", g.player.PowerAmount(core.PowerDarkEmbrace), g.player.PowerAmount(core.PowerCombust), g.player.PowerAmount(core.PowerMetallicize))
	}
	if g.player.PowerAmount(core.PowerFeelNoPain) != 0 || g.player.PowerAmount(core.PowerFireBreathing) != 0 || g.player.PowerAmount(core.PowerFlameBarrier) != 0 {
		t.Fatalf("expected reactive powers reset, got feelNoPain=%d fireBreathing=%d flameBarrier=%d", g.player.PowerAmount(core.PowerFeelNoPain), g.player.PowerAmount(core.PowerFireBreathing), g.player.PowerAmount(core.PowerFlameBarrier))
	}
	if g.player.PowerAmount(core.PowerRage) != 0 || g.player.PowerAmount(core.PowerRupture) != 0 || g.player.PowerAmount(core.PowerEvolve) != 0 || g.player.PowerAmount(core.PowerJuggernaut) != 0 {
		t.Fatalf("expected scaling powers reset, got rage=%d rupture=%d evolve=%d juggernaut=%d", g.player.PowerAmount(core.PowerRage), g.player.PowerAmount(core.PowerRupture), g.player.PowerAmount(core.PowerEvolve), g.player.PowerAmount(core.PowerJuggernaut))
	}
	if g.player.PowerAmount(core.PowerDemonForm) != 0 || g.player.PowerAmount(core.PowerBerserk) != 0 || g.player.PowerAmount(core.PowerDoubleTap) != 0 {
		t.Fatalf("expected turn powers reset, got demonForm=%d berserk=%d doubleTap=%d", g.player.PowerAmount(core.PowerDemonForm), g.player.PowerAmount(core.PowerBerserk), g.player.PowerAmount(core.PowerDoubleTap))
	}
	if len(g.player.Powers) != 0 {
		t.Fatalf("expected all powers cleared on reset, got %d", len(g.player.Powers))
	}
	if g.player.Barricade || g.player.HasPower(core.PowerBrutality) || g.player.Corruption {
		t.Fatalf("expected stance booleans reset, got barricade=%v brutality=%v corruption=%v", g.player.Barricade, g.player.HasPower(core.PowerBrutality), g.player.Corruption)
	}
	if g.player.OnDebuffApplied == nil {
		t.Fatalf("expected combat hooks reinstalled after initCombat")
	}
	if g.player.PowerAmount(core.PowerJuggernaut) != 0 {
		t.Fatalf("expected Juggernaut power cleared on reset, got %d", g.player.PowerAmount(core.PowerJuggernaut))
	}
}

func mustStatusCard(t *testing.T, catalog *cards.Catalog, name string) *core.Card {
	t.Helper()
	data, ok := core.FindCard(catalog.Statuses, name)
	if !ok {
		t.Fatalf("missing status card %q", name)
	}
	return core.NewCard(data, core.ResolveCardEffect(name))
}

func TestArmaments_UpgradeForCombatOnlyOnChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	armaments := mustIroncladCard(t, catalog, "Armaments")
	strike := mustIroncladCard(t, catalog, "Strike")
	status := core.MakeWound()
	curse := core.MakeInjury()

	g.player.Hand = []*core.Card{strike, status, curse}
	g.queuedInputs = []uint{1}

	armaments.Effect(g, g.player, nil, armaments)

	if !strike.CombatUpgrade {
		t.Fatal("expected chosen Strike to gain combat-only upgrade")
	}
	if strike.Upgraded {
		t.Fatal("expected chosen Strike not to gain permanent upgrade")
	}
	if !strings.Contains(strike.DescPlus, "Deal 9 damage.") {
		t.Fatal("expected Strike+ description to be available for combat-only upgrade")
	}
	if status.CombatUpgrade {
		t.Fatal("expected status card not to gain combat-only upgrade")
	}
	if curse.CombatUpgrade {
		t.Fatal("expected curse card not to gain combat-only upgrade")
	}

	g.initCombat()

	if strike.CombatUpgrade {
		t.Fatal("expected combat-only upgrade to clear after combat reset")
	}
	if strike.Upgraded {
		t.Fatal("expected Strike to remain permanently unupgraded after combat")
	}
}

// A rest-of-combat upgrade (Armaments) must change the card's effect values, not
// just its name/cost — otherwise a "Strike+" would still deal base damage.
func TestCombatUpgrade_UsesUpgradedEffectValues(t *testing.T) {
	g, catalog := newTestGame(t)
	strike := mustIroncladCard(t, catalog, "Strike")

	if info, ok := core.AttackPreview(g.player, strike); !ok || info.PerHit != 6 {
		t.Fatalf("unupgraded Strike per-hit = %d (ok=%v), want 6", info.PerHit, ok)
	}

	strike.UpgradeForCombat()
	if strike.Upgraded {
		t.Fatal("precondition: combat upgrade must not set the permanent Upgraded flag")
	}
	if info, ok := core.AttackPreview(g.player, strike); !ok || info.PerHit != 9 {
		t.Fatalf("combat-upgraded Strike per-hit = %d (ok=%v), want 9", info.PerHit, ok)
	}
	if got := strike.EffectiveCost(); got != strike.CostPlus {
		t.Fatalf("combat-upgraded Strike cost = %d, want upgraded cost %d", got, strike.CostPlus)
	}
}

// Every effect must read the card's effective upgrade state, so a card upgraded
// for the rest of combat hits for its upgraded numbers, not its base ones.
func TestCombatUpgrade_DrivesHandRolledUpgradeChecks(t *testing.T) {
	g, catalog := newTestGame(t)
	twin := mustIroncladCard(t, catalog, "Twin Strike")
	twin.UpgradeForCombat()
	foe := newDummyEnemy(40)
	g.foes = []*en.Enemy{foe}

	twin.Effect(g, g.player, &foe.Combatant, twin)

	if got := foe.HP; got != 40-14 {
		t.Fatalf("expected combat-upgraded Twin Strike to deal 7 twice, got HP %d", got)
	}
}

// A combat-upgraded card must read as upgraded everywhere it is listed, not only
// in the hand: selection menus (discard, exhaust, Armaments) share this renderer.
func TestCombatUpgrade_ShowsUpgradedNameAndDescInMenus(t *testing.T) {
	_, catalog := newTestGame(t)
	strike := mustIroncladCard(t, catalog, "Strike")
	strike.UpgradeForCombat()

	if got := cardMenuName(strike); got != "Strike+" {
		t.Fatalf("expected combat-upgraded Strike to render as %q, got %q", "Strike+", got)
	}
	if got := cardMenuDesc(strike); !strings.Contains(got, "Deal 9 damage.") {
		t.Fatalf("expected combat-upgraded Strike to show its upgraded description, got %q", got)
	}
}

// Armaments' upgrade is mandatory: the menu lists only cards the upgrade can
// actually affect, with no Skip option.
func TestArmaments_UpgradeMenuOffersOnlyUpgradeableCardsAndNoSkip(t *testing.T) {
	g, catalog := newTestGame(t)
	armaments := mustIroncladCard(t, catalog, "Armaments")
	strike := mustIroncladCard(t, catalog, "Strike")
	upgradedDefend := mustIroncladCard(t, catalog, "Defend")
	upgradedDefend.Upgrade()
	bash := mustIroncladCard(t, catalog, "Bash")

	g.player.Hand = []*core.Card{strike, core.MakeWound(), upgradedDefend, bash}
	g.queuedInputs = []uint{2}

	out := captureStdout(t, func() { armaments.Effect(g, g.player, nil, armaments) })

	if strings.Contains(out, "Skip") {
		t.Fatalf("expected no Skip option in the Armaments upgrade menu, got:\n%s", out)
	}
	if strings.Contains(out, "Wound") || strings.Contains(out, "Defend") {
		t.Fatalf("expected only upgradeable cards to be listed, got:\n%s", out)
	}
	// Choice 2 is Bash — the second *upgradeable* card, not the second in hand.
	if !bash.CombatUpgrade {
		t.Fatal("expected the second listed card (Bash) to be combat-upgraded")
	}
	if strike.CombatUpgrade {
		t.Fatal("expected Strike not to be upgraded")
	}
}

func TestArmaments_NoUpgradeableCardsSkipsThePrompt(t *testing.T) {
	g, catalog := newTestGame(t)
	armaments := mustIroncladCard(t, catalog, "Armaments")
	status := core.MakeWound()
	curse := core.MakeInjury()

	g.player.Hand = []*core.Card{status, curse}

	out := captureStdout(t, func() { armaments.Effect(g, g.player, nil, armaments) })

	if strings.Contains(out, "Upgrade a card in your hand") {
		t.Fatalf("expected no upgrade prompt when nothing in hand can be upgraded, got:\n%s", out)
	}
	if got := g.player.Block; got != 5 {
		t.Fatalf("expected Armaments to still grant 5 Block, got %d", got)
	}
}

func TestArmamentsPlus_UpgradesOnlyPlayableCardsForCombat(t *testing.T) {
	g, catalog := newTestGame(t)
	armaments := mustIroncladCard(t, catalog, "Armaments")
	armaments.Upgrade()
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	status := core.MakeBurn()
	curse := core.MakeInjury()

	g.player.Hand = []*core.Card{strike, defend, status, curse}

	armaments.Effect(g, g.player, nil, armaments)

	if !strike.CombatUpgrade || !defend.CombatUpgrade {
		t.Fatal("expected Armaments+ to combat-upgrade normal playable cards in hand")
	}
	if strike.Upgraded || defend.Upgraded {
		t.Fatal("expected Armaments+ not to permanently upgrade cards")
	}
	if status.CombatUpgrade {
		t.Fatal("expected Armaments+ not to upgrade status cards")
	}
	if curse.CombatUpgrade {
		t.Fatal("expected Armaments+ not to upgrade curse cards")
	}

	g.initCombat()

	if strike.CombatUpgrade || defend.CombatUpgrade {
		t.Fatal("expected initCombat to clear combat-only upgrades")
	}
	if strike.Upgraded || defend.Upgraded {
		t.Fatal("expected cards to remain permanently unupgraded after combat reset")
	}
}

func TestInfernalBlade_AddsZeroCostAttackToHand(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Infernal Blade")

	if len(g.player.Hand) != 0 {
		t.Fatalf("expected empty hand, got %d cards", len(g.player.Hand))
	}

	card.Effect(g, g.player, nil, card)

	if len(g.player.Hand) != 1 {
		t.Fatalf("expected 1 generated attack in hand, got %d", len(g.player.Hand))
	}
	if g.player.Hand[0].Type != core.TypeAttack {
		t.Fatalf("expected generated card to be Attack, got %s", g.player.Hand[0].Type)
	}
	if got := g.player.Hand[0].EffectiveCost(); got != 0 {
		t.Fatalf("expected generated attack to cost 0 this turn, got %d", got)
	}
}

// Blood for Blood is 1 Energy cheaper for each *time* its owner has lost HP,
// however much came off and whatever took it — an enemy's attack counts the
// same as an Offering.
func TestBloodForBlood_CostFallsOncePerTimeHPIsLost(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Blood for Blood")
	g.player.Hand = []*core.Card{card}

	if got := card.EffectiveCost(); got != 4 {
		t.Fatalf("expected initial Blood for Blood cost 4, got %d", got)
	}

	// A card's HP cost: one time, whatever the size.
	g.loseHPFromCard(1)
	if got := card.EffectiveCost(); got != 3 {
		t.Fatalf("expected cost 3 after one HP loss, got %d", got)
	}

	// An enemy's attack: also one time, and the bug this rules out — a fight
	// that had taken 26 HP off the player left the card at its printed 4.
	foe := newDummyEnemy(50)
	foe.DealDamage(&g.player.Combatant, 18)
	if got := card.EffectiveCost(); got != 2 {
		t.Fatalf("expected an enemy attack to make Blood for Blood cheaper, got %d", got)
	}

	// A big loss is still one time, not one per HP.
	g.loseHPFromCard(9)
	if got := card.EffectiveCost(); got != 1 {
		t.Fatalf("expected 9 HP lost at once to count once, got %d", got)
	}

	g.loseHPFromCard(1)
	g.loseHPFromCard(1)
	if got := card.EffectiveCost(); got != 0 {
		t.Fatalf("expected the cost floored at 0, got %d", got)
	}

	g.initCombat()
	card = mustIroncladCard(t, catalog, "Blood for Blood")
	if got := card.EffectiveCost(); got != 4 {
		t.Fatalf("expected Blood for Blood cost to reset each combat, got %d", got)
	}
}

// Every hit of a multi-hit attack that reaches HP is its own time, so a
// three-stab turn knocks three Energy off.
func TestBloodForBlood_CountsEachHitOfAMultiHitAttack(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Blood for Blood")
	g.player.Hand = []*core.Card{card}

	foe := newDummyEnemy(50)
	foe.BeginAttackSequence()
	for range 3 {
		foe.DealDamage(&g.player.Combatant, 4)
	}
	foe.EndAttackSequence()

	if got := card.EffectiveCost(); got != 1 {
		t.Fatalf("expected 3 hits to bring the cost to 1, got %d", got)
	}
}

// A hit Block soaks whole costs no HP, so it does not make the card cheaper.
func TestBloodForBlood_BlockedHitDoesNotCheapenIt(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Blood for Blood")
	g.player.Hand = []*core.Card{card}
	g.player.Block = 20

	foe := newDummyEnemy(50)
	foe.DealDamage(&g.player.Combatant, 8)

	if got := card.EffectiveCost(); got != 4 {
		t.Fatalf("expected a fully blocked hit to leave the cost at 4, got %d", got)
	}
}

// The discount follows the card into whatever pile it is sitting in, and comes
// off what the card is printed at — an upgraded copy starts from 3, not 4.
func TestBloodForBlood_UpgradedCopyDiscountsFromItsOwnPrintedCost(t *testing.T) {
	g, catalog := newTestGame(t)
	hand := mustIroncladCard(t, catalog, "Blood for Blood")
	drawn := mustIroncladCard(t, catalog, "Blood for Blood")
	drawn.Upgrade()
	discarded := mustIroncladCard(t, catalog, "Blood for Blood")
	g.player.Hand = []*core.Card{hand}
	g.player.DrawPile = []*core.Card{drawn}
	g.player.DiscardPile = []*core.Card{discarded}

	if got := drawn.EffectiveCost(); got != 3 {
		t.Fatalf("expected Blood for Blood+ to be printed at 3, got %d", got)
	}

	g.loseHPFromCard(2)

	if got := hand.EffectiveCost(); got != 3 {
		t.Fatalf("hand copy: expected 3, got %d", got)
	}
	if got := drawn.EffectiveCost(); got != 2 {
		t.Fatalf("upgraded draw-pile copy: expected 3-1=2, got %d", got)
	}
	if got := discarded.EffectiveCost(); got != 3 {
		t.Fatalf("discard-pile copy: expected 3, got %d", got)
	}
}

// Confusion prices the card as it is drawn, and bleeding comes off *that* price:
// the discount is 1 less than what the card costs, not "printed 4, less the
// losses". The bug this rules out is a Snecko roll being thrown away by the
// first HP lost — a Blood for Blood sitting at 0 was repriced to 3 by the very
// Hemokinesis that was supposed to make it cheaper.
func TestBloodForBlood_DiscountsTheConfusedRollRatherThanReplacingIt(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Blood for Blood")
	card.RandomizeCostForCombat(1) // what Confusion does on the draw
	g.player.Hand = []*core.Card{card}

	if got := card.EffectiveCost(); got != 1 {
		t.Fatalf("expected the Confusion roll of 1 to stand, got %d", got)
	}

	g.loseHPFromCard(1)
	if got := card.EffectiveCost(); got != 0 {
		t.Fatalf("expected the roll of 1 to fall to 0 on the first loss, got %d", got)
	}

	// Already free: the loss is not owed back to the card.
	g.loseHPFromCard(1)
	if got := card.EffectiveCost(); got != 0 {
		t.Fatalf("expected a card already at 0 to stay there, got %d", got)
	}
}

// The same rule for a price a card effect set: Madness makes it free for the
// combat, and bleeding cannot undo that.
func TestBloodForBlood_DiscountDoesNotUndoACostAnEffectSet(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Blood for Blood")
	card.SetCombatCost(0)
	g.player.Hand = []*core.Card{card}

	g.loseHPFromCard(1)

	if got := card.EffectiveCost(); got != 0 {
		t.Fatalf("expected the card to stay free, got %d", got)
	}
}

func TestSentinel_GrantsEnergyWhenExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Sentinel")
	g.player.Hand = []*core.Card{card}
	g.player.Energy = 0

	exhausted := g.ExhaustHandCard(0)
	if exhausted == nil {
		t.Fatal("expected card to be exhausted")
	}
	if got := g.player.Energy; got != 2 {
		t.Fatalf("expected Sentinel to grant 2 energy, got %d", got)
	}
}

func TestSentinelPlus_GrantsThreeEnergyWhenExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Sentinel")
	card.Upgrade()
	g.player.Hand = []*core.Card{card}
	g.player.Energy = 0

	exhausted := g.ExhaustHandCard(0)
	if exhausted == nil {
		t.Fatal("expected card to be exhausted")
	}
	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Sentinel+ to grant 3 energy, got %d", got)
	}
}

func TestCorruption_MakesSkillsFreeAndExhaust(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Shrug It Off")
	g.player.Hand = []*core.Card{card}
	g.player.Energy = 3
	g.player.Corruption = true

	g.playCard(0)

	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Corruption to make skill cost 0, got energy %d", got)
	}
	if len(g.player.ExhaustPile) != 1 || g.player.ExhaustPile[0].Name != "Shrug It Off" {
		t.Fatalf("expected Shrug It Off to be exhausted under Corruption")
	}
}

// The hand has to read as what Corruption will actually do: free Skills that
// exhaust. It showed the printed cost and no warning, and marked an affordable
// card unaffordable when the pool was low.
func TestCorruption_HandShowsSkillsAsFreeAndExhausting(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(g.rng)}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Shrug It Off"),   // a plain Skill
		mustColorlessCard(t, catalog, "Transmutation"), // an X-cost Skill
		mustIroncladCard(t, catalog, "Strike"),         // not a Skill
	}
	g.player.Energy = 0
	g.player.Corruption = true

	out := captureStdout(t, func() { g.printCombatState() })

	if !strings.Contains(out, "  1. [0] Shrug It Off") {
		t.Fatalf("expected the Skill to be priced at 0, got:\n%s", out)
	}
	if !strings.Contains(out, "Gain 8 Block. Draw 1 card. Exhaust.") {
		t.Fatalf("expected the Skill to warn that it exhausts, got:\n%s", out)
	}
	// X-cost Skills are the exception Corruption does not pay for.
	if !strings.Contains(out, "[X] Transmutation") {
		t.Fatalf("expected the X-cost Skill to keep its cost, got:\n%s", out)
	}
	if !strings.Contains(out, "! 3. [1] Strike") {
		t.Fatalf("expected the Attack to be untouched and unaffordable at 0 energy, got:\n%s", out)
	}
}

func TestHavoc_PlaysTopCardAndExhaustsIt(t *testing.T) {
	g, catalog := newTestGame(t)
	havoc := mustIroncladCard(t, catalog, "Havoc")
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	enemy := newDummyEnemy(20)

	g.foes = []*en.Enemy{enemy}
	g.player.Hand = []*core.Card{havoc}
	g.player.DrawPile = []*core.Card{defend, strike}
	g.player.Energy = 3

	g.playCard(0)

	// Havoc's own 1 is the whole bill: the card it turns up is free.
	if got := g.player.Energy; got != 2 {
		t.Fatalf("expected only Havoc's own cost spent, energy 3 -> %d", got)
	}
	if got := enemy.HP; got != 14 {
		t.Fatalf("expected Havoc to play top Strike for 6 damage, got enemy HP %d", got)
	}
	if got := len(g.player.DrawPile); got != 1 {
		t.Fatalf("expected Havoc to remove only the top card from draw pile, got %d cards", got)
	}
	if got := g.player.DrawPile[0].Name; got != "Defend" {
		t.Fatalf("expected remaining draw pile card to be Defend, got %q", got)
	}
	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected only the played top card to exhaust, got %d exhausted cards", got)
	}
	if got := g.player.ExhaustPile[0].Name; got != "Strike" {
		t.Fatalf("expected top card Strike to exhaust, got %q", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected Havoc itself to go to discard pile, got %d cards", got)
	}
	if got := g.player.DiscardPile[0].Name; got != "Havoc" {
		t.Fatalf("expected Havoc to go to discard after resolving, got %q", got)
	}
}

func TestHeadbutt_PutsChosenDiscardOnTrueTopOfDrawPile(t *testing.T) {
	g, catalog := newTestGame(t)
	headbutt := mustIroncladCard(t, catalog, "Headbutt")
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	enemy := newDummyEnemy(30)

	g.foes = []*en.Enemy{enemy}
	g.player.DiscardPile = []*core.Card{strike}
	g.player.DrawPile = []*core.Card{defend}

	headbutt.Effect(g, g.player, &enemy.Combatant, headbutt)

	if got := len(g.player.DrawPile); got != 2 {
		t.Fatalf("expected Headbutt to add one card to draw pile, got %d cards", got)
	}
	if got := g.player.DrawPile[len(g.player.DrawPile)-1].Name; got != "Strike" {
		t.Fatalf("expected Strike on true top of draw pile, got %q", got)
	}
	if got := g.player.DrawPile[0].Name; got != "Defend" {
		t.Fatalf("expected existing bottom card Defend to remain below top card, got %q", got)
	}
}

func TestWarcry_PutsChosenHandCardOnTrueTopOfDrawPile(t *testing.T) {
	g, catalog := newTestGame(t)
	warcry := mustIroncladCard(t, catalog, "Warcry")
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	bash := mustIroncladCard(t, catalog, "Bash")

	g.player.Hand = []*core.Card{strike, defend}
	g.player.DrawPile = []*core.Card{bash}
	g.queuedInputs = []uint{1}

	warcry.Effect(g, g.player, nil, warcry)

	if got := len(g.player.DrawPile); got != 1 {
		t.Fatalf("expected Warcry to leave one card in draw pile after drawing 1, got %d cards", got)
	}
	if got := g.player.DrawPile[len(g.player.DrawPile)-1].Name; got != "Strike" {
		t.Fatalf("expected chosen Strike on true top of draw pile, got %q", got)
	}
}

func TestDarkEmbraceAndFeelNoPain_TriggerWhenCardExhausts(t *testing.T) {
	g, catalog := newTestGame(t)
	burningPact := mustIroncladCard(t, catalog, "Burning Pact")
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	bash := mustIroncladCard(t, catalog, "Bash")

	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.AddPower(core.PowerFeelNoPain, 3)
	g.player.Hand = []*core.Card{strike}
	g.player.DrawPile = []*core.Card{defend, defend, bash}
	g.queuedInputs = []uint{1}

	burningPact.Effect(g, g.player, nil, burningPact)

	if got := g.player.Block; got != 3 {
		t.Fatalf("expected Feel No Pain to grant 3 Block on exhaust, got %d", got)
	}
	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected Dark Embrace plus Burning Pact draw to leave 2 cards in hand, got %d", got)
	}
	if got := g.player.Hand[0].Name; got != "Bash" {
		t.Fatalf("expected first drawn card to be Bash from top of draw pile, got %q", got)
	}
	if got := g.player.Hand[1].Name; got != "Defend" {
		t.Fatalf("expected second drawn card to be Defend, got %q", got)
	}
	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected exhausted card recorded once, got %d cards", got)
	}
}

func TestPerfectedStrike_CountsStrikeCardsOnceAcrossCombatPiles(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Perfected Strike")
	enemy := newDummyEnemy(50)

	strike1 := mustIroncladCard(t, catalog, "Strike")
	strike2 := mustIroncladCard(t, catalog, "Strike")
	strike3 := mustIroncladCard(t, catalog, "Strike")
	strike4 := mustIroncladCard(t, catalog, "Strike")
	strike5 := mustIroncladCard(t, catalog, "Strike")

	g.foes = []*en.Enemy{enemy}
	g.player.Deck = []*core.Card{strike1, strike2, strike3, strike4, strike5, card}
	g.player.Hand = []*core.Card{card, strike1}
	g.player.DrawPile = []*core.Card{strike2, strike3}
	g.player.DiscardPile = []*core.Card{strike4}
	g.player.ExhaustPile = []*core.Card{strike5}

	card.Effect(g, g.player, &enemy.Combatant, card)

	if got := enemy.HP; got != 32 {
		t.Fatalf("expected Perfected Strike to deal 18 damage with 6 Strike cards total, got enemy HP %d", got)
	}
}

func TestFeed_FatalRaisesMaxHP(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Feed")
	enemy := newDummyEnemy(10)

	g.foes = []*en.Enemy{enemy}
	beforeMax := g.player.MAX_HP
	beforeHP := g.player.HP

	hpBefore, blockBefore := enemy.HP, enemy.Block
	g.player.DealDamage(&enemy.Combatant, 10)
	g.RecordAttackResult(&enemy.Combatant, hpBefore, enemy.HP, blockBefore)
	if !g.LastAttackWasFatal() {
		t.Fatal("expected fatal attack bookkeeping to be true")
	}

	enemy = newDummyEnemy(10)
	g.foes = []*en.Enemy{enemy}
	card.Effect(g, g.player, &enemy.Combatant, card)

	if g.player.MAX_HP != beforeMax+3 {
		t.Fatalf("expected Feed to raise max HP by 3, got %d -> %d", beforeMax, g.player.MAX_HP)
	}
	if g.player.HP != beforeHP+3 {
		t.Fatalf("expected Feed to heal current HP by 3 max-hp gain, got %d -> %d", beforeHP, g.player.HP)
	}
}

// Fatal means a non-minion kill, so Feed cannot fatten on summoned help.
// https://slay-the-spire.fandom.com/wiki/Minion
func TestFeed_IsNotFatalOnAMinion(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Feed")
	minion := newDummyEnemy(5)
	minion.Minion = true
	g.foes = []*en.Enemy{minion, newDummyEnemy(50)}

	beforeMax := g.player.MAX_HP
	card.Effect(g, g.player, &minion.Combatant, card)

	if minion.HP != 0 {
		t.Fatalf("expected Feed to kill the 5 HP minion, got %d HP", minion.HP)
	}
	if g.player.MAX_HP != beforeMax {
		t.Fatalf("expected no Max HP from a minion kill, got %d -> %d", beforeMax, g.player.MAX_HP)
	}
}

// An enemy its kin will haul back up has not been killed. A Darkling at 0 HP
// with a Darkling still standing is Half-Dead — it keeps its place in the
// line-up and gets up again — so Feed is owed nothing for putting it there.
func TestFeed_IsNotFatalOnAnEnemyItsKinRevive(t *testing.T) {
	g, catalog := newTestGame(t)
	feed := mustIroncladCard(t, catalog, "Feed")

	dying, standing := newDummyEnemy(5), newDummyEnemy(50)
	g.foes = []*en.Enemy{dying, standing}
	for _, d := range g.foes {
		d.Allies = &g.foes
		d.Undying = func(e *en.Enemy) bool {
			for _, ally := range g.foes {
				if ally != e && ally.HP > 0 {
					return true
				}
			}
			return false
		}
	}

	beforeMax := g.player.MAX_HP
	captureStdout(t, func() { feed.Effect(g, g.player, &dying.Combatant, feed) })

	if dying.HP != 0 {
		t.Fatalf("expected Feed to put the 5 HP enemy down, got %d HP", dying.HP)
	}
	if g.LastAttackWasFatal() {
		t.Fatal("expected an enemy that gets back up not to count as a kill")
	}
	if g.player.MAX_HP != beforeMax {
		t.Fatalf("expected no Max HP from a Half-Dead enemy, got %d -> %d", beforeMax, g.player.MAX_HP)
	}

	// The last of them is a real kill, and pays.
	standing.HP = 0
	dying.HP = 5
	captureStdout(t, func() { feed.Effect(g, g.player, &dying.Combatant, feed) })

	if !g.LastAttackWasFatal() {
		t.Fatal("expected the last of them to be a kill")
	}
	if g.player.MAX_HP != beforeMax+3 {
		t.Fatalf("expected Feed to pay for the last one, got %d -> %d", beforeMax, g.player.MAX_HP)
	}
}

// TestFeed_NonFatalAfterPriorKillDoesNotRaiseMaxHP guards the stale-flag bug:
// after a prior fatal attack, playing Feed on a target it does NOT kill must not
// raise Max HP. It records its own hit rather than reading LastAttackFatal.
func TestFeed_NonFatalAfterPriorKillDoesNotRaiseMaxHP(t *testing.T) {
	g, catalog := newTestGame(t)
	feed := mustIroncladCard(t, catalog, "Feed")

	// Kill a first enemy so LastAttackFatal is left true.
	dead := newDummyEnemy(6)
	g.foes = []*en.Enemy{dead}
	hpBefore, blockBefore := dead.HP, dead.Block
	g.player.DealDamage(&dead.Combatant, 10)
	g.RecordAttackResult(&dead.Combatant, hpBefore, dead.HP, blockBefore)
	if !g.LastAttackWasFatal() {
		t.Fatal("setup: expected the first kill to leave a fatal flag")
	}

	// Feed a healthy enemy it cannot kill.
	tanky := newDummyEnemy(100)
	g.foes = []*en.Enemy{tanky}
	beforeMax := g.player.MAX_HP
	feed.Effect(g, g.player, &tanky.Combatant, feed)

	if g.player.MAX_HP != beforeMax {
		t.Fatalf("expected no Max HP gain when Feed does not kill, got %d -> %d", beforeMax, g.player.MAX_HP)
	}
}

// TestHeavyBlade_ScalesStrengthByThree pins the fix for the double-count: the
// reference is 14 + 3×Strength (unupgraded), not 14 + 4×Strength.
func TestHeavyBlade_ScalesStrengthByThree(t *testing.T) {
	g, catalog := newTestGame(t)
	heavyBlade := mustIroncladCard(t, catalog, "Heavy Blade")
	enemy := newDummyEnemy(100)
	g.foes = []*en.Enemy{enemy}
	g.player.Strength = 4

	heavyBlade.Effect(g, g.player, &enemy.Combatant, heavyBlade)

	if got := enemy.HP; got != 100-(14+3*4) {
		t.Fatalf("expected Heavy Blade to deal 14 + 3*Str = 26 (HP -> 74), got %d", got)
	}
}

func TestReaper_HealsOnlyUnblockedDamage(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Reaper")

	e1 := newDummyEnemy(20)
	e2 := newDummyEnemy(20)
	e2.Block = 10
	g.foes = []*en.Enemy{e1, e2}

	g.player.HP = 40
	g.player.MAX_HP = 80

	card.Effect(g, g.player, nil, card)

	// Reaper deals 4 to all enemies:
	// e1 takes 4 HP loss, e2 takes 0 HP loss because block absorbs it.
	if got := g.player.HP; got != 44 {
		t.Fatalf("expected Reaper to heal 4 HP from unblocked damage only, got HP %d", got)
	}
}

func TestFlameBarrier_ReflectsWhenAttackedEvenIfFullyBlocked(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Flame Barrier")
	enemy := newDummyEnemy(40)
	g.foes = []*en.Enemy{enemy}
	g.currentEnemyAttacker = enemy

	card.Effect(g, g.player, nil, card)
	if g.player.PowerAmount(core.PowerFlameBarrier) != 4 {
		t.Fatalf("expected Flame Barrier thorns 4, got %d", g.player.PowerAmount(core.PowerFlameBarrier))
	}

	// Flame Barrier should trigger on being attacked, even if all damage is blocked.
	g.player.Block = 999
	beforeEnemyHP := enemy.HP
	beforePlayerHP := g.player.HP
	g.player.TriggerAttacked(&enemy.Combatant)
	if enemy.HP >= beforeEnemyHP {
		t.Fatalf("expected reflected damage on blocked attack, got enemy HP %d -> %d", beforeEnemyHP, enemy.HP)
	}
	if g.player.HP != beforePlayerHP {
		t.Fatalf("expected player HP unchanged on fully blocked attack")
	}

	// It should also reflect when the attack deals HP damage.
	g.player.Block = 0
	beforeEnemyHP = enemy.HP
	g.player.TriggerAttacked(&enemy.Combatant)
	if enemy.HP >= beforeEnemyHP {
		t.Fatalf("expected reflected damage after unblocked attack, got enemy HP %d -> %d", beforeEnemyHP, enemy.HP)
	}
}

func TestSearingBlow_CanUpgradeMultipleTimes(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Searing Blow")
	g.player.Deck = []*core.Card{card}

	// Each upgrade is worth one more damage than the last: +4, +5, +6.
	for level, wantMisc := range []int{4, 9, 15} {
		g.UpgradeDeckCard(0)
		if got := card.Misc; got != wantMisc {
			t.Fatalf("expected cumulative bonus %d after upgrade %d, got %d", wantMisc, level+1, got)
		}
		if got := core.SearingBlowLevel(card); got != level+1 {
			t.Fatalf("expected upgrade level %d, got %d", level+1, got)
		}
		if got := core.SearingBlowDamage(card); got != 12+wantMisc {
			t.Fatalf("expected damage %d at level %d, got %d", 12+wantMisc, level+1, got)
		}
	}

	enemy := newDummyEnemy(200)
	g.foes = []*en.Enemy{enemy}

	baseDamage := 12
	expectedDamage := baseDamage + card.Misc
	hpBefore, blockBefore := enemy.HP, enemy.Block
	g.player.DealDamage(&enemy.Combatant, uint(expectedDamage))
	g.RecordAttackResult(&enemy.Combatant, hpBefore, enemy.HP, blockBefore)

	actualDamage := int(hpBefore - enemy.HP)
	if actualDamage != expectedDamage {
		t.Fatalf("expected Searing Blow damage %d after repeated upgrades, got %d", expectedDamage, actualDamage)
	}
}

// "Can be Upgraded any number of times" holds for the upgrades a fight hands out
// too, not only for the smith at a rest site. An Armaments+ used to upgrade the
// whole hand around a Searing Blow+ and leave it exactly as it was.
func TestSearingBlow_ArmamentsUpgradesItAgainForTheCombat(t *testing.T) {
	g, catalog := newTestGame(t)
	blow := mustIroncladCard(t, catalog, "Searing Blow")
	blow.Upgrade() // already a Searing Blow+ from the deck
	blow.AddPermanentMisc(4)
	arm := mustIroncladCard(t, catalog, "Armaments")
	arm.Upgrade() // Armaments+ upgrades the whole hand
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.player.Hand = []*core.Card{arm, blow}
	g.player.Energy = 3

	before := core.SearingBlowDamage(blow)
	captureStdout(t, func() { g.playCard(0) })

	// One more level: the second upgrade is worth 5 where the first was worth 4.
	if got, want := core.SearingBlowDamage(blow), before+5; got != want {
		t.Fatalf("expected Armaments+ to upgrade it to %d damage, got %d", want, got)
	}
	if got := core.SearingBlowLevel(blow); got != 2 {
		t.Fatalf("expected level 2, got %d", got)
	}

	// And only for this combat: the level it keeps is the deck's.
	if got := blow.Misc; got != 4 {
		t.Fatalf("expected the permanent level untouched, got Misc %d", got)
	}
	blow.ClearCombatMisc()
	if got := core.SearingBlowDamage(blow); got != before {
		t.Fatalf("expected the fight's upgrade to end with it, got %d", got)
	}
}

// The other two in-combat upgrades are the same rule: they all ask
// CanUpgradeForCombat and they all go through UpgradeForCombat.
func TestSearingBlow_EveryInCombatUpgradeReachesIt(t *testing.T) {
	_, catalog := newTestGame(t)
	blow := mustIroncladCard(t, catalog, "Searing Blow")
	blow.Upgrade()

	if !core.CanUpgradeForCombat(blow) {
		t.Fatal("expected an upgraded Searing Blow to still be worth upgrading")
	}

	before := core.SearingBlowDamage(blow)
	blow.UpgradeForCombat()
	if got := core.SearingBlowDamage(blow); got <= before {
		t.Fatalf("expected a combat upgrade to raise its damage from %d, got %d", before, got)
	}
	if blow.CombatUpgrade {
		t.Fatal("expected the level to carry the upgrade, not the flag")
	}
}

func TestRampage_UpdatesDisplayedDamageAfterUse(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Rampage")
	enemy := newDummyEnemy(40)
	g.foes = []*en.Enemy{enemy}

	card.Effect(g, g.player, &enemy.Combatant, card)

	if got := enemy.HP; got != 32 {
		t.Fatalf("expected Rampage to deal 8 damage on first use, got enemy HP %d", got)
	}
	if got := card.CombatMisc; got != 5 {
		t.Fatalf("expected Rampage to gain 5 combat damage after first use, got %d", got)
	}
	if got := card.Misc; got != 0 {
		t.Fatalf("expected Rampage not to gain permanent misc after first use, got %d", got)
	}

	card.Effect(g, g.player, &enemy.Combatant, card)

	if got := enemy.HP; got != 19 {
		t.Fatalf("expected Rampage to deal 13 damage on second use, got enemy HP %d", got)
	}
	if got := card.CombatMisc; got != 10 {
		t.Fatalf("expected Rampage to gain 10 total combat damage after second use, got %d", got)
	}
	if got := card.Misc; got != 0 {
		t.Fatalf("expected Rampage not to gain permanent misc after second use, got %d", got)
	}
}

func TestRampage_CombatMiscClearsOnCombatResetAndPreservesPermanentMisc(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Rampage")
	card.Misc = 7
	enemy := newDummyEnemy(60)
	g.foes = []*en.Enemy{enemy}
	g.player.Hand = []*core.Card{card}

	card.Effect(g, g.player, &enemy.Combatant, card)

	if got := enemy.HP; got != 45 {
		t.Fatalf("expected Rampage to deal 15 damage with permanent misc, got enemy HP %d", got)
	}
	if got := card.CombatMisc; got != 5 {
		t.Fatalf("expected Rampage to gain 5 combat damage after use, got %d", got)
	}
	if got := card.Misc; got != 7 {
		t.Fatalf("expected Rampage permanent misc to remain 7 after use, got %d", got)
	}

	g.initCombat()

	if got := card.CombatMisc; got != 0 {
		t.Fatalf("expected Rampage combat damage bonus to clear after combat reset, got %d", got)
	}
	if got := card.Misc; got != 7 {
		t.Fatalf("expected Rampage permanent misc to be preserved after combat reset, got %d", got)
	}
}

func TestTransformDeckCard_RemovesOriginalAndAppendsAtEnd(t *testing.T) {
	g, catalog := newTestGame(t)
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	bash := mustIroncladCard(t, catalog, "Bash")
	g.player.Deck = []*core.Card{strike, defend, bash}

	if !g.transformDeckCard(1) { // transform the middle card (Defend)
		t.Fatal("expected transform to succeed")
	}

	if len(g.player.Deck) != 3 {
		t.Fatalf("expected deck size unchanged at 3, got %d", len(g.player.Deck))
	}
	if g.player.Deck[0] != strike || g.player.Deck[1] != bash {
		t.Fatalf("expected surviving cards to keep order [Strike, Bash], got [%s, %s]",
			g.player.Deck[0].Name, g.player.Deck[1].Name)
	}
	last := g.player.Deck[2]
	if last == strike || last == bash {
		t.Fatal("expected the transformed card to be a new card appended at the end")
	}
	for _, c := range g.player.Deck {
		if c.Name == "Defend" {
			t.Fatal("expected the original Defend to be removed by the transform")
		}
	}
}

// What a Transform hands back comes from the pool of the card it consumed
// (wiki, Transform#Rules): a Curse becomes another Curse and a Colorless card
// another Colorless, so neither is a way of trading rubbish for a class card.
func TestTransform_DrawsFromThePoolOfTheCardItConsumed(t *testing.T) {
	t.Run("a Curse becomes a Curse", func(t *testing.T) {
		g, catalog := newTestGame(t)
		for range 40 {
			g.player.Deck = []*core.Card{mustCurseCard(t, catalog, "Regret")}
			captureStdout(t, func() { g.transformDeckCard(0) })
			if len(g.player.Deck) != 1 {
				t.Fatalf("expected one card back, got %v", g.player.Deck)
			}
			got := g.player.Deck[0]
			if got.Type != core.TypeCurse {
				t.Fatalf("expected another Curse, got %s (%s)", got.Name, got.Type)
			}
			if got.Name == "Regret" {
				t.Fatal("expected a different Curse than the one transformed")
			}
			if got.Rarity == core.RaritySpecial {
				t.Fatalf("expected no Special Curse from a Transform, got %s", got.Name)
			}
		}
	})

	t.Run("a Colorless card becomes Colorless", func(t *testing.T) {
		g, catalog := newTestGame(t)
		for range 40 {
			g.player.Deck = []*core.Card{mustColorlessCard(t, catalog, "Bandage Up")}
			captureStdout(t, func() { g.transformDeckCard(0) })
			if len(g.player.Deck) != 1 {
				t.Fatalf("expected one card back, got %v", g.player.Deck)
			}
			got := g.player.Deck[0]
			if !g.isColorlessCard(got.Name) {
				t.Fatalf("expected another Colorless card, got %s", got.Name)
			}
			if got.Name == "Bandage Up" {
				t.Fatal("expected a different card than the one transformed")
			}
		}
	})

	t.Run("a class card stays in the class", func(t *testing.T) {
		g, catalog := newTestGame(t)
		for range 40 {
			g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
			captureStdout(t, func() { g.transformDeckCard(0) })
			got := g.player.Deck[0]
			if _, ok := core.FindCard(catalog.Ironclad, got.Name); !ok {
				t.Fatalf("expected an Ironclad card, got %s", got.Name)
			}
			if got.Rarity == core.RarityBasic {
				t.Fatalf("expected no Basic card from a Transform, got %s", got.Name)
			}
			if got.Upgraded {
				t.Fatalf("expected an unupgraded card without an egg, got %s", got.Name)
			}
		}
	})
}

// The Curse a Transform makes is a Curse obtained, so it arrives through the
// same door as any other: an Omamori swallows it, and the card it replaced is
// gone all the same.
func TestTransform_OmamoriSwallowsTheCurseATransformMakes(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Omamori", Desc: "Negate the next 2 Curses you obtain.",
	})
	g.player.Deck = []*core.Card{mustCurseCard(t, catalog, "Regret")}

	out := captureStdout(t, func() { g.transformDeckCard(0) })

	if len(g.player.Deck) != 0 {
		t.Fatalf("expected the swallowed Curse to leave an empty deck, got %v", g.player.Deck)
	}
	if !strings.Contains(out, "Omamori negates") {
		t.Fatalf("expected the Omamori to speak, got:\n%s", out)
	}
	if left, _, _ := g.player.RelicCounter("Omamori"); left != 1 {
		t.Fatalf("expected one charge spent, %d left", left)
	}
}

func TestAttackDamageTag_StrengthWeakHitsAndSpecials(t *testing.T) {
	catalog := loadTestCatalog(t)

	tag := func(setup func(*Game), cardName string) string {
		g := &Game{rng: core.NewRng(1), catalog: catalog, testNoInput: true}
		g.player = NewIronclad(catalog)
		g.initCombat()
		if setup != nil {
			setup(g)
		}
		return g.attackDamageTag(mustIroncladCard(t, catalog, cardName))
	}

	cases := []struct {
		name  string
		setup func(*Game)
		card  string
		want  string
	}{
		{"strength adds to Strike", func(g *Game) { g.player.Strength = 3 }, "Strike", "  → 9 dmg"},
		{"weak reduces Strike", func(g *Game) { g.player.AddPower(core.PowerWeak, 1) }, "Strike", "  → 4 dmg"},
		{"multi-hit", nil, "Twin Strike", "  → 5×2 dmg"},
		{"aoe", nil, "Cleave", "  → 8 dmg to all"},
		{"body slam uses block", func(g *Game) { g.player.Block = 15 }, "Body Slam", "  → 15 dmg"},
		{"whirlwind hits = energy", func(g *Game) { g.player.Energy = 3 }, "Whirlwind", "  → 5×3 dmg to all"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tag(tc.setup, tc.card); got != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

// The hand prices its cards against the enemies actually standing there, so the
// figure is the one the swing lands for. It used to be priced against nobody:
// 6 for a Strike into a Vulnerable enemy that takes 9, and 6 into an Intangible
// one that takes 1.
func TestAttackDamageTag_PricesTheEnemyOnTheField(t *testing.T) {
	catalog := loadTestCatalog(t)

	tag := func(setup func(*Game, *en.Enemy)) string {
		g := &Game{rng: core.NewRng(1), catalog: catalog, testNoInput: true}
		g.player = NewIronclad(catalog)
		g.initCombat()
		foe := newDummyEnemy(50)
		g.foes = []*en.Enemy{foe}
		if setup != nil {
			setup(g, foe)
		}
		return g.attackDamageTag(mustIroncladCard(t, catalog, "Strike"))
	}

	for _, tc := range []struct {
		name  string
		setup func(*Game, *en.Enemy)
		want  string
	}{
		{"a plain enemy takes the printed hit", nil, "  → 6 dmg"},
		{"Vulnerable raises it by half", func(g *Game, foe *en.Enemy) {
			foe.AddPower(core.PowerVulnerable, 2)
		}, "  → 9 dmg"},
		{"Slow raises it per card played", func(g *Game, foe *en.Enemy) {
			foe.ApplyBuff(&foe.Combatant, core.BuffSlow, 1)
			for range 5 {
				foe.TriggerCardPlayed(g, core.TypeSkill)
			}
		}, "  → 9 dmg"},
		{"Flying halves it", func(g *Game, foe *en.Enemy) {
			foe.AddPower(core.PowerFlying, 1)
		}, "  → 3 dmg"},
		{"Intangible answers whatever arrives", func(g *Game, foe *en.Enemy) {
			foe.AddPower(core.PowerIntangible, 1)
		}, "  → 1 dmg"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tag(tc.setup); got != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

// Two enemies that do not answer alike get both ends rather than a number that
// is right for one of them — the target is not chosen until the card is played.
func TestAttackDamageTag_ShowsARangeWhenEnemiesDiffer(t *testing.T) {
	g, catalog := newTestGame(t)
	plain, vulnerable := newDummyEnemy(50), newDummyEnemy(50)
	vulnerable.AddPower(core.PowerVulnerable, 2)
	g.foes = []*en.Enemy{plain, vulnerable}

	if got := g.attackDamageTag(mustIroncladCard(t, catalog, "Strike")); got != "  → 6–9 dmg" {
		t.Fatalf("expected both ends of what a Strike would land for, got %q", got)
	}

	// Alike again, and the range collapses back to the one figure.
	plain.AddPower(core.PowerVulnerable, 2)
	if got := g.attackDamageTag(mustIroncladCard(t, catalog, "Strike")); got != "  → 9 dmg" {
		t.Fatalf("expected one figure when the enemies answer alike, got %q", got)
	}
}

func TestAttackDamageTag_PerfectedStrikeScalesWithDeck(t *testing.T) {
	catalog := loadTestCatalog(t)
	g := &Game{rng: core.NewRng(1), catalog: catalog, testNoInput: true}
	g.player = NewIronclad(catalog)
	g.initCombat()
	// Deck: 3 cards containing "Strike" (2 Strike + Perfected Strike itself).
	strike := mustIroncladCard(t, catalog, "Strike")
	ps := mustIroncladCard(t, catalog, "Perfected Strike")
	g.player.Deck = []*core.Card{strike, mustIroncladCard(t, catalog, "Strike"), ps}

	// 6 + 3 * 2 = 12
	if got := g.attackDamageTag(ps); got != "  → 12 dmg" {
		t.Fatalf("expected Perfected Strike to scale with deck (12), got %q", got)
	}
}

func TestAttackDamageTag_NonAttackRendersNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	if got := g.attackDamageTag(mustIroncladCard(t, catalog, "Defend")); got != "" {
		t.Fatalf("expected no damage tag for a non-attack, got %q", got)
	}
}

// The reported bug: the driver charges an X card before its effect runs, so
// Whirlwind read an already-empty energy pool and hit zero times — it spent all
// three energy and did nothing.
func TestWhirlwind_PlayedThroughDriverHitsOncePerEnergySpent(t *testing.T) {
	g, catalog := newTestGame(t)
	whirlwind := mustIroncladCard(t, catalog, "Whirlwind")
	first, second := newDummyEnemy(100), newDummyEnemy(100)
	g.foes = []*en.Enemy{first, second}
	g.player.Hand = []*core.Card{whirlwind}
	g.player.Energy = 3

	g.playCard(0)

	for i, foe := range []*en.Enemy{first, second} {
		if got := foe.HP; got != 100-15 {
			t.Fatalf("enemy %d: expected 3 hits of 5 damage, got HP %d", i+1, got)
		}
	}
	if got := g.player.Energy; got != 0 {
		t.Fatalf("expected Whirlwind to spend all energy, got %d", got)
	}
}

func TestWhirlwind_UpgradedHitsForEight(t *testing.T) {
	g, catalog := newTestGame(t)
	whirlwind := mustIroncladCard(t, catalog, "Whirlwind")
	whirlwind.Upgrade()
	foe := newDummyEnemy(100)
	g.foes = []*en.Enemy{foe}
	g.player.Hand = []*core.Card{whirlwind}
	g.player.Energy = 2

	g.playCard(0)

	if got := foe.HP; got != 100-16 {
		t.Fatalf("expected 2 hits of 8 damage, got HP %d", got)
	}
}

// Corruption makes Skills free, but a free X card would resolve as X = 0 — the
// card would cost nothing and do nothing. X-cost Skills keep charging the pool.
func TestCorruption_DoesNotZeroXCostSkills(t *testing.T) {
	g, _ := newTestGame(t)
	transmutation := mustColorlessCard(t, g.catalog, "Transmutation")
	g.player.Corruption = true
	g.player.Hand = []*core.Card{transmutation}
	g.player.Energy = 3

	g.playCard(0)

	if got := g.player.Energy; got != 0 {
		t.Fatalf("expected an X-cost Skill to still spend all energy under Corruption, got %d", got)
	}
	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected X=3 colorless cards in hand, got %d", got)
	}
}

// The cost sentinels are negative so they can never look affordable, which
// means every place that shows a cost has to translate them: an X card reads
// "[X]" and a Status reads "[U]", never "[-1]" or "[-2]".
func TestCostDisplay_ShowsXAndUnplayableRatherThanSentinels(t *testing.T) {
	g, catalog := newTestGame(t)
	whirlwind := mustIroncladCard(t, catalog, "Whirlwind")
	if whirlwind.Cost != core.CostX {
		t.Fatalf("precondition: Whirlwind should carry the X sentinel, got %d", whirlwind.Cost)
	}
	// A catalog-built Status carries the Unplayable sentinel; core.MakeBurn's
	// hand-built copy prices itself at 0.
	unplayable := mustStatusCard(t, catalog, "Burn")
	g.player.Deck = []*core.Card{whirlwind, unplayable}
	g.player.Hand = []*core.Card{whirlwind, unplayable}
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	deckOut := captureStdout(t, func() { g.player.PrintDeck() })
	handOut := captureStdout(t, func() { g.printCombatState() })
	rewardOut := captureStdout(t, func() {
		data, ok := core.FindCard(catalog.Ironclad, "Whirlwind")
		if !ok {
			t.Fatal("missing Whirlwind card data")
		}
		g.queuedInputs = []uint{2} // skip the reward
		g.chooseCardReward([]core.CardData{data}, "  Choose a card:")
	})

	for name, out := range map[string]string{"deck view": deckOut, "hand": handOut, "card reward": rewardOut} {
		if strings.Contains(out, "[-1]") || strings.Contains(out, "[-2]") {
			t.Errorf("%s prints a raw cost sentinel:\n%s", name, out)
		}
		if !strings.Contains(out, "[X]") {
			t.Errorf("%s does not show Whirlwind's cost as [X]:\n%s", name, out)
		}
	}
	if !strings.Contains(deckOut, "[U]") {
		t.Errorf("deck view does not show Burn as unplayable:\n%s", deckOut)
	}
}

// A cost override must not overwrite an X or Unplayable cost. Pricing an X card
// at 0 would make it spend nothing and so do nothing, and pricing a Status would
// make it look playable.
func TestSetCost_LeavesSentinelCostsAlone(t *testing.T) {
	_, catalog := newTestGame(t)
	whirlwind := mustIroncladCard(t, catalog, "Whirlwind")
	burn := mustStatusCard(t, catalog, "Burn")

	whirlwind.SetTempCost(0)
	whirlwind.SetCombatCost(0)
	burn.SetTempCost(0)

	if got := whirlwind.EffectiveCost(); got != core.CostX {
		t.Fatalf("expected Whirlwind to stay an X card, got cost %d", got)
	}
	if got := burn.EffectiveCost(); got != core.CostUnplayable {
		t.Fatalf("expected Burn to stay unplayable, got cost %d", got)
	}
}

// An empty energy pool is a legal X of 0, not a reason to refuse the card. The
// turn loop used to demand at least 1 energy, which locked away the play
// Chemical X exists for: two points of X that cost nothing at all.
func TestWhirlwind_PlaysOnAnEmptyEnergyPool(t *testing.T) {
	g, catalog := newTestGame(t)
	enemy := en.NewJawWorm(core.NewRng(1))
	before := enemy.HP
	g.foes = []*en.Enemy{enemy}
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Chemical X",
		Desc: "The effects of your cost X cards are increased by 2.",
	})
	// A pool the turn's refill leaves empty, and nothing to draw on top of the
	// one card the hand is meant to hold.
	g.player.MaxEnergy = 0
	g.player.DrawPile = nil
	g.player.DiscardPile = nil
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Whirlwind")}
	g.queuedKeys = []byte{'1', keyEndTurn}

	out := captureStdout(t, func() { g.HandleUserTurn() })

	if strings.Contains(out, "Need at least 1 energy") {
		t.Fatalf("expected an empty pool to allow the play, got:\n%s", out)
	}
	// Chemical X's two points, 5 damage each.
	if got := before - enemy.HP; got != 10 {
		t.Fatalf("expected two free hits for 10 damage, got %d", got)
	}
}

// Without the relic the same play lands nothing — and is still a play: the card
// is spent, which is all Shuriken, Sundial and the rest are counting.
func TestWhirlwind_EmptyPoolWithoutChemicalXSpendsTheCardForNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	enemy := en.NewJawWorm(core.NewRng(1))
	before := enemy.HP
	g.foes = []*en.Enemy{enemy}
	g.player.MaxEnergy = 0
	g.player.DrawPile = nil
	g.player.DiscardPile = nil
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Whirlwind")}
	g.queuedKeys = []byte{'1', keyEndTurn}

	captureStdout(t, func() { g.HandleUserTurn() })

	if got := enemy.HP; got != before {
		t.Fatalf("expected an X of 0 to land nothing, got enemy HP %d of %d", got, before)
	}
	if got := g.player.CardsPlayedThisTurn; got != 1 {
		t.Fatalf("expected the card to count as played, got %d", got)
	}
}

// And the hand says as much before the card is thrown: no unaffordable mark on
// a card that can be played, and ×0 rather than a bare figure that reads as one
// hint of damage the swing will not land.
func TestWhirlwind_HandReadsAnEmptyPoolAsZeroHits(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.Energy = 0
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Whirlwind")}

	out := captureStdout(t, func() { g.printCombatState() })

	line := ""
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "Whirlwind") {
			line = l
		}
	}
	if line == "" {
		t.Fatalf("expected Whirlwind in the hand, got:\n%s", out)
	}
	if strings.Contains(line, "!") {
		t.Fatalf("expected no unaffordable mark on a playable X card, got %q", line)
	}
	if !strings.Contains(line, "×0") {
		t.Fatalf("expected the tag to show no hits, got %q", line)
	}
}

// Chemical X adds 2 to the X of any X card, not just Whirlwind — the driver
// banks it, so every X card gets it without knowing the relic exists.
func TestChemicalX_AppliesToEveryXCard(t *testing.T) {
	g, _ := newTestGame(t)
	transmutation := mustColorlessCard(t, g.catalog, "Transmutation")
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Chemical X",
		Desc: "The effects of your cost X cards are increased by 2.",
	})
	g.player.Hand = []*core.Card{transmutation}
	g.player.Energy = 1

	g.playCard(0)

	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected X=1+2 colorless cards in hand, got %d", got)
	}
	if got := g.player.Energy; got != 0 {
		t.Fatalf("expected the single energy to be spent, got %d", got)
	}
}

// Medical Kit makes Status cards playable. Their cost is the Unplayable
// sentinel, which must not be spent as -2 energy — that handed back 2 energy.
func TestMedicalKit_PlayingAStatusCostsNoEnergyAndGrantsNone(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Medical Kit",
		Desc: "Status cards can be played. Playing a Status exhausts it.",
	})
	g.player.Hand = []*core.Card{mustStatusCard(t, g.catalog, "Burn")}
	g.player.Energy = 2

	g.playCard(0)

	if got := g.player.Energy; got != 2 {
		t.Fatalf("expected playing a Status to be free, not to change energy: got %d", got)
	}
}

// The data marks Status and Curse cards unplayable through the cost column, and
// the loader has to lift that into the flag the play guard reads — otherwise a
// catalog-built Burn or Regret can be played straight out of hand.
func TestLoader_UnplayableCostSetsTheUnplayableFlag(t *testing.T) {
	_, catalog := newTestGame(t)

	for _, c := range []*core.Card{
		mustStatusCard(t, catalog, "Burn"),
		mustStatusCard(t, catalog, "Wound"),
		mustCurseCard(t, catalog, "Regret"),
	} {
		if c.Cost != core.CostUnplayable {
			t.Fatalf("precondition: %s should carry the Unplayable sentinel, got %d", c.Name, c.Cost)
		}
		if !c.Unplayable {
			t.Errorf("%s parses as unplayable but its Unplayable flag is false", c.Name)
		}
	}

	// A curse the data prices normally stays playable (Pride costs 1).
	if pride := mustCurseCard(t, catalog, "Pride"); pride.Unplayable {
		t.Error("expected Pride, a priced curse, to stay playable")
	}
}

// Burning Pact says "Exhaust 1 card": an instruction, not an offer. With one
// card in hand there is nothing to choose, so it burns without asking.
func TestBurningPact_SingleCardIsExhaustedWithoutAsking(t *testing.T) {
	g, catalog := newTestGame(t)
	pact := mustIroncladCard(t, catalog, "Burning Pact")
	shockwave := mustIroncladCard(t, catalog, "Shockwave")
	g.player.Hand = []*core.Card{pact, shockwave}
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	g.player.Energy = 3

	out := captureStdout(t, func() { g.playCard(0) })

	if strings.Contains(out, "Skip") {
		t.Fatalf("expected no Skip option, got:\n%s", out)
	}
	if strings.Contains(out, "Exhaust a card:") {
		t.Fatalf("expected no prompt for a one-card hand, got:\n%s", out)
	}
	if got := len(g.player.ExhaustPile); got != 1 || g.player.ExhaustPile[0].Name != "Shockwave" {
		t.Fatalf("expected Shockwave exhausted, got %v", g.player.ExhaustPile)
	}
	if got := len(g.player.Hand); got != 2 {
		t.Fatalf("expected 2 cards drawn into the emptied hand, got %d", got)
	}
}

// With nothing left to burn the draw still happens.
func TestBurningPact_EmptyHandStillDraws(t *testing.T) {
	g, catalog := newTestGame(t)
	pact := mustIroncladCard(t, catalog, "Burning Pact")
	g.player.Hand = []*core.Card{pact}
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	g.player.Energy = 3

	captureStdout(t, func() { g.playCard(0) })

	if got := len(g.player.ExhaustPile); got != 0 {
		t.Fatalf("expected nothing exhausted from an empty hand, got %d", got)
	}
	if got := len(g.player.Hand); got != 2 {
		t.Fatalf("expected 2 cards drawn, got %d", got)
	}
}

// With a real choice the menu appears — still with no way out of it.
func TestBurningPact_ChoiceMenuHasNoSkip(t *testing.T) {
	g, catalog := newTestGame(t)
	pact := mustIroncladCard(t, catalog, "Burning Pact")
	g.player.Hand = []*core.Card{
		pact,
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.player.Energy = 3
	g.queuedInputs = []uint{2} // exhaust Defend

	out := captureStdout(t, func() { g.playCard(0) })

	if strings.Contains(out, "Skip") {
		t.Fatalf("expected no Skip option, got:\n%s", out)
	}
	if got := len(g.player.ExhaustPile); got != 1 || g.player.ExhaustPile[0].Name != "Defend" {
		t.Fatalf("expected the chosen Defend exhausted, got %v", g.player.ExhaustPile)
	}
}

// True Grit+ carries the same "Exhaust 1 card" instruction.
func TestTrueGritUpgraded_ExhaustCannotBeSkipped(t *testing.T) {
	g, catalog := newTestGame(t)
	trueGrit := mustIroncladCard(t, catalog, "True Grit")
	trueGrit.Upgrade()
	g.player.Hand = []*core.Card{
		trueGrit,
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	g.player.Energy = 3
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.playCard(0) })

	if strings.Contains(out, "Skip") {
		t.Fatalf("expected no Skip option on True Grit+, got:\n%s", out)
	}
	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected exactly 1 card exhausted, got %d", got)
	}
}

// Cancelling the target prompt must undo the whole play: ESC is a change of
// mind, not a wasted card. Before the fix the card was already gone from hand
// and the energy already spent by the time the prompt appeared.
func TestPlayCard_CancelledTargetRestoresTheCardAndEnergy(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(20), newDummyEnemy(20)}
	bash := mustIroncladCard(t, catalog, "Bash")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.Hand = []*core.Card{bash, defend}
	g.player.Energy = 3
	g.queuedKeys = []byte{keyEsc}

	captureStdout(t, func() { g.playCard(0) })

	if got := len(g.player.Hand); got != 2 || g.player.Hand[0] != bash {
		t.Fatalf("expected the cancelled card back at its place in hand, got %v", g.player.Hand)
	}
	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected the energy to be refunded, got %d", got)
	}
	if got := len(g.player.DiscardPile) + len(g.player.ExhaustPile); got != 0 {
		t.Fatalf("expected the card not to reach any pile, got %d", got)
	}
	if got := g.player.CardsPlayedThisTurn; got != 0 {
		t.Fatalf("expected a cancelled play not to count as played, got %d", got)
	}
	for i, foe := range g.foes {
		if foe.HP != 20 {
			t.Fatalf("expected enemy %d untouched, got HP %d", i+1, foe.HP)
		}
	}
}

// A targeted Skill cancels the same way — this is the case in the report.
func TestPlayCard_CancelledTargetedSkillIsFullyUndone(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1)), en.NewJawWorm(core.NewRng(2))}
	spot := mustIroncladCard(t, catalog, "Spot Weakness")
	g.player.Hand = []*core.Card{spot}
	g.player.Energy = 3
	g.queuedKeys = []byte{keyEsc}

	out := captureStdout(t, func() { g.playCard(0) })

	if got := len(g.player.Hand); got != 1 || g.player.Hand[0] != spot {
		t.Fatalf("expected Spot Weakness back in hand, got %v", g.player.Hand)
	}
	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected the energy to be refunded, got %d", got)
	}
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected no Strength from a cancelled Spot Weakness, got %d", got)
	}
	if strings.Contains(out, "Played Spot Weakness") {
		t.Fatalf("expected no play to be logged, got:\n%s", out)
	}
}

// Choosing a target still resolves normally.
func TestPlayCard_ChosenTargetStillResolves(t *testing.T) {
	g, catalog := newTestGame(t)
	first, second := newDummyEnemy(20), newDummyEnemy(20)
	g.foes = []*en.Enemy{first, second}
	bash := mustIroncladCard(t, catalog, "Bash")
	g.player.Hand = []*core.Card{bash}
	g.player.Energy = 3
	g.queuedKeys = []byte{'2'}

	captureStdout(t, func() { g.playCard(0) })

	if second.HP != 12 {
		t.Fatalf("expected the chosen enemy to take 8 damage, got HP %d", second.HP)
	}
	if first.HP != 20 {
		t.Fatalf("expected the other enemy untouched, got HP %d", first.HP)
	}
	if got := g.player.Energy; got != 1 {
		t.Fatalf("expected Bash to cost 2 energy, got %d", got)
	}
	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected the played card to leave the hand, got %d", got)
	}
}

// Upgrading Limit Break removes its Exhaust, so an upgraded copy goes to the
// discard pile and can be played again. This holds for a rest-of-combat upgrade
// (Armaments) exactly as it does for a permanent one.
func TestLimitBreak_UpgradedCopyDoesNotExhaust(t *testing.T) {
	for _, tc := range []struct {
		name    string
		upgrade func(*core.Card)
	}{
		{name: "permanent", upgrade: func(c *core.Card) { c.Upgrade() }},
		{name: "rest of combat", upgrade: func(c *core.Card) { c.UpgradeForCombat() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, catalog := newTestGame(t)
			limitBreak := mustIroncladCard(t, catalog, "Limit Break")
			tc.upgrade(limitBreak)
			g.player.Hand = []*core.Card{limitBreak}
			g.player.Strength = 3
			g.player.Energy = 3

			captureStdout(t, func() { g.playCard(0) })

			if got := len(g.player.ExhaustPile); got != 0 {
				t.Fatalf("expected an upgraded Limit Break not to exhaust, got %d exhausted", got)
			}
			if got := len(g.player.DiscardPile); got != 1 {
				t.Fatalf("expected it in the discard pile, got %d cards", got)
			}
			if got := g.player.Strength; got != 6 {
				t.Fatalf("expected Strength to double to 6, got %d", got)
			}
		})
	}
}

func TestLimitBreak_BaseCopyStillExhausts(t *testing.T) {
	g, catalog := newTestGame(t)
	limitBreak := mustIroncladCard(t, catalog, "Limit Break")
	g.player.Hand = []*core.Card{limitBreak}
	g.player.Strength = 3
	g.player.Energy = 3

	captureStdout(t, func() { g.playCard(0) })

	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected the base Limit Break to exhaust, got %d exhausted", got)
	}
}

// The loader reads Exhaust from each description separately, so cards that shed
// it on upgrade carry both flags.
func TestLoader_ExhaustFlagsFollowEachDescription(t *testing.T) {
	_, catalog := newTestGame(t)

	for _, name := range []string{"Limit Break"} {
		c := mustIroncladCard(t, catalog, name)
		if !c.Exhaust || c.ExhaustPlus {
			t.Errorf("%s: expected Exhaust=true ExhaustPlus=false, got %v/%v", name, c.Exhaust, c.ExhaustPlus)
		}
	}
	for _, name := range []string{"Discovery", "Secret Technique", "Secret Weapon", "Thinking Ahead"} {
		c := mustColorlessCard(t, catalog, name)
		if !c.Exhaust || c.ExhaustPlus {
			t.Errorf("%s: expected Exhaust=true ExhaustPlus=false, got %v/%v", name, c.Exhaust, c.ExhaustPlus)
		}
	}
	// A card that keeps Exhaust when upgraded keeps both flags.
	if c := mustIroncladCard(t, catalog, "Reaper"); !c.Exhaust || !c.ExhaustPlus {
		t.Errorf("Reaper: expected Exhaust on both, got %v/%v", c.Exhaust, c.ExhaustPlus)
	}
}

func TestPlayCard_LogsTheUpgradedCardName(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(g.rng)}
	// A rest-of-combat upgrade (Armaments) counts the same as a permanent one.
	shock := mustIroncladCard(t, catalog, "Shockwave")
	shock.UpgradeForCombat()
	g.player.Hand = []*core.Card{shock}
	g.player.Energy = 3

	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "Played Shockwave+.") {
		t.Fatalf("expected the played card to be named with its upgrade, got:\n%s", out)
	}
	if !strings.Contains(out, "(Shockwave+ exhausted.)") {
		t.Fatalf("expected Shockwave+ to exhaust under its upgraded name, got:\n%s", out)
	}
	if len(g.player.ExhaustPile) != 1 {
		t.Fatalf("expected Shockwave+ in the exhaust pile, got %d cards", len(g.player.ExhaustPile))
	}
}

// playDoubleTapThenStrike plays Double Tap (upgraded if asked) and then a
// Strike, and reports what the Strike took off the dummy and what was logged.
func playDoubleTapThenStrike(t *testing.T, g *Game, catalog *cards.Catalog, foe *en.Enemy, upgraded bool, betweenTurns bool) (uint, string) {
	t.Helper()
	tap := mustIroncladCard(t, catalog, "Double Tap")
	if upgraded {
		tap.Upgrade()
	}
	g.player.Energy = 10
	g.player.Hand = []*core.Card{tap}
	captureStdout(t, func() { g.playCard(0) })

	if betweenTurns {
		captureStdout(t, func() { g.endPlayerTurn() })
		g.player.Energy = 10
	}

	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	before := foe.HP
	out := captureStdout(t, func() { g.playCard(0) })
	return before - foe.HP, out
}

// Double Tap replays the next Attack — and only the next one.
func TestDoubleTap_ReplaysTheNextAttackOnly(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	dealt, out := playDoubleTapThenStrike(t, g, catalog, foe, false, false)
	if !strings.Contains(out, "Double Tap replays") {
		t.Fatalf("expected Double Tap to replay the Strike, got:\n%s", out)
	}
	if dealt != 12 {
		t.Fatalf("expected a doubled 6-damage Strike to deal 12, dealt %d", dealt)
	}
	if g.player.HasPower(core.PowerDoubleTap) {
		t.Fatalf("expected the charge to be spent, got %d left", g.player.PowerAmount(core.PowerDoubleTap))
	}

	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	before := foe.HP
	captureStdout(t, func() { g.playCard(0) })
	if got := before - foe.HP; got != 6 {
		t.Fatalf("expected the second Strike to land once for 6, dealt %d", got)
	}
}

// The replay is thrown where the first swing was. A Strike that kills what it
// was aimed at is replayed into the corpse and hits nothing — it does not turn
// and take a free swing at whatever else is standing.
func TestDoubleTap_ReplayDoesNotReaimAtAnotherEnemy(t *testing.T) {
	g, catalog := newTestGame(t)
	dying := newDummyEnemy(4)
	bystander := newDummyEnemy(40)
	g.foes = []*en.Enemy{dying, bystander}
	captureStdout(t, func() { g.initCombat() })

	g.player.AddPower(core.PowerDoubleTap, 1)
	g.player.Energy = 10
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.queuedKeys = []byte{'1'} // aim at the dying one

	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "Double Tap replays") {
		t.Fatalf("expected the charge to be spent on the replay, got:\n%s", out)
	}
	if dying.HP != 0 {
		t.Fatalf("expected the first Strike to kill its target, got %d HP", dying.HP)
	}
	if bystander.HP != 40 {
		t.Fatalf("expected the replay to hit nothing, but the bystander took %d damage", 40-bystander.HP)
	}
}

// With nothing left standing there is nothing to replay into, so the fight is
// not made to sit through a second play of the card that ended it.
func TestDoubleTap_NoReplayOnceTheFightIsOver(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(4)
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	g.player.AddPower(core.PowerDoubleTap, 1)
	g.player.Energy = 10
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}

	out := captureStdout(t, func() { g.playCard(0) })

	if strings.Contains(out, "Double Tap replays") {
		t.Fatalf("expected no replay with every enemy down, got:\n%s", out)
	}
}

// A replay is a second play of the card, so everything that counts plays counts
// both: Kunai's third Attack of the turn can be the second half of a Double Tap.
func TestDoubleTap_ReplayCountsAsACardPlayed(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Kunai", Desc: "Every time you play 3 Attacks in a single turn, gain 1 Dexterity.",
	})
	captureStdout(t, func() { g.initCombat() })

	playsBefore := g.player.CardsPlayedThisTurn
	g.player.AddPower(core.PowerDoubleTap, 1)
	g.player.Energy = 10
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
	}
	// Two Attacks played, but three swings: Kunai reaches its third on the
	// replay of the second one.
	captureStdout(t, func() { g.playCard(0) })
	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "Kunai grants 1 Dexterity") {
		t.Fatalf("expected the replay to be Kunai's third Attack, got:\n%s", out)
	}
	if got := g.player.CardsPlayedThisTurn - playsBefore; got != 3 {
		t.Fatalf("expected the replay to count as a card played, got %d plays", got)
	}
	if got := g.player.Dexterity; got != 1 {
		t.Fatalf("expected 1 Dexterity from Kunai, got %d", got)
	}
}

// "This turn": a charge the turn ends on is lost, rather than waiting around for
// an Attack next turn. https://slay-the-spire.fandom.com/wiki/Double_Tap
func TestDoubleTap_ChargesDoNotCrossTurns(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	dealt, out := playDoubleTapThenStrike(t, g, catalog, foe, false, true)
	if strings.Contains(out, "Double Tap replays") {
		t.Fatalf("expected the charge to expire with the turn, got:\n%s", out)
	}
	if dealt != 6 {
		t.Fatalf("expected an undoubled Strike to deal 6, dealt %d", dealt)
	}
	if g.player.HasPower(core.PowerDoubleTap) {
		t.Fatalf("expected Double Tap to be gone at end of turn, got %d charges", g.player.PowerAmount(core.PowerDoubleTap))
	}
}

// The replay sources stack rather than stand in for one another: a Strike thrown
// with a Double Tap charge and a Duplication Potion behind it is played three
// times, and both charges are spent on it.
func TestDoubleTap_StacksWithTheDuplicationPotion(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	g.player.AddPower(core.PowerDoubleTap, 1)
	g.player.AddPower(core.PowerDuplication, 1)
	g.player.Energy = 10
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}

	before := foe.HP
	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "Double Tap replays") || !strings.Contains(out, "Duplication Potion replays") {
		t.Fatalf("expected both sources to replay the Strike, got:\n%s", out)
	}
	if dealt := before - foe.HP; dealt != 18 {
		t.Fatalf("expected three 6-damage Strikes to deal 18, dealt %d", dealt)
	}
	if g.player.HasPower(core.PowerDoubleTap) {
		t.Fatalf("expected the Double Tap charge spent, got %d left", g.player.PowerAmount(core.PowerDoubleTap))
	}
	if g.player.HasPower(core.PowerDuplication) {
		t.Fatalf("expected the potion's charge spent, got %d left", g.player.PowerAmount(core.PowerDuplication))
	}
}

// Upgraded, it is the next two Attacks — both within the same turn.
func TestDoubleTap_UpgradedReplaysTwoAttacks(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	if dealt, _ := playDoubleTapThenStrike(t, g, catalog, foe, true, false); dealt != 12 {
		t.Fatalf("expected the first Strike to be doubled, dealt %d", dealt)
	}
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	before := foe.HP
	captureStdout(t, func() { g.playCard(0) })
	if got := before - foe.HP; got != 12 {
		t.Fatalf("expected the second Strike to be doubled too, dealt %d", got)
	}
	if g.player.HasPower(core.PowerDoubleTap) {
		t.Fatalf("expected both charges spent, got %d left", g.player.PowerAmount(core.PowerDoubleTap))
	}
}

// Disarm is a Skill whose effect reads its target, so it must be flagged
// targeted; otherwise playCard passes a nil target and the Strength loss no-ops.
func TestDisarm_ReducesEnemyStrengthThroughPlayCard(t *testing.T) {
	g, catalog := newTestGame(t)
	disarm := mustIroncladCard(t, catalog, "Disarm")
	jaw := en.NewJawWorm(core.NewRng(1))
	g.foes = []*en.Enemy{jaw}
	g.player.Hand = []*core.Card{disarm}
	g.player.Energy = 3

	before := jaw.Strength
	captureStdout(t, func() { g.playCard(0) })

	if got := jaw.Strength; got != before-2 {
		t.Fatalf("expected Disarm to lower enemy Strength by 2 (from %d), got %d", before, got)
	}
}

// TestSpotWeakness_TargetedPlayGrantsStrength plays Spot Weakness the real way —
// through playCard, which must route the chosen enemy to this Skill — against an
// attacking enemy, and confirms it grants Strength. Before the fix, non-attack
// cards got a nil target and Spot Weakness never fired.
func TestSpotWeakness_TargetedPlayGrantsStrength(t *testing.T) {
	g, catalog := newTestGame(t)
	spot := mustIroncladCard(t, catalog, "Spot Weakness")
	if !spot.Targeted {
		t.Fatal("Spot Weakness should be flagged Targeted so playCard aims it")
	}
	jaw := en.NewJawWorm(core.NewRng(1)) // opens with Chomp (an Attack)
	g.foes = []*en.Enemy{jaw}
	g.player.Hand = []*core.Card{spot}
	g.player.Energy = 3

	g.playCard(0)

	if g.player.Strength != 3 {
		t.Fatalf("expected 3 Strength from Spot Weakness vs an attacker, got %d", g.player.Strength)
	}
}

// A rest-of-combat upgrade (Armaments) must drive the effect's numbers, not just
// the card's displayed name: a Spot Weakness shown as "Spot Weakness+" has to
// grant the upgraded 4 Strength.
func TestSpotWeakness_CombatUpgradeGrantsUpgradedStrength(t *testing.T) {
	g, catalog := newTestGame(t)
	spot := mustIroncladCard(t, catalog, "Spot Weakness")
	spot.UpgradeForCombat()
	jaw := en.NewJawWorm(core.NewRng(1)) // opens with Chomp (an Attack)
	g.foes = []*en.Enemy{jaw}
	g.player.Hand = []*core.Card{spot}
	g.player.Energy = 3

	g.playCard(0)

	if g.player.Strength != 4 {
		t.Fatalf("expected 4 Strength from a combat-upgraded Spot Weakness, got %d", g.player.Strength)
	}
}

// TestSpotWeakness_RecognizesMultiHitAttack guards the reported bug: an enemy
// whose intent renders as a multi-hit attack (e.g. Hexaghost's Tackle "5 * 2")
// must still count as intending to attack. The old detector matched the intent
// string's "dmg" suffix, which multi-hit renders ("… * N") never have.
func TestSpotWeakness_RecognizesMultiHitAttack(t *testing.T) {
	g, _ := newTestGame(t)
	hexa := en.NewHexaghost(core.NewRng(7))
	g.foes = []*en.Enemy{hexa}

	for i := 0; i < 40; i++ {
		if strings.Contains(hexa.Intent(g.player), " * ") { // multi-hit render
			if !g.EnemyIntendsToAttack(&hexa.Combatant) {
				t.Fatalf("multi-hit intent %q should be recognised as an attack", hexa.Intent(g.player))
			}
			return
		}
		hexa.TakeTurn(g.player, g.rng)
		g.player.HP = g.player.MAX_HP // keep the target alive across boss turns
	}
	t.Fatal("Hexaghost never presented a multi-hit intent within the turn budget")
}

func TestSpotWeakness_LogsSuccessAndFailure(t *testing.T) {
	t.Run("success against attacking enemy", func(t *testing.T) {
		g, catalog := newTestGame(t)
		spot := mustIroncladCard(t, catalog, "Spot Weakness")
		jaw := en.NewJawWorm(core.NewRng(1))
		jaw.TakeTurn(g.player, g.rng)
		g.foes = []*en.Enemy{jaw}

		out := captureStdout(t, func() {
			spot.Effect(g, g.player, &jaw.Combatant, spot)
		})

		if !strings.Contains(out, "Spot Weakness grants 3 Strength. (3)") {
			t.Fatalf("expected successful Spot Weakness log, got %q", out)
		}
		if got := g.player.Strength; got != 3 {
			t.Fatalf("expected Spot Weakness to grant 3 Strength, got %d", got)
		}
	})

	t.Run("failure against non-attacking enemy", func(t *testing.T) {
		g, catalog := newTestGame(t)
		spot := mustIroncladCard(t, catalog, "Spot Weakness")
		// Cultist opens with Incantation (a Buff), so it does not intend to attack.
		cultist := en.NewCultist(core.NewRng(1))
		g.foes = []*en.Enemy{cultist}
		g.player.Hand = []*core.Card{spot}
		g.player.Energy = 3

		out := captureStdout(t, func() {
			g.playCard(0)
		})

		if !strings.Contains(out, "Spot Weakness finds no attacking target.") {
			t.Fatalf("expected failed Spot Weakness log, got %q", out)
		}
		if got := g.player.Strength; got != 0 {
			t.Fatalf("expected failed Spot Weakness not to grant Strength, got %d", got)
		}
	})
}

// ─── Dual Wield ──────────────────────────────────────────────────────────────

// The card says "choose an Attack or Power", so those are what it offers. It
// used to list the whole hand, take a Skill, and then silently do nothing with
// it — the choice was made and the card was spent for it.
func TestDualWield_OffersOnlyAttacksAndPowers(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Dual Wield"),
		mustIroncladCard(t, catalog, "Defend"),  // Skill — not on offer
		mustIroncladCard(t, catalog, "Strike"),  // Attack
		mustIroncladCard(t, catalog, "Inflame"), // Power
	}
	g.queuedInputs = []uint{2} // the second thing offered, which is the Power

	out := captureStdout(t, func() { g.playCard(0) })

	if strings.Contains(out, "Defend") {
		t.Fatalf("expected no Skill on the menu, got:\n%s", out)
	}
	// Two rows and no more: the Attack, the Power, and nothing to skip with.
	if strings.Contains(out, "3. ") {
		t.Fatalf("expected exactly the two cards it can copy, got:\n%s", out)
	}
	if strings.Contains(out, "Skip") {
		t.Fatalf("expected no way to decline a mandatory choice, got:\n%s", out)
	}

	inflames := 0
	for _, c := range g.player.Hand {
		if c.Name == "Inflame" {
			inflames++
		}
	}
	if inflames != 2 {
		t.Fatalf("expected the chosen Power copied into hand, holding %d:\n%s", inflames, out)
	}
}

// Upgraded, it copies twice.
func TestDualWieldPlus_CopiesTheChosenCardTwice(t *testing.T) {
	g, catalog := newTestGame(t)
	dual := mustIroncladCard(t, catalog, "Dual Wield")
	dual.Upgrade()
	g.player.Hand = []*core.Card{dual, mustIroncladCard(t, catalog, "Strike")}
	g.queuedInputs = []uint{1}

	captureStdout(t, func() { g.playCard(0) })

	strikes := 0
	for _, c := range g.player.Hand {
		if c.Name == "Strike" {
			strikes++
		}
	}
	if strikes != 3 {
		t.Fatalf("expected the Strike and two copies of it, holding %d", strikes)
	}
}

// A hand with nothing it can copy says so, rather than opening a menu of cards
// it would refuse.
func TestDualWield_SaysSoWhenThereIsNothingToCopy(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Dual Wield"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "finds no Attack or Power") {
		t.Fatalf("expected the card to say it found nothing, got:\n%s", out)
	}
	if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Defend" {
		t.Fatalf("expected the hand untouched but for the Dual Wield, got %v", g.player.Hand)
	}
}

// Every in-combat card menu prices its rows the way the hand above it does —
// through playCost — so a Corruption that makes Skills free is not quoted at 2
// by a prompt sitting under a hand that shows 0.
func TestChooseCardFromSlice_PricesTheCardsLikeTheHand(t *testing.T) {
	g, catalog := newTestGame(t)
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.Corruption = true
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() {
		g.ChooseCardFromSlice("Choose a card:", []*core.Card{defend}, false)
	})

	if !strings.Contains(out, "[0] Defend") {
		t.Fatalf("expected the free Skill offered at 0 as the hand shows it, got:\n%s", out)
	}
}

// Sever Soul had a damage preview and no effect, so it exhausted nothing and
// hit nobody: everything that is not an Attack burns, and then it lands.
func TestSeverSoul_ExhaustsNonAttacksThenDeals16(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(50)
	g.foes = []*en.Enemy{foe}
	sever := mustIroncladCard(t, catalog, "Sever Soul")
	g.player.Hand = []*core.Card{
		sever,
		mustIroncladCard(t, catalog, "Defend"),  // Skill — burns
		mustIroncladCard(t, catalog, "Strike"),  // Attack — stays
		mustIroncladCard(t, catalog, "Inflame"), // Power — burns
		core.MakeBurn(),                         // Status — burns
	}

	captureStdout(t, func() { g.playCard(0) })

	if got := foe.HP; got != 34 {
		t.Fatalf("expected 16 damage (50 → 34), got %d", got)
	}
	if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Strike" {
		t.Fatalf("expected only the Attack left in hand, got %v", g.player.Hand)
	}
	if got := len(g.player.ExhaustPile); got != 3 {
		t.Fatalf("expected the three non-Attacks exhausted, exhaust pile: %v", g.player.ExhaustPile)
	}
}

func TestSeverSoulPlus_Deals22(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(50)
	g.foes = []*en.Enemy{foe}
	sever := mustIroncladCard(t, catalog, "Sever Soul")
	sever.Upgrade()
	g.player.Hand = []*core.Card{sever}

	captureStdout(t, func() { g.playCard(0) })

	if got := foe.HP; got != 28 {
		t.Fatalf("expected 22 damage (50 → 28), got %d", got)
	}
}

// The exhaust comes first, so what a Dark Embrace draws for it is in hand before
// the blow lands rather than after.
func TestSeverSoul_ExhaustsBeforeItStrikes(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(50)}
	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Sever Soul"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	out := captureStdout(t, func() { g.playCard(0) })

	draw := strings.Index(out, "Dark Embrace draws")
	hit := strings.Index(out, "deals 16 damage")
	if draw < 0 || hit < 0 {
		t.Fatalf("expected the Dark Embrace draw and the hit, got:\n%s", out)
	}
	if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Bash" {
		t.Fatalf("expected the drawn Bash in hand, got %v", g.player.Hand)
	}
	if draw > hit {
		t.Fatalf("expected the exhaust (and its draw) before the damage, got:\n%s", out)
	}
}

// Every card Second Wind burns is a Block gain of its own, so Dexterity is paid
// on each of them rather than once on their total.
func TestSecondWind_DexterityIsPaidOnEachCardExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Dexterity = 2
	g.player.Energy = 3
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Second Wind"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.Block; got != 21 {
		t.Fatalf("expected 3 × (5 + 2 Dexterity) = 21 Block, got %d", got)
	}
}

// The same three gains are three chances for Juggernaut, not one.
func TestSecondWind_JuggernautAnswersEachCardExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(50)
	g.foes = []*en.Enemy{foe}
	g.player.AddPower(core.PowerJuggernaut, 5)
	g.player.Energy = 3
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Second Wind"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	captureStdout(t, func() { g.playCard(0) })

	if got := foe.HP; got != 35 {
		t.Fatalf("expected Juggernaut to fire 3 times for 5 (50 → 35), got HP %d", got)
	}
}

// A card is named as it burns, before whatever answers the exhaust speaks: the
// Dark Embrace draw reads as the reply to the card printed above it.
func TestExhaust_NamesTheCardBeforeWhatAnswersIt(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
	}
	g.player.Energy = 3
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Second Wind"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	out := captureStdout(t, func() { g.playCard(0) })

	named := strings.Index(out, "(Defend exhausted.)")
	answered := strings.Index(out, "Dark Embrace draws")
	if named < 0 || answered < 0 {
		t.Fatalf("expected the exhaust and the draw it caused, got:\n%s", out)
	}
	if named > answered {
		t.Fatalf("expected the exhausted card named before its Dark Embrace draw, got:\n%s", out)
	}
}

// The Block is announced as it is gained, so each instalment reads as the answer
// to the card burned just above it — not as one total once the sweep is over.
func TestSecondWind_AnnouncesTheBlockForEachCardAsItBurns(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Dexterity = 2
	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
	}
	second := mustIroncladCard(t, catalog, "Second Wind")
	second.Upgrade()
	g.player.Hand = []*core.Card{
		second,
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	g.player.Energy = 3
	g.player.Block = 0

	out := captureStdout(t, func() { g.playCard(0) })

	if got := strings.Count(out, "gains 9 Block."); got != 2 {
		t.Fatalf("expected one 9 Block line per card burned (2), got %d:\n%s", got, out)
	}
	if strings.Contains(out, "gains 18 Block.") {
		t.Fatalf("expected no total line, got:\n%s", out)
	}
	// Each gain lands between the exhaust that earned it and the next one.
	firstGain := strings.Index(out, "gains 9 Block. (9)")
	lastGain := strings.Index(out, "gains 9 Block. (18)")
	firstExhaust := strings.Index(out, "(Defend exhausted.)")
	lastExhaust := strings.LastIndex(out, "(Defend exhausted.)")
	if firstGain < 0 || lastGain < 0 || firstExhaust == lastExhaust {
		t.Fatalf("expected two exhausts and two Block lines, got:\n%s", out)
	}
	if !(firstExhaust < firstGain && firstGain < lastExhaust && lastExhaust < lastGain) {
		t.Fatalf("expected each Block line under the card it was paid for, got:\n%s", out)
	}
}

// Feel No Pain answers the same exhausts, and says so itself. Its Block is no
// longer folded into the card's line, which used to report both as the card's.
func TestSecondWind_FeelNoPainsBlockIsItsOwn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.AddPower(core.PowerFeelNoPain, 3)
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Second Wind"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	g.player.Energy = 3
	g.player.Block = 0

	out := captureStdout(t, func() { g.playCard(0) })

	if got := strings.Count(out, "Feel No Pain grants 3 Block."); got != 2 {
		t.Fatalf("expected Feel No Pain to speak for each exhaust (2), got %d:\n%s", got, out)
	}
	if got := strings.Count(out, "gains 5 Block."); got != 2 {
		t.Fatalf("expected the card to claim only its own 5 per card burned, got %d:\n%s", got, out)
	}
	if got := g.player.Block; got != 16 {
		t.Fatalf("expected 2×3 Feel No Pain + 2×5 Second Wind = 16 Block, got %d", got)
	}
}

// Entrench doubles the Block already standing rather than granting Block of its
// own, so it is a Block gain like any other — Juggernaut answers it, and it says
// what it did before the answer comes.
func TestEntrench_DoublesBlockAndTriggersJuggernaut(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(50)
	g.foes = []*en.Enemy{foe}
	g.player.AddPower(core.PowerJuggernaut, 7)
	g.player.Block = 20
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Entrench")}
	g.player.Energy = 3

	out := captureStdout(t, func() { g.playCard(0) })

	if got := g.player.Block; got != 40 {
		t.Fatalf("expected 20 Block doubled to 40, got %d", got)
	}
	if foe.HP != 43 {
		t.Fatalf("expected Juggernaut to answer the gain for 7 (50 → 43), got HP %d", foe.HP)
	}
	said := strings.Index(out, "Entrench doubles your Block to 40.")
	answered := strings.Index(out, "Juggernaut deals 7 damage.")
	if said < 0 || answered < 0 {
		t.Fatalf("expected Entrench's line and Juggernaut's, got:\n%s", out)
	}
	if said > answered {
		t.Fatalf("expected Entrench to speak before Juggernaut answers, got:\n%s", out)
	}
}

// The Block it doubles is Block already gained, so nothing that prices a card's
// Block touches it: not Dexterity, not Frail, and not the lock a Panic Button
// leaves behind.
func TestEntrench_IgnoresWhatPricesACardsBlock(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Dexterity = 3
	g.player.AddPower(core.PowerFrail, 2)
	g.player.NoBlockFromCardsTurns = 2 // a Panic Button played last turn
	g.player.Block = 30
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Entrench")}
	g.player.Energy = 3

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.Block; got != 60 {
		t.Fatalf("expected a plain doubling to 60, got %d", got)
	}
}

// With nothing to double it does nothing, and does not say it did.
func TestEntrench_SaysNothingWithNoBlockToDouble(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Block = 0
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Entrench")}
	g.player.Energy = 3

	out := captureStdout(t, func() { g.playCard(0) })

	if g.player.Block != 0 {
		t.Fatalf("expected no Block, got %d", g.player.Block)
	}
	if strings.Contains(out, "Entrench doubles") {
		t.Fatalf("expected no doubling line, got:\n%s", out)
	}
}
