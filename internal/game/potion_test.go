package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The potion belt and what drinking does (potion.go).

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

// The Colorless Potion is the fourth of the card-conjuring potions: three
// Colorless cards to choose from, the chosen one free for the turn.
func TestColorlessPotion_OffersThreeColorlessCardsFree(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Hand = nil
	g.player.Potions = []core.Potion{{Name: "Colorless Potion"}}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() {
		if !g.usePotion(0, true) {
			t.Fatal("expected the Colorless Potion to resolve")
		}
	})

	if n := strings.Count(out, "Choose 1 of 3 cards from Colorless Potion:"); n != 1 {
		t.Fatalf("expected one offer of three cards, got:\n%s", out)
	}
	if len(g.player.Hand) != 1 {
		t.Fatalf("expected one card in hand, got %d", len(g.player.Hand))
	}
	card := g.player.Hand[0]
	if _, ok := core.FindCard(catalog.Colorless, card.Name); !ok {
		t.Fatalf("expected a Colorless card, got %s", card.Name)
	}
	if card.EffectiveCost() != 0 {
		t.Fatalf("expected the conjured card free this turn, costs %d", card.EffectiveCost())
	}
	if len(g.player.Potions) != 0 {
		t.Fatal("expected the potion spent")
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

func TestUsePotion_ToyOrnithopterHealsFiveHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Toy Ornithopter",
		Desc: "Whenever you use a potion, heal 5 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 60
	g.player.Potions = []core.Potion{{Name: "Block Potion", Desc: "Gain 12 Block."}}

	used := g.usePotion(0, true)
	if !used {
		t.Fatal("expected potion use to succeed")
	}
	if got := g.player.HP; got != 65 {
		t.Fatalf("expected Toy Ornithopter to heal to 65 HP, got %d", got)
	}
	if got := len(g.player.Potions); got != 0 {
		t.Fatalf("expected used potion to be removed, got %d potions left", got)
	}
}

// ─── The rarity tiers ─────────────────────────────────────────────────────────

// The tiers exist to be rolled at 65/25/10 (global_statistics.md), so a long run
// of rolls has to land in that shape — not uniformly across the whole list.
func TestRollWeightedPotion_FollowsTheTierOdds(t *testing.T) {
	g, _ := newTestGame(t)
	pool := g.potionPool()
	for _, rarity := range []core.PotionRarity{core.PotionCommon, core.PotionUncommon, core.PotionRare} {
		if len(core.PotionsOfRarity(pool, rarity)) == 0 {
			// An empty tier falls through to the next by design, which moves every
			// share. There is nothing to measure until all three are stocked.
			t.Skipf("no %v potions yet", rarity)
		}
	}

	const rolls = 4000
	got := map[core.PotionRarity]int{}
	for range rolls {
		got[g.rollWeightedPotion().Rarity]++
	}

	for rarity, want := range map[core.PotionRarity]int{
		core.PotionCommon:   65,
		core.PotionUncommon: 25,
		core.PotionRare:     10,
	} {
		share := got[rarity] * 100 / rolls
		if share < want-6 || share > want+6 {
			t.Errorf("expected %v potions around %d%% of rolls, got %d%%", rarity, want, share)
		}
	}
}

// The events and relics the reference lists as exceptions ignore the tiers, so
// their roll is flat across the whole pool.
func TestRollUniformPotion_IgnoresTheTiers(t *testing.T) {
	g, _ := newTestGame(t)
	pool := g.potionPool()
	if len(core.PotionsOfRarity(pool, core.PotionCommon)) == len(pool) {
		t.Skip("every potion is still Common; the uniform roll cannot be told apart yet")
	}

	const rolls = 4000
	commons := 0
	for range rolls {
		if g.rollUniformPotion().Rarity == core.PotionCommon {
			commons++
		}
	}
	// Flat means the Common share is just the Common share of the list.
	want := len(core.PotionsOfRarity(pool, core.PotionCommon)) * 100 / len(pool)
	if share := commons * 100 / rolls; share < want-6 || share > want+6 {
		t.Fatalf("expected a flat roll to draw Commons about %d%% of the time, got %d%%", want, share)
	}
}

// A potion belonging to another character is never rolled for this one.
func TestPotionPool_DropsTheOtherClassesPotions(t *testing.T) {
	g, _ := newTestGame(t)
	if g.player.Name != "Ironclad" {
		t.Fatalf("expected the test game to run the Ironclad, got %s", g.player.Name)
	}
	for _, p := range g.potionPool() {
		if p.Class != "" && p.Class != "Ironclad" {
			t.Fatalf("the Ironclad's pool offers %s, which belongs to %s", p.Name, p.Class)
		}
	}
}
