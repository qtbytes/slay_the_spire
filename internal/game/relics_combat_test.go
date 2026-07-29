package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// Relics that fire on the shape of a combat rather than on what is played in it:
// the opening bell, the start and end of a turn, and the first HP lost. The ones
// that answer a card go in relics_card_test.go, the ones that only matter
// between fights in relics_map_test.go, and the pickup-only ones in
// relics_pickup_test.go.

func TestGremlinVisage_AppliesWeakAtCombatStart(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Gremlin Visage",
		Desc: "Start each combat with 1 Weak.",
	})

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected Gremlin Visage to apply 1 Weak at combat start, got %d", got)
	}
}

func TestInitCombat_ClockworkSouvenirGrantsArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Clockwork Souvenir",
		Desc: "Start each combat with 1 Artifact.",
	})

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerArtifact); got != 1 {
		t.Fatalf("expected Clockwork Souvenir to grant 1 Artifact, got %d", got)
	}
}

func TestInitCombat_SlingOfCourageGrantsStrengthInEliteCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Sling of Courage",
		Desc: "Start each Elite combat with 2 Strength.",
	})

	g.lastCombatWasElite = true
	g.initCombat()

	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected Sling of Courage to grant 2 Strength in elite combat, got %d", got)
	}

	g.lastCombatWasElite = false
	g.initCombat()

	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected Sling of Courage to grant no Strength in normal combat, got %d", got)
	}
}

func TestInitCombat_ToolboxAddsColorlessCardToHand(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Toolbox",
		Desc: "At the start of each combat, choose 1 of 3 random Colorless cards and add the chosen card into your hand.",
	})
	g.queuedInputs = []uint{1}

	g.initCombat()

	foundColorless := false
	for _, c := range g.player.Hand {
		for _, colorless := range g.catalog.Colorless {
			if c.Name == colorless.Name {
				foundColorless = true
				break
			}
		}
		if foundColorless {
			break
		}
	}
	if !foundColorless {
		t.Fatal("expected Toolbox to add a Colorless card to hand at combat start")
	}
}

func TestWarpedTongs_UpgradesRandomHandCardForCombatAtStartOfTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Warped Tongs",
		Desc: "At the start of your turn, Upgrade a random card in your hand for the rest of combat.",
	})

	strike := mustIroncladCard(t, catalog, "Strike")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.DrawPile = []*core.Card{strike, defend}
	g.player.DiscardPile = nil
	g.player.Hand = nil
	g.player.Energy = 0

	g.HandleUserTurn()

	upgraded := 0
	for _, c := range g.player.Hand {
		if c != nil && c.CombatUpgrade {
			upgraded++
		}
	}
	if upgraded != 1 {
		t.Fatalf("expected Warped Tongs to combat-upgrade exactly 1 hand card, got %d", upgraded)
	}
}

func TestWarpedTongs_SkipsStatusCurseAndAlreadyUpgradedCards(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Warped Tongs",
		Desc: "At the start of your turn, Upgrade a random card in your hand for the rest of combat.",
	})

	strike := mustIroncladCard(t, catalog, "Strike")
	strike.Upgrade()
	wound := core.MakeWound()
	injury := core.MakeInjury()
	g.player.DrawPile = []*core.Card{strike, wound, injury}
	g.player.DiscardPile = nil
	g.player.Hand = nil
	g.player.Energy = 0

	g.HandleUserTurn()

	for _, c := range g.player.Hand {
		if c == nil {
			continue
		}
		if c.Name == "Wound" && c.CombatUpgrade {
			t.Fatal("expected Warped Tongs not to upgrade status cards")
		}
		if c.Name == "Injury" && c.CombatUpgrade {
			t.Fatal("expected Warped Tongs not to upgrade curse cards")
		}
		if c.Name == "Strike" && c.CombatUpgrade {
			t.Fatal("expected Warped Tongs not to combat-upgrade already permanently upgraded cards")
		}
	}
}

