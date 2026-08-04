package game

import (
	"fmt"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

func giveRelic(g *Game, name string) core.Relic {
	for _, relic := range g.bossRelicPool() {
		if relic.Name == name {
			g.obtainRelic(relic)
			return relic
		}
	}
	panic("boss relic not in pool: " + name)
}

// ─── Pool ────────────────────────────────────────────────────────────────────

func TestBossRelicPool_OffersBlackBloodOnlyWithBurningBlood(t *testing.T) {
	g, _ := newTestGame(t)

	if !core.HasRelic(g.player.Relics, "Burning Blood") {
		t.Fatal("precondition: the Ironclad starts with Burning Blood")
	}
	// Black Blood is the Ironclad's Boss relic, so it is in the pool for the
	// length of the run; whether it may be offered is the gate's answer, since
	// the pool is dealt before Neow can take the starter it replaces.
	if !slicesContainRelic(g.bossRelicPool(), "Black Blood") {
		t.Fatal("expected the Ironclad's Boss pool to hold Black Blood")
	}
	if !slicesContainRelic(g.availableRelics(g.bossRelicPool()), "Black Blood") {
		t.Fatal("expected Black Blood to be offered while Burning Blood is held")
	}

	g.player.Relics = core.RemoveRelic(g.player.Relics, "Burning Blood")
	if slicesContainRelic(g.availableRelics(g.bossRelicPool()), "Black Blood") {
		t.Fatal("expected Black Blood to stop being offered once Burning Blood is gone")
	}
}

// A class relic belongs to its class's pools and nobody else's. All ten of the
// Ironclad's were in the shared pools but three, so a Silent run would have been
// offered Champion Belt and Paper Phrog.
func TestClassRelics_AreOfferedToTheirClassAlone(t *testing.T) {
	g, catalog := newTestGame(t)

	for key, own := range classRelics["Ironclad"] {
		pool := g.relicPoolCatalog()[key]
		for _, relic := range own {
			if !slicesContainRelic(pool, relic.Name) {
				t.Errorf("expected the Ironclad's %s pool to offer %s", key, relic.Name)
			}
		}
	}

	silent := &Game{rng: core.NewRng(1), catalog: catalog, testNoInput: true}
	silent.player = silentCharacter.build(catalog)
	for key, own := range classRelics["Ironclad"] {
		pool := silent.relicPoolCatalog()[key]
		for _, relic := range own {
			if slicesContainRelic(pool, relic.Name) {
				t.Errorf("%s is the Ironclad's, but the Silent's %s pool offers it", relic.Name, key)
			}
		}
	}
}

func TestRandomBossRelics_DrawsDistinctUnownedRelics(t *testing.T) {
	g, _ := newTestGame(t)

	picks := g.randomBossRelics(3)
	if len(picks) != 3 {
		t.Fatalf("expected 3 boss relic offers, got %d", len(picks))
	}
	seen := map[string]bool{}
	for _, relic := range picks {
		if seen[relic.Name] {
			t.Fatalf("expected distinct offers, got %s twice", relic.Name)
		}
		seen[relic.Name] = true
	}
}

func slicesContainRelic(pool []core.Relic, name string) bool {
	for _, relic := range pool {
		if relic.Name == name {
			return true
		}
	}
	return false
}

// ─── The energy tier ─────────────────────────────────────────────────────────

func TestBossEnergyRelics_RaiseMaxEnergyOnPickup(t *testing.T) {
	for name := range bossEnergyRelics {
		t.Run(name, func(t *testing.T) {
			g, _ := newTestGame(t)
			// Pickup effects of some of these ask for input; the test game
			// answers with quit, which the menus treat as "skip".
			before := g.player.MaxEnergy

			captureStdout(t, func() { giveRelic(g, name) })

			if got := g.player.MaxEnergy; got != before+1 {
				t.Fatalf("expected %s to raise max energy %d -> %d, got %d", name, before, before+1, got)
			}
		})
	}
}

func TestSlaversCollar_GrantsEnergyOnlyInEliteAndBossFights(t *testing.T) {
	g, _ := newTestGame(t)
	giveRelic(g, "Slaver's Collar")
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	g.initCombat()
	g.lastCombatWasElite = false
	g.inBossCombat = false
	captureStdout(t, func() { g.HandleUserTurn() })
	if got := g.player.Energy; got != g.player.MaxEnergy {
		t.Fatalf("expected no bonus energy in a normal fight, got %d", got)
	}

	g.initCombat()
	g.lastCombatWasElite = true
	captureStdout(t, func() { g.HandleUserTurn() })
	if got := g.player.Energy; got != g.player.MaxEnergy+1 {
		t.Fatalf("expected 1 bonus energy in an elite fight, got %d", got)
	}
}

// ─── Drawbacks ───────────────────────────────────────────────────────────────

func TestBustedCrown_ShrinksCardRewards(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Busted Crown") })

	if got := g.relicRewardCardCount(3); got != 1 {
		t.Fatalf("expected card rewards to shrink from 3 to 1, got %d", got)
	}
}

func TestEctoplasm_BlocksAllGoldGain(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Ectoplasm") })
	before := g.player.Gold

	out := captureStdout(t, func() { g.GainGold(100) })

	if got := g.player.Gold; got != before {
		t.Fatalf("expected gold to stay at %d, got %d", before, got)
	}
	if !strings.Contains(out, "Ectoplasm") {
		t.Fatalf("expected the lost gold to be reported, got:\n%s", out)
	}
}

func TestSozu_BlocksPotions(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Sozu") })

	out := captureStdout(t, func() { g.AddPotion(core.BasicPotionPool()[0]) })

	if got := len(g.player.Potions); got != 0 {
		t.Fatalf("expected Sozu to refuse the potion, got %d held", got)
	}
	if !strings.Contains(out, "Sozu") {
		t.Fatalf("expected the refusal to be reported, got:\n%s", out)
	}
}

func TestCoffeeDripper_RemovesRestFromTheRestSite(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Coffee Dripper") })
	g.player.HP = 10
	g.queuedInputs = []uint{2} // "Leave" — now the 2nd option

	out := captureStdout(t, func() { g.runRestSite() })

	if strings.Contains(out, "1. Rest") {
		t.Fatalf("expected Rest to be gone from the menu, got:\n%s", out)
	}
	if !strings.Contains(out, "Smith") {
		t.Fatalf("expected Smith to remain, got:\n%s", out)
	}
	if got := g.player.HP; got != 10 {
		t.Fatalf("expected no healing without a Rest option, got HP %d", got)
	}
}

func TestFusionHammer_RemovesSmithFromTheRestSite(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Fusion Hammer") })
	g.queuedInputs = []uint{2} // "Leave" — now the 2nd option

	out := captureStdout(t, func() { g.runRestSite() })

	if strings.Contains(out, "2. Smith") {
		t.Fatalf("expected Smith to be gone from the menu, got:\n%s", out)
	}
	if !strings.Contains(out, "Rest") {
		t.Fatalf("expected Rest to remain, got:\n%s", out)
	}
}

func TestCursedKey_AddsACurseWhenOpeningAChest(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Cursed Key") })
	before := len(g.player.Deck)
	g.queuedInputs = []uint{1, 2} // open the chest, leave the relic

	captureStdout(t, func() { g.runTreasure() })

	if got := len(g.player.Deck); got != before+1 {
		t.Fatalf("expected a curse added to the deck, got %d -> %d", before, got)
	}
	if got := g.player.Deck[len(g.player.Deck)-1]; got.Type != core.TypeCurse {
		t.Fatalf("expected the added card to be a Curse, got %s (%s)", got.Name, got.Type)
	}
}

func TestVelvetChoker_StopsThePlayerAtSixCards(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Velvet Choker") })

	for played := range velvetChokerLimit {
		if g.velvetChokerBlocksPlay() {
			t.Fatalf("expected card %d of the turn to be allowed", played+1)
		}
		g.player.CardsPlayedThisTurn++
	}
	if !g.velvetChokerBlocksPlay() {
		t.Fatalf("expected the %dth card to be refused", velvetChokerLimit+1)
	}
}

func TestRunicDome_HidesEnemyIntents(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Runic Dome") })
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	out := captureStdout(t, func() { g.printCombatState() })

	if strings.Contains(out, "Chomp") {
		t.Fatalf("expected the intent to be hidden, got:\n%s", out)
	}
	if !strings.Contains(out, "Runic Dome hides its intent") {
		t.Fatalf("expected the hidden-intent marker, got:\n%s", out)
	}
}

// ─── Combat behaviors ────────────────────────────────────────────────────────

func TestMarkOfPain_ShufflesTwoWoundsIntoTheDrawPile(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Mark of Pain") })

	captureStdout(t, func() { g.initCombat() })

	wounds := 0
	for _, c := range g.player.DrawPile {
		if c != nil && c.Name == "Wound" {
			wounds++
		}
	}
	if wounds != 2 {
		t.Fatalf("expected 2 Wounds in the draw pile, got %d", wounds)
	}
}

func TestPhilosophersStone_GivesEveryEnemyStrength(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Philosopher's Stone") })
	g.foes = []*en.Enemy{newDummyEnemy(20), newDummyEnemy(20)}

	captureStdout(t, func() { g.initCombat() })

	for i, foe := range g.foes {
		if got := foe.Strength; got != 1 {
			t.Fatalf("expected enemy %d to start with 1 Strength, got %d", i+1, got)
		}
	}
}

func TestSneckoEye_DrawsTwoExtraAndRandomizesCosts(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Snecko Eye") })
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	captureStdout(t, func() {
		g.initCombat()
		g.HandleUserTurn()
	})

	if got := len(g.player.Hand); got != 7 {
		t.Fatalf("expected a 7-card opening hand, got %d", got)
	}
	for _, c := range g.player.Hand {
		if c.CostForCombat == nil {
			t.Fatalf("expected Snecko Eye to price %s at random, but its cost was untouched", c.Name)
		}
		if cost := c.EffectiveCost(); cost < 0 || cost > 3 {
			t.Fatalf("expected a randomized cost in 0–3 for %s, got %d", c.Name, cost)
		}
	}
}

func TestRunicPyramid_KeepsTheHandAtEndOfTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Runic Pyramid") })
	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.Hand = []*core.Card{strike, defend}

	captureStdout(t, func() { g.endPlayerTurn() })

	if got := len(g.player.Hand); got != 2 {
		t.Fatalf("expected the hand to be kept, got %d cards", got)
	}
	if got := len(g.player.DiscardPile); got != 0 {
		t.Fatalf("expected nothing discarded, got %d cards", got)
	}
}

