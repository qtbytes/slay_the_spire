package game

import (
	"bytes"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

func mustCurseCard(t *testing.T, catalog *cards.Catalog, name string) *core.Card {
	t.Helper()
	data, ok := core.FindCard(catalog.Curses, name)
	if !ok {
		t.Fatalf("missing curse card %q", name)
	}
	return core.NewCard(data, core.ResolveCardEffect(name))
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w

	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	fn()

	_ = w.Close()
	os.Stdout = old
	out := <-done
	_ = r.Close()
	return out
}

func TestRead_QueuedInputsSupportsMultiDigitChoices(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{12}

	if got := g.Read(15); got != 12 {
		t.Fatalf("expected queued multi-digit choice 12, got %d", got)
	}
}

// With a full 10-card hand, pressing '1' must wait: Enter confirms card 1,
// '0' extends to card 10. It must not instantly play card 1.
func TestReadHandSelection_TenCardHandWaitsForSecondDigit(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < 10; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}

	g.queuedKeys = []byte{'\r'} // '1' then Enter → card 1
	if idx, ok := g.readHandSelection('1'); !ok || idx != 0 {
		t.Fatalf("'1' + Enter: got idx=%d ok=%v, want idx=0 ok=true", idx, ok)
	}

	g.queuedKeys = []byte{'0'} // '1' then '0' → card 10
	if idx, ok := g.readHandSelection('1'); !ok || idx != 9 {
		t.Fatalf("'1' + '0': got idx=%d ok=%v, want idx=9 ok=true", idx, ok)
	}
}

// A leading digit that cannot begin a two-digit option resolves immediately
// (no wait), even with a 10-card hand.
func TestReadHandSelection_NonPrefixDigitResolvesImmediately(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < 10; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}

	// No queued keys: '5' must resolve without reading a second key.
	if idx, ok := g.readHandSelection('5'); !ok || idx != 4 {
		t.Fatalf("'5' on a 10-card hand: got idx=%d ok=%v, want idx=4 ok=true", idx, ok)
	}
}

// A small hand never waits and rejects out-of-range digits.
func TestReadHandSelection_SmallHandRejectsOutOfRange(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	if idx, ok := g.readHandSelection('2'); !ok || idx != 1 {
		t.Fatalf("'2' on a 2-card hand: got idx=%d ok=%v, want idx=1 ok=true", idx, ok)
	}
	captureStdout(t, func() {
		if idx, ok := g.readHandSelection('7'); ok {
			t.Fatalf("'7' on a 2-card hand: expected rejection, got idx=%d", idx)
		}
	})
}

func TestShouldUseFirstThreeEncounterPool_UsesCombatCountNotFloor(t *testing.T) {
	g, _ := newTestGame(t)
	g.floor = 10
	g.combatCount = 0

	if !g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected non-elite combat with combatCount 0 to use first-three encounter pool even on later floor")
	}

	g.combatCount = 2
	if !g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected non-elite combat with combatCount 2 to still use first-three encounter pool")
	}

	g.combatCount = 3
	if g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected non-elite combat with combatCount 3 not to use first-three encounter pool")
	}
}

func TestShouldUseFirstThreeEncounterPool_EliteNeverUsesFirstThreePool(t *testing.T) {
	g, _ := newTestGame(t)
	g.combatCount = 0

	if g.shouldUseFirstThreeEncounterPool(true) {
		t.Fatal("expected elite combat never to use first-three encounter pool")
	}
}

func TestShouldUseFirstThreeEncounterPool_EventBeforeCombatKeepsFirstThreeEligibility(t *testing.T) {
	g, _ := newTestGame(t)
	g.combatCount = 0

	if !g.shouldUseFirstThreeEncounterPool(false) {
		t.Fatal("expected first combat after non-combat rooms to still use first-three encounter pool")
	}

	if got := g.combatCount; got != 0 {
		t.Fatalf("expected non-combat progression not to increment combat count, got %d", got)
	}
}

func TestActivePowerSummary_IncludesUsedPowerCards(t *testing.T) {
	g, _ := newTestGame(t)

	g.player.AddPower(core.PowerCombust, 5)
	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.AddPower(core.PowerMetallicize, 3)
	g.player.AddPower(core.PowerJuggernaut, 5)
	g.player.Barricade = true
	g.player.Corruption = true

	got := g.activePowerSummary()

	for _, want := range []string{
		"Combust 5",
		"Dark Embrace 1",
		"Metallicize 3",
		"Juggernaut 5",
		"Barricade",
		"Corruption",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected active power summary %q to contain %q", got, want)
		}
	}
}

func TestPrintPileView_DrawPileHiddenWithoutFrozenEye(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Inflame"),
		mustIroncladCard(t, catalog, "Barricade"),
	}

	out := captureStdout(t, func() {
		g.printPileView("Draw Pile", g.player.DrawPile, false)
	})

	if !strings.Contains(out, "Order hidden without Frozen Eye. Showing cards sorted by rarity.") {
		t.Fatalf("expected hidden draw pile message, got %q", out)
	}
	for _, want := range []string{
		"1. [3] Barricade",
		"2. [1] Inflame",
		"3. [1] Strike",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected draw pile listing %q to contain %q", out, want)
		}
	}
}

