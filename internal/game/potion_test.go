package game

import (
	"regexp"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The potion belt and what drinking does (potion.go).

// A map-usable potion is offered whatever the state of the run: drinking a Blood
// Potion at full HP wastes it, but that is the player's decision to make.
func TestHasOutOfCombatPotion_BloodPotionOfferedEvenAtFullHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{{Name: "Blood Potion", Desc: "Heal 20% HP."}}

	g.player.HP = g.player.MAX_HP
	if !g.hasOutOfCombatPotion() {
		t.Fatal("Blood Potion at full HP should still surface the map [V] prompt")
	}

	g.player.HP = g.player.MAX_HP - 1
	if !g.hasOutOfCombatPotion() {
		t.Fatal("Blood Potion below max HP should surface the map [V] prompt")
	}
}

// And drinking it there spends it, healing nothing it cannot heal.
func TestBloodPotion_DrinkableAtFullHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{{Name: "Blood Potion"}}
	g.player.HP = g.player.MAX_HP

	captureStdout(t, func() {
		if !g.usePotion(0, false) {
			t.Fatal("expected a Blood Potion at full HP to be drinkable on the map")
		}
	})

	if g.player.HP != g.player.MAX_HP {
		t.Fatalf("expected HP to stay at the maximum, got %d/%d", g.player.HP, g.player.MAX_HP)
	}
	if len(g.player.Potions) != 0 {
		t.Fatal("expected the potion spent")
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

	// Cancel (the row after the 3 potions) leaves the incoming potion behind.
	fill()
	g.queuedInputs = []uint{4}
	if g.AddPotion(core.Potion{Name: "Fire Potion"}) {
		t.Fatal("expected cancelling to leave the incoming potion")
	}
	if len(g.player.Potions) != 3 || g.player.Potions[0].Name != "Block Potion" {
		t.Fatalf("expected belt unchanged when cancelling, got %v", g.player.Potions)
	}
}

// The last row and Esc are two answers. The row gives the potion up; Esc backs
// out without answering, and leaves the potion wherever it was offered from.
func TestAddPotion_SkipGivesUpThePotionAndEscSetsItAside(t *testing.T) {
	belt := func(g *Game) {
		g.player.Potions = []core.Potion{{Name: "Block Potion"}, {Name: "Energy Potion"}, {Name: "Swift Potion"}}
	}

	g, _ := newTestGame(t)
	belt(g)
	g.queuedInputs = []uint{4} // Skip

	out := captureStdout(t, func() {
		if g.AddPotion(core.Potion{Name: "Fire Potion"}) {
			t.Fatal("expected Skip to leave the incoming potion")
		}
	})
	if !strings.Contains(out, "Skip (give up the Fire Potion)") {
		t.Fatalf("expected the row to say what it gives up, got:\n%s", out)
	}
	if !strings.Contains(out, "Gave up the Fire Potion.") {
		t.Fatalf("expected the potion given up to be named, got:\n%s", out)
	}
	if len(g.player.Potions) != 3 || g.player.Potions[0].Name != "Block Potion" {
		t.Fatalf("expected the belt untouched, got %v", g.player.Potions)
	}

	g2, _ := newTestGame(t)
	belt(g2)
	g2.testNoInput = false // so the queued Esc is what answers
	g2.queuedKeys = []byte{keyEsc}

	out = captureStdout(t, func() {
		if g2.AddPotion(core.Potion{Name: "Fire Potion"}) {
			t.Fatal("expected Esc to leave the incoming potion")
		}
	})
	if !strings.Contains(out, "Left the Fire Potion where it was.") {
		t.Fatalf("expected backing out to say the potion stayed put, got:\n%s", out)
	}
	if len(g2.player.Potions) != 3 || g2.player.Potions[0].Name != "Block Potion" {
		t.Fatalf("expected the belt untouched, got %v", g2.player.Potions)
	}
}