func TestRunicPyramid_StillExhaustsEtherealCards(t *testing.T) {
	g, catalog := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Runic Pyramid") })
	strike := mustIroncladCard(t, catalog, "Strike")
	g.player.Hand = []*core.Card{strike, core.MakeDazed()}

	captureStdout(t, func() { g.endPlayerTurn() })

	if got := len(g.player.Hand); got != 1 || g.player.Hand[0].Name != "Strike" {
		t.Fatalf("expected only the Ethereal Dazed to leave the hand, got %v", g.player.Hand)
	}
	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected the Dazed to be exhausted, got %d exhausted", got)
	}
}

// A card that goes off at the end of the turn spends itself doing so, and the
// Pyramid does not hold on to it. A Burn it kept would burn again every turn for
// the rest of the fight; the same goes for the four curses that fire here.
func TestRunicPyramid_DoesNotKeepTheCardsThatGoOffAtEndOfTurn(t *testing.T) {
	for _, name := range []string{"Burn", "Decay", "Doubt", "Shame", "Regret"} {
		t.Run(name, func(t *testing.T) {
			g, catalog := newTestGame(t)
			captureStdout(t, func() { giveRelic(g, "Runic Pyramid") })
			strike := mustIroncladCard(t, catalog, "Strike")
			card := core.MakeBurn()
			if name != "Burn" {
				card = mustCurseCard(t, catalog, name)
			}
			g.player.Hand = []*core.Card{strike, card}

			captureStdout(t, func() { g.endPlayerTurn() })

			if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Strike" {
				t.Fatalf("expected only the Strike kept, got %v", g.player.Hand)
			}
			if len(g.player.DiscardPile) != 1 || g.player.DiscardPile[0].Name != name {
				t.Fatalf("expected the %s discarded, got %v", name, g.player.DiscardPile)
			}
		})
	}
}