func TestPrintPileView_DrawPileOrderedWithFrozenEye(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	out := captureStdout(t, func() {
		g.printPileView("Draw Pile", g.player.DrawPile, true)
	})

	if !strings.Contains(out, "1. [1] Defend") {
		t.Fatalf("expected Frozen Eye ordered draw pile to show top card first, got %q", out)
	}
	if !strings.Contains(out, "2. [2] Bash") {
		t.Fatalf("expected Frozen Eye ordered draw pile to show second card next, got %q", out)
	}
	if !strings.Contains(out, "3. [1] Strike") {
		t.Fatalf("expected Frozen Eye ordered draw pile to show bottom card last, got %q", out)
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

func TestBigFishBananaHealsOneThirdMaxHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 20
	g.player.MAX_HP = 90

	choice := NewBigFishEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.HP; got != 49 {
		t.Fatalf("expected Big Fish Banana to heal to 49 HP, got %d", got)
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

func TestPrintCombatState_ShowsTurnCounter(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.CombatTurnCount = 3
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	out := captureStdout(t, func() {
		g.printCombatState()
	})

	if !strings.Contains(out, "═══ Turn 3 │") {
		t.Fatalf("expected combat UI to show turn counter, got %q", out)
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

func TestFlameBarrier_DealsRawReflectedDamageThroughBlock(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(20)
	attacker.Block = 3
	g.foes = []*en.Enemy{attacker}
	g.currentEnemyAttacker = attacker
	g.player.AddPower(core.PowerFlameBarrier, 4)

	g.player.TriggerAttacked(&attacker.Combatant)

	if got := attacker.Block; got != 0 {
		t.Fatalf("expected Flame Barrier to remove attacker block first, got %d", got)
	}
	if got := attacker.HP; got != 19 {
		t.Fatalf("expected Flame Barrier to deal 1 raw HP damage after block, got %d", got)
	}
}

func TestBigFishDonutAddsMaxHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 40
	g.player.MAX_HP = 80

	choice := NewBigFishEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.MAX_HP; got != 85 {
		t.Fatalf("expected Big Fish Donut to raise max HP to 85, got %d", got)
	}
	if got := g.player.HP; got != 45 {
		t.Fatalf("expected Big Fish Donut to also heal current HP by 5 to 45, got %d", got)
	}
}

func TestBigFishBoxAddsRegretAndRelic(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)
	beforeRelics := len(g.player.Relics)

	choice := NewBigFishEvent().Choices[2]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Big Fish Box to add Regret to deck, got deck size %d -> %d", beforeDeck, got)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Big Fish Box to add a relic, got relic count %d -> %d", beforeRelics, got)
	}
	want := mustCurseCard(t, catalog, "Regret").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected Big Fish Box to add %q, got %q", want, got)
	}
}

func TestGoldenShrinePrayChoiceGainsGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99

	choice := NewGoldenShrineEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 199 {
		t.Fatalf("expected Golden Shrine Pray to raise gold to 199, got %d", got)
	}
}

func TestGoldenShrineDesecrateAddsRegretAndGold(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	beforeDeck := len(g.player.Deck)

	choice := NewGoldenShrineEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 374 {
		t.Fatalf("expected Golden Shrine Desecrate to raise gold to 374, got %d", got)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Golden Shrine Desecrate to add Regret, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Regret").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected Golden Shrine Desecrate to add %q", want)
	}
}

func TestSsssserpentAgreeAddsDoubtAndGold(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	beforeDeck := len(g.player.Deck)

	choice := NewSsssserpentEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 274 {
		t.Fatalf("expected The Ssssserpent Agree to raise gold to 274, got %d", got)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected The Ssssserpent Agree to add Doubt, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Doubt").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected The Ssssserpent Agree to add %q, got %q", want, got)
	}
}

func TestPurifierRemovesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewPurifierEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != 1 {
		t.Fatalf("expected Purifier to remove one card, got deck size %d", got)
	}
	if got := g.player.Deck[0].Name; got != "Strike" {
		t.Fatalf("expected Purifier to remove Bash and leave Strike, got %q", got)
	}
}

func TestTransmogrifierTransformsChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewTransmogrifierEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != 2 {
		t.Fatalf("expected Transmogrifier to keep deck size 2, got %d", got)
	}
	// Bash (chosen) is removed and the new card is appended at the end; the
	// unchosen Strike shifts to the front.
	if got := g.player.Deck[0].Name; got != "Strike" {
		t.Fatalf("expected unchosen Strike to shift to the front, got %q", got)
	}
	if got := g.player.Deck[1].Name; got == "Bash" {
		t.Fatalf("expected Bash to be transformed into a different card, got %q", got)
	}
}

func TestUpgradeShrineUpgradesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewUpgradeShrineEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if !g.player.Deck[0].Upgraded {
		t.Fatal("expected Upgrade Shrine to upgrade chosen Bash")
	}
	if g.player.Deck[1].Upgraded {
		t.Fatal("expected Upgrade Shrine to leave unchosen Strike unupgraded")
	}
}

func TestLivingWallForgetRemovesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewLivingWallEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != 1 {
		t.Fatalf("expected Living Wall Forget to remove one card, got deck size %d", got)
	}
	if got := g.player.Deck[0].Name; got != "Bash" {
		t.Fatalf("expected Living Wall Forget to remove Strike and leave Bash, got %q", got)
	}
}

func TestLivingWallChangeTransformsChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewLivingWallEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Deck[0].Name; got != "Bash" {
		t.Fatalf("expected Living Wall Change to leave unchosen Bash unchanged, got %q", got)
	}
	if got := g.player.Deck[1].Name; got == "Strike" {
		t.Fatalf("expected Living Wall Change to transform chosen Strike")
	}
}

func TestLivingWallGrowUpgradesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewLivingWallEvent().Choices[2]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if g.player.Deck[0].Upgraded {
		t.Fatal("expected Living Wall Grow to leave unchosen Bash unupgraded")
	}
	if !g.player.Deck[1].Upgraded {
		t.Fatal("expected Living Wall Grow to upgrade chosen Strike")
	}
}

func TestClericHealCostsGoldAndHeals(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.player.HP = 20
	g.player.MAX_HP = 80

	choice := NewClericEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 64 {
		t.Fatalf("expected Cleric Heal to reduce gold to 64, got %d", got)
	}
	if got := g.player.HP; got != 40 {
		t.Fatalf("expected Cleric Heal to heal to 40 HP, got %d", got)
	}
}

func TestClericPurifyCostsGoldAndRemovesCard(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{1}

	choice := NewClericEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 49 {
		t.Fatalf("expected Cleric Purify to reduce gold to 49, got %d", got)
	}
	if got := len(g.player.Deck); got != 1 {
		t.Fatalf("expected Cleric Purify to remove one card, got deck size %d", got)
	}
	if got := g.player.Deck[0].Name; got != "Strike" {
		t.Fatalf("expected Cleric Purify to remove Bash and leave Strike, got %q", got)
	}
}

func TestOldBeggarOfferGoldCostsGoldAndRemovesCard(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewOldBeggarEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 24 {
		t.Fatalf("expected Old Beggar Offer Gold to reduce gold to 24, got %d", got)
	}
	if got := len(g.player.Deck); got != 1 {
		t.Fatalf("expected Old Beggar Offer Gold to remove one card, got deck size %d", got)
	}
	if got := g.player.Deck[0].Name; got != "Bash" {
		t.Fatalf("expected Old Beggar Offer Gold to remove Strike and leave Bash, got %q", got)
	}
}

func TestShiningLightEnterUpgradesTwoCardsAndLosesHP(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.HP = 80
	g.player.MAX_HP = 80
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.Deck = []*core.Card{bash, strike, defend}

	choice := NewShiningLightEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	upgraded := 0
	for _, c := range g.player.Deck {
		if c.Upgraded {
			upgraded++
		}
	}
	if upgraded != 2 {
		t.Fatalf("expected Shining Light to upgrade 2 cards, got %d", upgraded)
	}
	if got := g.player.HP; got != 64 {
		t.Fatalf("expected Shining Light to reduce HP to 64, got %d", got)
	}
}

func TestWorldOfGoopGatherGoldAddsGoldAndLosesHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.player.HP = 80
	g.player.MAX_HP = 80

	choice := NewWorldOfGoopEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 174 {
		t.Fatalf("expected World of Goop Gather Gold to raise gold to 174, got %d", got)
	}
	if got := g.player.HP; got != 69 {
		t.Fatalf("expected World of Goop Gather Gold to reduce HP to 69, got %d", got)
	}
}

func TestWorldOfGoopLeaveItLosesGoldWithinRange(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99

	choice := NewWorldOfGoopEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	lost := 99 - g.player.Gold
	if lost < 20 || lost > 50 {
		t.Fatalf("expected World of Goop Leave It to lose 20-50 gold, lost %d", lost)
	}
}

func TestHasOutOfCombatPotion_BloodPotionOnlyBelowMaxHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{{Name: "Blood Potion", Desc: "Heal 20% HP."}}

	g.player.HP = g.player.MAX_HP
	if g.hasOutOfCombatPotion() {
		t.Fatal("Blood Potion at full HP should not surface the map [V] prompt")
	}

	g.player.HP = g.player.MAX_HP - 1
	if !g.hasOutOfCombatPotion() {
		t.Fatal("Blood Potion below max HP should surface the map [V] prompt")
	}
}

func TestHasOutOfCombatPotion_CombatOnlyPotionNeverOffered(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = g.player.MAX_HP - 20 // plenty of room to heal
	g.player.Potions = []core.Potion{{Name: "Fire Potion", Desc: "Deal 20 damage."}}

	if g.hasOutOfCombatPotion() {
		t.Fatal("a combat-only potion must never surface the map [V] prompt")
	}
}

func TestAddPotion_AddsPotionUntilInventoryFull(t *testing.T) {
	g, _ := newTestGame(t)

	if !g.AddPotion(core.Potion{Name: "Attack Potion"}) {
		t.Fatal("expected first potion to be added")
	}
	if !g.AddPotion(core.Potion{Name: "Block Potion"}) {
		t.Fatal("expected second potion to be added")
	}
	if !g.AddPotion(core.Potion{Name: "Blood Potion"}) {
		t.Fatal("expected third potion to be added")
	}
	if g.AddPotion(core.Potion{Name: "Energy Potion"}) {
		t.Fatal("expected fourth potion to be rejected when inventory is full")
	}
	if got := len(g.CurrentPotions()); got != 3 {
		t.Fatalf("expected potion inventory size 3, got %d", got)
	}
}

