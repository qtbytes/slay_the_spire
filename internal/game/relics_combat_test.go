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
// ones that only matter outside a fight — on pickup, on the map — are in
// relics_test.go.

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

// Odd Mushroom bends the Vulnerable multiplier: a 20-damage swing lands for 30
// on a Vulnerable player, and for 25 on one holding the mushroom. The relic list
// is asked as the hit is calculated, so the mushroom works the moment it is
// picked up — mid-combat included — and stops the moment N'loth eats it.
func TestOddMushroom_SoftensVulnerableToQuarter(t *testing.T) {
	const baseDamage = 20

	g, _ := newTestGame(t)
	foe := newDummyEnemy(50)
	g.player.ApplyBuff(&g.player.Combatant, core.BuffVulnerable, 2)

	if got := foe.CalcDamage(&g.player.Combatant, baseDamage); got != 30 {
		t.Fatalf("expected a Vulnerable player to take 30, got %d", got)
	}

	g.player.Relics = append(g.player.Relics, oddMushroom)
	if got := foe.CalcDamage(&g.player.Combatant, baseDamage); got != 25 {
		t.Fatalf("expected Odd Mushroom to soften the hit to 25, got %d", got)
	}

	g.player.Relics = core.RemoveRelic(g.player.Relics, "Odd Mushroom")
	if got := foe.CalcDamage(&g.player.Combatant, baseDamage); got != 30 {
		t.Fatalf("expected the full 50%% once the mushroom is gone, got %d", got)
	}
}

// The mushroom protects whoever carries it, and enemies carry nothing: one the
// player has made Vulnerable still takes the full 50%.
func TestOddMushroom_LeavesEnemyVulnerableAlone(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, oddMushroom)
	foe := newDummyEnemy(50)

	g.player.ApplyBuff(&foe.Combatant, core.BuffVulnerable, 2)

	if got := g.player.CalcDamage(&foe.Combatant, 20); got != 30 {
		t.Fatalf("expected a Vulnerable enemy to still take 30, got %d", got)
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

// Girya is Strength bought at the campfire: every lift taken there is worth 1
// Strength at the start of every combat afterwards, and it keeps paying — an
// unlifted Girya is worth nothing.
func TestInitCombat_GiryaGrantsOneStrengthPerLift(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Girya",
		Desc: "You can now gain Strength at Rest Sites (up to 3 times).",
	})

	captureStdout(t, func() { g.initCombat() })
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected an unlifted Girya to grant nothing, got %d", got)
	}

	for lift := 1; lift <= 2; lift++ {
		if _, _, ok := g.player.RaiseRelicCounter("Girya"); !ok {
			t.Fatalf("expected lift %d to be allowed", lift)
		}
		captureStdout(t, func() { g.initCombat() })
		if got := g.player.Strength; got != lift {
			t.Fatalf("expected %d Strength after %d lift(s), got %d", lift, lift, got)
		}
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

// The relic says what it does above the HP it takes off, like every other
// source of damage in the log. It used to announce itself underneath, so the
// turn opened with two enemies losing HP for no stated reason.
func TestHandleUserTurn_MercuryHourglassIsAnnouncedBeforeItsDamage(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Mercury Hourglass",
		Desc: "At the start of your turn, deal 3 damage to ALL enemies.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(10)}
	g.player.DrawPile = nil
	g.player.DiscardPile = nil
	g.player.Hand = nil
	g.queuedInputs = []uint{6}

	out := captureStdout(t, func() { g.HandleUserTurn() })

	says := strings.Index(out, "Mercury Hourglass deals 3 damage to all enemies.")
	loses := strings.Index(out, "Dummy loses 3 HP.")
	if says < 0 || loses < 0 {
		t.Fatalf("expected both the relic's line and the HP it took, got:\n%s", out)
	}
	if says > loses {
		t.Fatalf("expected the relic announced before its damage, got:\n%s", out)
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
	if got := g.player.HPLossesThisCombat; got != 0 {
		t.Fatalf("expected a prevented hit not to count as a time you lost HP, got %d", got)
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

// Relics that fire off what the player does in combat: a card played, a pile
// shuffled, a Block broken, an enemy killed.

func TestDrawCards_TheAbacusGrantsBlockOnShuffle(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "The Abacus",
		Desc: "Whenever you shuffle your draw pile, gain 6 Block.",
	})

	g.player.DrawPile = nil
	g.player.DiscardPile = []*core.Card{
		core.MakeWound(),
		core.MakeBurn(),
	}

	g.drawCards(1)

	if got := g.player.Block; got != 6 {
		t.Fatalf("expected The Abacus to grant 6 Block on shuffle, got %d", got)
	}
	if len(g.player.Hand) != 1 {
		t.Fatalf("expected to draw 1 card after shuffle, got %d", len(g.player.Hand))
	}
}

// One card shuffled in is not a shuffle of the draw pile. The Abacus and the
// Sundial count the discard pile coming back, so a Wound or a Dazed arriving
// mid-turn must not pay out — and must not disturb the order of what is already
// in the pile.
func TestShuffleCardIntoDraw_IsNotAShuffle(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "The Abacus",
		Desc: "Whenever you shuffle your draw pile, gain 6 Block.",
	})
	g.player.Block = 0
	// A known order, top of the pile last.
	bottom := mustIroncladCard(t, catalog, "Bash")
	top := mustIroncladCard(t, catalog, "Anger")
	g.player.DrawPile = []*core.Card{bottom, top}

	captureStdout(t, func() { g.ShuffleCardIntoDraw("Hex", core.MakeDazed()) })

	if got := g.player.Block; got != 0 {
		t.Fatalf("expected The Abacus not to fire for one card arriving, got %d Block", got)
	}
	if got := len(g.player.DrawPile); got != 3 {
		t.Fatalf("expected the card in the pile, got %d cards", got)
	}
	// Bash is still under Anger: only the Dazed moved.
	var order []string
	for _, c := range g.player.DrawPile {
		if c.Name != "Dazed" {
			order = append(order, c.Name)
		}
	}
	if len(order) != 2 || order[0] != "Bash" || order[1] != "Anger" {
		t.Fatalf("expected the pile's own order untouched, got %v", order)
	}
}

// It lands anywhere in the pile, top and bottom included — that is the whole of
// "shuffle into your draw pile".
func TestShuffleCardIntoDraw_LandsAtARandomDepth(t *testing.T) {
	seen := map[int]bool{}
	for seed := uint64(0); seed < 60; seed++ {
		g, catalog := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.player.DrawPile = []*core.Card{
			mustIroncladCard(t, catalog, "Bash"),
			mustIroncladCard(t, catalog, "Anger"),
		}

		captureStdout(t, func() { g.ShuffleCardIntoDraw("", core.MakeDazed()) })

		for i, c := range g.player.DrawPile {
			if c.Name == "Dazed" {
				seen[i] = true
			}
		}
	}
	for _, depth := range []int{0, 1, 2} {
		if !seen[depth] {
			t.Fatalf("expected a card to be able to land at depth %d, saw %v", depth, seen)
		}
	}
}

// The line says who put it there, once.
func TestShuffleCardIntoDraw_NamesItsSource(t *testing.T) {
	g, _ := newTestGame(t)

	out := captureStdout(t, func() { g.ShuffleCardIntoDraw("Hex", core.MakeDazed()) })
	if got := strings.Count(out, "draw pile"); got != 1 {
		t.Fatalf("expected one line, got %d:\n%s", got, out)
	}
	if !strings.Contains(out, "Hex shuffles Dazed into your draw pile.") {
		t.Fatalf("expected the Hex to be named, got:\n%s", out)
	}

	out = captureStdout(t, func() { g.ShuffleCardIntoDraw("", core.MakeWound()) })
	if !strings.Contains(out, "Wound is shuffled into your draw pile.") {
		t.Fatalf("expected an unattributed line without a source, got:\n%s", out)
	}
}

func TestDealDamage_HandDrillAppliesVulnerableOnBlockBreak(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Hand Drill",
		Desc: "Whenever you break an enemy's Block, apply 2 Vulnerable.",
	})

	enemy := newDummyEnemy(40)
	enemy.Block = 5

	g.player.DealDamage(&enemy.Combatant, 5)

	if got := enemy.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected Hand Drill to apply 2 Vulnerable after breaking Block, got %d", got)
	}
	if got := enemy.Block; got != 0 {
		t.Fatalf("expected enemy Block to be broken to 0, got %d", got)
	}
}

func TestMedicalKit_AllowsPlayingStatusCardsAndExhaustsThem(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Medical Kit",
		Desc: "Unplayable Status cards can now be played. Whenever you play a Status card, Exhaust it.",
	})

	wound := core.MakeWound()
	g.player.Hand = []*core.Card{wound}
	g.player.Energy = 3

	g.playCard(0)

	if len(g.player.Hand) != 0 {
		t.Fatalf("expected played Status card removed from hand, got %d cards left", len(g.player.Hand))
	}
	if len(g.player.ExhaustPile) != 1 || g.player.ExhaustPile[0].Name != "Wound" {
		t.Fatalf("expected Medical Kit to exhaust played Wound")
	}
}

func TestWhirlwind_ChemicalXAddsTwoExtraHits(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Whirlwind")
	enemy := newDummyEnemy(100)

	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Chemical X",
		Desc: "The effects of your cost X cards are increased by 2.",
	})
	g.foes = []*en.Enemy{enemy}
	g.player.Hand = []*core.Card{card}
	g.player.Energy = 3

	// Played through the driver: it charges the X card and banks the X value,
	// so an effect that reads the energy pool directly would see 0 here.
	g.playCard(0)

	if got := enemy.HP; got != 75 {
		t.Fatalf("expected Chemical X Whirlwind to deal 25 total damage from 5 hits, got enemy HP %d", got)
	}
	if got := g.player.Energy; got != 0 {
		t.Fatalf("expected Whirlwind to consume all energy, got %d", got)
	}
}

func TestStrangeSpoon_PreventsCorruptionExhaust(t *testing.T) {
	g, catalog := newTestGame(t)
	shrug := mustIroncladCard(t, catalog, "Shrug It Off")

	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Strange Spoon"})
	g.player.Corruption = true
	g.player.Hand = []*core.Card{shrug}
	g.player.Energy = 3
	prevent := true
	g.strangeSpoonOverride = &prevent

	g.playCard(0)

	if got := g.player.Energy; got != 3 {
		t.Fatalf("expected Corruption to keep skill free under Strange Spoon, got energy %d", got)
	}
	if got := len(g.player.ExhaustPile); got != 0 {
		t.Fatalf("expected Strange Spoon to prevent exhaust, got %d exhausted cards", got)
	}
	if got := len(g.player.DiscardPile); got != 1 {
		t.Fatalf("expected prevented exhaust card to go to discard, got %d cards", got)
	}
	if got := g.player.DiscardPile[0].Name; got != "Shrug It Off" {
		t.Fatalf("expected Shrug It Off in discard after Strange Spoon prevention, got %q", got)
	}
}