// It goes off once on its way out, not once per turn for the rest of the fight.
func TestRunicPyramid_ABurnBurnsOnceAndLeaves(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Runic Pyramid") })
	g.player.HP = 50
	g.player.Hand = []*core.Card{core.MakeBurn()}

	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.HP; got != 48 {
		t.Fatalf("expected the Burn to take its 2 HP, got %d", got)
	}

	// A second turn with the Burn gone from hand costs nothing.
	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.HP; got != 48 {
		t.Fatalf("expected the spent Burn not to burn again, got %d", got)
	}
}

func TestRunicCube_DrawsOnHPLoss(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Runic Cube") })
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	captureStdout(t, func() { g.initCombat() })
	g.player.Hand = nil

	captureStdout(t, func() { g.LoseHP(3) })

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Runic Cube to draw 1 card on HP loss, got %d", got)
	}
}

func TestBlackBlood_ReplacesBurningBloodAndHealsTwelve(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Black Blood") })

	if core.HasRelic(g.player.Relics, "Burning Blood") {
		t.Fatal("expected Black Blood to replace Burning Blood")
	}

	g.player.HP = 40
	g.player.MAX_HP = 80
	captureStdout(t, func() { g.finishCombat() })

	if got := g.player.HP; got != 52 {
		t.Fatalf("expected Black Blood to heal 12 HP, got %d", got)
	}
}