func TestDrawCards_StopsAtFullHandLeavingCardsInDrawPile(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < 9; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	captureStdout(t, func() { g.drawCards(3) })

	if got := len(g.player.Hand); got != maxHandSize {
		t.Fatalf("expected hand capped at %d, got %d", maxHandSize, got)
	}
	if got := len(g.player.DrawPile); got != 2 {
		t.Fatalf("expected 2 undrawn cards to remain in the draw pile, got %d", got)
	}
}

func TestAddCardToHand_FullHandRoutesToDiscardPile(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < maxHandSize; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}
	g.player.DiscardPile = nil

	captureStdout(t, func() { g.AddCardToHand(core.MakeWound()) })

	if got := len(g.player.Hand); got != maxHandSize {
		t.Fatalf("expected hand to stay at %d, got %d", maxHandSize, got)
	}
	if got := len(g.player.DiscardPile); got != 1 || g.player.DiscardPile[0].Name != "Wound" {
		t.Fatalf("expected the overflow Wound in the discard pile, got %v", g.player.DiscardPile)
	}
}

func TestRestSiteSmith_MenuShowsUpgradePreview(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.queuedInputs = []uint{2, 2, 3} // Smith, Back (returns to the menu), then Leave

	out := captureStdout(t, func() { g.runRestSite() })

	// Numeric-only upgrades merge into one line rather than repeating it.
	if !strings.Contains(out, "Deal 6 (9) damage.") {
		t.Fatalf("expected Smith menu to preview the upgraded card, got:\n%s", out)
	}
	if strings.Contains(out, "→") {
		t.Fatalf("merged preview must not also print an arrow, got:\n%s", out)
	}
}

// Backing out of the smith is a cancel, not a spent rest site: the menu comes
// back, so the player can still rest instead.
func TestRestSiteSmith_BackReturnsToTheRestSiteMenu(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.player.HP = 10
	g.queuedInputs = []uint{2, 2, 1} // Smith, Back, then Rest

	out := captureStdout(t, func() { g.runRestSite() })

	if n := strings.Count(out, "── Rest Site ──"); n != 2 {
		t.Fatalf("expected the rest site menu to be re-shown after Back, saw it %d time(s) in:\n%s", n, out)
	}
	if g.player.Deck[0].Upgraded {
		t.Fatal("Back must not upgrade a card")
	}
	if g.player.HP <= 10 {
		t.Fatalf("expected the following Rest to still heal, got HP %d", g.player.HP)
	}
}

// A deck with nothing left to upgrade must not consume the rest site either.
func TestRestSiteSmith_NothingToUpgradeReturnsToTheMenu(t *testing.T) {
	g, catalog := newTestGame(t)
	strike := mustIroncladCard(t, catalog, "Strike")
	strike.Upgrade()
	g.player.Deck = []*core.Card{strike}
	g.player.HP = 10
	g.queuedInputs = []uint{2, 1} // Smith (nothing upgradeable), then Rest

	out := captureStdout(t, func() { g.runRestSite() })

	if !strings.Contains(out, "No cards can be upgraded.") {
		t.Fatalf("expected the empty forge to be reported, got:\n%s", out)
	}
	if g.player.HP <= 10 {
		t.Fatalf("expected the following Rest to still heal, got HP %d", g.player.HP)
	}
}

func TestChooseDeckCard_UpgradeMenuPreviewsCostAndDescChange(t *testing.T) {
	g, catalog := newTestGame(t)
	// Blood for Blood upgrades 4→3 cost and 18→22 damage: preview shows both.
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Blood for Blood")}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() {
		g.chooseDeckCard("  Choose a card to upgrade:", false, upgradeableDeckCards)
	})

	if !strings.Contains(out, "[4 (3)]") || !strings.Contains(out, "Deal 18 (22) damage.") {
		t.Fatalf("expected merged cost [4 (3)] and damage 18 (22) in preview, got:\n%s", out)
	}
}

// A card whose upgrade rewrites its text has no merged form, so the prompt
// still has to show both descriptions.
func TestChooseDeckCard_RewrittenUpgradeKeepsArrowPreview(t *testing.T) {
	g, catalog := newTestGame(t)
	// Pommel Strike: "Draw 1 card." becomes "Draw 2 cards.", not a number swap.
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Pommel Strike")}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() {
		g.chooseDeckCard("  Choose a card to upgrade:", false, upgradeableDeckCards)
	})

	if !strings.Contains(out, "Deal 9 damage. Draw 1 card.  →  Deal 10 damage. Draw 2 cards.") {
		t.Fatalf("expected before → after preview for a rewritten upgrade, got:\n%s", out)
	}
}