func TestPlayCard_StrangeSpoonPreventsExhaustWhenRollSucceeds(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Infernal Blade")
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Strange Spoon",
		Desc: "Cards which Exhaust when played will instead discard 50% of the time.",
	})
	preventExhaust := true
	g.strangeSpoonOverride = &preventExhaust
	g.player.Hand = []*core.Card{card}
	g.player.Energy = 3

	g.playCard(0)

	if len(g.player.ExhaustPile) != 0 {
		t.Fatalf("expected Strange Spoon to prevent exhaust, got exhaust pile size %d", len(g.player.ExhaustPile))
	}
	foundInDiscard := false
	for _, c := range g.player.DiscardPile {
		if c.Name == "Infernal Blade" {
			foundInDiscard = true
			break
		}
	}
	if !foundInDiscard {
		t.Fatal("expected Strange Spoon to place Infernal Blade into discard pile")
	}
}

func TestStrangeSpoon_DoesNotPreventEtherealEndTurnExhaust(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Strange Spoon",
		Desc: "Cards which Exhaust when played will instead discard 50% of the time.",
	})
	preventExhaust := true
	g.strangeSpoonOverride = &preventExhaust

	ghostlyArmor := mustIroncladCard(t, catalog, "Ghostly Armor")
	g.player.Hand = []*core.Card{ghostlyArmor}

	g.endPlayerTurn()

	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected Ethereal end-turn exhaust to ignore Strange Spoon, got exhaust pile size %d", got)
	}
	if got := len(g.player.DiscardPile); got != 0 {
		t.Fatalf("expected Ethereal end-turn exhaust not to discard under Strange Spoon, got discard pile size %d", got)
	}
	if got := g.player.ExhaustPile[0].Name; got != "Ghostly Armor" {
		t.Fatalf("expected Ghostly Armor to exhaust at end of turn, got %q", got)
	}
}

func TestOrangePellets_RemovesDebuffsAfterPowerAttackSkill(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orange Pellets",
		Desc: "Whenever you play a Power, Attack, and Skill in the same turn, remove all of your debuffs.",
	})

	g.player.AddPower(core.PowerWeak, 2)
	g.player.AddPower(core.PowerVulnerable, 3)
	g.player.AddPower(core.PowerFrail, 1)
	g.player.AddPower(core.PowerEntangle, 1)
	// A stat a debuff docked is a debuff too, and a Spire Shield's Bash is where
	// the player meets one.
	g.player.Strength = -2
	g.player.Dexterity = 3 // earned, and not the pellets' business

	g.player.PlayedPowerThisTurn = true
	g.player.PlayedAttackThisTurn = true
	g.player.PlayedSkillThisTurn = false

	skill := &core.Card{
		CardData: core.CardData{
			Name:     "Test Skill",
			Type:     core.TypeSkill,
			Cost:     1,
			CostPlus: 1,
			Desc:     "Test.",
			DescPlus: "Test.",
		},
		Effect: core.MakeNoOpEffect(),
	}
	g.player.Hand = []*core.Card{skill}
	g.player.Energy = 3

	g.playCard(0)

	if g.player.PowerAmount(core.PowerWeak) != 0 || g.player.PowerAmount(core.PowerVulnerable) != 0 || g.player.PowerAmount(core.PowerFrail) != 0 || g.player.PowerAmount(core.PowerEntangle) != 0 {
		t.Fatalf("expected Orange Pellets to clear debuffs, got weak=%d vulnerable=%d frail=%d entangle=%d",
			g.player.PowerAmount(core.PowerWeak), g.player.PowerAmount(core.PowerVulnerable), g.player.PowerAmount(core.PowerFrail), g.player.PowerAmount(core.PowerEntangle))
	}
	if g.player.Strength != 0 {
		t.Fatalf("expected the docked Strength cleared, got %d", g.player.Strength)
	}
	if g.player.Dexterity != 3 {
		t.Fatalf("expected the earned Dexterity left alone, got %d", g.player.Dexterity)
	}
}

func TestOrangePellets_DoesNotTriggerWithoutAllThreeCardTypes(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orange Pellets",
		Desc: "Whenever you play a Power, Attack, and Skill in the same turn, remove all of your debuffs.",
	})

	g.player.AddPower(core.PowerWeak, 2)
	g.player.AddPower(core.PowerVulnerable, 3)
	g.player.AddPower(core.PowerFrail, 1)
	g.player.AddPower(core.PowerEntangle, 1)

	g.player.PlayedPowerThisTurn = true
	g.player.PlayedAttackThisTurn = false
	g.player.PlayedSkillThisTurn = false

	skill := &core.Card{
		CardData: core.CardData{
			Name:     "Test Skill",
			Type:     core.TypeSkill,
			Cost:     1,
			CostPlus: 1,
			Desc:     "Test.",
			DescPlus: "Test.",
		},
		Effect: core.MakeNoOpEffect(),
	}
	g.player.Hand = []*core.Card{skill}
	g.player.Energy = 3

	g.playCard(0)

	if g.player.PowerAmount(core.PowerWeak) != 2 || g.player.PowerAmount(core.PowerVulnerable) != 3 || g.player.PowerAmount(core.PowerFrail) != 1 || g.player.PowerAmount(core.PowerEntangle) != 1 {
		t.Fatalf("expected Orange Pellets not to trigger early, got weak=%d vulnerable=%d frail=%d entangle=%d",
			g.player.PowerAmount(core.PowerWeak), g.player.PowerAmount(core.PowerVulnerable), g.player.PowerAmount(core.PowerFrail), g.player.PowerAmount(core.PowerEntangle))
	}
}

func TestChooseDrawPileCard_FrozenEyeUsesTopOfDrawPileOrder(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Frozen Eye",
		Desc: "When viewing your Draw Pile, the cards are now shown in order.",
	})
	strike := mustIroncladCard(t, catalog, "Strike")
	bash := mustIroncladCard(t, catalog, "Bash")
	defend := mustIroncladCard(t, catalog, "Defend")
	g.player.DrawPile = []*core.Card{strike, bash, defend}
	g.queuedInputs = []uint{1}

	idx := g.ChooseDrawPileCard("Choose a draw pile card:", false)
	if idx != 2 {
		t.Fatalf("expected Frozen Eye selection to map top-of-draw-pile choice to underlying index 2, got %d", idx)
	}
}

func TestPlayCard_NunchakuGrantsEnergyAfterTenAttacks(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Nunchaku",
		Desc: "Every time you play 10 Attacks, gain [E].",
	})
	target := newDummyEnemy(200)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 20

	for range 10 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := g.player.Energy; got != 11 {
		t.Fatalf("expected Nunchaku to refund 1 energy after 10 attacks, got %d", got)
	}
}

func TestPlayCard_KunaiGrantsDexterityAfterThreeAttacksInTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Kunai",
		Desc: "Every time you play 3 Attacks in a single turn, gain 1 Dexterity.",
	})
	target := newDummyEnemy(100)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 10

	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := g.player.Dexterity; got != 1 {
		t.Fatalf("expected Kunai to grant 1 Dexterity after 3 attacks, got %d", got)
	}
}

func TestPlayCard_ShurikenGrantsStrengthAfterThreeAttacksInTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Shuriken",
		Desc: "Every time you play 3 Attacks in a single turn, gain 1 Strength.",
	})
	target := newDummyEnemy(100)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 10

	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := g.player.Strength; got != 1 {
		t.Fatalf("expected Shuriken to grant 1 Strength after 3 attacks, got %d", got)
	}
}

func TestPlayCard_LetterOpenerDealsFiveDamageAfterThreeSkills(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Letter Opener",
		Desc: "Every time you play 3 Skills in a single turn, deal 5 damage to ALL enemies.",
	})
	e1 := newDummyEnemy(30)
	e2 := newDummyEnemy(28)
	g.foes = []*en.Enemy{e1, e2}
	g.player.Energy = 10

	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
		g.playCard(0)
	}

	if got := e1.HP; got != 25 {
		t.Fatalf("expected Letter Opener to reduce first enemy to 25 HP, got %d", got)
	}
	if got := e2.HP; got != 23 {
		t.Fatalf("expected Letter Opener to reduce second enemy to 23 HP, got %d", got)
	}
}

// The log reads top-down as cause then effect: the card that was played, then
// what playing it set off, then what that did to the enemies.
func TestPlayCard_LogsTheCardBeforeWhatItSetsOff(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Letter Opener",
		Desc: "Every time you play 3 Skills in a single turn, deal 5 damage to ALL enemies.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(30)}
	g.player.Energy = 10

	var out string
	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
		out = captureStdout(t, func() { g.playCard(0) })
	}

	played := strings.Index(out, "Played Defend.")
	opener := strings.Index(out, "Letter Opener deals 5 damage")
	damage := strings.Index(out, "loses 5 HP")
	if played < 0 || opener < 0 || damage < 0 {
		t.Fatalf("expected the play, the relic and the damage all to be logged, got:\n%s", out)
	}
	if !(played < opener && opener < damage) {
		t.Fatalf("expected the order play → Letter Opener → damage, got:\n%s", out)
	}
}

func TestPlayCard_InkBottleDrawsOneCardAfterTenCardsPlayed(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ink Bottle",
		Desc: "Whenever you play 10 cards, draw 1 card.",
	})
	target := newDummyEnemy(200)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 20
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.player.Hand = nil

	for range 9 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected Ink Bottle not to draw before 10th card, got hand size %d", got)
	}

	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	g.playCard(0)

	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Ink Bottle to draw 1 card after 10th card played, got hand size %d", got)
	}
	if got := g.player.Hand[0].Name; got != "Bash" {
		t.Fatalf("expected Ink Bottle to draw Bash, got %q", got)
	}
}

func TestPlayCard_OrnamentalFanGrantsFourBlockAfterThreeAttacks(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ornamental Fan",
		Desc: "Every time you play 3 Attacks in a single turn, gain 4 Block.",
	})
	target := newDummyEnemy(100)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 10

	for range 3 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.playCard(0)
	}

	if got := g.player.Block; got != 4 {
		t.Fatalf("expected Ornamental Fan to grant 4 Block after 3 attacks, got %d", got)
	}
}