func TestSacredBark_DoublesPotionEffects(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Sacred Bark") })
	g.player.Potions = []core.Potion{{Name: "Strength Potion", Desc: "Gain 2 Strength."}}

	captureStdout(t, func() { g.usePotion(0, true) })

	if got := g.player.Strength; got != 4 {
		t.Fatalf("expected Sacred Bark to double 2 Strength to 4, got %d", got)
	}
}

func TestBlackStar_DropsASecondRelicFromElites(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() { giveRelic(g, "Black Star") })
	before := len(g.player.Relics)
	g.lastCombatWasElite = true

	captureStdout(t, func() { g.grantCombatRewards() })

	if got := len(g.player.Relics) - before; got != 2 {
		t.Fatalf("expected an elite to drop 2 relics with Black Star, got %d", got)
	}
}

// The Black Star's own relic is never Girya, Peace Pipe or Shovel. Both drops
// are rolled before either is picked up, so without the exclusion an elite could
// hand a run already carrying one campfire relic two more.
func TestBlackStar_ExtraRelicIsNeverACampfireRelic(t *testing.T) {
	// setup leaves the Rare pool holding only what pool says, with the Common and
	// Uncommon pools drawn dry, so an elite's drops both come from it.
	setup := func(t *testing.T, pool []core.Relic) *Game {
		t.Helper()
		g, _ := newTestGame(t)
		captureStdout(t, func() { giveRelic(g, "Black Star") })
		captureStdout(t, func() { g.obtainRelic(core.Relic{Name: "Shovel", Desc: "You can now Dig for relics at Rest Sites."}) })
		g.lastCombatWasElite = true
		g.initRelicPools()
		g.relicPools[relicPoolCommon] = nil
		g.relicPools[relicPoolUncommon] = nil
		g.relicPools[relicPoolRare] = pool
		return g
	}

	campfire := []core.Relic{
		{Name: "Girya", Desc: "You can now gain Strength at Rest Sites (up to 3 times)."},
		{Name: "Peace Pipe", Desc: "You can now remove cards from your deck at Rest Sites."},
	}
	g := setup(t, campfire)
	captureStdout(t, func() { g.grantCombatRewards() })
	if got := len(g.relicPools[relicPoolRare]); got != 1 {
		t.Fatalf("expected the extra relic to pass over the campfire relics, %d of 2 left in the pool", got)
	}
	if held := g.campfireRelicsHeld(); held > maxCampfireRelics {
		t.Fatalf("expected at most %d campfire relics, holding %d", maxCampfireRelics, held)
	}

	// The control: the same elite with two relics it may give does drop both, so
	// what stopped the second above was the exclusion and not an empty pool.
	g = setup(t, append([]core.Relic{
		{Name: "Ginger", Desc: "You can no longer become Weakened."},
		{Name: "Turnip", Desc: "You can no longer become Frail."},
	}, campfire...))
	captureStdout(t, func() { g.grantCombatRewards() })
	if got := len(g.relicPools[relicPoolRare]); got != 2 {
		t.Fatalf("expected two drops when two can be taken, %d of 4 left in the pool", got)
	}
	for _, name := range []string{"Ginger", "Turnip"} {
		if !core.HasRelic(g.player.Relics, name) {
			t.Fatalf("expected the elite to drop %s, holding %v", name, g.player.Relics)
		}
	}
}

