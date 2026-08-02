package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The combat loop itself: whose Block survives whose turn, what a full hand
// does to a draw, and which pool a fight is drawn from.

// ─── Dying to your own cards ─────────────────────────────────────────────────

// HP you spend yourself kills you as readily as HP an enemy takes: a
// Bloodletting at 2 HP is a death, not three free energy at zero. The turn used
// to carry on with the player standing at 0 HP, printing the hand again and
// asking for another card.
func TestSelfInflictedHPLoss_KillsAndEndsTheTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(g.rng)}
	captureStdout(t, func() { g.initCombat() })
	g.player.Potions = nil // no Fairy in a Bottle to stand them back up
	g.player.Relics = nil  // and no Lizard Tail
	g.player.HP = 2
	g.player.Energy = 3
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Bloodletting")}

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.HP; got != 0 {
		t.Fatalf("expected losing 3 HP at 2 HP to be fatal, got %d HP", got)
	}

	// The turn is over: nothing is asked, and the hand is not offered again.
	out := captureStdout(t, func() { g.HandleUserTurn() })
	if strings.Contains(out, "play card") {
		t.Fatalf("expected a dead player to be asked nothing, got:\n%s", out)
	}

	// And the fight ends there rather than dealing another turn.
	out = captureStdout(t, func() { g.runCombat() })
	if strings.Contains(out, "play card") {
		t.Fatalf("expected the combat loop to end at 0 HP, got:\n%s", out)
	}
	if got := len(g.foes); got == 0 {
		t.Fatal("expected the enemy still standing — this is a death, not a win")
	}
}

// The log says what the effect was worth, not what the HP bar had room for. A
// Bloodletting costs 3 HP whether or not the player had 3 to give, and a Burning
// Blood heals 6 whether or not there was 6 missing — the figures either side of
// the slash say the rest.
func TestHPLog_ReportsTheEffectRatherThanWhatWasLeftToTake(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(g.rng)}
	captureStdout(t, func() { g.initCombat() })
	g.player.Relics, g.player.Potions = nil, nil
	g.player.MAX_HP, g.player.HP = 94, 2
	g.player.Energy = 3
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Bloodletting")}

	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "You lose 3 HP. (0/94)") {
		t.Fatalf("expected the card's own 3 HP reported, got:\n%s", out)
	}
}

func TestHPLog_HealReportsTheEffectRatherThanTheRoomForIt(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{core.NewBurningBlood()}
	g.player.MAX_HP, g.player.HP = 80, 75

	out := captureStdout(t, func() { g.finishCombat() })

	if !strings.Contains(out, "Burning Blood heals 6 HP. (80/80)") {
		t.Fatalf("expected the relic's own 6 HP reported, got:\n%s", out)
	}

	// A heal with nowhere to land is still nothing, and says nothing.
	full, _ := newTestGame(t)
	full.player.Relics = []core.Relic{core.NewBurningBlood()}
	full.player.MAX_HP, full.player.HP = 80, 80

	out = captureStdout(t, func() { full.finishCombat() })

	if strings.Contains(out, "Burning Blood heals") {
		t.Fatalf("expected silence at full HP, got:\n%s", out)
	}
}

// ─── Cards played by something other than the player ─────────────────────────

// A card the player did not choose is not a card the player pays for. A Havoc,
// a Mayhem and a Distilled Chaos all throw the top of the draw pile, and it used
// to be charged at its printed price — which is how a turn holding 1 energy
// ended it at -2 after three cards came off the top.
func TestFreePlays_DoNotSpendEnergy(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(80)}
	g.player.Hand = nil
	// Three cards worth 6 energy between them, played with 1 in the pool.
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Bludgeon"), // 3
		mustIroncladCard(t, catalog, "Bash"),     // 2
		mustIroncladCard(t, catalog, "Strike"),   // 1
	}
	g.player.Energy = 1

	captureStdout(t, func() {
		for range 3 {
			g.PlayTopDrawCardDirect(false)
		}
	})

	if got := g.player.Energy; got != 1 {
		t.Fatalf("expected the pool untouched by cards it did not pay for, got %d", got)
	}
	if got := len(g.player.DrawPile); got != 0 {
		t.Fatalf("expected all three played off the top, %d left", got)
	}
	if got := len(g.player.DiscardPile); got != 3 {
		t.Fatalf("expected the three plays to land in the discard, got %d", got)
	}
}

// An X card is the exception, and by its own text: it asks how much energy there
// is and takes it, whoever threw the card.
func TestFreePlays_XCardsStillSpendThePool(t *testing.T) {
	g, catalog := newTestGame(t)
	foe := newDummyEnemy(80)
	g.foes = []*en.Enemy{foe}
	g.player.Hand = nil
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Whirlwind")}
	g.player.Energy = 2

	captureStdout(t, func() { g.PlayTopDrawCardDirect(false) })

	if got := g.player.Energy; got != 0 {
		t.Fatalf("expected the X card to drain the pool, energy 2 -> %d", got)
	}
	if got := foe.HP; got != 80-10 {
		t.Fatalf("expected two swings of 5 (80 -> 70), got %d", got)
	}
}