// A prompt with no way out does not gain one: Esc at a mandatory choice is not
// an answer, and the prompt goes on asking.
func TestRead_EscIsNotAnAnswerToAMandatoryPrompt(t *testing.T) {
	g, _ := newTestGame(t)
	g.testNoInput = false // so the queued keys are what answers
	g.queuedKeys = []byte{keyEsc, '2'}

	var got uint
	captureStdout(t, func() { got = g.Read(3) })
	if got != 2 {
		t.Fatalf("expected the Esc to be refused and the 2 to answer, got %d", got)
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

// Sacred Bark hands over two copies of the card that was chosen, not a second
// pick out of the three.
func TestCardPotion_SacredBarkAddsTwoCopiesOfTheChosenCard(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Hand = nil
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Sacred Bark", Desc: "Double the effectiveness of potions.",
	})
	g.player.Potions = []core.Potion{{Name: "Skill Potion"}}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() {
		if !g.usePotion(0, true) {
			t.Fatal("expected the Skill Potion to resolve")
		}
	})

	if n := strings.Count(out, "Choose 1 of"); n != 1 {
		t.Fatalf("expected a single choice, got %d:\n%s", n, out)
	}
	if len(g.player.Hand) != 2 {
		t.Fatalf("expected 2 cards in hand, got %d", len(g.player.Hand))
	}
	first, second := g.player.Hand[0], g.player.Hand[1]
	if first.Name != second.Name {
		t.Fatalf("expected two copies of one card, got %s and %s", first.Name, second.Name)
	}
	if first == second {
		t.Fatal("expected the copy to be its own card, not the same pointer twice")
	}
	if first.EffectiveCost() != 0 || second.EffectiveCost() != 0 {
		t.Fatalf("expected both copies free this turn, costs %d and %d",
			first.EffectiveCost(), second.EffectiveCost())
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

// Blessing of the Forge upgrades the hand for the fight only — the same upgrade
// Armaments+ makes, so the deck is untouched when the combat ends.
func TestBlessingOfTheForge_UpgradesTheHandForTheCombat(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Hand = []*core.Card{strike}
	g.player.Deck = []*core.Card{strike}

	g.player.Potions = []core.Potion{{Name: "Blessing of the Forge"}}
	captureStdout(t, func() {
		if !g.usePotion(0, true) {
			t.Fatal("expected Blessing of the Forge to resolve")
		}
	})

	if !strike.IsUpgraded() {
		t.Fatal("expected the hand upgraded")
	}
	if strike.Upgraded {
		t.Fatal("expected a combat-only upgrade, not a permanent one")
	}

	// It leaves with the combat, like Armaments'.
	strike.ClearCombatUpgrade()
	if strike.IsUpgraded() {
		t.Fatal("expected the upgrade to end with the combat")
	}
}

// A hand with nothing to upgrade is a cancel, not a wasted potion.
func TestBlessingOfTheForge_NothingToUpgradeKeepsThePotion(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	curse := mustCurseCard(t, catalog, "Regret")
	g.player.Hand = []*core.Card{curse}
	g.player.Potions = []core.Potion{{Name: "Blessing of the Forge"}}

	captureStdout(t, func() {
		if g.usePotion(0, true) {
			t.Fatal("expected the potion to refuse a hand of curses")
		}
	})

	if len(g.player.Potions) != 1 {
		t.Fatal("expected the potion kept")
	}
}

// ─── The Uncommon potions ─────────────────────────────────────────────────────

// drinkPotion puts one potion on the belt and drinks it in combat, returning what
// it printed. The belt is otherwise empty, so the potion is always at index 0.
// ─── The map's potion menu ───────────────────────────────────────────────────

// The map lists the whole belt, so its numbers are the belt's numbers. The
// potions it will not take are shown dimmed and say why, rather than being left
// out — a menu that skipped them renumbered the rest, and the player had no way
// to see what was being carried into the next fight.
func TestUseOutOfCombatPotion_ListsTheWholeBeltAndMarksWhatItWillNotTake(t *testing.T) {
	belt := func() []core.Potion {
		return []core.Potion{
			{Name: "Entropic Brew", Desc: "Fill all your empty potion slots with random potions."},
			{Name: "Distilled Chaos", Desc: "Play the top 3 cards of your draw pile."},
			{Name: "Fruit Juice", Desc: "Raise your Max HP by 5."},
		}
	}

	g, _ := newTestGame(t)
	g.player.MAX_HP, g.player.HP = 80, 80
	g.player.Potions = belt()
	g.queuedInputs = []uint{3} // Fruit Juice, third on the belt and third on the menu

	out := captureStdout(t, func() { g.useOutOfCombatPotion() })

	for _, want := range []string{"1. Entropic Brew", "2. Distilled Chaos", "3. Fruit Juice", "4. Pour one out", "5. Cancel"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected the belt listed in its own order (%q), got:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "(in combat only)") {
		t.Fatalf("expected the combat-only potion to say so, got:\n%s", out)
	}
	if got := g.player.MAX_HP; got != 85 {
		t.Fatalf("expected the third row to drink the third potion, Max HP 80 -> %d:\n%s", got, out)
	}

	// And picking a dimmed row is answered rather than silently ignored.
	g2, _ := newTestGame(t)
	g2.player.Potions = belt()
	g2.queuedInputs = []uint{2} // Distilled Chaos, which the map will not take

	out = captureStdout(t, func() { g2.useOutOfCombatPotion() })

	if !strings.Contains(out, "Distilled Chaos can only be used in combat.") {
		t.Fatalf("expected the refusal to name the potion and the reason, got:\n%s", out)
	}
	if got := len(g2.player.Potions); got != 3 {
		t.Fatalf("expected the belt untouched by a refused pick, %d left", got)
	}
}

// The dimming is colour and the reason is words, so a monochrome terminal loses
// nothing: strip the escapes and the menu reads exactly as it did.
// The combat menu pours one out too — the fight is where a belt with no room
// costs you the drop it is about to be offered.
func TestCombatPotionMenu_PoursOneOutToFreeASlot(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(g.rng)}
	g.player.Potions = []core.Potion{
		{Name: "Fire Potion", Desc: "Deal 20 damage."},
		{Name: "Block Potion", Desc: "Gain 12 Block."},
	}
	// 'v' opens the belt, row 3 pours one out, row 1 picks the Fire Potion, then
	// the turn ends. The menus read keys rather than answering "quit", which is
	// what a headless game gives them.
	g.testNoInput = false
	g.queuedKeys = []byte{keyPotion, '3', '1', keyEndTurn}

	out := captureStdout(t, func() { g.HandleUserTurn() })

	if got := len(g.player.Potions); got != 1 || g.player.Potions[0].Name != "Block Potion" {
		t.Fatalf("expected the Fire Potion poured out, got %v:\n%s", g.player.Potions, out)
	}
	if !strings.Contains(out, "Pour one out — free a slot") {
		t.Fatalf("expected the row to be offered in combat, got:\n%s", out)
	}
}