// ─── Pickup effects ──────────────────────────────────────────────────────────

func TestEmptyCage_RemovesTwoChosenCards(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Deck)
	g.queuedInputs = []uint{1, 1}

	captureStdout(t, func() { giveRelic(g, "Empty Cage") })

	if got := len(g.player.Deck); got != before-2 {
		t.Fatalf("expected 2 cards removed, got deck %d -> %d", before, got)
	}
}

func TestPandorasBox_TransformsEveryStrikeAndDefend(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Deck)

	captureStdout(t, func() { giveRelic(g, "Pandora's Box") })

	if got := len(g.player.Deck); got != before {
		t.Fatalf("expected the deck size to be unchanged, got %d -> %d", before, got)
	}
	for _, c := range g.player.Deck {
		if c.Name == "Strike" || c.Name == "Defend" {
			t.Fatalf("expected no Strike or Defend to survive, found %s", c.Name)
		}
	}
}

// What comes out of a Transform is a card added to the deck, and an egg hatches
// over one of those wherever it came from. A Pandora's Box under a Toxic Egg is
// a deck of upgraded Skills, and it used to be a deck of printed ones.
func TestPandorasBox_EggsHatchOverWhatItTransforms(t *testing.T) {
	g, _ := newTestGame(t)
	giveCombatRelic(t, g, "Toxic Egg")

	captureStdout(t, func() { giveRelic(g, "Pandora's Box") })

	skills, upgraded := 0, 0
	for _, c := range g.player.Deck {
		if c.Type != core.TypeSkill {
			continue
		}
		skills++
		if c.Upgraded {
			upgraded++
		}
	}
	if skills == 0 {
		t.Fatal("expected the Box to turn up at least one Skill to hatch over")
	}
	if upgraded != skills {
		t.Fatalf("expected the Toxic Egg to upgrade every Skill it made, got %d of %d", upgraded, skills)
	}
	// And only its own type: the Attacks it made are as printed.
	for _, c := range g.player.Deck {
		if c.Type == core.TypeAttack && c.Upgraded {
			t.Fatalf("expected the Toxic Egg to leave the Attacks alone, %s came up upgraded", c.Name)
		}
	}
}

// The Ceramic Fish is paid for a Transform too — the same "you added a card"
// the eggs answer.
func TestPandorasBox_CeramicFishPaysForEachTransform(t *testing.T) {
	g, _ := newTestGame(t)
	giveCombatRelic(t, g, "Ceramic Fish")
	strikes, defends := 0, 0
	for _, c := range g.player.Deck {
		switch c.Name {
		case "Strike":
			strikes++
		case "Defend":
			defends++
		}
	}
	transforms := strikes + defends
	gold := g.player.Gold

	captureStdout(t, func() { giveRelic(g, "Pandora's Box") })

	if want := gold + 9*transforms; g.player.Gold != want {
		t.Fatalf("expected 9 gold for each of %d transforms (%d), got %d", transforms, want, g.player.Gold)
	}
}

func TestAstrolabe_TransformsAndUpgradesThreeCards(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Deck)
	g.queuedInputs = []uint{1, 2, 3}

	captureStdout(t, func() { giveRelic(g, "Astrolabe") })

	if got := len(g.player.Deck); got != before {
		t.Fatalf("expected the deck size to be unchanged, got %d -> %d", before, got)
	}
	upgraded := 0
	for _, c := range g.player.Deck {
		if c.Upgraded {
			upgraded++
		}
	}
	if upgraded != 3 {
		t.Fatalf("expected 3 upgraded cards, got %d", upgraded)
	}
}