func TestFaceRelics_AreFlavorOnlyDuringCombatInit(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Cultist Headpiece", Desc: "You feel more talkative."},
		core.Relic{Name: "Face of Cleric", Desc: "The face smiles benevolently."},
		core.Relic{Name: "Ssserpent Head", Desc: "Whenever you enter a ? room, gain 50 Gold."},
	)

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerWeak); got != 0 {
		t.Fatalf("expected face relics not to apply Weak, got %d", got)
	}
	if got := g.player.PowerAmount(core.PowerArtifact); got != 0 {
		t.Fatalf("expected face relics not to grant Artifact, got %d", got)
	}
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected face relics not to grant Strength, got %d", got)
	}
	if got := g.player.Gold; got != 0 {
		t.Fatalf("expected face relics not to change gold during combat init, got %d", got)
	}
}

func TestInitCombat_AnchorGrantsTenBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Anchor",
		Desc: "Start each combat with 10 Block.",
	})

	g.initCombat()

	if got := g.player.Block; got != 10 {
		t.Fatalf("expected Anchor to grant 10 Block at combat start, got %d", got)
	}
}

// Combat-start Block has to survive the first turn's block decay, or Anchor
// would be granted and immediately wiped before the player ever acts.
func TestAnchor_BlockSurvivesFirstTurnAndDecaysOnTheSecond(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Anchor",
		Desc: "Start each combat with 10 Block.",
	})

	g.initCombat()
	g.HandleUserTurn()

	if got := g.player.Block; got != 10 {
		t.Fatalf("expected Anchor's 10 Block to survive the first turn start, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Block to decay at the second turn start, got %d", got)
	}
}

func TestInitCombat_BagOfMarblesAppliesVulnerableToAllEnemies(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Bag of Marbles",
		Desc: "At the start of each combat, apply 1 Vulnerable to ALL enemies.",
	})
	e1 := newDummyEnemy(20)
	e2 := newDummyEnemy(20)
	g.foes = []*en.Enemy{e1, e2}

	g.initCombat()

	if got := e1.PowerAmount(core.PowerVulnerable); got != 1 {
		t.Fatalf("expected Bag of Marbles to apply 1 Vulnerable to first enemy, got %d", got)
	}
	if got := e2.PowerAmount(core.PowerVulnerable); got != 1 {
		t.Fatalf("expected Bag of Marbles to apply 1 Vulnerable to second enemy, got %d", got)
	}
}

func TestInitCombat_BloodVialHealsTwoHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Blood Vial",
		Desc: "At the start of each combat, heal 2 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 70

	g.initCombat()

	if got := g.player.HP; got != 72 {
		t.Fatalf("expected Blood Vial to heal to 72 HP, got %d", got)
	}
}

func TestInitCombat_BronzeScalesAddsCombatThorns(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Bronze Scales",
		Desc: "Start each combat with 3 Thorns.",
	})

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerThorns); got != 3 {
		t.Fatalf("expected Bronze Scales to grant 3 combat thorns, got %d", got)
	}
}

func TestInitCombat_LanternAddsOneEnergyOnFirstTurnOnly(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Lantern",
		Desc: "Start each combat with an additional [E].",
	})

	g.initCombat()
	g.HandleUserTurn()

	if got := g.player.Energy; got != 4 {
		t.Fatalf("expected Lantern to grant 4 energy on first turn, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Lantern bonus to be consumed after first turn, got %d energy on second turn", got)
	}
}

func TestInitCombat_OddlySmoothStoneGrantsDexterity(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Oddly Smooth Stone",
		Desc: "Start each combat with 1 Dexterity.",
	})

	g.initCombat()

	if got := g.player.Dexterity; got != 1 {
		t.Fatalf("expected Oddly Smooth Stone to grant 1 Dexterity, got %d", got)
	}
}

func TestInitCombat_VajraGrantsStrength(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Vajra",
		Desc: "Start each combat with 1 Strength.",
	})

	g.initCombat()

	if got := g.player.Strength; got != 1 {
		t.Fatalf("expected Vajra to grant 1 Strength, got %d", got)
	}
}

func TestHandleUserTurn_HappyFlowerGrantsEnergyEveryThirdTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Happy Flower",
		Desc: "Every 3 turns, gain [E].",
	})

	g.HandleUserTurn()
	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Happy Flower not to trigger on first turn, got %d energy", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()
	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Happy Flower not to trigger on second turn, got %d energy", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()
	if got := g.player.Energy; got != 4 {
		t.Fatalf("expected Happy Flower to grant 4 energy on third turn, got %d", got)
	}
}