// ─── The end of a turn ───────────────────────────────────────────────────────

// Relics, then powers, then the cards in hand. A Plated Armor grants its Block
// before a Burn goes off, so the Burn lands on that Block and the armour is not
// dented by damage its own Block absorbed. The hand used to go first, which cost
// the HP and the stack both.
func TestEndPlayerTurn_PlatedArmorBlocksTheBurnItPrecedes(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 34
	g.player.Block = 0
	g.player.AddPower(core.PowerPlatedArmor, 3)
	g.player.Hand = []*core.Card{core.MakeBurn()} // 2 damage at end of turn

	out := captureStdout(t, func() { g.endPlayerTurn() })

	if got := g.player.HP; got != 34 {
		t.Fatalf("expected the Burn to land on the armour's Block, HP went 34 -> %d:\n%s", got, out)
	}
	if got := g.player.PowerAmount(core.PowerPlatedArmor); got != 3 {
		t.Fatalf("expected blocked damage to leave the armour at 3, got %d:\n%s", got, out)
	}
	if got := g.player.Block; got != 1 {
		t.Fatalf("expected 3 Block less the Burn's 2, got %d:\n%s", got, out)
	}
	// The order is what did it, and the log says so in order.
	armour := strings.Index(out, "Plated Armor grants")
	burn := strings.Index(out, "Burn deals")
	if armour < 0 || burn < 0 || armour > burn {
		t.Fatalf("expected the armour to grant its Block before the Burn goes off, got:\n%s", out)
	}
}

// Orichalcum keeps its place at the front of that order: it asks whether the
// turn is ending bare, and it has to ask before the powers answer.
func TestEndPlayerTurn_OrichalcumAsksBeforeThePowersGrantTheirBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Block = 0
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orichalcum",
		Desc: "If you end your turn without Block, gain 6 Block.",
	})
	g.player.AddPower(core.PowerPlatedArmor, 3)

	out := captureStdout(t, func() { g.endPlayerTurn() })

	if got := g.player.Block; got != 9 {
		t.Fatalf("expected the relic's 6 and the armour's 3 to stack, got %d:\n%s", got, out)
	}
}

// centurionAndMystic sets up the pair with their Allies wired, as the encounter
// spawner does.
func centurionAndMystic(t *testing.T, g *Game) (*en.Enemy, *en.Enemy) {
	t.Helper()
	centurion := en.NewCenturion(g.rng)
	mystic := en.NewMystic(g.rng)
	g.foes = []*en.Enemy{centurion, mystic}
	for _, f := range g.foes {
		f.Allies = &g.foes
	}
	return centurion, mystic
}

// Protect shields the Mystic for 15, and the Mystic's own turn — later in the
// same phase — must not throw that shield away. The Mystic gains no Block of
// its own, so any Block it holds afterwards came from the Centurion.
func TestCenturionProtect_ShieldSurvivesTheMysticsTurn(t *testing.T) {
	const shieldAmount = 15

	shielded := 0
	for seed := uint64(0); seed < 40 && shielded < 5; seed++ {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.player.HP, g.player.MAX_HP = 5000, 5000
		centurion, mystic := centurionAndMystic(t, g)

		for range 6 {
			out := captureStdout(t, func() { g.runEnemyTurns() })
			centurion.HP, mystic.HP = centurion.MAX_HP, mystic.MAX_HP

			if !strings.Contains(out, "raises its shield over Mystic") {
				continue
			}
			shielded++
			if mystic.Block < shieldAmount {
				t.Fatalf("seed %d: the Centurion shielded the Mystic for %d, but it ended the phase on %d Block",
					seed, shieldAmount, mystic.Block)
			}
		}
	}

	if shielded == 0 {
		t.Fatal("the Centurion never used Protect across 40 seeds — the test proved nothing")
	}
}

// Last round's Block is still shed, or enemies would hoard it forever.
func TestEnemyTurns_ShedsLastRoundsBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	foe := en.NewCultist(g.rng)
	g.foes = []*en.Enemy{foe}
	foe.Block = 12

	captureStdout(t, func() { g.runEnemyTurns() })

	if foe.Block != 0 {
		t.Fatalf("expected last round's Block to be shed, got %d", foe.Block)
	}
}

// Barricade keeps its Block through the shed.
func TestEnemyTurns_BarricadeKeepsItsBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	foe := en.NewCultist(g.rng)
	foe.AddPower(core.PowerBarricade, 1)
	g.foes = []*en.Enemy{foe}
	foe.Block = 12

	captureStdout(t, func() { g.runEnemyTurns() })

	if foe.Block != 12 {
		t.Fatalf("expected Barricade to keep its 12 Block, got %d", foe.Block)
	}
}

// Drawing and holding cards: what happens when the hand is full.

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

// Which encounter pool a fight is drawn from (game.go's
// shouldUseFirstThreeEncounterPool). The pools themselves and the rule against
// repeating a fight are in encounters_test.go; their per-act membership is in
// city_test.go and beyond_test.go.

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