// A potion can be poured out as well as drunk: the slot is worth more than the
// potion when the next one offered is one you want.
func TestUseOutOfCombatPotion_PoursOneOutToFreeASlot(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{
		{Name: "Entropic Brew", Desc: "Fill all your empty potion slots with random potions."},
		{Name: "Fire Potion", Desc: "Deal 20 damage."},
	}
	g.queuedInputs = []uint{3, 2} // "Pour one out", then the Fire Potion

	out := captureStdout(t, func() { g.useOutOfCombatPotion() })

	if got := len(g.player.Potions); got != 1 || g.player.Potions[0].Name != "Entropic Brew" {
		t.Fatalf("expected only the Entropic Brew left, got %v", g.player.Potions)
	}
	if !strings.Contains(out, "You pour out the Fire Potion.") {
		t.Fatalf("expected the potion poured out to be named, got:\n%s", out)
	}
}

// Cancelling the second prompt pours nothing out — and neither does a headless
// game, which answers no row at all. A prompt that destroys something is not
// resolved on the player's behalf.
func TestDiscardPotionFromBelt_CancelKeepsTheBelt(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{{Name: "Fire Potion"}, {Name: "Block Potion"}}
	g.queuedInputs = []uint{3} // the Cancel row

	captureStdout(t, func() { g.discardPotionFromBelt(g.Read) })
	if got := len(g.player.Potions); got != 2 {
		t.Fatalf("expected the belt kept on Cancel, %d potions left", got)
	}

	captureStdout(t, func() { g.discardPotionFromBelt(g.Read) }) // nothing queued
	if got := len(g.player.Potions); got != 2 {
		t.Fatalf("expected a headless read to pour nothing out, %d potions left", got)
	}
}

