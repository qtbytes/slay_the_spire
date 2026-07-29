package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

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

func TestDrawCards_TheAbacusGrantsBlockOnShuffleCardIntoDraw(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "The Abacus",
		Desc: "Whenever you shuffle your draw pile, gain 6 Block.",
	})

	card := mustIroncladCard(t, catalog, "Strike")
	g.player.Block = 0
	g.player.DrawPile = nil

	g.ShuffleCardIntoDraw(card)

	if got := g.player.Block; got != 6 {
		t.Fatalf("expected The Abacus to grant 6 Block when shuffling a card into draw pile, got %d", got)
	}
	if got := len(g.player.DrawPile); got != 1 {
		t.Fatalf("expected shuffled card to be added to draw pile, got %d cards", got)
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