// Happy Flower counts turns for the whole run, not per combat: a fight won in
// two turns leaves it one turn short, and the next fight opens with the Energy
// on turn 1.
func TestInitCombat_HappyFlowerCounterCarriesIntoNextCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Happy Flower",
		Desc: "Every 3 turns, gain [E].",
	})

	// Win the first fight in two turns, leaving the counter at 2 of 3.
	g.HandleUserTurn()
	g.endPlayerTurn()
	g.HandleUserTurn()
	g.endPlayerTurn()
	if cur, _, ok := g.player.RelicCounter("Happy Flower"); !ok || cur != 2 {
		t.Fatalf("expected counter 2/3 after two turns, got %d (ok=%v)", cur, ok)
	}

	// The next combat must not reset it, so its first turn is the third turn.
	g.initCombat()
	g.HandleUserTurn()
	if got := g.player.Energy; got != 4 {
		t.Fatalf("expected Happy Flower to grant Energy on the next combat's first turn, got %d energy", got)
	}
}

func TestHandleUserTurn_IncenseBurnerGrantsIntangibleEverySixthTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Incense Burner",
		Desc: "Every 6 turns, gain 1 Intangible.",
	})

	for turn := 1; turn <= 5; turn++ {
		g.HandleUserTurn()
		if g.player.HasPower(core.PowerIntangible) {
			t.Fatalf("expected no Intangible on turn %d", turn)
		}
		g.endPlayerTurn()
	}

	g.HandleUserTurn()
	if got := g.player.PowerAmount(core.PowerIntangible); got != 1 {
		t.Fatalf("expected 1 Intangible on the sixth turn, got %d", got)
	}

	// It covers that turn and the enemy phase, then the seventh turn's tick
	// spends it — it must not linger into a turn it was not paid for.
	g.endPlayerTurn()
	g.HandleUserTurn()
	if g.player.HasPower(core.PowerIntangible) {
		t.Fatalf("expected Intangible to expire by the seventh turn, still had %d", g.player.PowerAmount(core.PowerIntangible))
	}
}

// The 6-turn count is run-scoped: turns spread across two fights still add up.
func TestInitCombat_IncenseBurnerCounterCarriesIntoNextCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Incense Burner",
		Desc: "Every 6 turns, gain 1 Intangible.",
	})

	// Four turns, then the fight ends.
	for range 4 {
		g.HandleUserTurn()
		g.endPlayerTurn()
	}
	if cur, _, ok := g.player.RelicCounter("Incense Burner"); !ok || cur != 4 {
		t.Fatalf("expected counter 4/6 after four turns, got %d (ok=%v)", cur, ok)
	}

	// The next fight picks up at 5, so its second turn is the sixth overall.
	g.initCombat()
	g.HandleUserTurn()
	if g.player.HasPower(core.PowerIntangible) {
		t.Fatal("expected no Intangible on the fifth turn overall")
	}
	g.endPlayerTurn()
	g.HandleUserTurn()
	if got := g.player.PowerAmount(core.PowerIntangible); got != 1 {
		t.Fatalf("expected Intangible on the sixth turn overall, got %d", got)
	}
}

func TestEndPlayerTurn_ArtOfWarReadiesExtraEnergyWhenNoAttacksPlayed(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Art of War",
		Desc: "If you do not play any Attacks during your turn, gain an additional [E] next turn.",
	})
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
	g.player.Energy = 3

	g.playCard(0)
	g.endPlayerTurn()

	if !g.player.ArtOfWarReady {
		t.Fatal("expected Art of War to ready an extra energy after a turn with no attacks")
	}

	g.HandleUserTurn()

	if got := g.player.Energy; got != 4 {
		t.Fatalf("expected Art of War to grant 4 energy next turn, got %d", got)
	}
	if g.player.ArtOfWarReady {
		t.Fatal("expected Art of War ready flag to clear after granting energy")
	}
}

func TestEndPlayerTurn_ArtOfWarDoesNotReadyAfterAttackPlayed(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Art of War",
		Desc: "If you do not play any Attacks during your turn, gain an additional [E] next turn.",
	})
	target := newDummyEnemy(30)
	g.foes = []*en.Enemy{target}
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.player.Energy = 3

	g.playCard(0)
	g.endPlayerTurn()

	if g.player.ArtOfWarReady {
		t.Fatal("expected Art of War not to ready after playing an attack")
	}
}

