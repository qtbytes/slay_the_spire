package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/core"
	en "github.com/qtbytes/slay_the_spire/enemies"
)

func mustCurseCard(t *testing.T, catalog *CardCatalog, name string) *core.Card {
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

func TestActivePowerSummary_IncludesUsedPowerCards(t *testing.T) {
	g, _ := newTestGame(t)

	g.player.CombustDamage = 5
	g.player.DarkEmbrace = 1
	g.player.Metallicize = 3
	g.player.Juggernaut = 5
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
	g.Gold = 100
	looter := newDummyEnemy(0)
	looter.Name = "Looter"
	looter.GoldStolen = 30
	g.foes = []*en.Enemy{looter}

	g.removeDead()

	if got := g.Gold; got != 130 {
		t.Fatalf("expected looter death to refund stolen gold to 130, got %d", got)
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
	choice.Buff.apply(g.player)

	if got := g.player.HP; got != 49 {
		t.Fatalf("expected Big Fish Banana to heal to 49 HP, got %d", got)
	}
}

func TestBigFishDonutAddsMaxHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 40
	g.player.MAX_HP = 80

	choice := NewBigFishEvent().Choices[1]
	choice.Buff.apply(g.player)

	if got := g.player.MAX_HP; got != 85 {
		t.Fatalf("expected Big Fish Donut to raise max HP to 85, got %d", got)
	}
	if got := g.player.HP; got != 45 {
		t.Fatalf("expected Big Fish Donut to also heal current HP by 5 to 45, got %d", got)
	}
}

func TestBigFishBoxAddsRegret(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)

	choice := NewBigFishEvent().Choices[2]
	choice.Debuff.apply(g.player)

	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Big Fish Box to add Regret to deck, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Regret").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected Big Fish Box to add %q, got %q", want, got)
	}
}

func TestGoldenShrinePrayChoiceGainsGold(t *testing.T) {
	choice := NewGoldenShrineEvent().Choices[0]
	gold, ok := choice.Buff.(GainGold)
	if !ok {
		t.Fatal("expected Golden Shrine Pray choice to grant gold")
	}
	if gold.amount != 100 {
		t.Fatalf("expected Golden Shrine Pray to grant 100 gold, got %d", gold.amount)
	}
}

func TestGoldenShrineDesecrateAddsRegretAndGold(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)

	choice := NewGoldenShrineEvent().Choices[1]
	gold, ok := choice.Buff.(GainGold)
	if !ok {
		t.Fatal("expected Golden Shrine Desecrate choice to grant gold")
	}
	if gold.amount != 275 {
		t.Fatalf("expected Golden Shrine Desecrate to grant 275 gold, got %d", gold.amount)
	}
	choice.Debuff.apply(g.player)

	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected Golden Shrine Desecrate to add Regret, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Regret").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected Golden Shrine Desecrate to add %q, got %q", want, got)
	}
}

func TestSsssserpentAgreeAddsDoubtAndGold(t *testing.T) {
	g, catalog := newTestGame(t)
	beforeDeck := len(g.player.Deck)

	choice := NewSsssserpentEvent().Choices[0]
	gold, ok := choice.Buff.(GainGold)
	if !ok {
		t.Fatal("expected The Ssssserpent Agree choice to grant gold")
	}
	if gold.amount != 175 {
		t.Fatalf("expected The Ssssserpent Agree to grant 175 gold, got %d", gold.amount)
	}
	choice.Debuff.apply(g.player)

	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected The Ssssserpent Agree to add Doubt, got deck size %d -> %d", beforeDeck, got)
	}
	want := mustCurseCard(t, catalog, "Doubt").Name
	if got := g.player.Deck[len(g.player.Deck)-1].Name; got != want {
		t.Fatalf("expected The Ssssserpent Agree to add %q, got %q", want, got)
	}
}

func TestPurifierDefinitionHasRemoveChoice(t *testing.T) {
	event := NewPurifierEvent()
	if event.Name != "Purifier" {
		t.Fatalf("expected Purifier event name, got %q", event.Name)
	}
	if len(event.Choices) != 2 {
		t.Fatalf("expected Purifier to have 2 choices, got %d", len(event.Choices))
	}
	if got := event.Choices[0].Label; got != "Pray" {
		t.Fatalf("expected first Purifier choice to be Pray, got %q", got)
	}
}

func TestTransmogrifierDefinitionHasTransformChoice(t *testing.T) {
	event := NewTransmogrifierEvent()
	if event.Name != "Transmogrifier" {
		t.Fatalf("expected Transmogrifier event name, got %q", event.Name)
	}
	if len(event.Choices) != 2 {
		t.Fatalf("expected Transmogrifier to have 2 choices, got %d", len(event.Choices))
	}
	if got := event.Choices[0].Label; got != "Pray" {
		t.Fatalf("expected first Transmogrifier choice to be Pray, got %q", got)
	}
}

func TestUpgradeShrineDefinitionHasUpgradeChoice(t *testing.T) {
	event := NewUpgradeShrineEvent()
	if event.Name != "Upgrade Shrine" {
		t.Fatalf("expected Upgrade Shrine event name, got %q", event.Name)
	}
	if len(event.Choices) != 2 {
		t.Fatalf("expected Upgrade Shrine to have 2 choices, got %d", len(event.Choices))
	}
	if got := event.Choices[0].Label; got != "Pray" {
		t.Fatalf("expected first Upgrade Shrine choice to be Pray, got %q", got)
	}
}