// openingHand plays a turn and returns what the combat screen dealt, so a test
// can read the hand the way the player does.
func openingHand(t *testing.T, g *Game) string {
	t.Helper()
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.initCombat()
	g.queuedKeys = []byte{keyEndTurn}
	return captureStdout(t, func() { g.HandleUserTurn() })
}

// "Innate" was text with nothing behind it: the card was shuffled and drawn like
// any other. It now opens in hand, however deep in the deck it starts.
func TestInnate_OpensInHand(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = []*core.Card{core.MakeWrithe()}
	for range 20 {
		g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Strike"))
	}

	out := openingHand(t, g)

	if !strings.Contains(out, "Writhe") {
		t.Fatalf("expected the innate Writhe in the opening hand, got:\n%s", out)
	}
}

// Brutality is the card that is only innate once upgraded, so the flag is read
// off the card's current state rather than its printed text.
func TestInnate_BrutalityOnlyOnceUpgraded(t *testing.T) {
	g, catalog := newTestGame(t)
	plain := mustIroncladCard(t, catalog, "Brutality")
	if plain.IsInnate() {
		t.Fatal("expected a printed Brutality not to be innate")
	}

	upgraded := mustIroncladCard(t, catalog, "Brutality")
	upgraded.Upgrade()
	if !upgraded.IsInnate() {
		t.Fatal("expected Brutality+ to be innate")
	}

	g.player.Deck = []*core.Card{upgraded}
	for range 20 {
		g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Strike"))
	}
	if out := openingHand(t, g); !strings.Contains(out, "Brutality") {
		t.Fatalf("expected the upgraded Brutality to open in hand, got:\n%s", out)
	}
}

// The promise is that they are all in the first hand, so more innate cards than
// a hand holds buy the extra draws they need.
func TestInnate_MoreThanAHandBuysExtraDraws(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Deck = nil
	for range 7 {
		g.player.Deck = append(g.player.Deck, core.MakeWrithe())
	}
	for range 10 {
		g.player.Deck = append(g.player.Deck, mustIroncladCard(t, catalog, "Strike"))
	}

	out := openingHand(t, g)

	if got := strings.Count(out, "Writhe"); got != 7 {
		t.Fatalf("expected all 7 innate cards dealt, saw %d in:\n%s", got, out)
	}
}

// Mind Blast says Innate on the card, and the catalog is where that is read.
func TestInnate_ReadFromTheCatalogText(t *testing.T) {
	_, catalog := newTestGame(t)
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"Mind Blast", true},
		{"Writhe", true},
		{"Pride", true},
		{"Strike", false},
	} {
		data, ok := catalog.FindCardData(tc.name)
		if !ok {
			t.Fatalf("missing %s in the catalog", tc.name)
		}
		if data.Innate != tc.want {
			t.Fatalf("expected %s innate=%v, got %v", tc.name, tc.want, data.Innate)
		}
	}
}

// A multi-hit attack stops at the body. The Heart's Blood Shots read out all
// twelve swings at a player who died on the second, each one announcing damage
// against 0 HP.
func TestMultiHit_StopsWhenTheTargetFalls(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(50)
	g.foes = []*en.Enemy{foe}
	g.player.HP = 10
	g.player.MAX_HP = 57

	out := captureStdout(t, func() {
		for range 12 {
			foe.DealDamage(&g.player.Combatant, 6)
		}
	})

	if got := g.player.HP; got != 0 {
		t.Fatalf("expected the player down, got %d HP", got)
	}
	// Two swings to kill, and no more.
	if got := strings.Count(out, "deals 6 damage."); got != 2 {
		t.Fatalf("expected the attack to stop at the second hit, got %d:\n%s", got, out)
	}
}

// The same in the other direction: the swings left over from a killing blow are
// not spent on the corpse.
func TestMultiHit_StopsWhenTheEnemyFalls(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(10)
	g.foes = []*en.Enemy{foe}

	out := captureStdout(t, func() {
		for range 5 {
			g.player.DealDamage(&foe.Combatant, 6)
		}
	})

	if got := foe.HP; got != 0 {
		t.Fatalf("expected the enemy down, got %d HP", got)
	}
	if got := strings.Count(out, "deals 6 damage."); got != 2 {
		t.Fatalf("expected the attack to stop at the second hit, got %d:\n%s", got, out)
	}
}

// What comes back up is hit again: the save resolves inside the blow that felled
// it, so the next hit of the same attack finds it standing.
func TestMultiHit_ContinuesAgainstWhatGetsBackUp(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(50)
	g.foes = []*en.Enemy{foe}
	g.player.HP = 4
	g.player.MAX_HP = 57
	revives := 0
	g.player.SurviveLethal = func() bool {
		if revives > 0 {
			return false
		}
		revives++
		g.player.HP = 4
		return true
	}

	out := captureStdout(t, func() {
		for range 4 {
			foe.DealDamage(&g.player.Combatant, 6)
		}
	})

	// Down, back up, down again — and then nothing.
	if got := strings.Count(out, "deals 6 damage."); got != 2 {
		t.Fatalf("expected the revived player to take a second hit and no third, got %d:\n%s", got, out)
	}
	if revives != 1 {
		t.Fatalf("expected exactly one save, got %d", revives)
	}
}