func TestEndPlayerTurn_OrichalcumGrantsBlockWhenEndingTurnWithNoBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orichalcum",
		Desc: "If you end your turn without Block, gain 6 Block.",
	})
	g.player.Hand = nil
	g.player.Block = 0

	g.endPlayerTurn()

	if got := g.player.Block; got != 6 {
		t.Fatalf("expected Orichalcum to grant 6 Block, got %d", got)
	}
}

func TestEndPlayerTurn_OrichalcumDoesNotGrantBlockWhenAlreadyBlocked(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orichalcum",
		Desc: "If you end your turn without Block, gain 6 Block.",
	})
	g.player.Hand = nil
	g.player.Block = 5

	g.endPlayerTurn()

	if got := g.player.Block; got != 5 {
		t.Fatalf("expected Orichalcum not to change existing Block, got %d", got)
	}
}

func TestHandleUserTurn_HornCleatGrantsBlockOnSecondTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Horn Cleat",
		Desc: "At the start of your 2nd turn, gain 14 Block.",
	})

	g.HandleUserTurn()
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Horn Cleat not to trigger on first turn, got %d Block", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Block; got != 14 {
		t.Fatalf("expected Horn Cleat to grant 14 Block on second turn, got %d", got)
	}
}

func TestHandleUserTurn_BrimstoneBuffsPlayerAndEnemiesEachTurn(t *testing.T) {
	g, _ := newTestGame(t)
	// A real enemy (not newDummyEnemy) so the combat screen can render an intent.
	enemy := en.NewFungiBeast(g.rng)
	enemy.Strength = 0
	g.foes = []*en.Enemy{enemy}
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Brimstone",
		Desc: "At the start of your turn, gain 2 Strength and ALL enemies gain 1 Strength.",
	})

	g.HandleUserTurn()
	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected Brimstone to grant 2 Strength on the first turn, got %d", got)
	}
	if got := enemy.Strength; got != 1 {
		t.Fatalf("expected Brimstone to grant the enemy 1 Strength, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Strength; got != 4 {
		t.Fatalf("expected Brimstone to stack to 4 Strength by the second turn, got %d", got)
	}
	if got := enemy.Strength; got != 2 {
		t.Fatalf("expected the enemy to stack to 2 Strength, got %d", got)
	}
}

func TestHandleUserTurn_CaptainsWheelGrantsBlockOnThirdTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Captain's Wheel",
		Desc: "At the start of your 3rd turn, gain 18 Block.",
	})

	g.HandleUserTurn()
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Captain's Wheel not to trigger on first turn, got %d Block", got)
	}
	if got := g.player.CombatTurnCount; got != 1 {
		t.Fatalf("expected combat turn count to be 1 after first turn start, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected Captain's Wheel not to trigger on second turn, got %d Block", got)
	}
	if got := g.player.CombatTurnCount; got != 2 {
		t.Fatalf("expected combat turn count to be 2 after second turn start, got %d", got)
	}

	g.endPlayerTurn()
	g.HandleUserTurn()

	if got := g.player.Block; got != 18 {
		t.Fatalf("expected Captain's Wheel to grant 18 Block on third turn, got %d", got)
	}
	if got := g.player.CombatTurnCount; got != 3 {
		t.Fatalf("expected combat turn count to be 3 after third turn start, got %d", got)
	}
}

func TestInitCombat_ResetsCombatTurnCount(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.CombatTurnCount = 7

	g.initCombat()

	if got := g.player.CombatTurnCount; got != 0 {
		t.Fatalf("expected initCombat to reset combat turn count to 0, got %d", got)
	}
}

func TestInitCombat_RedMaskAppliesWeakToAllEnemies(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Red Mask",
		Desc: "At the start of each combat, apply 1 Weak to ALL enemies.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(20), newDummyEnemy(20)}

	g.initCombat()

	for i, foe := range g.foes {
		if got := foe.PowerAmount(core.PowerWeak); got != 1 {
			t.Fatalf("expected Red Mask to apply 1 Weak to enemy %d, got %d", i, got)
		}
	}
}