// Searing Blow upgrades without limit, so it stays selectable and its menu row
// tracks the damage it is at and the damage the next upgrade reaches.
func TestUpgradeMenu_SearingBlowPreviewsNextLevelEachTime(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Searing Blow")}

	// 12 → 16 → 21 → 27: each upgrade is worth one more than the last.
	wantRows := []string{
		"Searing Blow         Deal 12 (16) damage.",
		"Searing Blow+1       Deal 16 (21) damage.",
		"Searing Blow+2       Deal 21 (27) damage.",
	}
	for i, want := range wantRows {
		out := captureStdout(t, func() {
			g.queuedInputs = []uint{2, 1} // Smith, then upgrade card 1
			g.runRestSite()
		})
		if !strings.Contains(out, want) {
			t.Fatalf("upgrade %d: expected menu row %q, got:\n%s", i+1, want, out)
		}
	}

	if got := core.SearingBlowLevel(g.player.Deck[0]); got != 3 {
		t.Fatalf("expected Searing Blow at +3 after three upgrades, got +%d", got)
	}
}

// X-cost and unplayable cards hold negative cost sentinels that must never
// reach the screen as "[-1]" / "[-2]".
func TestUpgradeMenu_RendersXCostAsX(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Whirlwind")}
	g.queuedInputs = []uint{2, 2, 3} // Smith, Back (returns to the menu), then Leave

	out := captureStdout(t, func() { g.runRestSite() })

	if !strings.Contains(out, "[X] Whirlwind") {
		t.Fatalf("expected Whirlwind's X cost rendered as [X], got:\n%s", out)
	}
}

func TestChooseDeckCard_NonUpgradeMenuHasNoPreview(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() {
		g.chooseDeckCard("  Choose a card to remove:", false, removableDeckCards)
	})

	if strings.Contains(out, "→") {
		t.Fatalf("remove menu must not show an upgrade preview, got:\n%s", out)
	}
}

func TestRestSiteSmith_PrintsUpgradeMessageOnce(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.queuedInputs = []uint{2, 1} // Smith, then upgrade card 1

	out := captureStdout(t, func() { g.runRestSite() })

	if n := strings.Count(out, "Upgraded Strike in your deck."); n != 1 {
		t.Fatalf("expected exactly one upgrade message, got %d in:\n%s", n, out)
	}
	if !g.player.Deck[0].Upgraded {
		t.Fatal("expected the chosen card to be upgraded")
	}
}

func TestRestSiteSmith_SearingBlowReportsLevelWithoutGenericMessage(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Searing Blow")}
	g.queuedInputs = []uint{2, 1} // Smith, then upgrade card 1

	out := captureStdout(t, func() { g.runRestSite() })

	if n := strings.Count(out, "Upgraded Searing Blow to +"); n != 1 {
		t.Fatalf("expected one Searing Blow level message, got %d in:\n%s", n, out)
	}
	if strings.Contains(out, "in your deck.") {
		t.Fatalf("Searing Blow must not also print the generic deck message:\n%s", out)
	}
}

func TestRemovePotionAt_RemovesChosenPotion(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{
		{Name: "Attack Potion"},
		{Name: "Block Potion"},
		{Name: "Blood Potion"},
	}

	if !g.RemovePotionAt(1) {
		t.Fatal("expected potion removal to succeed")
	}
	if got := len(g.CurrentPotions()); got != 2 {
		t.Fatalf("expected potion inventory size 2 after removal, got %d", got)
	}
	if got := g.CurrentPotions()[0].Name; got != "Attack Potion" {
		t.Fatalf("expected first potion to remain Attack Potion, got %q", got)
	}
	if got := g.CurrentPotions()[1].Name; got != "Blood Potion" {
		t.Fatalf("expected third potion to shift into second slot, got %q", got)
	}
}

func TestLabFindSomePotionsAddsThreePotions(t *testing.T) {
	g, _ := newTestGame(t)

	choice := NewLabEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.CurrentPotions()); got != 3 {
		t.Fatalf("expected Lab to add 3 potions, got %d", got)
	}
	for _, potion := range g.CurrentPotions() {
		if potion.Name == "" {
			t.Fatal("expected Lab to add only named potions")
		}
	}
}

func TestWomanInBlueRequiresAtLeast50Gold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 49

	event := NewWomanInBlueEvent()
	if event.CanShow == nil {
		t.Fatal("expected The Woman in Blue to define a prerequisite")
	}
	if event.CanShow(g) {
		t.Fatal("expected The Woman in Blue to be unavailable below 50 gold")
	}

	g.player.Gold = 50
	if !event.CanShow(g) {
		t.Fatal("expected The Woman in Blue to be available at 50 gold")
	}
}

func TestWomanInBlueBuyOnePotionCosts20GoldAndAddsOnePotion(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.queuedInputs = []uint{1}

	choice := NewWomanInBlueEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 79 {
		t.Fatalf("expected Buy 1 Potion to reduce gold to 79, got %d", got)
	}
	if got := len(g.CurrentPotions()); got != 1 {
		t.Fatalf("expected Buy 1 Potion to add 1 potion, got %d", got)
	}
}

func TestWomanInBlueBuyTwoPotionsCosts30GoldAndAddsTwoPotions(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.queuedInputs = []uint{1, 1}

	choice := NewWomanInBlueEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 69 {
		t.Fatalf("expected Buy 2 Potions to reduce gold to 69, got %d", got)
	}
	if got := len(g.CurrentPotions()); got != 2 {
		t.Fatalf("expected Buy 2 Potions to add 2 potions, got %d", got)
	}
}