// A belt of combat-only potions still opens on the map: pouring one out is
// exactly what there is to do there, and the menu used to refuse to open at all.
func TestUseOutOfCombatPotion_OpensForABeltItCannotDrinkFrom(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{
		{Name: "Fire Potion", Desc: "Deal 20 damage."},
		{Name: "Block Potion", Desc: "Gain 12 Block."},
	}
	g.queuedInputs = []uint{3, 1} // "Pour one out", then the Fire Potion

	out := captureStdout(t, func() { g.useOutOfCombatPotion() })

	if got := len(g.player.Potions); got != 1 || g.player.Potions[0].Name != "Block Potion" {
		t.Fatalf("expected the Fire Potion poured out, got %v", g.player.Potions)
	}
	if strings.Contains(out, "no potions") {
		t.Fatalf("expected the menu to open, got:\n%s", out)
	}
}

func TestUseOutOfCombatPotion_ColourChangesNothingButTheColour(t *testing.T) {
	menu := func(t *testing.T) string {
		t.Helper()
		g, _ := newTestGame(t)
		g.player.Potions = []core.Potion{
			{Name: "Distilled Chaos", Desc: "Play the top 3 cards of your draw pile."},
			{Name: "Fruit Juice", Desc: "Raise your Max HP by 5."},
		}
		g.queuedInputs = []uint{3} // Cancel
		return captureStdout(t, func() { g.useOutOfCombatPotion() })
	}

	plain := menu(t)

	core.EnableColor(true)
	defer core.EnableColor(false)
	painted := menu(t)

	if painted == plain {
		t.Fatal("expected the unusable row to be dimmed once colour is on")
	}
	if got := stripANSI(painted); got != plain {
		t.Fatalf("colour changed more than the colour:\n--- plain ---\n%s\n--- painted, stripped ---\n%s", plain, got)
	}
}

// A potion that was drunk was not "removed", and the one named is the one that
// was drunk. Both were wrong at once: the belt was shortened first and the name
// read back out of the gap, so using the second of three announced the third.
func TestUsePotion_NamesThePotionUsedAndSaysItWasUsed(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.MAX_HP = 80
	g.player.Potions = []core.Potion{
		{Name: "Entropic Brew", Desc: "Fill all your empty potion slots with random potions."},
		{Name: "Fruit Juice", Desc: "Raise your Max HP by 5."},
		{Name: "Distilled Chaos", Desc: "Play the top 3 cards of your draw pile."},
	}

	out := captureStdout(t, func() {
		if !g.usePotion(1, false) {
			t.Fatal("expected Fruit Juice to be drinkable outside combat")
		}
	})

	if !strings.Contains(out, "(Fruit Juice used.)") {
		t.Fatalf("expected the potion drunk to be named as used, got:\n%s", out)
	}
	if strings.Contains(out, "Distilled Chaos") {
		t.Fatalf("expected the potion after it to go unmentioned, got:\n%s", out)
	}
	if strings.Contains(out, "Removed potion") {
		t.Fatalf("expected a drunk potion not to read as removed, got:\n%s", out)
	}

	left := []string{}
	for _, p := range g.player.Potions {
		left = append(left, p.Name)
	}
	if len(left) != 2 || left[0] != "Entropic Brew" || left[1] != "Distilled Chaos" {
		t.Fatalf("expected the Fruit Juice off the belt and the rest kept, got %v", left)
	}
}

// A potion given away at a shrine is given away, and named right for the same
// reason.
func TestRemoveChosenPotion_NamesWhatWasGivenAway(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{
		{Name: "Entropic Brew"},
		{Name: "Fruit Juice"},
		{Name: "Distilled Chaos"},
	}
	g.queuedInputs = []uint{2} // the middle one

	out := captureStdout(t, func() { RemoveChosenPotion{}.Apply(g) })

	if !strings.Contains(out, "You give away the Fruit Juice.") {
		t.Fatalf("expected the potion handed over to be named, got:\n%s", out)
	}
	if got := len(g.player.Potions); got != 2 {
		t.Fatalf("expected one potion gone, %d left", got)
	}
}

func drinkPotion(t *testing.T, g *Game, name string) string {
	t.Helper()
	g.player.Potions = []core.Potion{{Name: name}}
	var out string
	out = captureStdout(t, func() {
		if !g.usePotion(0, true) {
			t.Fatalf("expected %s to resolve", name)
		}
	})
	if len(g.player.Potions) != 0 {
		t.Fatalf("expected %s to be spent", name)
	}
	return out
}