func TestHandleUserTurn_MercuryHourglassDealsThreeDamageToAllEnemies(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Mercury Hourglass",
		Desc: "At the start of your turn, deal 3 damage to ALL enemies.",
	})
	first := newDummyEnemy(10)
	second := newDummyEnemy(12)
	g.foes = []*en.Enemy{first, second}
	g.player.DrawPile = nil
	g.player.DiscardPile = nil
	g.player.Hand = nil
	g.queuedInputs = []uint{6}

	g.HandleUserTurn()

	if got := first.HP; got != 7 {
		t.Fatalf("expected Mercury Hourglass to deal 3 damage to first enemy, got HP %d", got)
	}
	if got := second.HP; got != 9 {
		t.Fatalf("expected Mercury Hourglass to deal 3 damage to second enemy, got HP %d", got)
	}
}

func withFossilizedHelix(g *Game) {
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Fossilized Helix",
		Desc: "Prevent the first time you would lose HP each combat.",
	})
}

func TestFossilizedHelix_PreventsFirstHPLossFromAttack(t *testing.T) {
	g, _ := newTestGame(t)
	withFossilizedHelix(g)
	foe := newDummyEnemy(20)
	g.foes = []*en.Enemy{foe}

	g.initCombat()

	if got := g.player.PowerAmount(core.PowerBuffer); got != 1 {
		t.Fatalf("expected Fossilized Helix to grant 1 Buffer at combat start, got %d", got)
	}

	startHP := g.player.HP
	foe.DealDamage(&g.player.Combatant, 5)
	if got := g.player.HP; got != startHP {
		t.Fatalf("expected Fossilized Helix to prevent the first HP loss, got HP %d -> %d", startHP, got)
	}
	if got := g.player.HPDamageTakenThisCombat; got != 0 {
		t.Fatalf("expected a prevented hit to count as 0 damage taken, got %d", got)
	}
	if g.player.HasPower(core.PowerBuffer) {
		t.Fatalf("expected Buffer to be spent after preventing one HP loss")
	}

	foe.DealDamage(&g.player.Combatant, 5)
	if got := g.player.HP; got != startHP-5 {
		t.Fatalf("expected the second hit to land for 5, got HP %d", got)
	}
}

func TestFossilizedHelix_BlockedHitDoesNotSpendBuffer(t *testing.T) {
	g, _ := newTestGame(t)
	withFossilizedHelix(g)
	foe := newDummyEnemy(20)
	g.foes = []*en.Enemy{foe}

	g.initCombat()
	g.player.GainRawBlock(5)

	startHP := g.player.HP
	foe.DealDamage(&g.player.Combatant, 5)
	if got := g.player.HP; got != startHP {
		t.Fatalf("expected Block to absorb the hit, got HP %d", got)
	}
	if got := g.player.PowerAmount(core.PowerBuffer); got != 1 {
		t.Fatalf("expected a fully blocked hit to leave Buffer unspent, got %d", got)
	}
}

func TestFossilizedHelix_PreventsDirectHPLoss(t *testing.T) {
	g, _ := newTestGame(t)
	withFossilizedHelix(g)
	g.foes = []*en.Enemy{newDummyEnemy(20)}

	g.initCombat()

	startHP := g.player.HP
	g.LoseHP(3)
	if got := g.player.HP; got != startHP {
		t.Fatalf("expected Buffer to prevent direct HP loss, got HP %d", got)
	}
	g.LoseHP(3)
	if got := g.player.HP; got != startHP-3 {
		t.Fatalf("expected the second HP loss to land, got HP %d", got)
	}
}

func TestFossilizedHelix_RechargesEachCombat(t *testing.T) {
	g, _ := newTestGame(t)
	withFossilizedHelix(g)
	g.foes = []*en.Enemy{newDummyEnemy(20)}

	g.initCombat()
	g.LoseHP(3) // spends the charge

	g.resetPlayerPostCombatState()
	g.foes = []*en.Enemy{newDummyEnemy(20)}
	g.initCombat()

	if got := g.player.PowerAmount(core.PowerBuffer); got != 1 {
		t.Fatalf("expected Fossilized Helix to recharge next combat, got %d Buffer", got)
	}
}

// withGamblingChip hands the player the relic and re-runs combat start so the
// pending flag is armed the way a real fight would arm it.
func withGamblingChip(t *testing.T, g *Game, catalog *cards.Catalog, drawPile []string) {
	t.Helper()
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Gambling Chip",
		Desc: "At the start of each combat, discard any number of cards, then draw that many cards.",
	})
	g.initCombat()

	g.player.DrawPile = nil
	for _, name := range drawPile {
		g.player.DrawPile = append(g.player.DrawPile, mustIroncladCard(t, catalog, name))
	}
}