func TestRemoveDead_GremlinHornGrantsEnergyAndDrawWhenEnemyDies(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Gremlin Horn",
		Desc: "Whenever an enemy dies, gain [E] and draw 1 card.",
	})
	enemy := newDummyEnemy(0)
	g.foes = []*en.Enemy{enemy}
	g.player.Energy = 1
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.player.Hand = nil

	g.removeDead()

	if got := g.player.Energy; got != 2 {
		t.Fatalf("expected Gremlin Horn to grant 1 energy on enemy death, got %d", got)
	}
	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected Gremlin Horn to draw 1 card on enemy death, got hand size %d", got)
	}
	if got := g.player.Hand[0].Name; got != "Bash" {
		t.Fatalf("expected Gremlin Horn to draw Bash, got %q", got)
	}
}

// TestRelicCounter_PerTurnResetsButCumulativePersists proves the two reset
// cadences of the migrated counter relics: Kunai's per-turn counter is cleared
// at each turn start (OnPlayerTurnStart), whereas Nunchaku's counter accumulates
// across turns. Both react purely through the relic hook bus — no HasRelic check
// remains in the play loop.
func TestRelicCounter_PerTurnResetsButCumulativePersists(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Kunai", Desc: "Every 3 Attacks in a turn, gain 1 Dexterity."},
		core.Relic{Name: "Nunchaku", Desc: "Every 10 Attacks, gain 1 Energy."},
	)
	target := newDummyEnemy(500)
	g.foes = []*en.Enemy{target}
	g.player.Energy = 100

	playAttacks := func(n int) {
		for range n {
			g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
			g.playCard(0)
		}
	}

	// Two attacks: Kunai at 2/3 (no Dexterity yet), Nunchaku at 2/10.
	playAttacks(2)
	if got := g.player.Dexterity; got != 0 {
		t.Fatalf("expected no Dexterity after 2 attacks, got %d", got)
	}

	// Turn boundary resets Kunai's per-turn counter but not Nunchaku's.
	g.fireRelicHook(func(b core.RelicBehavior) { b.OnPlayerTurnStart(g) })

	// Kunai now needs a fresh 3 attacks; after 2 it must still be dry.
	playAttacks(2)
	if got := g.player.Dexterity; got != 0 {
		t.Fatalf("expected Kunai counter to reset at turn start (no Dexterity after 2+2 across turns), got %d", got)
	}
	// The 3rd attack this turn triggers Kunai.
	playAttacks(1)
	if got := g.player.Dexterity; got != 1 {
		t.Fatalf("expected Kunai to grant 1 Dexterity on the 3rd attack of the new turn, got %d", got)
	}

	// Nunchaku has seen 5 attacks so far (2+2+1) and must not have fired yet;
	// five more reach its cumulative 10th, proving the counter survived the
	// turn boundary. Ten Strikes were played total (−1 energy each) starting
	// from 100, and Nunchaku refunds exactly 1: 100 − 10 + 1 = 91.
	playAttacks(5)
	if got := g.player.Energy; got != 91 {
		t.Fatalf("expected Nunchaku to fire once on the cumulative 10th attack (energy 91), got %d", got)
	}
}

// ─── Relics that bend the combat math ────────────────────────────────────────
//
// Each of these is a HasRelic check where the rule is applied, so what they need
// proving is the boundary of the rule, not any bookkeeping.

// Torii turns any unblocked attack of 5 or less into 1, and leaves a 6 alone.
func TestTorii_ShrinksSmallUnblockedAttacks(t *testing.T) {
	torii := core.Relic{Name: "Torii", Desc: "Whenever you would receive 5 or less unblocked attack damage, reduce it to 1."}
	foe := newDummyEnemy(50)

	for _, tc := range []struct{ damage, want uint }{{5, 1}, {6, 6}, {1, 1}} {
		g, _ := newTestGame(t)
		g.player.HP, g.player.MAX_HP = 80, 80
		g.player.Relics = append(g.player.Relics, torii)

		captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, tc.damage) })

		if got := 80 - g.player.HP; got != tc.want {
			t.Fatalf("a %d-damage hit through Torii cost %d HP, want %d", tc.damage, got, tc.want)
		}
	}
}

// Block comes first: what Torii sees is the remainder, so a 10 stopped down to 4
// by Block lands as 1.
func TestTorii_AppliesToWhatGetsPastBlock(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 80, 80
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Torii", Desc: "Reduce it to 1."})
	g.player.GainRawBlock(6)
	foe := newDummyEnemy(50)

	captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 10) })

	if got := 80 - g.player.HP; got != 1 {
		t.Fatalf("expected the 4 that got past Block to land as 1, cost %d HP", got)
	}
}

// Torii is an attack relic: HP lost to a card is not attack damage.
func TestTorii_LeavesDirectHPLossAlone(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 80, 80
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Torii", Desc: "Reduce it to 1."})

	captureStdout(t, func() { g.LoseHP(3) })

	if got := g.player.HP; got != 77 {
		t.Fatalf("expected direct HP loss to bypass Torii (80 -> 77), got %d", got)
	}
}

// The tail spends itself standing you back up, and only once.
func TestLizardTail_RevivesAtHalfMaxHPOnce(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 10, 80
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Lizard Tail", Desc: "When you would die, heal to 50% of your Max HP instead (works once)."})
	foe := newDummyEnemy(50)

	captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 30) })

	if got := g.player.HP; got != 40 {
		t.Fatalf("expected the Lizard Tail to revive at 40/80, got %d", got)
	}
	if core.HasRelic(g.player.Relics, "Lizard Tail") {
		t.Fatal("expected the tail to be spent by reviving")
	}

	captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 60) })
	if got := g.player.HP; got != 0 {
		t.Fatalf("expected the second lethal hit to kill, got HP %d", got)
	}
}

// A death by any other means is a death all the same: HP loss from a card, and
// reflected damage, both reach the tail.
func TestLizardTail_CatchesDeathFromCardAndReflectedDamage(t *testing.T) {
	tail := core.Relic{Name: "Lizard Tail", Desc: "When you would die, heal to 50% of your Max HP instead (works once)."}

	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 5, 80
	g.player.Relics = append(g.player.Relics, tail)
	captureStdout(t, func() { g.LoseHP(9) })
	if got := g.player.HP; got != 40 {
		t.Fatalf("expected a fatal Burn to be caught by the tail (40/80), got %d", got)
	}

	g2, _ := newTestGame(t)
	g2.player.HP, g2.player.MAX_HP = 5, 80
	g2.player.Relics = append(g2.player.Relics, tail)
	captureStdout(t, func() { g2.player.TakeRawDamage(9) })
	if got := g2.player.HP; got != 40 {
		t.Fatalf("expected fatal reflected damage to be caught by the tail (40/80), got %d", got)
	}
}

// Mark of the Bloom refuses every heal in the run, the tail's included.
func TestLizardTail_RefusedByMarkOfTheBloom(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 10, 80
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Lizard Tail", Desc: "When you would die, heal to 50% of your Max HP instead (works once)."},
		markOfTheBloom,
	)
	foe := newDummyEnemy(50)

	captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 30) })

	if got := g.player.HP; got != 0 {
		t.Fatalf("expected Mark of the Bloom to refuse the revive, got HP %d", got)
	}
	if !core.HasRelic(g.player.Relics, "Lizard Tail") {
		t.Fatal("expected a refused tail not to be spent")
	}
}

// Calipers lets the turn boundary take 15 Block and no more; without it the
// whole shield goes.
func TestCalipers_KeepsBlockPastFifteen(t *testing.T) {
	for _, tc := range []struct {
		relics []core.Relic
		block  uint
		want   uint
	}{
		{nil, 20, 0},
		{[]core.Relic{{Name: "Calipers", Desc: "At the start of your turn, lose 15 less Block than normal."}}, 20, 5},
		{[]core.Relic{{Name: "Calipers", Desc: "At the start of your turn, lose 15 less Block than normal."}}, 12, 0},
	} {
		g, _ := newTestGame(t)
		g.player.Relics = append(g.player.Relics, tc.relics...)
		g.initCombat()
		g.player.CombatTurnCount = 1 // the turn about to start is the second
		g.player.GainRawBlock(tc.block)

		captureStdout(t, func() { g.HandleUserTurn() })

		if got := g.player.Block; got != tc.want {
			t.Fatalf("with %d Block and relics %v: kept %d, want %d", tc.block, tc.relics, got, tc.want)
		}
	}
}

// Ice Cream carries leftover Energy into the next turn instead of refilling to
// the maximum.
func TestIceCream_ConservesEnergyBetweenTurns(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Ice Cream", Desc: "Energy is now conserved between turns."})
	g.initCombat()
	g.player.CombatTurnCount = 1
	g.player.Energy = 2

	captureStdout(t, func() { g.HandleUserTurn() })

	if got := g.player.Energy; got != g.player.MaxEnergy+2 {
		t.Fatalf("expected the 2 leftover Energy to be kept (%d), got %d", g.player.MaxEnergy+2, got)
	}
}

func TestEnergy_ResetsToMaxWithoutIceCream(t *testing.T) {
	g, _ := newTestGame(t)
	g.initCombat()
	g.player.CombatTurnCount = 1
	g.player.Energy = 2

	captureStdout(t, func() { g.HandleUserTurn() })

	if got := g.player.Energy; got != g.player.MaxEnergy {
		t.Fatalf("expected the refill to replace leftover Energy (%d), got %d", g.player.MaxEnergy, got)
	}
}

// ─── Relics that answer a combat event ───────────────────────────────────────

// Bird-Faced Urn heals on Powers only, and Mummified Hand discounts a card in
// hand on the same trigger. Inflame is the Power; a Strike proves the trigger is
// not "any card".
func TestBirdFacedUrnAndMummifiedHand_FireOnPowersOnly(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Bird-Faced Urn", Desc: "Whenever you play a Power, heal 2 HP."},
		core.Relic{Name: "Mummified Hand", Desc: "Whenever you play a Power card, a random card in your hand costs 0 that turn."},
	)
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()
	g.player.HP, g.player.MAX_HP = 50, 80
	g.player.Energy = 10

	// An Attack triggers neither.
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	captureStdout(t, func() { g.playCard(0) })
	if got := g.player.HP; got != 50 {
		t.Fatalf("expected a Strike not to heal, got HP %d", got)
	}

	// A Power heals 2 and makes the other card in hand free.
	bystander := mustIroncladCard(t, catalog, "Bash")
	costBefore := bystander.EffectiveCost()
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Inflame"), bystander}
	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.HP; got != 52 {
		t.Fatalf("expected Bird-Faced Urn to heal 2 (50 -> 52), got %d", got)
	}
	if got := bystander.EffectiveCost(); got != 0 {
		t.Fatalf("expected Mummified Hand to make the Bash free (was %d), got %d", costBefore, got)
	}
}