func TestWomanInBlueBuyThreePotionsCosts40GoldAndAddsThreePotions(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.queuedInputs = []uint{1, 1, 1}

	choice := NewWomanInBlueEvent().Choices[2]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 59 {
		t.Fatalf("expected Buy 3 Potions to reduce gold to 59, got %d", got)
	}
	if got := len(g.CurrentPotions()); got != 3 {
		t.Fatalf("expected Buy 3 Potions to add 3 potions, got %d", got)
	}
}

func TestWeMeetAgainGivePotionRemovesPotionAndAddsRelic(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{
		{Name: "Attack Potion"},
		{Name: "Block Potion"},
	}
	beforeRelics := len(g.player.Relics)
	g.queuedInputs = []uint{2}

	choice := NewWeMeetAgainEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.CurrentPotions()); got != 1 {
		t.Fatalf("expected Give Potion to remove one potion, got %d", got)
	}
	if got := g.CurrentPotions()[0].Name; got != "Attack Potion" {
		t.Fatalf("expected Give Potion to remove the chosen Block Potion, got remaining %q", got)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Give Potion to add one relic, got %d -> %d", beforeRelics, got)
	}
}

func TestWeMeetAgainGiveGoldLosesGoldWithinRangeAndAddsRelic(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 120
	beforeRelics := len(g.player.Relics)

	choice := NewWeMeetAgainEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	lost := 120 - g.player.Gold
	if lost < 50 || lost > 120 {
		t.Fatalf("expected Give Gold to lose 50-120 gold, lost %d", lost)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Give Gold to add one relic, got %d -> %d", beforeRelics, got)
	}
}

func TestWeMeetAgainGiveCardRemovesOnlyValidCardAndAddsRelic(t *testing.T) {
	g, catalog := newTestGame(t)
	strike := mustIroncladCard(t, catalog, "Strike")
	inflame := mustIroncladCard(t, catalog, "Inflame")
	regret := mustCurseCard(t, catalog, "Regret")
	g.player.Deck = []*core.Card{strike, inflame, regret}
	beforeRelics := len(g.player.Relics)

	choice := NewWeMeetAgainEvent().Choices[2]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != 2 {
		t.Fatalf("expected Give Card to remove one card, got deck size %d", got)
	}
	if !slices.ContainsFunc(g.player.Deck, func(c *core.Card) bool { return c.Name == "Strike" }) {
		t.Fatal("expected Give Card not to remove Basic Strike")
	}
	if !slices.ContainsFunc(g.player.Deck, func(c *core.Card) bool { return c.Name == "Regret" }) {
		t.Fatal("expected Give Card not to remove Curse Regret")
	}
	if slices.ContainsFunc(g.player.Deck, func(c *core.Card) bool { return c.Name == "Inflame" }) {
		t.Fatal("expected Give Card to remove the only valid non-Basic non-Curse card")
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Give Card to add one relic, got %d -> %d", beforeRelics, got)
	}
}

func TestWeMeetAgainAttackDoesNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 99
	g.player.Potions = []core.Potion{{Name: "Attack Potion"}}
	bash := mustIroncladCard(t, catalog, "Bash")
	g.player.Deck = []*core.Card{bash}
	beforeRelics := len(g.player.Relics)
	beforeGold := g.player.Gold
	beforePotions := len(g.player.Potions)
	beforeDeck := len(g.player.Deck)

	choice := NewWeMeetAgainEvent().Choices[3]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if g.player.Gold != beforeGold {
		t.Fatalf("expected Attack to leave gold unchanged at %d, got %d", beforeGold, g.player.Gold)
	}
	if len(g.player.Potions) != beforePotions {
		t.Fatalf("expected Attack to leave potions unchanged at %d, got %d", beforePotions, len(g.player.Potions))
	}
	if len(g.player.Deck) != beforeDeck {
		t.Fatalf("expected Attack to leave deck size unchanged at %d, got %d", beforeDeck, len(g.player.Deck))
	}
	if len(g.player.Relics) != beforeRelics {
		t.Fatalf("expected Attack to leave relic count unchanged at %d, got %d", beforeRelics, len(g.player.Relics))
	}
}

func TestClericEventRequiresAtLeast35Gold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 34

	event := NewClericEvent()
	if event.CanShow == nil {
		t.Fatal("expected The Cleric to define a prerequisite")
	}
	if event.CanShow(g) {
		t.Fatal("expected The Cleric to be unavailable below 35 gold")
	}

	g.player.Gold = 35
	if !event.CanShow(g) {
		t.Fatal("expected The Cleric to be available at 35 gold")
	}
}

func TestOldBeggarEventRequiresAtLeast75Gold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 74

	event := NewOldBeggarEvent()
	if event.CanShow == nil {
		t.Fatal("expected Old Beggar to define a prerequisite")
	}
	if event.CanShow(g) {
		t.Fatal("expected Old Beggar to be unavailable below 75 gold")
	}

	g.player.Gold = 75
	if !event.CanShow(g) {
		t.Fatal("expected Old Beggar to be available at 75 gold")
	}
}

func TestFaceTraderTouchLosesHPAndGainsGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.player.HP = 80
	g.player.MAX_HP = 80

	choice := NewFaceTraderEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := g.player.Gold; got != 174 {
		t.Fatalf("expected Face Trader Touch to raise gold to 174, got %d", got)
	}
	if got := g.player.HP; got != 72 {
		t.Fatalf("expected Face Trader Touch to reduce HP to 72, got %d", got)
	}
}