func handNames(cards []*core.Card) []string {
	names := make([]string, 0, len(cards))
	for _, c := range cards {
		names = append(names, c.Name)
	}
	return names
}

func TestGamblingChip_ReplacesTheChosenCards(t *testing.T) {
	g, catalog := newTestGame(t)
	// Bottom to top: the opening hand is drawn off the end of the slice.
	withGamblingChip(t, g, catalog, []string{
		"Anger", "Armaments", "Body Slam", "Clash", "Cleave", "Clothesline", "Flex",
	})
	// Discard the first card, then the first of what is left, then stop.
	g.queuedInputs = []uint{1, 1, 4}

	captureStdout(t, g.HandleUserTurn)

	wantHand := []string{"Cleave", "Clash", "Body Slam", "Armaments", "Anger"}
	if got := handNames(g.player.Hand); !slices.Equal(got, wantHand) {
		t.Fatalf("expected hand %v, got %v", wantHand, got)
	}
	wantDiscard := []string{"Clothesline", "Flex"}
	if got := handNames(g.player.DiscardPile); !slices.Equal(got, wantDiscard) {
		t.Fatalf("expected discard pile %v, got %v", wantDiscard, got)
	}
	if len(g.queuedInputs) != 0 {
		t.Fatalf("expected every queued choice to be consumed, %d left", len(g.queuedInputs))
	}
	if g.player.GamblingChipPending {
		t.Fatal("expected Gambling Chip to be spent for the combat")
	}
}

func TestGamblingChip_KeepingTheHandDiscardsNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	withGamblingChip(t, g, catalog, []string{
		"Anger", "Armaments", "Body Slam", "Clash", "Cleave", "Clothesline", "Flex",
	})
	g.queuedInputs = []uint{6} // Skip, offered after the 5 cards in hand

	captureStdout(t, g.HandleUserTurn)

	wantHand := []string{"Flex", "Clothesline", "Cleave", "Clash", "Body Slam"}
	if got := handNames(g.player.Hand); !slices.Equal(got, wantHand) {
		t.Fatalf("expected the opening hand untouched, got %v", got)
	}
	if got := len(g.player.DiscardPile); got != 0 {
		t.Fatalf("expected an empty discard pile, got %d cards", got)
	}
}

func TestGamblingChip_EmptyHandAsksNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	withGamblingChip(t, g, catalog, nil)

	out := captureStdout(t, g.HandleUserTurn)

	if len(g.player.Hand) != 0 {
		t.Fatalf("expected no cards to draw from an empty pile, got %d", len(g.player.Hand))
	}
	if strings.Contains(out, "Gambling Chip") {
		t.Fatalf("expected no Gambling Chip prompt with an empty hand, got:\n%s", out)
	}
}

func TestGamblingChip_ArmsAgainEachCombat(t *testing.T) {
	g, catalog := newTestGame(t)
	withGamblingChip(t, g, catalog, []string{"Anger", "Armaments", "Body Slam", "Clash", "Cleave"})
	g.queuedInputs = []uint{6}
	captureStdout(t, g.HandleUserTurn)

	g.resetPlayerPostCombatState()
	g.initCombat()

	if !g.player.GamblingChipPending {
		t.Fatal("expected Gambling Chip to arm again at the next combat start")
	}
}

func TestGamblingChip_ShowsTheEnemiesBeforePrompting(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(g.rng)}
	withGamblingChip(t, g, catalog, []string{"Anger", "Armaments", "Body Slam", "Clash", "Cleave"})
	g.queuedInputs = []uint{6} // keep the hand

	out := captureStdout(t, g.HandleUserTurn)

	roster := strings.Index(out, "Enemy 1: Jaw Worm")
	prompt := strings.Index(out, "Gambling Chip: discard")
	if roster < 0 || prompt < 0 {
		t.Fatalf("expected both the enemy roster and the prompt, got:\n%s", out)
	}
	if roster > prompt {
		t.Fatalf("expected the enemy roster before the Gambling Chip prompt, got:\n%s", out)
	}
}