// Mark of the Bloom refuses the Urn's healing like every other heal.
func TestBirdFacedUrn_RefusedByMarkOfTheBloom(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Bird-Faced Urn", Desc: "Whenever you play a Power, heal 2 HP."},
		markOfTheBloom,
	)
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()
	g.player.HP, g.player.MAX_HP = 50, 80
	g.player.Energy = 10

	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Inflame")}
	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.HP; got != 50 {
		t.Fatalf("expected Mark of the Bloom to refuse the Urn's heal, got HP %d", got)
	}
}

// Bag of Preparation deals two extra cards on the opening hand and never again.
func TestBagOfPreparation_DrawsTwoExtraOnTheOpeningHandOnly(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Bag of Preparation",
		Desc: "At the start of each combat, draw 2 additional cards.",
	})

	g.initCombat()
	captureStdout(t, func() { g.HandleUserTurn() })
	if got := len(g.player.Hand); got != 7 {
		t.Fatalf("expected an opening hand of 7, got %d", got)
	}

	// Discard the opening hand so the next turn has a full pile to draw from.
	g.player.DiscardPile = append(g.player.DiscardPile, g.player.Hand...)
	g.player.Hand = nil

	captureStdout(t, func() { g.HandleUserTurn() })
	if got := len(g.player.Hand); got != 5 {
		t.Fatalf("expected the second turn to deal the usual 5, got %d", got)
	}
}

// The puzzle draws 3 on the first HP loss of the combat, and stays quiet for the
// rest of it — then rearms for the next fight.
func TestCentennialPuzzle_DrawsOncePerCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Centennial Puzzle",
		Desc: "The first time you lose HP each combat, draw 3 cards.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()
	g.player.Hand = nil

	captureStdout(t, func() { g.LoseHP(3) })
	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected the first HP loss to draw 3, got a hand of %d", got)
	}

	captureStdout(t, func() { g.LoseHP(3) })
	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected the second HP loss to draw nothing, got a hand of %d", got)
	}

	g.initCombat()
	g.player.Hand = nil
	captureStdout(t, func() { g.LoseHP(3) })
	if got := len(g.player.Hand); got != 3 {
		t.Fatalf("expected the puzzle to rearm for the next combat, got a hand of %d", got)
	}
}

// The HP that set the puzzle off is reported before the draw it paid for: a
// relic answering a loss must read as the answer, not as something that
// happened first.
func TestCentennialPuzzle_TheHPLossIsReportedFirst(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Centennial Puzzle",
		Desc: "The first time you lose HP each combat, draw 3 cards.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()

	out := captureStdout(t, func() { g.LoseHP(6) })

	lost := strings.Index(out, "You lose 6 HP.")
	drew := strings.Index(out, "Centennial Puzzle draws 3 cards.")
	if lost < 0 || drew < 0 {
		t.Fatalf("expected the HP loss and the puzzle's draw, got:\n%s", out)
	}
	if lost > drew {
		t.Fatalf("expected the HP loss above the draw it caused, got:\n%s", out)
	}
}

// Every exhaust grows a replacement card in hand.
func TestDeadBranch_GrowsACardOnEveryExhaust(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Dead Branch",
		Desc: "Whenever you Exhaust a card, add a random card to your hand.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()
	g.player.Hand = nil

	for i := 1; i <= 3; i++ {
		captureStdout(t, func() { g.RecordCardExhausted(mustIroncladCard(t, catalog, "Strike")) })
		if got := len(g.player.Hand); got != i {
			t.Fatalf("expected exhaust %d to have grown %d cards, got %d", i, i, got)
		}
	}
}

// The branch conjures at printed cost. Every relic that discounts what it makes
// says so — Enchiridion "It costs 0 for that turn", Mummified Hand "costs 0 that
// turn" — and Dead Branch's wording has no such clause.
func TestDeadBranch_GrowsCardsAtTheirPrintedCost(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Dead Branch",
		Desc: "Whenever you Exhaust a card, add a random card to your hand.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()
	g.player.Hand = nil

	free := 0
	for range 40 {
		captureStdout(t, func() { g.RecordCardExhausted(mustIroncladCard(t, catalog, "Strike")) })
		grown := g.player.Hand[len(g.player.Hand)-1]
		if grown.EffectiveCost() != grown.Cost {
			free++
			t.Fatalf("%s came in at %d, printed cost is %d", grown.Name, grown.EffectiveCost(), grown.Cost)
		}
		g.player.Hand = nil
	}
	if free > 0 {
		t.Fatalf("%d of 40 conjured cards were discounted", free)
	}
}

// One uniform draw over the class pool, not a type rolled first: the Ironclad's
// conjurable pool is 40/40/20 Attack/Skill/Power, so a third of everything being
// a Power would mean the type was picked before the card.
func TestDeadBranch_DrawsUniformlyFromTheClassPool(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Dead Branch",
		Desc: "Whenever you Exhaust a card, add a random card to your hand.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()

	pool := g.conjurableClassCards()
	if len(pool) == 0 {
		t.Fatal("expected the Ironclad to have a conjurable pool")
	}
	var wantPowers int
	for _, c := range pool {
		if c.Type == core.TypePower {
			wantPowers++
		}
	}

	const draws = 600
	powers, colorless := 0, 0
	for range draws {
		g.player.Hand = nil
		captureStdout(t, func() { g.RecordCardExhausted(mustIroncladCard(t, catalog, "Strike")) })
		grown := g.player.Hand[len(g.player.Hand)-1]
		switch grown.Type {
		case core.TypePower:
			powers++
		case core.TypeCurse, core.TypeStatus:
			t.Fatalf("Dead Branch conjured %s, a %s", grown.Name, grown.Type)
		}
		if _, isColorless := core.FindCard(g.catalog.Colorless, grown.Name); isColorless {
			colorless++
		}
	}

	if colorless > 0 {
		t.Fatalf("expected no colorless cards (the branch is class-coloured), got %d of %d", colorless, draws)
	}
	// The pool share is 20%; a type-first roll would sit at 33%. Allow generous
	// slack around the true share and still separate the two hypotheses.
	share := float64(powers) / draws
	want := float64(wantPowers) / float64(len(pool))
	if share < want-0.06 || share > want+0.06 {
		t.Fatalf("Powers came up %.0f%% of %d draws; the pool share is %.0f%% (a type-first roll would be 33%%)",
			share*100, draws, want*100)
	}
}

// Sundial pays out on every 3rd shuffle, counting across combats the way Happy
// Flower counts turns — three shuffles in one fight is rare.
func TestSundial_GrantsEnergyOnEveryThirdShuffleAcrossCombats(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Sundial",
		Desc: "Every 3 times you shuffle your draw pile, gain [E] [E].",
	})
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()
	g.player.Energy = 0

	captureStdout(t, func() { g.ShuffleDraw(); g.ShuffleDraw() })
	if got := g.player.Energy; got != 0 {
		t.Fatalf("expected no Energy after 2 shuffles, got %d", got)
	}
	if cur, threshold, ok := g.player.RelicCounter("Sundial"); !ok || cur != 2 || threshold != 3 {
		t.Fatalf("expected the Sundial to read 2/3, got %d/%d (ok=%v)", cur, threshold, ok)
	}

	// A new combat must not wipe the progress: the 3rd shuffle still pays.
	g.initCombat()
	g.player.Energy = 0
	captureStdout(t, func() { g.ShuffleDraw() })
	if got := g.player.Energy; got != 2 {
		t.Fatalf("expected the 3rd shuffle to grant 2 Energy, got %d", got)
	}
}

// The Abacus moved onto the shuffle hook; it must still block on every shuffle.
func TestTheAbacus_GrantsBlockOnEveryShuffle(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "The Abacus",
		Desc: "Whenever you shuffle your draw pile, gain 6 Block.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()

	captureStdout(t, func() { g.ShuffleDraw(); g.ShuffleDraw() })

	if got := g.player.Block; got != 12 {
		t.Fatalf("expected 6 Block per shuffle (12 after two), got %d", got)
	}
}

// The wiki's Excluded Cards list for Dead Branch, whole. Every name on it must
// be unconjurable — most because they are Special cards that no shop or reward
// ever offers, the rest by name in core's exclusion list. The Silent, Defect and
// Watcher entries are unreachable today; they are here so the rule is already
// right when those classes are.
// https://slaythespire.wiki.gg/wiki/Dead_Branch
func TestConjuring_ExcludesEveryCardTheWikiListsForDeadBranch(t *testing.T) {
	excluded := []string{
		// Attacks.
		"Feed", "Reaper", "Lesson Learned", "Bite", "Ritual Dagger",
		"Shiv", "Smite", "Through Violence",
		// Skills.
		"Alchemize", "Wish", "Bandage Up", "Apparition", "J.A.X.",
		"Beta", "Insight", "Miracle", "Safety",
		// Powers.
		"Self Repair", "Omega",
	}

	_, catalog := newTestGame(t)
	for _, name := range excluded {
		data, ok := catalog.FindCardData(name)
		if !ok {
			t.Fatalf("%q is not in the catalog — the exclusion list has drifted from the card data", name)
		}
		if got := core.ConjurableCards([]core.CardData{data}); len(got) != 0 {
			t.Fatalf("%q (%s %s) can be conjured; the wiki excludes it", name, data.Rarity, data.Type)
		}
	}
}

// The exclusion list must not swallow ordinary cards: a plain reward card of
// each type stays conjurable.
func TestConjuring_KeepsOrdinaryRewardCards(t *testing.T) {
	_, catalog := newTestGame(t)
	for _, name := range []string{"Cleave", "Shrug It Off", "Inflame", "Dark Embrace"} {
		data, ok := catalog.FindCardData(name)
		if !ok {
			t.Fatalf("%q is not in the catalog", name)
		}
		if got := core.ConjurableCards([]core.CardData{data}); len(got) != 1 {
			t.Fatalf("expected %q to stay conjurable", name)
		}
	}
}

// ─── More relics that bend the combat math ───────────────────────────────────