// One selection, off the deck as it stands: the three picks are made against a
// single list, and nothing the relic itself puts into the deck is offered back.
// Asked one prompt at a time, the second list held the card the first transform
// had just made.
func TestAstrolabe_ChoosesAllThreeFromOneList(t *testing.T) {
	g, _ := newTestGame(t)
	deckSize := len(g.player.Deck)
	g.queuedInputs = []uint{1, 2, 3}

	out := captureStdout(t, func() { giveRelic(g, "Astrolabe") })

	if got := strings.Count(out, "Astrolabe: choose"); got != 1 {
		t.Fatalf("expected one selection prompt, got %d:\n%s", got, out)
	}
	// The list is the deck, printed once — the transformed cards come after it.
	if got := strings.Count(out, "Transformed "); got != 3 {
		t.Fatalf("expected 3 transforms, got %d:\n%s", got, out)
	}
	listEnd := strings.Index(out, "Chose ")
	if listEnd < 0 {
		t.Fatalf("expected the picks to be confirmed, got:\n%s", out)
	}
	if strings.Contains(out[:listEnd], "Transformed ") {
		t.Fatalf("expected nothing to transform until all three were picked, got:\n%s", out)
	}
	// Every row offered was a card the deck already held.
	if rows := strings.Count(out[:listEnd], "\n    "); rows != deckSize {
		t.Fatalf("expected the %d-card deck listed once, got %d rows:\n%s", deckSize, rows, out)
	}
}

// A card already picked keeps its row and is refused rather than counted twice —
// three picks are three cards.
func TestAstrolabe_RefusesTheSameCardTwice(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{1, 1, 2, 3}

	out := captureStdout(t, func() { giveRelic(g, "Astrolabe") })

	if !strings.Contains(out, "Already chosen.") {
		t.Fatalf("expected the repeat pick to be refused, got:\n%s", out)
	}
	if got := strings.Count(out, "Transformed "); got != 3 {
		t.Fatalf("expected 3 distinct cards transformed, got %d:\n%s", got, out)
	}
	upgraded := 0
	for _, c := range g.player.Deck {
		if c.Upgraded {
			upgraded++
		}
	}
	if upgraded != 3 {
		t.Fatalf("expected 3 upgraded cards, got %d", upgraded)
	}
}

func TestTinyHouse_GivesItsWholeShoppingList(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 50
	g.player.MAX_HP = 80
	beforeGold, beforeDeck := g.player.Gold, len(g.player.Deck)
	g.queuedInputs = []uint{1} // take the offered card

	captureStdout(t, func() { giveRelic(g, "Tiny House") })

	if got := g.player.MAX_HP; got != 85 {
		t.Fatalf("expected Max HP 80 -> 85, got %d", got)
	}
	if got := g.player.Gold; got != beforeGold+50 {
		t.Fatalf("expected 50 gold, got %d -> %d", beforeGold, got)
	}
	if got := len(g.player.Potions); got != 1 {
		t.Fatalf("expected 1 potion, got %d", got)
	}
	if got := len(g.player.Deck); got != beforeDeck+1 {
		t.Fatalf("expected 1 card added, got deck %d -> %d", beforeDeck, got)
	}
}

func TestCallingBell_GivesACurseAndThreeRelics(t *testing.T) {
	g, _ := newTestGame(t)
	beforeRelics, beforeDeck := len(g.player.Relics), len(g.player.Deck)
	// Take whatever is offered first, three times over.
	g.queuedInputs = []uint{1, 1, 1}

	captureStdout(t, func() { giveRelic(g, "Calling Bell") })

	// Calling Bell itself, plus the 3 it summons.
	if got := len(g.player.Relics) - beforeRelics; got != 4 {
		t.Fatalf("expected Calling Bell plus 3 relics, got %d new relics", got)
	}
	if got := len(g.player.Deck) - beforeDeck; got != 1 {
		t.Fatalf("expected 1 curse added, got %d cards", got)
	}
	// The unique Curse the relic's text promises: the Bell's own, which no pool
	// holds and no removal will take back.
	got := g.player.Deck[beforeDeck]
	if got.Name != "Curse of the Bell" || got.Type != core.TypeCurse {
		t.Fatalf("expected Curse of the Bell, got %s (%s)", got.Name, got.Type)
	}
	if !got.Unremovable {
		t.Fatal("expected the Bell's Curse to be unremovable")
	}
}