func TestAncientPotion_GrantsOneArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}

	drinkPotion(t, g, "Ancient Potion")

	if got := g.player.PowerAmount(core.PowerArtifact); got != 1 {
		t.Fatalf("expected 1 Artifact, got %d", got)
	}
}

// Sacred Bark is the only way to two charges.
func TestAncientPotion_SacredBarkGrantsTwo(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Sacred Bark", Desc: "Double the effectiveness of potions.",
	})

	drinkPotion(t, g, "Ancient Potion")

	if got := g.player.PowerAmount(core.PowerArtifact); got != 2 {
		t.Fatalf("expected 2 Artifact under Sacred Bark, got %d", got)
	}
}

func TestEssenceOfSteel_GrantsFourPlatedArmor(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}

	drinkPotion(t, g, "Essence of Steel")

	if got := g.player.PowerAmount(core.PowerPlatedArmor); got != 4 {
		t.Fatalf("expected 4 Plated Armor, got %d", got)
	}
}

func TestLiquidBronze_GrantsThreeThorns(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}

	drinkPotion(t, g, "Liquid Bronze")

	if got := g.player.PowerAmount(core.PowerThorns); got != 3 {
		t.Fatalf("expected 3 Thorns, got %d", got)
	}
}

// Regeneration heals at the end of the turn and fades by 1 each time, unlike the
// enemies' Regenerate, which holds its number for the whole fight.
func TestRegenPotion_HealsAtEndOfTurnAndFades(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.HP = g.player.MAX_HP - 30

	drinkPotion(t, g, "Regen Potion")
	if got := g.player.PowerAmount(core.PowerRegeneration); got != 5 {
		t.Fatalf("expected 5 Regeneration, got %d", got)
	}

	before := g.player.HP
	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.HP - before; got != 5 {
		t.Fatalf("expected 5 HP healed at end of turn, got %d", got)
	}
	if got := g.player.PowerAmount(core.PowerRegeneration); got != 4 {
		t.Fatalf("expected Regeneration to fade to 4, got %d", got)
	}

	// And it leaves for good once it has faded away.
	for range 4 {
		captureStdout(t, func() { g.endPlayerTurn() })
	}
	if g.player.HasPower(core.PowerRegeneration) {
		t.Fatal("expected a faded Regeneration to leave the power list")
	}
}

func TestDistilledChaos_PlaysTheTopThreeDrawPileCards(t *testing.T) {
	g, catalog := newTestGame(t)
	enemy := newDummyEnemy(60)
	g.foes = []*en.Enemy{enemy}
	g.player.Hand = nil
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
	}
	g.player.Energy = 1

	drinkPotion(t, g, "Distilled Chaos")

	if got := g.player.Energy; got != 1 {
		t.Fatalf("expected the potion to pay for its own plays, energy 1 -> %d", got)
	}

	// Three Strikes at 6, played off the top and free — the potion pays, not the
	// energy pool.
	if got := enemy.HP; got != 60-18 {
		t.Fatalf("expected three Strikes to land (60 -> 42), got %d", got)
	}
	if got := len(g.player.DrawPile); got != 1 {
		t.Fatalf("expected 3 cards taken off the draw pile, %d left", got)
	}
}

// The potion's charge replays any card, which is what separates it from Double
// Tap: here it doubles a Skill.
func TestDuplicationPotion_PlaysTheNextCardTwice(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
	g.player.Energy = 3

	drinkPotion(t, g, "Duplication Potion")
	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.Block; got != 10 {
		t.Fatalf("expected a doubled Defend to give 10 Block, got %d", got)
	}
	if g.player.HasPower(core.PowerDuplication) {
		t.Fatal("expected the charge spent")
	}
}

// The charge is a buff and reads as one: it sat in a Role field before, so the
// only sign of it was the line the potion printed as it was drunk.
func TestDuplicationPotion_ShowsInTheBuffList(t *testing.T) {
	g, _ := newTestGame(t)
	// A real enemy: the combat screen prints the roster, and a roster line asks
	// its enemy what it intends.
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	drinkPotion(t, g, "Duplication Potion")

	out := captureStdout(t, func() { g.printCombatState() })
	if !strings.Contains(out, "Duplication (this turn, your next card is played twice)") {
		t.Fatalf("expected the charge on the buff line, got:\n%s", out)
	}

	// A second charge counts up like any other stack.
	g.player.AddPower(core.PowerDuplication, 1)
	out = captureStdout(t, func() { g.printCombatState() })
	if !strings.Contains(out, "Duplication 2 (this turn, your next 2 cards are played twice)") {
		t.Fatalf("expected two charges to read as two, got:\n%s", out)
	}
}