func TestFaceTraderTradeAddsOneFaceRelic(t *testing.T) {
	g, _ := newTestGame(t)
	beforeRelics := len(g.player.Relics)

	choice := NewFaceTraderEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Face Trader Trade to add one relic, got %d -> %d", beforeRelics, got)
	}

	gotName := g.player.Relics[len(g.player.Relics)-1].Name
	valid := map[string]bool{
		"Cultist Headpiece":    true,
		"Face of Cleric":       true,
		"Gremlin Visage":       true,
		"N'Loth's Hungry Face": true,
		"Ssserpent Head":       true,
	}
	if !valid[gotName] {
		t.Fatalf("expected Face Trader Trade to grant a face relic, got %q", gotName)
	}
}

func TestOminousForgeRummageAddsPainAndWarpedTongs(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)
	beforeRelics := len(g.player.Relics)

	choice := NewOminousForgeEvent().Choices[1]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Ominous Forge Rummage to add Pain, got deck size %d -> %d", beforeDeck, got)
	}
	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected Ominous Forge Rummage to add Warped Tongs, got relic count %d -> %d", beforeRelics, got)
	}

	wantCurse := mustCurseCard(t, catalog, "Pain").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != wantCurse {
		t.Fatalf("expected Ominous Forge Rummage to add %q, got %q", wantCurse, got)
	}
	if got := g.player.Relics[len(g.player.Relics)-1].Name; got != "Warped Tongs" {
		t.Fatalf("expected Ominous Forge Rummage to add Warped Tongs, got %q", got)
	}
}

func TestOminousForgeForgeUpgradesChosenCard(t *testing.T) {
	g, catalog := newTestGame(t)
	bash := mustIroncladCard(t, catalog, "Bash")
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{bash, strike}
	g.queuedInputs = []uint{2}

	choice := NewOminousForgeEvent().Choices[0]
	for _, action := range choice.Actions {
		action.Apply(g)
	}

	if g.player.Deck[0].Upgraded {
		t.Fatal("expected Ominous Forge Forge to leave unchosen Bash unupgraded")
	}
	if !g.player.Deck[1].Upgraded {
		t.Fatal("expected Ominous Forge Forge to upgrade chosen Strike")
	}
}

func TestMushrooms_EatHeals25Percent(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.HP = 40

	ev := NewMushroomsEvent()
	for _, a := range ev.Choices[1].Actions { // "Eat"
		a.Apply(g)
	}
	if g.player.HP != 60 {
		t.Fatalf("expected Eat to heal 25%% of 80 (40 -> 60), got %d", g.player.HP)
	}
}

func TestMushroomsAndDeadAdventurer_GatedToFloor7(t *testing.T) {
	g, _ := newTestGame(t)
	for _, ev := range []EventDef{NewMushroomsEvent(), NewDeadAdventurerEvent()} {
		g.floor = 6
		if ev.CanShow(g) {
			t.Fatalf("expected %q not to show on floor 6", ev.Name)
		}
		g.floor = 7
		if !ev.CanShow(g) {
			t.Fatalf("expected %q to show on floor 7", ev.Name)
		}
	}
}

func TestNoteForYourself_GainCardByNameAddsIronWave(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Deck)
	GainCardByName{name: "Iron Wave"}.Apply(g)
	if len(g.player.Deck) != before+1 {
		t.Fatalf("expected deck to grow by 1, got %d -> %d", before, len(g.player.Deck))
	}
	if g.player.Deck[len(g.player.Deck)-1].Name != "Iron Wave" {
		t.Fatalf("expected Iron Wave added, got %q", g.player.Deck[len(g.player.Deck)-1].Name)
	}
}

func TestBonfireSpirits_CurseYieldsRelic_BasicYieldsNothing(t *testing.T) {
	g, catalog := newTestGame(t)

	// Offering a Curse grants Spirit Poop.
	g.player.Deck = []*core.Card{core.MakeInjury()}
	g.queuedInputs = []uint{1}
	bonfireOffer{}.Apply(g)
	if !core.HasRelic(g.player.Relics, "Spirit Poop") {
		t.Fatal("expected offering a Curse to grant Spirit Poop")
	}

	// Offering a Basic card (Strike) heals nothing.
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.player.MAX_HP, g.player.HP = 80, 40
	g.queuedInputs = []uint{1}
	bonfireOffer{}.Apply(g)
	if g.player.HP != 40 {
		t.Fatalf("expected offering a Basic card to heal nothing, HP changed to %d", g.player.HP)
	}
}

func TestNewAct1Events_Registered(t *testing.T) {
	names := map[string]bool{}
	for _, ev := range Act1Events() {
		names[ev.Name] = true
	}
	for _, want := range []string{"Mushrooms", "Dead Adventurer", "Bonfire Spirits", "Wheel of Change", "A Note For Yourself"} {
		if !names[want] {
			t.Fatalf("expected %q to be registered in Act1Events", want)
		}
	}
}

func TestPotionBelt_RelicAddsTwoSlots(t *testing.T) {
	g, _ := newTestGame(t)
	if got := g.maxPotionSlots(); got != 3 {
		t.Fatalf("expected 3 base potion slots, got %d", got)
	}
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Potion Belt"})
	if got := g.maxPotionSlots(); got != 5 {
		t.Fatalf("expected 5 slots with Potion Belt, got %d", got)
	}
}