// The Bell's three relics are offered, not handed over: the player picks the
// order they arrive in and can walk away from the ones they do not want.
func TestCallingBell_RelicsAreTakenInTheChosenOrderAndCanBeLeft(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Relics)
	// Take the third on offer, then the second of what is left, then leave the
	// last one behind.
	g.queuedInputs = []uint{3, 2, 2}

	out := captureStdout(t, func() { giveRelic(g, "Calling Bell") })

	// The Bell itself plus the two that were taken.
	if got := len(g.player.Relics) - before; got != 3 {
		t.Fatalf("expected the Bell and 2 chosen relics, got %d new relics", got)
	}
	if !strings.Contains(out, "leave the rest of the Bell's relics behind") {
		t.Fatalf("expected the last relic to be left behind, got:\n%s", out)
	}

	// The order taken is the order they were picked, not the order rolled.
	offered := callingBellOffers(t, out)
	taken := []string{g.player.Relics[before+1].Name, g.player.Relics[before+2].Name}
	if taken[0] != offered[2] || taken[1] != offered[1] {
		t.Fatalf("expected %q then %q, got %v", offered[2], offered[1], taken)
	}
}

// callingBellOffers reads the three relic names off the Bell's first menu.
func callingBellOffers(t *testing.T, out string) []string {
	t.Helper()
	_, menu, ok := strings.Cut(out, "Calling Bell offers:\n")
	if !ok {
		t.Fatalf("expected the Bell to offer 3 relics, got:\n%s", out)
	}
	var names []string
	for i, line := range strings.Split(menu, "\n") {
		if i >= 3 {
			break
		}
		name, _, ok := strings.Cut(strings.TrimSpace(line), " — ")
		if !ok {
			t.Fatalf("expected a named relic row, got %q", line)
		}
		names = append(names, strings.TrimSpace(strings.TrimPrefix(name, fmt.Sprintf("%d.", i+1))))
	}
	return names
}

// ─── Sources ─────────────────────────────────────────────────────────────────

func TestRunBossChest_OffersThreeBossRelicsAndCanBeDeclined(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Relics)
	g.queuedInputs = []uint{1, 4} // open it, then take none of the three

	out := captureStdout(t, func() { g.runBossChest() })

	if got := strings.Count(out, " — "); got < 3 {
		t.Fatalf("expected 3 relic offers to be listed, got:\n%s", out)
	}
	if got := len(g.player.Relics); got != before {
		t.Fatalf("expected declining to grant nothing, got %d -> %d", before, got)
	}
}

// A chest left unopened shows nothing and gives nothing — the state a quick
// restart drops back out of, into the boss's rewards.
func TestRunBossChest_LeftUnopenedShowsNothing(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.player.Relics)
	g.queuedInputs = []uint{2} // leave it

	out := captureStdout(t, func() { g.runBossChest() })

	if !strings.Contains(out, "You leave the boss chest unopened.") {
		t.Fatalf("expected the chest to be left unopened, got:\n%s", out)
	}
	if strings.Contains(out, "It holds:") {
		t.Fatalf("expected an unopened chest to show nothing, got:\n%s", out)
	}
	if got := len(g.player.Relics); got != before {
		t.Fatalf("expected nothing taken, got %d -> %d", before, got)
	}
}