// The Boot is Torii's mirror: it props a feeble hit up to 5, and leaves a real
// one alone. Measured on what got past Block, like Torii.
func TestTheBoot_RaisesFeebleHitsToFive(t *testing.T) {
	boot := core.Relic{Name: "The Boot", Desc: "Whenever you would deal 4 or less unblocked attack damage, increase it to 5."}

	for _, tc := range []struct {
		damage, block, want uint
	}{
		{4, 0, 5},  // a weak hit is stomped up
		{5, 0, 5},  // already 5, untouched
		{9, 0, 9},  // a real hit is left alone
		{10, 8, 5}, // Block took it down to 2, so the Boot props that up
	} {
		g, _ := newTestGame(t)
		g.player.Relics = append(g.player.Relics, boot)
		foe := newDummyEnemy(60)
		foe.Block = tc.block

		captureStdout(t, func() { g.player.DealDamage(&foe.Combatant, tc.damage) })

		if got := 60 - foe.HP; got != tc.want {
			t.Fatalf("a %d-damage hit into %d Block cost %d HP, want %d", tc.damage, tc.block, got, tc.want)
		}
	}
}

// The Rod takes 1 off every kind of HP loss, and stacks with Torii: a small
// attack becomes 1, then nothing at all.
func TestTungstenRod_TakesOneOffEveryHPLoss(t *testing.T) {
	rod := core.Relic{Name: "Tungsten Rod", Desc: "Whenever you would lose HP, lose 1 less."}

	// An attack.
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 80, 80
	g.player.Relics = append(g.player.Relics, rod)
	foe := newDummyEnemy(50)
	captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 10) })
	if got := g.player.HP; got != 71 {
		t.Fatalf("expected a 10-damage attack to cost 9 (80 -> 71), got %d", got)
	}

	// Direct HP loss from a card.
	captureStdout(t, func() { g.LoseHP(3) })
	if got := g.player.HP; got != 69 {
		t.Fatalf("expected a 3-HP card cost to take 2 (71 -> 69), got %d", got)
	}

	// Reflected damage.
	captureStdout(t, func() { g.player.TakeRawDamage(4) })
	if got := g.player.HP; got != 66 {
		t.Fatalf("expected 4 reflected damage to take 3 (69 -> 66), got %d", got)
	}

	// With Torii, a small attack is cut to 1 and then to nothing.
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Torii", Desc: "Reduce it to 1."})
	captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 5) })
	if got := g.player.HP; got != 66 {
		t.Fatalf("expected Torii and the Rod together to shrug the hit off entirely, got %d", got)
	}
}

// Ginger and Turnip refuse their debuff outright, and refuse it every time —
// unlike an Artifact charge, nothing is spent.
func TestGingerAndTurnip_RefuseWeakAndFrailForever(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Ginger", Desc: "You can no longer become Weakened."},
		core.Relic{Name: "Turnip", Desc: "You can no longer become Frail."},
	)
	foe := newDummyEnemy(50)

	for range 3 {
		captureStdout(t, func() {
			foe.ApplyBuff(&g.player.Combatant, core.BuffWeak, 2)
			foe.ApplyBuff(&g.player.Combatant, core.BuffFrail, 2)
		})
	}
	if got := g.player.PowerAmount(core.PowerWeak); got != 0 {
		t.Fatalf("expected Ginger to refuse every Weak, got %d", got)
	}
	if got := g.player.PowerAmount(core.PowerFrail); got != 0 {
		t.Fatalf("expected Turnip to refuse every Frail, got %d", got)
	}

	// Vulnerable is nobody's business here and still lands.
	captureStdout(t, func() { foe.ApplyBuff(&g.player.Combatant, core.BuffVulnerable, 2) })
	if got := g.player.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected Vulnerable to land regardless, got %d", got)
	}
}

// An Artifact charge must not be spent on a debuff Ginger was going to refuse
// for free.
func TestGinger_RefusalDoesNotSpendArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Ginger", Desc: "You can no longer become Weakened."})
	g.player.AddPower(core.PowerArtifact, 1)
	foe := newDummyEnemy(50)

	captureStdout(t, func() { foe.ApplyBuff(&g.player.Combatant, core.BuffWeak, 1) })

	if got := g.player.PowerAmount(core.PowerArtifact); got != 1 {
		t.Fatalf("expected the Artifact charge to survive a free refusal, got %d", got)
	}
}

// Champion Belt rides every Vulnerable the player lands, and does not come back
// around on the Weak it adds.
func TestChampionBelt_AddsWeakToEveryVulnerable(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Champion Belt", Desc: "Whenever you apply Vulnerable, apply 1 Weak."})
	foe := newDummyEnemy(50)

	captureStdout(t, func() { g.player.ApplyBuff(&foe.Combatant, core.BuffVulnerable, 2) })

	if got := foe.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected 2 Vulnerable, got %d", got)
	}
	if got := foe.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected the Belt to add exactly 1 Weak, got %d", got)
	}

	// A second application adds another single Weak.
	captureStdout(t, func() { g.player.ApplyBuff(&foe.Combatant, core.BuffVulnerable, 1) })
	if got := foe.PowerAmount(core.PowerWeak); got != 2 {
		t.Fatalf("expected a second Vulnerable to add a second Weak, got %d", got)
	}
}

// A Vulnerable the player inflicts on themselves (Berserk) must not Weaken them
// too.
func TestChampionBelt_IgnoresSelfInflictedVulnerable(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Champion Belt", Desc: "Whenever you apply Vulnerable, apply 1 Weak."})

	captureStdout(t, func() { g.player.ApplyBuff(&g.player.Combatant, core.BuffVulnerable, 1) })

	if got := g.player.PowerAmount(core.PowerWeak); got != 0 {
		t.Fatalf("expected no self-Weaken from the Belt, got %d", got)
	}
}

// Paper Phrog sharpens Vulnerable to 75% for the enemies the player hits, and
// changes nothing about what the player takes.
func TestPaperPhrog_SharpensVulnerableOnEnemiesOnly(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Paper Phrog", Desc: "Enemies with Vulnerable take 75% more damage rather than 50%."})
	foe := newDummyEnemy(200)

	g.player.ApplyBuff(&foe.Combatant, core.BuffVulnerable, 2)
	if got := g.player.CalcDamage(&foe.Combatant, 20); got != 35 {
		t.Fatalf("expected a Vulnerable enemy to take 35 with the Phrog, got %d", got)
	}

	// The player's own Vulnerable is still the usual 50%.
	g.player.ApplyBuff(&g.player.Combatant, core.BuffVulnerable, 2)
	if got := foe.CalcDamage(&g.player.Combatant, 20); got != 30 {
		t.Fatalf("expected the player to still take 30, got %d", got)
	}
}

// The Magic Flower is worth half again as much in a fight, and nothing outside
// one — a Rest Site heals the same with it as without.
func TestMagicFlower_BoostsHealingInCombatOnly(t *testing.T) {
	flower := core.Relic{Name: "Magic Flower", Desc: "Healing is 50% more effective during combat."}

	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, flower)
	g.player.MAX_HP, g.player.HP = 80, 40
	g.inCombat = true
	captureStdout(t, func() { g.Heal(10) })
	if got := g.player.HP; got != 55 {
		t.Fatalf("expected 10 healing to land as 15 in combat (40 -> 55), got %d", got)
	}

	g.inCombat = false
	g.player.HP = 40
	captureStdout(t, func() { g.Heal(10) })
	if got := g.player.HP; got != 50 {
		t.Fatalf("expected 10 healing outside combat to stay 10 (40 -> 50), got %d", got)
	}
}

// ─── Relics that answer the shape of a turn ──────────────────────────────────

// The Pantograph pays out for a boss and nobody else.
func TestPantograph_HealsOnlyForBossFights(t *testing.T) {
	pantograph := core.Relic{Name: "Pantograph", Desc: "At the start of Boss combats, heal 25 HP."}

	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, pantograph)
	g.player.MAX_HP, g.player.HP = 80, 40
	captureStdout(t, func() { g.initCombat() })
	if got := g.player.HP; got != 40 {
		t.Fatalf("expected no healing outside a boss fight, got %d", got)
	}

	g.inBossCombat = true
	captureStdout(t, func() { g.initCombat() })
	if got := g.player.HP; got != 65 {
		t.Fatalf("expected the Pantograph to heal 25 for the boss (40 -> 65), got %d", got)
	}
}

// The doll turns each curse into a point of opening Strength, and gives nothing
// for a clean deck.
func TestDuVuDoll_TradesCursesForOpeningStrength(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Du-Vu Doll",
		Desc: "For each Curse in your deck, start each combat with 1 Strength.",
	})

	captureStdout(t, func() { g.initCombat(); g.HandleUserTurn() })
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected no Strength from a clean deck, got %d", got)
	}

	g.player.Deck = append(g.player.Deck,
		mustCurseCard(t, catalog, "Regret"),
		mustCurseCard(t, catalog, "Injury"),
	)
	captureStdout(t, func() { g.initCombat(); g.HandleUserTurn() })
	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected 1 Strength per curse (2), got %d", got)
	}
}

func TestThreadAndNeedle_StartsCombatWithPlatedArmor(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Thread and Needle",
		Desc: "Start each combat with 4 Plated Armor.",
	})

	captureStdout(t, func() { g.initCombat() })

	if got := g.player.PowerAmount(core.PowerPlatedArmor); got != 4 {
		t.Fatalf("expected 4 Plated Armor at combat start, got %d", got)
	}
}

// The calendar comes due at the end of turn 7 and not before.
func TestStoneCalendar_FiresAtTheEndOfTurnSeven(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Stone Calendar",
		Desc: "At the end of turn 7, deal 52 damage to ALL enemies.",
	})
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	g.initCombat()

	for turn := 1; turn <= 6; turn++ {
		g.player.CombatTurnCount = turn
		captureStdout(t, func() { g.fireRelicHook(func(b core.RelicBehavior) { b.OnPlayerTurnEnd(g) }) })
	}
	if got := foe.HP; got != 200 {
		t.Fatalf("expected the calendar to hold until turn 7, enemy at %d", got)
	}

	g.player.CombatTurnCount = 7
	captureStdout(t, func() { g.fireRelicHook(func(b core.RelicBehavior) { b.OnPlayerTurnEnd(g) }) })
	if got := foe.HP; got != 148 {
		t.Fatalf("expected 52 damage at the end of turn 7 (200 -> 148), got %d", got)
	}
}