func TestAddPotion_FullBeltSwapAndKeep(t *testing.T) {
	g, _ := newTestGame(t)
	fill := func() {
		g.player.Potions = []core.Potion{{Name: "Block Potion"}, {Name: "Energy Potion"}, {Name: "Swift Potion"}}
	}

	// Discard the first potion to make room.
	fill()
	g.queuedInputs = []uint{1}
	if !g.AddPotion(core.Potion{Name: "Fire Potion"}) {
		t.Fatal("expected swap to take the incoming potion")
	}
	if g.player.Potions[0].Name != "Fire Potion" || len(g.player.Potions) != 3 {
		t.Fatalf("expected Fire Potion to replace slot 0, got %v", g.player.Potions)
	}

	// Keep current belt (option after the 3 potions) skips the incoming.
	fill()
	g.queuedInputs = []uint{4}
	if g.AddPotion(core.Potion{Name: "Fire Potion"}) {
		t.Fatal("expected keeping the belt to skip the incoming potion")
	}
	if len(g.player.Potions) != 3 || g.player.Potions[0].Name != "Block Potion" {
		t.Fatalf("expected belt unchanged when keeping, got %v", g.player.Potions)
	}
}

func TestBloodPotion_Heals20Percent(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP, g.player.HP = 80, 20
	g.player.Potions = []core.Potion{{Name: "Blood Potion"}}
	g.usePotion(0, true)
	if g.player.HP != 36 { // 20% of 80 = 16
		t.Fatalf("expected Blood Potion to heal 20%% (20 -> 36), got %d", g.player.HP)
	}
}

func TestPotion_PhaseGating(t *testing.T) {
	g, _ := newTestGame(t)

	// Combat-only potion is refused (and not consumed) outside combat.
	g.player.Potions = []core.Potion{{Name: "Fire Potion"}}
	if g.usePotion(0, false) {
		t.Fatal("expected Fire Potion to be blocked outside combat")
	}
	if len(g.player.Potions) != 1 {
		t.Fatal("expected a blocked potion not to be consumed")
	}

	// Blood Potion may be used outside combat.
	g.player.MAX_HP, g.player.HP = 80, 20
	g.player.Potions = []core.Potion{{Name: "Blood Potion"}}
	if !g.usePotion(0, false) {
		t.Fatal("expected Blood Potion to be usable outside combat")
	}
}

func TestAttackPotion_OffersZeroCostAttackCards(t *testing.T) {
	g, _ := newTestGame(t)
	c := g.RandomAttackCard()
	if c == nil {
		t.Fatal("expected a random attack card")
	}
	if c.Type != core.TypeAttack {
		t.Fatalf("expected an Attack card, got %s", c.Type)
	}
	if c.EffectiveCost() != 0 {
		t.Fatalf("expected a potion-generated card to cost 0 this turn, got %d", c.EffectiveCost())
	}
}

func TestFirePotion_AutoTargetsLoneEnemy(t *testing.T) {
	g, _ := newTestGame(t)
	enemy := newDummyEnemy(30)
	g.foes = []*en.Enemy{enemy}
	g.player.Potions = []core.Potion{{Name: "Fire Potion"}}
	if !g.usePotion(0, true) {
		t.Fatal("expected Fire Potion to resolve against the lone enemy")
	}
	if enemy.HP != 10 { // 20 damage, no block
		t.Fatalf("expected Fire Potion to deal 20 (30 -> 10), got %d", enemy.HP)
	}
}

func TestPotionKey_HandledOnlyOutOfCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP, g.player.HP = 80, 20
	g.player.Potions = []core.Potion{{Name: "Blood Potion"}}

	// In combat, the turn loop owns potions; the global handler ignores the key.
	g.inCombat = true
	if g.handleGlobalKey(keyPotion) {
		t.Fatal("expected the potion key not to be handled globally during combat")
	}

	// On the map, the global key opens the out-of-combat potion menu.
	g.inCombat = false
	g.queuedInputs = []uint{1} // pick Blood Potion
	if !g.handleGlobalKey(keyPotion) {
		t.Fatal("expected the potion key to be handled on the map")
	}
	if g.player.HP != 36 {
		t.Fatalf("expected pressing the potion key to drink Blood Potion (20 -> 36), got %d", g.player.HP)
	}
}

func TestObtainMessages_IncludeDescription(t *testing.T) {
	g, _ := newTestGame(t)

	potionOut := captureStdout(t, func() {
		g.AddPotion(core.Potion{Name: "Fire Potion", Desc: "Deal 20 damage to target enemy."})
	})
	if !strings.Contains(potionOut, "Fire Potion — Deal 20 damage to target enemy.") {
		t.Fatalf("expected potion obtain message to include description, got %q", potionOut)
	}

	relicOut := captureStdout(t, func() {
		GainSpecificRelic{relic: core.Relic{Name: "Bag of Marbles", Desc: "At the start of each combat, apply 1 Vulnerable to ALL enemies."}}.Apply(g)
	})
	if !strings.Contains(relicOut, "Bag of Marbles — At the start of each combat") {
		t.Fatalf("expected relic obtain message to include description, got %q", relicOut)
	}
}