func TestRunBossChest_ClaimsTheChosenRelic(t *testing.T) {
	g, _ := newTestGame(t)
	// Counting relics would not do: one of the offers is Black Blood, which
	// replaces the starter rather than joining it.
	fromTheBossTier := map[string]bool{}
	for _, relic := range g.bossRelicPool() {
		fromTheBossTier[relic.Name] = true
	}
	g.queuedInputs = []uint{1, 1, 1, 1} // take the first; spare inputs for pickup prompts

	captureStdout(t, func() { g.runBossChest() })

	for _, relic := range g.player.Relics {
		if fromTheBossTier[relic.Name] {
			return
		}
	}
	t.Fatalf("expected the chosen relic to be claimed, holding %v", g.player.Relics)
}

func TestBossRelicSwap_TradesTheStarterRelic(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{1, 1, 1, 1}

	captureStdout(t, func() { BossRelicSwap{}.Apply(g) })

	if core.HasRelic(g.player.Relics, "Burning Blood") {
		t.Fatal("expected Neow to take the starter relic")
	}
	if len(g.player.Relics) == 0 {
		t.Fatal("expected a boss relic in exchange")
	}
}

// The one trade the swap may not make: a relic for its own upgrade. Black Blood
// replaces Burning Blood, so a Neow who drew before taking the starter could
// hand the Ironclad back the same relic worth twice as much.
func TestBossRelicSwap_NeverTradesTheStarterForItsUpgrade(t *testing.T) {
	for seed := range uint64(150) {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.relicPools = nil // deal this game's pools with Burning Blood in hand

		out := captureStdout(t, func() { BossRelicSwap{}.Apply(g) })

		if strings.Contains(out, "Black Blood") {
			t.Fatalf("seed %d: the swap handed back the starter upgraded:\n%s", seed, out)
		}
		if core.HasRelic(g.player.Relics, "Burning Blood") {
			t.Fatalf("seed %d: expected the starter taken", seed)
		}
	}
}

// The chest is a room of its own — floor 17 in the Exordium, 34 in the City —
// rather than a postscript printed on the boss's floor.
func TestBossChest_IsTheFloorAfterTheBoss(t *testing.T) {
	for _, tc := range []struct {
		act   int
		floor uint8
	}{{act: 1, floor: 17}, {act: 2, floor: 34}} {
		g, _ := newTestGame(t)
		g.act = tc.act
		g.floor = uint8(actmap.FirstFloor(tc.act) + actmap.ActFloors) // the boss's floor

		out := captureStdout(t, func() { g.runBossChestRoom() })

		if g.floor != tc.floor {
			t.Fatalf("act %d: expected the chest on floor %d, got %d", tc.act, tc.floor, g.floor)
		}
		if !strings.Contains(out, fmt.Sprintf("── Floor %d: Boss Chest ──", tc.floor)) {
			t.Fatalf("act %d: expected the chest to announce its floor, got:\n%s", tc.act, out)
		}
	}
}

// The Beyond has no chest floor: its boss ends the climb.
func TestBossChest_TheBeyondHasNone(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = actmap.FinalAct
	before := len(g.player.Relics)

	out := captureStdout(t, func() { g.runBossChestRoom() })

	if out != "" {
		t.Fatalf("expected no chest after the final boss, got:\n%s", out)
	}
	if got := len(g.player.Relics); got != before {
		t.Fatalf("expected no relic offered, got %d -> %d", before, got)
	}
}

// Nor does the final boss pay out: there is no floor left to spend it on.
func TestFinalBoss_GrantsNoCombatRewards(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = actmap.FinalAct
	g.inBossCombat = true
	beforeGold, beforeDeck := g.player.Gold, len(g.player.Deck)

	captureStdout(t, func() { g.grantCombatRewards() })

	if g.player.Gold != beforeGold || len(g.player.Deck) != beforeDeck {
		t.Fatalf("expected nothing from the final boss, got %d gold and %d cards",
			g.player.Gold-beforeGold, len(g.player.Deck)-beforeDeck)
	}
}

// An earlier act's boss still pays out in full.
func TestActBoss_StillGrantsCombatRewards(t *testing.T) {
	g, _ := newTestGame(t)
	g.act = 1
	g.inBossCombat = true
	beforeGold := g.player.Gold

	captureStdout(t, func() { g.grantCombatRewards() })

	if g.player.Gold <= beforeGold {
		t.Fatalf("expected the act boss to still pay gold, got %d -> %d", beforeGold, g.player.Gold)
	}
}