// A quiet turn buys a bigger hand; a busy one buys nothing.
func TestPocketwatch_RewardsAQuietTurnWithThreeCards(t *testing.T) {
	for _, tc := range []struct{ played, wantHand int }{
		{3, 8}, // quiet: 5 + 3
		{4, 5}, // busy: the usual 5
	} {
		g, _ := newTestGame(t)
		g.player.Relics = append(g.player.Relics, core.Relic{
			Name: "Pocketwatch",
			Desc: "Whenever you play 3 or less cards during your turn, draw 3 additional cards at the start of your next turn.",
		})
		g.initCombat()
		g.player.CardsPlayedThisTurn = tc.played

		captureStdout(t, func() { g.fireRelicHook(func(b core.RelicBehavior) { b.OnPlayerTurnEnd(g) }) })
		g.player.Hand = nil
		captureStdout(t, func() { g.HandleUserTurn() })

		if got := len(g.player.Hand); got != tc.wantHand {
			t.Fatalf("after playing %d cards the next hand was %d, want %d", tc.played, got, tc.wantHand)
		}
	}
}

// The clay promises Block for the turn after the hit, not the turn of it — and
// the promise survives the Block decay that opens that turn.
func TestSelfFormingClay_HardensOnTheNextTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Self-Forming Clay",
		Desc: "Whenever you lose HP, gain 3 Block next turn.",
	})
	g.player.HP, g.player.MAX_HP = 80, 80
	g.initCombat()
	g.player.CombatTurnCount = 1

	captureStdout(t, func() { g.LoseHP(5) })
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected no Block on the turn of the hit, got %d", got)
	}

	captureStdout(t, func() { g.HandleUserTurn() })
	if got := g.player.Block; got != 3 {
		t.Fatalf("expected 3 Block on the turn after the hit, got %d", got)
	}

	// And it is spent: the turn after that opens bare.
	captureStdout(t, func() { g.HandleUserTurn() })
	if got := g.player.Block; got != 0 {
		t.Fatalf("expected the promise to be spent once, got %d Block", got)
	}
}

// Two hits in a turn promise twice the Block.
func TestSelfFormingClay_StacksWithinATurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Self-Forming Clay",
		Desc: "Whenever you lose HP, gain 3 Block next turn.",
	})
	g.player.HP, g.player.MAX_HP = 80, 80
	g.initCombat()
	g.player.CombatTurnCount = 1

	captureStdout(t, func() { g.LoseHP(5); g.LoseHP(5) })
	captureStdout(t, func() { g.HandleUserTurn() })

	if got := g.player.Block; got != 6 {
		t.Fatalf("expected two hits to promise 6 Block, got %d", got)
	}
}

// The ashes burn every enemy on every exhaust.
func TestCharonsAshes_BurnsAllEnemiesOnExhaust(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Charon's Ashes",
		Desc: "Whenever you Exhaust a card, deal 3 damage to ALL enemies.",
	})
	first, second := newDummyEnemy(50), newDummyEnemy(50)
	g.foes = []*en.Enemy{first, second}
	g.initCombat()

	captureStdout(t, func() {
		g.RecordCardExhausted(mustIroncladCard(t, catalog, "Strike"))
		g.RecordCardExhausted(mustIroncladCard(t, catalog, "Strike"))
	})

	if first.HP != 44 || second.HP != 44 {
		t.Fatalf("expected two exhausts to burn both enemies for 6, got %d and %d", first.HP, second.HP)
	}
}

// An empty hand mid-turn spins the Top, whatever emptied it. Playing the last
// card is the common way and used to be the only one the Top noticed: a hand
// exhausted whole by an Elixir left the player holding nothing, with the Top on
// the belt and no card drawn.
func TestUnceasingTop_DrawsWhenAPotionEmptiesTheHand(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Unceasing Top",
		Desc: "Whenever you have no cards in hand during your turn, draw a card.",
	})
	// A real enemy: the loop prints the roster, and an intent needs actions.
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.initCombat()
	g.player.Hand = nil
	g.player.DiscardPile = nil
	// Five Wounds for the turn to deal out, and one card left under them, which
	// is what the Top will find. The pile is drawn from the end.
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		core.MakeWound(), core.MakeWound(), core.MakeWound(), core.MakeWound(), core.MakeWound(),
	}
	g.player.Potions = []core.Potion{{Name: "Elixir", Desc: "Exhaust any number of cards in your hand."}}
	g.queuedKeys = []byte{keyPotion}
	g.queuedInputs = []uint{1, 1, 1, 1, 1, 1} // the Elixir, then all five Wounds

	out := captureStdout(t, func() { g.HandleUserTurn() })

	if got := len(g.player.ExhaustPile); got != 5 {
		t.Fatalf("precondition: expected the Elixir to exhaust the whole hand, got %d exhausted:\n%s", got, out)
	}
	if !strings.Contains(out, "Unceasing Top spins you a card.") {
		t.Fatalf("expected the Top to notice a hand emptied by a potion, got:\n%s", out)
	}
	if len(g.player.Hand) != 1 || g.player.Hand[0].Name != "Bash" {
		t.Fatalf("expected the waiting card drawn into hand, got %v", g.player.Hand)
	}
}

// Outside the player's turn the Top is still.
func TestUnceasingTop_StaysStillOutsideYourTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Unceasing Top",
		Desc: "Whenever you have no cards in hand during your turn, draw a card.",
	})
	g.initCombat()
	g.player.Hand = nil
	g.player.TurnActive = false

	captureStdout(t, func() { g.unceasingTopDraw() })

	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected no draw outside the player's turn, got %d cards", got)
	}
}

// ─── Relics that price a card's damage ───────────────────────────────────────

// Strike Dummy adds 3 to anything with "Strike" in its name, per hit, and the
// hand's preview shows the same number the hit deals.
func TestStrikeDummy_AddsThreeToStrikeCardsAndShowsIt(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Strike Dummy",
		Desc: "Cards containing \"Strike\" deal 3 additional damage.",
	})
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	g.initCombat()
	g.player.Energy = 10

	strike := mustIroncladCard(t, catalog, "Strike")
	info, ok := core.AttackPreview(g.player, strike)
	if !ok || info.PerHit != 9 {
		t.Fatalf("expected the preview to show 6+3=9, got %d (ok=%v)", info.PerHit, ok)
	}

	g.player.Hand = []*core.Card{strike}
	captureStdout(t, func() { g.playCard(0) })
	if got := 200 - foe.HP; got != 9 {
		t.Fatalf("expected a Strike to deal 9, got %d", got)
	}

	// A card without "Strike" in its name is untouched.
	before := foe.HP
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Cleave")}
	captureStdout(t, func() { g.playCard(0) })
	if got := before - foe.HP; got != 8 {
		t.Fatalf("expected Cleave to deal its usual 8, got %d", got)
	}
}

// Akabeko boosts the combat's first Attack and nothing after it, and a Skill
// played first does not spend it.
func TestAkabeko_BoostsTheFirstAttackOfTheCombatOnly(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Akabeko",
		Desc: "Your first Attack each combat deals 8 additional damage.",
	})
	foe := newDummyEnemy(200)
	g.foes = []*en.Enemy{foe}
	g.initCombat()
	g.player.Energy = 20

	// A Skill first: the Attack bonus is still waiting afterwards.
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
	captureStdout(t, func() { g.playCard(0) })

	before := foe.HP
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	captureStdout(t, func() { g.playCard(0) })
	if got := before - foe.HP; got != 14 {
		t.Fatalf("expected the first Attack to deal 6+8=14, got %d", got)
	}

	before = foe.HP
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	captureStdout(t, func() { g.playCard(0) })
	if got := before - foe.HP; got != 6 {
		t.Fatalf("expected the second Attack to deal its usual 6, got %d", got)
	}

	// A new fight rearms it.
	g.initCombat()
	before = foe.HP
	g.player.Energy = 20
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
	captureStdout(t, func() { g.playCard(0) })
	if got := before - foe.HP; got != 14 {
		t.Fatalf("expected the next combat's first Attack to be boosted again, got %d", got)
	}
}

// Pen Nib doubles every 10th Attack — the whole hit, after Strength — and counts
// across combats.
func TestPenNib_DoublesEveryTenthAttack(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Pen Nib",
		Desc: "Every 10th Attack you play deals double damage.",
	})
	foe := newDummyEnemy(1000)
	g.foes = []*en.Enemy{foe}
	g.initCombat()
	g.player.Energy = 100
	g.player.Strength = 2 // so the doubling is visibly of the whole hit

	strike := func() uint {
		before := foe.HP
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		captureStdout(t, func() { g.playCard(0) })
		return before - foe.HP
	}

	for i := 1; i <= 9; i++ {
		if got := strike(); got != 8 {
			t.Fatalf("attack %d dealt %d, want the plain 6+2=8", i, got)
		}
	}
	if got := strike(); got != 16 {
		t.Fatalf("expected the 10th Attack to deal (6+2)*2=16, got %d", got)
	}
	// And the 11th is plain again.
	if got := strike(); got != 8 {
		t.Fatalf("expected the 11th Attack to be plain again, got %d", got)
	}
}

// Red Skull moves real Strength, so everything that reads Strength sees it —
// and it comes back off when the Ironclad is healed past half.
func TestRedSkull_TracksHalfHealthWithRealStrength(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Red Skull",
		Desc: "While your HP is at or below 50%, you have 3 additional Strength.",
	})
	g.player.MAX_HP, g.player.HP = 80, 80
	g.foes = []*en.Enemy{newDummyEnemy(200)}

	captureStdout(t, func() { g.initCombat() })
	g.inCombat = true // the Skull only speaks during a fight
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected no Strength at full health, got %d", got)
	}

	captureStdout(t, func() { g.LoseHP(40) }) // down to exactly half
	if got := g.player.Strength; got != 3 {
		t.Fatalf("expected 3 Strength at half health, got %d", got)
	}

	captureStdout(t, func() { g.Heal(20) })
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected the Strength to come back off above half, got %d", got)
	}

	// It does not stack: repeated hits below the line add nothing further.
	captureStdout(t, func() { g.LoseHP(30); g.LoseHP(5); g.LoseHP(5) })
	if got := g.player.Strength; got != 3 {
		t.Fatalf("expected the Skull to be worth 3 however many hits land, got %d", got)
	}
}