// The charge dies with the turn: it is "this turn", like Double Tap's.
func TestDuplicationPotion_ChargeExpiresWithTheTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}

	drinkPotion(t, g, "Duplication Potion")
	captureStdout(t, func() { g.endPlayerTurn() })

	if g.player.HasPower(core.PowerDuplication) {
		t.Fatalf("expected the charge to expire, %d left", g.player.PowerAmount(core.PowerDuplication))
	}
}

func TestElixir_ExhaustsTheChosenCards(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	// Exhaust the first card, then Skip.
	g.queuedInputs = []uint{1, 2}

	drinkPotion(t, g, "Elixir")

	if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Defend" {
		t.Fatalf("expected only the chosen card exhausted, hand: %v", g.player.Hand)
	}
	if len(g.player.ExhaustPile) != 1 || g.player.ExhaustPile[0].Name != "Strike" {
		t.Fatalf("expected the Strike in the exhaust pile, got %v", g.player.ExhaustPile)
	}
}

// Skipping the whole prompt is a cancel: the hand is untouched and the potion is
// still on the belt.
func TestElixir_SkippingKeepsThePotion(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.player.Potions = []core.Potion{{Name: "Elixir"}}
	g.queuedInputs = []uint{2} // Skip

	captureStdout(t, func() {
		if g.usePotion(0, true) {
			t.Fatal("expected a cancelled Elixir to report no use")
		}
	})

	if len(g.player.Hand) != 1 || len(g.player.Potions) != 1 {
		t.Fatalf("expected nothing spent, hand %d potions %d", len(g.player.Hand), len(g.player.Potions))
	}
}

func TestGamblersBrew_DiscardsAndRedrawsThatMany(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Bash"),
	}
	// Discard the first two, then Skip.
	g.queuedInputs = []uint{1, 1, 2}

	drinkPotion(t, g, "Gambler's Brew")

	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected the hand back to 3 cards, got %d", got)
	}
	if got := len(g.player.DiscardPile); got != 2 {
		t.Fatalf("expected 2 cards discarded, got %d", got)
	}
	bashes := 0
	for _, c := range g.player.Hand {
		if c.Name == "Bash" {
			bashes++
		}
	}
	if bashes != 2 {
		t.Fatalf("expected the two drawn Bashes in hand, got %d", bashes)
	}
}

func TestLiquidMemories_ReturnsADiscardedCardFree(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Hand = nil
	g.player.DiscardPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.queuedInputs = []uint{1}

	drinkPotion(t, g, "Liquid Memories")

	if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Bash" {
		t.Fatalf("expected Bash back in hand, got %v", g.player.Hand)
	}
	if got := g.player.Hand[0].EffectiveCost(); got != 0 {
		t.Fatalf("expected the returned card free this turn, costs %d", got)
	}
	if len(g.player.DiscardPile) != 0 {
		t.Fatalf("expected it taken out of the discard pile, %d left", len(g.player.DiscardPile))
	}
}

// The Ironclad's own potions are offered to nobody else: the Blood Potion is his
// as much as the Elixir and the Heart of Iron are.
func TestPotionPool_TheIroncladsOwnPotions(t *testing.T) {
	pool := core.BasicPotionPool()
	want := map[string]bool{"Blood Potion": false, "Elixir": false, "Heart of Iron": false}
	for _, p := range pool {
		if _, mine := want[p.Name]; !mine {
			continue
		}
		want[p.Name] = true
		if p.Class != "Ironclad" {
			t.Errorf("expected %s to be the Ironclad's, got %q", p.Name, p.Class)
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("expected %s in the pool", name)
		}
	}

	silent := core.PotionsForClass(pool, "Silent")
	if len(silent) != len(pool)-len(want) {
		t.Fatalf("expected the Silent's pool to be %d potions short, got %d of %d",
			len(want), len(silent), len(pool))
	}
}

// ─── The Rare potions ─────────────────────────────────────────────────────────