// A combat opened at low HP has the Skull applied on top of any combat-start
// Strength, not folded into it.
func TestRedSkull_StacksWithCombatStartStrength(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Red Skull", Desc: "While your HP is at or below 50%, you have 3 additional Strength."},
		core.Relic{Name: "Vajra", Desc: "Start each combat with 1 Strength."},
	)
	g.player.MAX_HP, g.player.HP = 80, 20

	captureStdout(t, func() { g.initCombat() })

	if got := g.player.Strength; got != 4 {
		t.Fatalf("expected Vajra's 1 plus the Skull's 3, got %d", got)
	}
}

// The Blue Candle makes a Curse playable, charges 1 HP for it, and exhausts it —
// which is how a Curse finally leaves a deck that cannot remove it.
func TestBlueCandle_PlaysACurseForOneHP(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Blue Candle",
		Desc: "Unplayable Curse cards can now be played. Whenever you play a Curse, lose 1 HP and Exhaust it.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(200)}
	g.initCombat()
	g.player.HP, g.player.MAX_HP = 80, 80
	g.player.Energy = 3

	curse := mustCurseCard(t, catalog, "Regret")
	if !curse.Unplayable {
		t.Fatal("expected Regret to be unplayable without the Candle")
	}
	if !g.relicUnlocksCard(curse) {
		t.Fatal("expected the Candle to unlock a Curse")
	}

	g.player.Hand = []*core.Card{curse}
	energyBefore := g.player.Energy
	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.HP; got != 79 {
		t.Fatalf("expected the Candle to burn 1 HP (80 -> 79), got %d", got)
	}
	if got := g.player.Energy; got != energyBefore {
		t.Fatalf("expected the Curse to cost no energy, got %d -> %d", energyBefore, got)
	}
	if len(g.player.ExhaustPile) != 1 || g.player.ExhaustPile[0].Name != "Regret" {
		t.Fatalf("expected the Curse to exhaust, exhaust pile: %v", g.player.ExhaustPile)
	}
	if len(g.player.Hand) != 0 {
		t.Fatalf("expected the Curse to leave the hand, got %v", g.player.Hand)
	}
}

// Without the Candle a Status is still unlocked by the Medical Kit and a Curse by
// nothing: the two relics unlock their own card type and no other.
func TestRelicUnlocksCard_EachRelicUnlocksItsOwnType(t *testing.T) {
	g, catalog := newTestGame(t)
	curse := mustCurseCard(t, catalog, "Regret")
	status := core.MakeWound()

	if g.relicUnlocksCard(curse) || g.relicUnlocksCard(status) {
		t.Fatal("expected nothing to be unlocked with neither relic held")
	}

	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Medical Kit", Desc: "Unplayable Status cards can now be played."})
	if !g.relicUnlocksCard(status) || g.relicUnlocksCard(curse) {
		t.Fatal("expected the Medical Kit to unlock a Status and not a Curse")
	}

	g.player.Relics = core.RemoveRelic(g.player.Relics, "Medical Kit")
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Blue Candle", Desc: "Unplayable Curse cards can now be played."})
	if !g.relicUnlocksCard(curse) || g.relicUnlocksCard(status) {
		t.Fatal("expected the Blue Candle to unlock a Curse and not a Status")
	}
}

// ─── What the Magic Flower reaches ───────────────────────────────────────────

// The Flower rounds up, which is the difference between 7 and 8 on an odd heal.
// https://slay-the-spire.fandom.com/wiki/Magic_Flower
func TestMagicFlower_RoundsUp(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Magic Flower", Desc: "Healing is 50% more effective during combat."})
	g.player.MAX_HP = 200

	for _, tc := range []struct{ heal, want int }{
		{1, 2},   // Face Of Cleric
		{2, 3},   // Blood Vial, Bird-Faced Urn
		{5, 8},   // Toy Ornithopter
		{6, 9},   // Burning Blood
		{12, 18}, // Meat on the Bone, Black Blood
		{25, 38}, // Pantograph
	} {
		g.player.HP = 1
		g.inCombat = true
		captureStdout(t, func() { g.Heal(tc.heal) })
		if got := int(g.player.HP) - 1; got != tc.want {
			t.Fatalf("a %d-HP heal landed as %d, want %d (rounded up)", tc.heal, got, tc.want)
		}
	}
}

// "During combat" reaches the opening bell: a Blood Vial's healing is boosted,
// which it was not while inCombat only went up at the first turn.
func TestMagicFlower_BoostsCombatStartHealing(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Magic Flower", Desc: "Healing is 50% more effective during combat."},
		core.Relic{Name: "Blood Vial", Desc: "At the start of each combat, heal 2 HP."},
	)
	g.player.MAX_HP, g.player.HP = 80, 40

	captureStdout(t, func() { g.initCombat() })

	if got := g.player.HP; got != 43 {
		t.Fatalf("expected the Blood Vial's 2 to heal 3 (40 -> 43), got %d", got)
	}
}

// The Pantograph's 25 becomes 38 at the start of a boss fight.
func TestMagicFlower_BoostsThePantograph(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Magic Flower", Desc: "Healing is 50% more effective during combat."},
		core.Relic{Name: "Pantograph", Desc: "At the start of Boss combats, heal 25 HP."},
	)
	g.player.MAX_HP, g.player.HP = 100, 20
	g.inBossCombat = true

	captureStdout(t, func() { g.initCombat() })

	if got := g.player.HP; got != 58 {
		t.Fatalf("expected the Pantograph's 25 to heal 38 (20 -> 58), got %d", got)
	}
}

// The Lizard Tail heals, so the Flower stands you up at 75% of Max HP.
func TestMagicFlower_LizardTailRevivesAtThreeQuarters(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Magic Flower", Desc: "Healing is 50% more effective during combat."},
		core.Relic{Name: "Lizard Tail", Desc: "When you would die, heal to 50% of your Max HP instead (works once)."},
	)
	g.player.MAX_HP, g.player.HP = 80, 10
	foe := newDummyEnemy(50)

	captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 30) })

	if got := g.player.HP; got != 60 {
		t.Fatalf("expected the tail to revive at 75%% of 80 = 60, got %d", got)
	}
}

// Feed's Max HP is a gain and the HP that comes with it is a heal, so the Flower
// reaches the second and not the first: +3 Max HP, +5 HP.
func TestMagicFlower_BoostsFeedsHealingNotItsMaxHP(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Magic Flower", Desc: "Healing is 50% more effective during combat."})
	g.player.MAX_HP, g.player.HP = 80, 40
	foe := newDummyEnemy(4) // dies to Feed, so it counts as Fatal
	g.foes = []*en.Enemy{foe}
	g.initCombat()
	g.player.Energy = 5
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Feed")}

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.MAX_HP; got != 83 {
		t.Fatalf("expected Feed's Max HP gain to stay 3 (80 -> 83), got %d", got)
	}
	if got := g.player.HP; got != 45 {
		t.Fatalf("expected Feed's 3 HP to heal 5 (40 -> 45), got %d", got)
	}
}

// Mark of the Bloom refuses the healing half of a Max HP gain, and leaves the
// Max HP itself alone.
func TestMarkOfTheBloom_RefusesFeedsHealingNotItsMaxHP(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, markOfTheBloom)
	g.player.MAX_HP, g.player.HP = 80, 40
	foe := newDummyEnemy(4)
	g.foes = []*en.Enemy{foe}
	g.initCombat()
	g.player.Energy = 5
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Feed")}

	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.MAX_HP; got != 83 {
		t.Fatalf("expected the Max HP to rise regardless (80 -> 83), got %d", got)
	}
	if got := g.player.HP; got != 40 {
		t.Fatalf("expected the Bloom to refuse the healing, got %d", got)
	}
}

// One exhaust, one moment: the powers that answer it and the relics that answer
// it all fire from the same point, so a card exhausted by any route sets off
// Dark Embrace, Dead Branch and Charon's Ashes together.
func TestExhaust_PowersAndRelicsShareTheMoment(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Dead Branch", Desc: "Whenever you Exhaust a card, add a random card to your hand."},
		core.Relic{Name: "Charon's Ashes", Desc: "Whenever you Exhaust a card, deal 3 damage to ALL enemies."},
	)
	foe := newDummyEnemy(50)
	g.foes = []*en.Enemy{foe}
	g.initCombat()
	g.player.Hand = nil
	g.player.AddPower(core.PowerDarkEmbrace, 1) // draws 1 on every exhaust

	captureStdout(t, func() { g.recordExhaust(mustIroncladCard(t, catalog, "Strike")) })

	// Dark Embrace's card and Dead Branch's card, from the one exhaust.
	if got := len(g.player.Hand); got != 2 {
		t.Fatalf("expected the power and the relic to each add a card, got a hand of %d", got)
	}
	if got := 50 - foe.HP; got != 3 {
		t.Fatalf("expected Charon's Ashes to burn the enemy for 3, got %d", got)
	}
	if got := len(g.player.ExhaustPile); got != 1 {
		t.Fatalf("expected the card to be in the exhaust pile, got %d", got)
	}
}

// One HP loss, one moment: every relic that answers it fires from the same
// point, and a multi-hit attack is one loss rather than one per hit.
func TestHPLoss_EveryRelicAnswersTheSameMoment(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Runic Cube", Desc: "Whenever you lose HP, draw 1 card."},
		core.Relic{Name: "Centennial Puzzle", Desc: "The first time you lose HP each combat, draw 3 cards."},
		core.Relic{Name: "Self-Forming Clay", Desc: "Whenever you lose HP, gain 3 Block next turn."},
	)
	g.player.HP, g.player.MAX_HP = 80, 80
	g.initCombat()
	g.player.Hand = nil

	captureStdout(t, func() { g.LoseHP(5) })

	// Runic Cube's 1 and the Puzzle's 3, from the one loss.
	if got := len(g.player.Hand); got != 4 {
		t.Fatalf("expected the Cube's 1 and the Puzzle's 3, got a hand of %d", got)
	}
	if got := g.player.NextTurnBlock; got != 3 {
		t.Fatalf("expected the clay to promise 3 Block, got %d", got)
	}

	// A second loss: the Cube and the clay again, the Puzzle spent.
	g.player.Hand = nil
	captureStdout(t, func() { g.LoseHP(5) })
	if got := len(g.player.Hand); got != 1 {
		t.Fatalf("expected only the Cube's card on the second loss, got %d", got)
	}
	if got := g.player.NextTurnBlock; got != 6 {
		t.Fatalf("expected the clay to promise 3 more, got %d", got)
	}
}