func TestHeartOfIron_GrantsSixMetallicize(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}

	drinkPotion(t, g, "Heart of Iron")

	if got := g.player.PowerAmount(core.PowerMetallicize); got != 6 {
		t.Fatalf("expected 6 Metallicize, got %d", got)
	}
}

// The player's Ritual pays out at the end of the turn it was drunk on, and every
// turn after — unlike the Cultist's, which is given a turn's grace.
func TestCultistPotion_GrantsStrengthAtEveryTurnEnd(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}

	drinkPotion(t, g, "Cultist Potion")
	if got := g.player.PowerAmount(core.PowerRitual); got != 1 {
		t.Fatalf("expected 1 Ritual, got %d", got)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.Strength; got != 1 {
		t.Fatalf("expected 1 Strength at the first turn end, got %d", got)
	}
	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected Ritual to keep paying, got %d Strength", got)
	}
}

func TestSneckoOil_DrawsFiveAndRandomizesHandCosts(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Hand = nil
	g.player.DrawPile = nil
	for range 6 {
		g.player.DrawPile = append(g.player.DrawPile, mustIroncladCard(t, catalog, "Bash"))
	}

	drinkPotion(t, g, "Snecko Oil")

	if got := len(g.player.Hand); got != 5 {
		t.Fatalf("expected 5 cards drawn, got %d", got)
	}
	// Bash is printed at 2; a randomized cost is 0-3, and across five cards at
	// least one has to have moved off the printed price.
	moved := false
	for _, c := range g.player.Hand {
		if c.EffectiveCost() != 2 {
			moved = true
		}
	}
	if !moved {
		t.Fatal("expected Snecko Oil to reprice the hand")
	}
}

func TestFruitJuice_RaisesMaxHPAndWorksOnTheMap(t *testing.T) {
	g, _ := newTestGame(t)
	maxHP := g.player.MAX_HP
	g.player.Potions = []core.Potion{{Name: "Fruit Juice"}}

	if !g.hasOutOfCombatPotion() {
		t.Fatal("expected Fruit Juice to be offered on the map")
	}
	captureStdout(t, func() {
		if !g.usePotion(0, false) {
			t.Fatal("expected Fruit Juice to resolve out of combat")
		}
	})

	if got := g.player.MAX_HP; got != maxHP+5 {
		t.Fatalf("expected Max HP %d, got %d", maxHP+5, got)
	}
}

// The brew's own slot is freed by drinking it, so a belt with two gaps comes back
// with three potions on it.
func TestEntropicBrew_FillsTheBeltIncludingItsOwnSlot(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{{Name: "Entropic Brew"}}

	if !g.hasOutOfCombatPotion() {
		t.Fatal("expected the Entropic Brew to be offered on the map")
	}
	captureStdout(t, func() {
		if !g.usePotion(0, false) {
			t.Fatal("expected the Entropic Brew to resolve out of combat")
		}
	})

	if got := len(g.player.Potions); got != g.maxPotionSlots() {
		t.Fatalf("expected a full belt of %d, got %d", g.maxPotionSlots(), got)
	}
	if core.HasPotion(g.player.Potions, "Entropic Brew") && len(g.player.Potions) == 1 {
		t.Fatal("expected the brew itself to be spent")
	}
}

// The Fairy is never drunk: it empties itself the moment the player would die,
// and it goes before a Lizard Tail.
func TestFairyInABottle_RevivesInsteadOfDying(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.MAX_HP, g.player.HP = 80, 10
	g.player.Potions = []core.Potion{{Name: "Fairy in a Bottle"}}
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Lizard Tail",
		Desc: "When you would die, heal to 50% of your Max HP instead (works once).",
	})

	out := captureStdout(t, func() { g.LoseHP(50) })

	if got := g.player.HP; got != 24 { // 30% of 80
		t.Fatalf("expected the Fairy to leave the player on 24 HP, got %d (%s)", got, out)
	}
	if len(g.player.Potions) != 0 {
		t.Fatal("expected the Fairy to be spent")
	}
	if !core.HasRelic(g.player.Relics, "Lizard Tail") {
		t.Fatal("expected the Lizard Tail to still be there — the Fairy goes first")
	}
}

func TestFairyInABottle_CannotBeDrunk(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Potions = []core.Potion{{Name: "Fairy in a Bottle"}}

	out := captureStdout(t, func() {
		if g.usePotion(0, true) {
			t.Fatal("expected the Fairy to refuse being drunk")
		}
	})

	if !strings.Contains(out, "cannot be drunk") {
		t.Fatalf("expected the refusal to be explained, got:\n%s", out)
	}
	if len(g.player.Potions) != 1 {
		t.Fatal("expected the Fairy to stay on the belt")
	}
}

// A Smoke Bomb ends the fight with the enemies still standing: no rewards, and
// none of the end-of-combat relics that pay out for a victory.
func TestSmokeBomb_EscapesWithoutRewards(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Burning Blood", Desc: "At the end of combat, heal 6 HP.",
	})
	g.player.HP = g.player.MAX_HP - 20
	gold := g.player.Gold

	drinkPotion(t, g, "Smoke Bomb")
	if !g.escapedCombat {
		t.Fatal("expected the Smoke Bomb to end the fight")
	}

	hp := g.player.HP
	out := captureStdout(t, func() { g.escapeCombat() })

	if len(g.foes) != 0 || g.escapedCombat {
		t.Fatal("expected the escape to clear the fight")
	}
	if g.player.Gold != gold || strings.Contains(out, "Card reward") {
		t.Fatalf("expected no rewards, got:\n%s", out)
	}
	if g.player.HP != hp {
		t.Fatalf("expected no end-of-combat healing on an escape, HP %d -> %d", hp, g.player.HP)
	}
}

func TestSmokeBomb_RefusedAgainstABoss(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.inBossCombat = true
	g.player.Potions = []core.Potion{{Name: "Smoke Bomb"}}

	captureStdout(t, func() {
		if g.usePotion(0, true) {
			t.Fatal("expected the Smoke Bomb to refuse a boss fight")
		}
	})

	if g.escapedCombat || len(g.player.Potions) != 1 {
		t.Fatal("expected the potion kept and the fight still on")
	}
}

// A menu that lists the same card twice is a choice with an option missing. The
// conjuring potions rolled three times and took whatever came back, so a
// Colorless Potion could offer Magnetism, Magnetism and one real alternative.
func TestCardPotions_OfferThreeDifferentCards(t *testing.T) {
	for _, name := range []string{"Attack Potion", "Skill Potion", "Power Potion", "Colorless Potion"} {
		t.Run(name, func(t *testing.T) {
			// Several runs each: one roll of one seed proves nothing about a
			// collision that only some seeds produce.
			for attempt := range 25 {
				g, _ := newTestGame(t)
				g.rng = core.NewRng(uint64(attempt))
				g.foes = []*en.Enemy{newDummyEnemy(30)}
				g.player.Hand = nil
				g.player.Potions = []core.Potion{{Name: name}}
				g.queuedInputs = []uint{1}

				out := captureStdout(t, func() { g.usePotion(0, true) })

				seen := map[string]bool{}
				for _, line := range strings.Split(out, "\n") {
					row := regexp.MustCompile(`^\s+\d+\. \[.\] (\S+)`).FindStringSubmatch(line)
					if row == nil {
						continue
					}
					if seen[row[1]] {
						t.Fatalf("seed %d offered %s twice:\n%s", attempt, row[1], out)
					}
					seen[row[1]] = true
				}
				if len(seen) != 3 {
					t.Fatalf("seed %d: expected three offers, got %d:\n%s", attempt, len(seen), out)
				}
			}
		})
	}
}

// The roller is asked again on a repeat, and gives up rather than spinning when
// the pool cannot fill the menu.
func TestDistinctCardOffers_StopsWhenThePoolIsTooSmall(t *testing.T) {
	_, catalog := newTestGame(t)
	data, ok := core.FindCard(catalog.Colorless, "Panacea")
	if !ok {
		t.Fatal("missing the card this test rolls")
	}
	rolls := 0
	offers := distinctCardOffers(3, func() *core.Card {
		rolls++
		return core.NewCard(data, core.ResolveCardEffect(data.Name))
	})

	if len(offers) != 1 {
		t.Fatalf("expected a one-card pool to fill one row, got %d", len(offers))
	}
	if rolls > 24 {
		t.Fatalf("expected the retries to be bounded, rolled %d times", rolls)
	}
}