// The closure stays installed between rooms, so an event's HP cost reaches it —
// and none of these relics may answer it. A Shining Light is not a fight.
func TestHPLoss_RelicsStayQuietOutsideCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Runic Cube", Desc: "Whenever you lose HP, draw 1 card."},
		core.Relic{Name: "Self-Forming Clay", Desc: "Whenever you lose HP, gain 3 Block next turn."},
	)
	g.player.HP, g.player.MAX_HP = 80, 80
	g.initCombat()     // installs the closure
	g.inCombat = false // the fight is over; the run is back on the map
	g.player.Hand = nil

	captureStdout(t, func() { g.LoseHP(7) })

	if got := len(g.player.Hand); got != 0 {
		t.Fatalf("expected no drawing on the map, got a hand of %d", got)
	}
	if got := g.player.NextTurnBlock; got != 0 {
		t.Fatalf("expected no Block promised on the map, got %d", got)
	}
	if got := g.player.HP; got != 73 {
		t.Fatalf("expected the HP cost itself to land (80 -> 73), got %d", got)
	}
}

// Orichalcum stacks with the Block granted at the same moment it fires. It asks
// whether the turn is ending bare, and Metallicize, Plated Armor and Thread and
// Needle all pay out at the end of the turn too — so the answer must be taken
// before they do, or the relic is dead in every deck that has one.
// https://slay-the-spire.fandom.com/wiki/Orichalcum
func TestOrichalcum_StacksWithEndOfTurnBlockSources(t *testing.T) {
	orichalcum := core.Relic{Name: "Orichalcum", Desc: "If you end your turn without Block, gain 6 Block."}

	for _, tc := range []struct {
		name  string
		setup func(g *Game)
		want  uint
	}{
		{"Metallicize", func(g *Game) { g.player.AddPower(core.PowerMetallicize, 4) }, 10},
		{"Plated Armor", func(g *Game) { g.player.AddPower(core.PowerPlatedArmor, 4) }, 10},
		{"Thread and Needle", func(g *Game) {
			g.player.Relics = append(g.player.Relics, core.Relic{
				Name: "Thread and Needle",
				Desc: "Start each combat with 4 Plated Armor.",
			})
			captureStdout(t, func() { g.initCombat() })
		}, 10},
		{"nothing else", func(g *Game) {}, 6},
	} {
		g, _ := newTestGame(t)
		g.player.Relics = append(g.player.Relics, orichalcum)
		tc.setup(g)
		g.player.Hand = nil
		g.player.Block = 0

		captureStdout(t, func() { g.endPlayerTurn() })

		if got := g.player.Block; got != tc.want {
			t.Fatalf("Orichalcum with %s: ended the turn on %d Block, want %d", tc.name, got, tc.want)
		}
	}
}

// A card played for Block is what Orichalcum answers to: the turn did not end
// bare, so the relic stays quiet and only Metallicize pays.
func TestOrichalcum_StaysQuietWhenACardBlocked(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Orichalcum",
		Desc: "If you end your turn without Block, gain 6 Block.",
	})
	g.player.AddPower(core.PowerMetallicize, 4)
	g.player.Hand = nil
	g.player.Block = 5 // a Defend earlier in the turn

	captureStdout(t, func() { g.endPlayerTurn() })

	if got := g.player.Block; got != 9 {
		t.Fatalf("expected the 5 Block plus Metallicize's 4 and nothing from Orichalcum, got %d", got)
	}
}

// The hand shows the doubled number when the Pen Nib is one Attack away from
// its tenth: 9/10 on the relic line means the next swing lands for double, and
// the preview has to say so before it is thrown.
func TestPenNib_PreviewsTheDoubledHit(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Pen Nib",
		Desc: "Every 10th Attack you play deals double damage.",
	})
	g.foes = []*en.Enemy{newDummyEnemy(1000)}
	g.initCombat()
	g.player.Energy = 100

	playStrike := func() {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		captureStdout(t, func() { g.playCard(0) })
	}
	handTag := func() string {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		return g.attackDamageTag(g.player.Hand[0])
	}

	if got := handTag(); got != "  → 6 dmg" {
		t.Fatalf("expected a plain Strike to preview 6, got %q", got)
	}

	for range 9 {
		playStrike()
	}
	if got := handTag(); got != "  → 12 dmg" {
		t.Fatalf("expected the tenth Attack to preview its doubled 12, got %q", got)
	}

	// Spent: the count resets and the preview goes back to the plain hit.
	playStrike()
	if got := handTag(); got != "  → 6 dmg" {
		t.Fatalf("expected the preview to be plain again once the double is spent, got %q", got)
	}
}

// Shuriken pays out after the Attack that earned it, so the third Attack swings
// without the Strength it just won. It used to be granted first, which made the
// third Attack of every turn hit a point harder than the game's does.
func TestShuriken_StrengthLandsAfterTheThirdAttack(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Shuriken",
		Desc: "Every time you play 3 Attacks in a single turn, gain 1 Strength.",
	})
	foe := newDummyEnemy(1000)
	g.foes = []*en.Enemy{foe}
	g.initCombat()
	g.player.Energy = 100

	strike := func() uint {
		before := foe.HP
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		captureStdout(t, func() { g.playCard(0) })
		return before - foe.HP
	}

	if got := strike(); got != 6 {
		t.Fatalf("first Strike dealt %d, want 6", got)
	}
	if got := strike(); got != 6 {
		t.Fatalf("second Strike dealt %d, want 6", got)
	}
	if got := strike(); got != 6 {
		t.Fatalf("the third Strike must swing before the Strength lands, dealt %d, want 6", got)
	}
	if got := g.player.Strength; got != 1 {
		t.Fatalf("expected Shuriken's 1 Strength once the third Attack is done, got %d", got)
	}
	// The fourth is the first to carry it.
	if got := strike(); got != 7 {
		t.Fatalf("fourth Strike dealt %d, want 7 with the Strength", got)
	}
}

// The same rule, seen from the other side: the Ornamental Fan's Block arrives
// after the Attack that earned it, so a Body Slam thrown as the third Attack is
// thrown for the Block it had, not the Block the Fan is about to add.
func TestOrnamentalFan_BlockLandsAfterTheThirdAttack(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ornamental Fan",
		Desc: "Every time you play 3 Attacks in a single turn, gain 4 Block.",
	})
	foe := newDummyEnemy(1000)
	g.foes = []*en.Enemy{foe}
	g.initCombat()
	g.player.Energy = 100
	g.player.GainRawBlock(5)

	for range 2 {
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		captureStdout(t, func() { g.playCard(0) })
	}

	before := foe.HP
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Body Slam")}
	captureStdout(t, func() { g.playCard(0) })

	if got := before - foe.HP; got != 5 {
		t.Fatalf("expected Body Slam to be thrown for the 5 Block it had, dealt %d", got)
	}
	if got := g.player.Block; got != 9 {
		t.Fatalf("expected the Fan's 4 Block to land after the card, Block %d", got)
	}
}

// The tongs name the card they took, not the one they made: you had a Bash and
// now you have a Bash+, so "upgrades Bash+ for combat" names the wrong card.
func TestWarpedTongs_NamesTheCardItUpgraded(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Warped Tongs",
		Desc: "At the start of your turn, Upgrade a random card in your hand for the rest of combat.",
	})
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.queuedKeys = []byte{keyEndTurn}

	out := captureStdout(t, func() { g.HandleUserTurn() })

	if !strings.Contains(out, "Warped Tongs upgrades Bash for combat.") {
		t.Fatalf("expected the tongs to name the card they took, got:\n%s", out)
	}
	if strings.Contains(out, "upgrades Bash+ for combat") {
		t.Fatalf("expected no upgrade marker on the card named, got:\n%s", out)
	}
	// It did upgrade it, all the same — the hand is in the discard by now.
	if len(g.player.DiscardPile) != 1 || !g.player.DiscardPile[0].IsUpgraded() {
		t.Fatalf("expected the card to be upgraded for combat, discard: %v", g.player.DiscardPile)
	}
}

// Mummified Hand never spends its discount on a card that cannot use it: one
// that is already free, and one that can never be played at all. It used to
// pick out of the whole hand, so a Power played with a Void in hand announced
// that the Void was free this turn.
func TestMummifiedHand_SkipsCardsWithNoPriceToTake(t *testing.T) {
	g, catalog := newTestGame(t)
	alreadyFree := mustIroncladCard(t, catalog, "Defend")
	alreadyFree.SetTempCost(0)
	g.player.Hand = []*core.Card{
		mustStatusCard(t, catalog, "Void"),        // unplayable
		mustCurseCard(t, catalog, "Regret"),       // unplayable
		mustIroncladCard(t, catalog, "Whirlwind"), // X: a sentinel, not a price
		alreadyFree,
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Bash"),
	}

	// The two that cost something, one per Power played, and then nothing.
	freed := map[string]bool{}
	for range 2 {
		card := g.MakeRandomCardInHandFree()
		if card == nil {
			t.Fatalf("expected a card with a price on it, got none (freed %v)", freed)
		}
		if card.Name != "Strike" && card.Name != "Bash" {
			t.Fatalf("expected the discount to go to a card that can use it, got %s", card.Name)
		}
		if freed[card.Name] {
			t.Fatalf("expected the discount not to land twice on %s", card.Name)
		}
		freed[card.Name] = true
	}
	if card := g.MakeRandomCardInHandFree(); card != nil {
		t.Fatalf("expected nothing left worth discounting, got %s", card.Name)
	}
}

// Corruption is the case the wiki calls out: it frees every Skill before the
// relic looks, so the relic looks past them.
func TestMummifiedHand_SkipsSkillsFreedByCorruption(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Corruption = true
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Shrug It Off"),
		mustIroncladCard(t, catalog, "Strike"),
	}

	card := g.MakeRandomCardInHandFree()

	if card == nil || card.Name != "Strike" {
		t.Fatalf("expected the one card Corruption does not free, got %v", card)
	}
}

// The wiki's headline case: the discount holds even when the Power that earned
// it is Corruption, because Corruption has already freed the Skills by the time
// the relic looks. The relic answers a resolved card, not one still in flight.
func TestMummifiedHand_CorruptionFreesTheSkillsBeforeTheHandLooks(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{newDummyEnemy(50)}
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Mummified Hand",
		Desc: "Whenever you play a Power card, a random card in your hand costs 0 that turn.",
	})
	g.player.Energy = 10
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Corruption"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Shrug It Off"),
		mustIroncladCard(t, catalog, "Strike"),
	}

	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "Mummified Hand makes Strike free this turn.") {
		t.Fatalf("expected the one card Corruption left a price on, got:\n%s", out)
	}
}
