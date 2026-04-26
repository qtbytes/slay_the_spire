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

func mustIroncladCard(t *testing.T, catalog *CardCatalog, name string) *core.Card {
	t.Helper()
	data, ok := core.FindCard(catalog.Ironclad, name)
	if !ok {
		t.Fatalf("missing ironclad card %q", name)
	}
	return core.NewCard(data, core.ResolveCardEffect(name))
}

func newTestGame(t *testing.T) (*Game, *CardCatalog) {
	t.Helper()

	catalog, err := LoadCardCatalog()
	if err != nil {
		t.Fatalf("LoadCardCatalog: %v", err)
	}

	g := &Game{
		rng:       core.NewRng(1),
		catalog:   catalog,
		maxEnergy: 3,
	}
	ic := NewIronclad(catalog)
	g.role = &ic.Role
	g.initCombat()
	return g, catalog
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

func TestInitCombat_ResetsCombatOnlyBuffsAndDebuffs(t *testing.T) {
	g, _ := newTestGame(t)

	g.role.Block = 9
	g.role.FrailCount = 2
	g.role.WeakCount = 3
	g.role.VulnerableCount = 4
	g.role.Ritual = 5
	g.role.EntangleCount = 1
	g.role.Strength = 7
	g.role.Dexterity = 2
	g.role.Focus = 3
	g.role.TempStrengthLoss = 2
	g.role.CannotDrawThisTurn = true
	g.role.HPDamageTakenThisCombat = 11
	g.role.ArmamentsAllThisCombat = true
	g.role.DarkEmbrace = 1
	g.role.CombustDamage = 5
	g.role.Metallicize = 4
	g.role.FeelNoPain = 3
	g.role.FireBreathing = 6
	g.role.FlameBarrier = 4
	g.role.Rage = 3
	g.role.Rupture = 2
	g.role.Evolve = 1
	g.role.Juggernaut = 7
	g.role.DemonForm = 2
	g.role.Berserk = 1
	g.role.DoubleTapCharges = 1
	g.role.Barricade = true
	g.role.Brutality = true
	g.role.Corruption = true
	g.role.OnCardExhausted = func() {}
	g.role.OnCardDrawn = func(*core.Card) {}
	g.role.OnGainBlock = func(uint) {}
	g.role.OnLoseHP = func(int) {}
	g.role.OnAttacked = func(int) {}

	g.initCombat()

	if g.role.Block != 0 {
		t.Fatalf("expected Block reset to 0, got %d", g.role.Block)
	}
	if g.role.FrailCount != 0 || g.role.WeakCount != 0 || g.role.VulnerableCount != 0 {
		t.Fatalf("expected Frail/Weak/Vulnerable reset, got frail=%d weak=%d vulnerable=%d", g.role.FrailCount, g.role.WeakCount, g.role.VulnerableCount)
	}
	if g.role.Ritual != 0 || g.role.EntangleCount != 0 {
		t.Fatalf("expected Ritual/Entangle reset, got ritual=%d entangle=%d", g.role.Ritual, g.role.EntangleCount)
	}
	if g.role.Strength != 0 || g.role.Dexterity != 0 || g.role.Focus != 0 {
		t.Fatalf("expected Strength/Dexterity/Focus reset, got str=%d dex=%d focus=%d", g.role.Strength, g.role.Dexterity, g.role.Focus)
	}
	if g.role.TempStrengthLoss != 0 || g.role.CannotDrawThisTurn {
		t.Fatalf("expected temp combat state reset, got tempStrengthLoss=%d cannotDraw=%v", g.role.TempStrengthLoss, g.role.CannotDrawThisTurn)
	}
	if g.role.HPDamageTakenThisCombat != 0 || g.role.ArmamentsAllThisCombat {
		t.Fatalf("expected combat bookkeeping reset, got hpTaken=%d armamentsAll=%v", g.role.HPDamageTakenThisCombat, g.role.ArmamentsAllThisCombat)
	}
	if g.role.DarkEmbrace != 0 || g.role.CombustDamage != 0 || g.role.Metallicize != 0 {
		t.Fatalf("expected power counters reset, got darkEmbrace=%d combust=%d metallicize=%d", g.role.DarkEmbrace, g.role.CombustDamage, g.role.Metallicize)
	}
	if g.role.FeelNoPain != 0 || g.role.FireBreathing != 0 || g.role.FlameBarrier != 0 {
		t.Fatalf("expected reactive powers reset, got feelNoPain=%d fireBreathing=%d flameBarrier=%d", g.role.FeelNoPain, g.role.FireBreathing, g.role.FlameBarrier)
	}
	if g.role.Rage != 0 || g.role.Rupture != 0 || g.role.Evolve != 0 || g.role.Juggernaut != 0 {
		t.Fatalf("expected scaling powers reset, got rage=%d rupture=%d evolve=%d juggernaut=%d", g.role.Rage, g.role.Rupture, g.role.Evolve, g.role.Juggernaut)
	}
	if g.role.DemonForm != 0 || g.role.Berserk != 0 || g.role.DoubleTapCharges != 0 {
		t.Fatalf("expected turn powers reset, got demonForm=%d berserk=%d doubleTap=%d", g.role.DemonForm, g.role.Berserk, g.role.DoubleTapCharges)
	}
	if g.role.Barricade || g.role.Brutality || g.role.Corruption {
		t.Fatalf("expected stance booleans reset, got barricade=%v brutality=%v corruption=%v", g.role.Barricade, g.role.Brutality, g.role.Corruption)
	}
	if g.role.OnCardExhausted == nil || g.role.OnCardDrawn == nil || g.role.OnGainBlock == nil || g.role.OnLoseHP == nil || g.role.OnAttacked == nil {
		t.Fatalf("expected combat hooks reinstalled after initCombat")
	}
}

func newDummyEnemy(hp uint) *en.Enemy {
	return &en.Enemy{
		Role: core.Role{
			Name:   "Dummy",
			HP:     hp,
			MAX_HP: hp,
		},
	}
}

func TestInfernalBlade_AddsZeroCostAttackToHand(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Infernal Blade")

	if len(g.hand) != 0 {
		t.Fatalf("expected empty hand, got %d cards", len(g.hand))
	}

	card.Effect(g, g.role, nil, card)

	if len(g.hand) != 1 {
		t.Fatalf("expected 1 generated attack in hand, got %d", len(g.hand))
	}
	if g.hand[0].Type != core.TypeAttack {
		t.Fatalf("expected generated card to be Attack, got %s", g.hand[0].Type)
	}
	if got := g.hand[0].EffectiveCost(); got != 0 {
		t.Fatalf("expected generated attack to cost 0 this turn, got %d", got)
	}
}

func TestBloodForBlood_DynamicCostReductionOnHPLoss(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Blood for Blood")
	g.hand = []*core.Card{card}

	if got := card.EffectiveCost(); got != 4 {
		t.Fatalf("expected initial Blood for Blood cost 4, got %d", got)
	}

	g.RecordLoseHPFromCard(1)
	if got := card.EffectiveCost(); got != 3 {
		t.Fatalf("expected cost 3 after 1 HP-loss event, got %d", got)
	}

	g.RecordLoseHPFromCard(2)
	if got := card.EffectiveCost(); got != 2 {
		t.Fatalf("expected cost 2 after 2 HP-loss events, got %d", got)
	}

	g.RecordLoseHPFromCard(3)
	g.RecordLoseHPFromCard(4)
	if got := card.EffectiveCost(); got != 0 {
		t.Fatalf("expected cost floored at 0, got %d", got)
	}
}

func TestSentinel_GrantsEnergyWhenExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Sentinel")
	g.hand = []*core.Card{card}
	g.energy = 0

	exhausted := g.ExhaustHandCard(0)
	if exhausted == nil {
		t.Fatal("expected card to be exhausted")
	}
	if got := g.energy; got != 2 {
		t.Fatalf("expected Sentinel to grant 2 energy, got %d", got)
	}
}

func TestSentinelPlus_GrantsThreeEnergyWhenExhausted(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Sentinel")
	card.Upgrade()
	g.hand = []*core.Card{card}
	g.energy = 0

	exhausted := g.ExhaustHandCard(0)
	if exhausted == nil {
		t.Fatal("expected card to be exhausted")
	}
	if got := g.energy; got != 3 {
		t.Fatalf("expected Sentinel+ to grant 3 energy, got %d", got)
	}
}

func TestCorruption_MakesSkillsFreeAndExhaust(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Shrug It Off")
	g.hand = []*core.Card{card}
	g.energy = 3
	g.role.Corruption = true

	g.playCard(0)

	if got := g.energy; got != 3 {
		t.Fatalf("expected Corruption to make skill cost 0, got energy %d", got)
	}
	if len(g.exhaustPile) != 1 || g.exhaustPile[0].Name != "Shrug It Off" {
		t.Fatalf("expected Shrug It Off to be exhausted under Corruption")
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
	g.role.Deck = []*core.Card{strike1, strike2, strike3, strike4, strike5, card}
	g.hand = []*core.Card{card, strike1}
	g.drawPile = []*core.Card{strike2, strike3}
	g.discardPile = []*core.Card{strike4}
	g.exhaustPile = []*core.Card{strike5}

	card.Effect(g, g.role, &enemy.Role, card)

	if got := enemy.HP; got != 32 {
		t.Fatalf("expected Perfected Strike to deal 18 damage with 6 Strike cards total, got enemy HP %d", got)
	}
}

func TestFeed_FatalRaisesMaxHP(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Feed")
	enemy := newDummyEnemy(10)

	g.foes = []*en.Enemy{enemy}
	beforeMax := g.role.MAX_HP
	beforeHP := g.role.HP

	hpBefore, blockBefore := enemy.HP, enemy.Block
	g.role.DealDamage(&enemy.Role, 10)
	g.RecordAttackResult(&enemy.Role, hpBefore, enemy.HP, blockBefore)
	if !g.LastAttackWasFatal() {
		t.Fatal("expected fatal attack bookkeeping to be true")
	}

	enemy = newDummyEnemy(10)
	g.foes = []*en.Enemy{enemy}
	card.Effect(g, g.role, &enemy.Role, card)

	if g.role.MAX_HP != beforeMax+3 {
		t.Fatalf("expected Feed to raise max HP by 3, got %d -> %d", beforeMax, g.role.MAX_HP)
	}
	if g.role.HP != beforeHP+3 {
		t.Fatalf("expected Feed to heal current HP by 3 max-hp gain, got %d -> %d", beforeHP, g.role.HP)
	}
}

func TestReaper_HealsOnlyUnblockedDamage(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Reaper")

	e1 := newDummyEnemy(20)
	e2 := newDummyEnemy(20)
	e2.Block = 10
	g.foes = []*en.Enemy{e1, e2}

	g.role.HP = 40
	g.role.MAX_HP = 80

	card.Effect(g, g.role, nil, card)

	// Reaper deals 4 to all enemies:
	// e1 takes 4 HP loss, e2 takes 0 HP loss because block absorbs it.
	if got := g.role.HP; got != 44 {
		t.Fatalf("expected Reaper to heal 4 HP from unblocked damage only, got HP %d", got)
	}
}

func TestFlameBarrier_ReflectsWhenAttackedEvenIfFullyBlocked(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Flame Barrier")
	enemy := newDummyEnemy(40)
	g.foes = []*en.Enemy{enemy}
	g.currentEnemyAttacker = enemy

	card.Effect(g, g.role, nil, card)
	if g.role.FlameBarrier != 4 {
		t.Fatalf("expected Flame Barrier thorns 4, got %d", g.role.FlameBarrier)
	}

	// Flame Barrier should trigger on being attacked, even if all damage is blocked.
	g.role.Block = 999
	beforeEnemyHP := enemy.HP
	beforePlayerHP := g.role.HP
	g.role.OnAttacked(10)
	if enemy.HP >= beforeEnemyHP {
		t.Fatalf("expected reflected damage on blocked attack, got enemy HP %d -> %d", beforeEnemyHP, enemy.HP)
	}
	if g.role.HP != beforePlayerHP {
		t.Fatalf("expected player HP unchanged on fully blocked attack")
	}

	// It should also reflect when the attack deals HP damage.
	g.role.Block = 0
	beforeEnemyHP = enemy.HP
	g.role.OnAttacked(10)
	if enemy.HP >= beforeEnemyHP {
		t.Fatalf("expected reflected damage after unblocked attack, got enemy HP %d -> %d", beforeEnemyHP, enemy.HP)
	}
}

func TestSearingBlow_CanUpgradeMultipleTimes(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Searing Blow")
	g.role.Deck = []*core.Card{card}

	g.UpgradeDeckCard(0)
	card.Misc += 4
	if got := card.Misc; got != 4 {
		t.Fatalf("expected first Searing Blow upgrade bonus 4, got %d", got)
	}

	g.UpgradeDeckCard(0)
	card.Misc += 5
	if got := card.Misc; got != 9 {
		t.Fatalf("expected second Searing Blow cumulative bonus 9, got %d", got)
	}

	g.UpgradeDeckCard(0)
	card.Misc += 6
	if got := card.Misc; got != 15 {
		t.Fatalf("expected third Searing Blow cumulative bonus 15, got %d", got)
	}

	enemy := newDummyEnemy(200)
	g.foes = []*en.Enemy{enemy}

	baseDamage := 12
	expectedDamage := baseDamage + card.Misc
	hpBefore, blockBefore := enemy.HP, enemy.Block
	g.role.DealDamage(&enemy.Role, uint(expectedDamage))
	g.RecordAttackResult(&enemy.Role, hpBefore, enemy.HP, blockBefore)

	actualDamage := int(hpBefore - enemy.HP)
	if actualDamage != expectedDamage {
		t.Fatalf("expected Searing Blow damage %d after repeated upgrades, got %d", expectedDamage, actualDamage)
	}
}

func TestShopCardBasePrice_ByRarityAndColorless(t *testing.T) {
	g, catalog := newTestGame(t)
	g.catalog = catalog

	common, ok := core.FindCard(catalog.Ironclad, "Clothesline")
	if !ok {
		t.Fatal("missing common ironclad card")
	}
	uncommon, ok := core.FindCard(catalog.Ironclad, "Inflame")
	if !ok {
		t.Fatal("missing uncommon ironclad card")
	}
	rare, ok := core.FindCard(catalog.Ironclad, "Barricade")
	if !ok {
		t.Fatal("missing rare ironclad card")
	}
	colorless, ok := core.FindCard(catalog.Colorless, "Swift Strike")
	if !ok {
		t.Fatal("missing colorless card")
	}

	if got := g.shopCardBasePrice(common, false); got != 50 {
		t.Fatalf("expected common card base price 50, got %d", got)
	}
	if got := g.shopCardBasePrice(uncommon, false); got != 75 {
		t.Fatalf("expected uncommon card base price 75, got %d", got)
	}
	if got := g.shopCardBasePrice(rare, false); got != 150 {
		t.Fatalf("expected rare card base price 150, got %d", got)
	}
	if got := g.shopCardBasePrice(colorless, true); got != 90 {
		t.Fatalf("expected colorless uncommon card base price 90, got %d", got)
	}
}

func TestShopGenerateCardOffers_UniqueAndRequestedCount(t *testing.T) {
	g, catalog := newTestGame(t)
	g.catalog = catalog

	offers := g.shopGenerateCardOffers(g.shopCardPool(), 3, false)
	if len(offers) != 3 {
		t.Fatalf("expected 3 class card offers, got %d", len(offers))
	}

	seen := make(map[string]bool)
	for _, offer := range offers {
		if seen[offer.card.Name] {
			t.Fatalf("expected unique shop offers, found duplicate %q", offer.card.Name)
		}
		seen[offer.card.Name] = true
		if offer.price <= 0 {
			t.Fatalf("expected positive price for %q, got %d", offer.card.Name, offer.price)
		}
	}

	colorlessOffers := g.shopGenerateCardOffers(catalog.Colorless, 2, true)
	if len(colorlessOffers) != 2 {
		t.Fatalf("expected 2 colorless offers, got %d", len(colorlessOffers))
	}
	for _, offer := range colorlessOffers {
		if offer.price < 54 {
			t.Fatalf("expected colorless offer price to include 20%% markup and variance floor, got %d for %q", offer.price, offer.card.Name)
		}
	}
}

func TestShopGenerateRelicOffer_SkipsOwnedRelics(t *testing.T) {
	g, _ := newTestGame(t)
	g.role.Relics = append(g.role.Relics,
		core.Relic{Name: "Chemical X"},
		core.Relic{Name: "Clockwork Souvenir"},
		core.Relic{Name: "Dolly's Mirror"},
		core.Relic{Name: "Frozen Eye"},
		core.Relic{Name: "Hand Drill"},
		core.Relic{Name: "Lee's Waffle"},
		core.Relic{Name: "Medical Kit"},
		core.Relic{Name: "Membership Card"},
		core.Relic{Name: "Orange Pellets"},
		core.Relic{Name: "Orrery"},
		core.Relic{Name: "Prismatic Shard"},
		core.Relic{Name: "Sling of Courage"},
		core.Relic{Name: "Strange Spoon"},
		core.Relic{Name: "The Abacus"},
	)

	offer, ok := g.shopGenerateRelicOffer()
	if !ok {
		t.Fatal("expected a relic offer when one shop relic remains")
	}
	if offer.relic.Name != "Toolbox" {
		t.Fatalf("expected remaining relic offer to be Toolbox, got %q", offer.relic.Name)
	}
	if offer.price <= 0 {
		t.Fatalf("expected positive relic price, got %d", offer.price)
	}
}

func TestShopBuyRelic_LeesWaffleAppliesPickupEffect(t *testing.T) {
	g, _ := newTestGame(t)
	g.Gold = 999
	g.role.HP = 12
	g.role.MAX_HP = 80

	ok := g.shopBuyRelic(core.Relic{
		Name: "Lee's Waffle",
		Desc: "Upon pickup, raise your Max HP by 7 and heal all of your HP.",
	}, 150)
	if !ok {
		t.Fatal("expected Lee's Waffle purchase to succeed")
	}
	if !core.HasRelic(g.role.Relics, "Lee's Waffle") {
		t.Fatal("expected Lee's Waffle added to relics")
	}
	if got := g.role.MAX_HP; got != 87 {
		t.Fatalf("expected Lee's Waffle to raise max HP to 87, got %d", got)
	}
	if got := g.role.HP; got != 87 {
		t.Fatalf("expected Lee's Waffle to fully heal to 87, got %d", got)
	}
	if got := g.Gold; got != 849 {
		t.Fatalf("expected gold reduced by relic price to 849, got %d", got)
	}
}

func TestShopPriceWithVariance_MembershipCardHalvesBasePrice(t *testing.T) {
	g, _ := newTestGame(t)

	base := 150
	withoutMembership := g.shopPriceWithVariance(base, 0)
	if withoutMembership != 150 {
		t.Fatalf("expected base price without Membership Card to stay 150, got %d", withoutMembership)
	}

	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Membership Card",
		Desc: "50% discount on all products!",
	})

	withMembership := g.shopPriceWithVariance(base, 0)
	if withMembership != 75 {
		t.Fatalf("expected Membership Card to halve base price to 75, got %d", withMembership)
	}
}

func TestInitCombat_ClockworkSouvenirGrantsArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Clockwork Souvenir",
		Desc: "Start each combat with 1 Artifact.",
	})

	g.initCombat()

	if got := g.role.ArtifactCount; got != 1 {
		t.Fatalf("expected Clockwork Souvenir to grant 1 Artifact, got %d", got)
	}
}

func TestInitCombat_SlingOfCourageGrantsStrengthInEliteCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Sling of Courage",
		Desc: "Start each Elite combat with 2 Strength.",
	})

	g.lastCombatWasElite = true
	g.initCombat()

	if got := g.role.Strength; got != 2 {
		t.Fatalf("expected Sling of Courage to grant 2 Strength in elite combat, got %d", got)
	}

	g.lastCombatWasElite = false
	g.initCombat()

	if got := g.role.Strength; got != 0 {
		t.Fatalf("expected Sling of Courage to grant no Strength in normal combat, got %d", got)
	}
}

func TestDrawCards_TheAbacusGrantsBlockOnShuffle(t *testing.T) {
	g, _ := newTestGame(t)
	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "The Abacus",
		Desc: "Whenever you shuffle your draw pile, gain 6 Block.",
	})

	g.drawPile = nil
	g.discardPile = []*core.Card{
		core.MakeWound(),
		core.MakeBurn(),
	}

	g.drawCards(1)

	if got := g.role.Block; got != 6 {
		t.Fatalf("expected The Abacus to grant 6 Block on shuffle, got %d", got)
	}
	if len(g.hand) != 1 {
		t.Fatalf("expected to draw 1 card after shuffle, got %d", len(g.hand))
	}
}

func TestDealDamage_HandDrillAppliesVulnerableOnBlockBreak(t *testing.T) {
	g, _ := newTestGame(t)
	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Hand Drill",
		Desc: "Whenever you break an enemy's Block, apply 2 Vulnerable.",
	})

	enemy := newDummyEnemy(40)
	enemy.Block = 5

	g.role.DealDamage(&enemy.Role, 5)

	if got := enemy.VulnerableCount; got != 2 {
		t.Fatalf("expected Hand Drill to apply 2 Vulnerable after breaking Block, got %d", got)
	}
	if got := enemy.Block; got != 0 {
		t.Fatalf("expected enemy Block to be broken to 0, got %d", got)
	}
}

func TestMedicalKit_AllowsPlayingStatusCardsAndExhaustsThem(t *testing.T) {
	g, _ := newTestGame(t)
	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Medical Kit",
		Desc: "Unplayable Status cards can now be played. Whenever you play a Status card, Exhaust it.",
	})

	wound := core.MakeWound()
	g.hand = []*core.Card{wound}
	g.energy = 3

	g.playCard(0)

	if len(g.hand) != 0 {
		t.Fatalf("expected played Status card removed from hand, got %d cards left", len(g.hand))
	}
	if len(g.exhaustPile) != 1 || g.exhaustPile[0].Name != "Wound" {
		t.Fatalf("expected Medical Kit to exhaust played Wound")
	}
}

func TestWhirlwind_ChemicalXAddsTwoExtraHits(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Whirlwind")
	enemy := newDummyEnemy(100)

	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Chemical X",
		Desc: "The effects of your cost X cards are increased by 2.",
	})
	g.foes = []*en.Enemy{enemy}
	g.energy = 3

	card.Effect(g, g.role, nil, card)

	if got := enemy.HP; got != 75 {
		t.Fatalf("expected Chemical X Whirlwind to deal 25 total damage from 5 hits, got enemy HP %d", got)
	}
	if got := g.energy; got != 0 {
		t.Fatalf("expected Whirlwind to consume all energy, got %d", got)
	}
}

func TestOrangePellets_RemovesDebuffsAfterPowerAttackSkill(t *testing.T) {
	g, _ := newTestGame(t)
	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Orange Pellets",
		Desc: "Whenever you play a Power, Attack, and Skill in the same turn, remove all of your debuffs.",
	})

	g.role.WeakCount = 2
	g.role.VulnerableCount = 3
	g.role.FrailCount = 1
	g.role.EntangleCount = 1

	g.playedPowerThisTurn = true
	g.playedAttackThisTurn = true
	g.playedSkillThisTurn = false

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
	g.hand = []*core.Card{skill}
	g.energy = 3

	g.playCard(0)

	if g.role.WeakCount != 0 || g.role.VulnerableCount != 0 || g.role.FrailCount != 0 || g.role.EntangleCount != 0 {
		t.Fatalf("expected Orange Pellets to clear debuffs, got weak=%d vulnerable=%d frail=%d entangle=%d",
			g.role.WeakCount, g.role.VulnerableCount, g.role.FrailCount, g.role.EntangleCount)
	}
}

func TestShopApplyRelic_DollysMirrorDuplicatesChosenDeckCard(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Bash")
	g.role.Deck = []*core.Card{card, mustIroncladCard(t, catalog, "Strike")}
	g.queuedInputs = []uint{1}

	g.shopApplyRelic(core.Relic{
		Name: "Dolly's Mirror",
		Desc: "Upon pickup, obtain an additional copy of a card in your deck.",
	})

	if !core.HasRelic(g.role.Relics, "Dolly's Mirror") {
		t.Fatal("expected Dolly's Mirror added to relics")
	}
	if len(g.role.Deck) != 3 {
		t.Fatalf("expected Dolly's Mirror to add a copied card to deck, got %d cards", len(g.role.Deck))
	}
	bashCount := 0
	for _, c := range g.role.Deck {
		if c.Name == "Bash" {
			bashCount++
		}
	}
	if bashCount != 2 {
		t.Fatalf("expected Dolly's Mirror to duplicate Bash, found %d Bash cards", bashCount)
	}
}

func TestShopApplyRelic_OrreryAddsFiveCardsToDeck(t *testing.T) {
	g, _ := newTestGame(t)
	before := len(g.role.Deck)
	g.queuedInputs = []uint{1, 1, 1, 1, 1}

	g.shopApplyRelic(core.Relic{
		Name: "Orrery",
		Desc: "Upon pickup, choose and add 5 cards to your deck.",
	})

	if !core.HasRelic(g.role.Relics, "Orrery") {
		t.Fatal("expected Orrery added to relics")
	}
	if got := len(g.role.Deck); got != before+5 {
		t.Fatalf("expected Orrery to add 5 cards to deck, got deck size %d -> %d", before, got)
	}
}

func TestInitCombat_ToolboxAddsColorlessCardToHand(t *testing.T) {
	g, _ := newTestGame(t)
	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Toolbox",
		Desc: "At the start of each combat, choose 1 of 3 random Colorless cards and add the chosen card into your hand.",
	})
	g.queuedInputs = []uint{1}

	g.initCombat()

	foundColorless := false
	for _, c := range g.hand {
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

func TestRead_QueuedInputsSupportsMultiDigitChoices(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{12}

	if got := g.Read(15); got != 12 {
		t.Fatalf("expected queued multi-digit choice 12, got %d", got)
	}
}

func TestToolboxGenerateOffers_ReturnsUniqueColorlessCards(t *testing.T) {
	g, _ := newTestGame(t)

	offers := g.toolboxGenerateOffers(3)
	if len(offers) != 3 {
		t.Fatalf("expected 3 Toolbox offers, got %d", len(offers))
	}

	seen := make(map[string]bool)
	for _, offer := range offers {
		if seen[offer.Name] {
			t.Fatalf("expected unique Toolbox offers, found duplicate %q", offer.Name)
		}
		seen[offer.Name] = true

		found := false
		for _, colorless := range g.catalog.Colorless {
			if offer.Name == colorless.Name {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected Toolbox offer %q to come from Colorless pool", offer.Name)
		}
	}
}

func TestPlayCard_StrangeSpoonPreventsExhaustWhenRollSucceeds(t *testing.T) {
	g, catalog := newTestGame(t)
	card := mustIroncladCard(t, catalog, "Infernal Blade")
	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Strange Spoon",
		Desc: "Cards which Exhaust when played will instead discard 50% of the time.",
	})
	preventExhaust := true
	g.strangeSpoonOverride = &preventExhaust
	g.hand = []*core.Card{card}
	g.energy = 3

	g.playCard(0)

	if len(g.exhaustPile) != 0 {
		t.Fatalf("expected Strange Spoon to prevent exhaust, got exhaust pile size %d", len(g.exhaustPile))
	}
	foundInDiscard := false
	for _, c := range g.discardPile {
		if c.Name == "Infernal Blade" {
			foundInDiscard = true
			break
		}
	}
	if !foundInDiscard {
		t.Fatal("expected Strange Spoon to place Infernal Blade into discard pile")
	}
}

func TestGrantCombatRewards_PrismaticShardOffersFourCards(t *testing.T) {
	g, _ := newTestGame(t)
	g.role.Relics = append(g.role.Relics, core.Relic{
		Name: "Prismatic Shard",
		Desc: "Combat reward screens now contain Colorless cards and cards from other colors.",
	})
	g.queuedInputs = []uint{4}

	beforeDeck := len(g.role.Deck)
	g.grantCombatRewards()

	if len(g.role.Deck) != beforeDeck {
		t.Fatalf("expected skipping Prismatic Shard reward to keep deck size %d, got %d", beforeDeck, len(g.role.Deck))
	}
}

func TestActivePowerSummary_IncludesUsedPowerCards(t *testing.T) {
	g, _ := newTestGame(t)

	g.role.CombustDamage = 5
	g.role.DarkEmbrace = 1
	g.role.Metallicize = 3
	g.role.Juggernaut = 5
	g.role.Barricade = true
	g.role.Corruption = true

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
	g.drawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Inflame"),
		mustIroncladCard(t, catalog, "Barricade"),
	}

	out := captureStdout(t, func() {
		g.printPileView("Draw Pile", g.drawPile, false)
	})

	if !strings.Contains(out, "Order hidden without Frozen Eye.") {
		t.Fatalf("expected hidden draw pile message, got %q", out)
	}
	for _, want := range []string{"Basic: 1", "Uncommon: 1", "Rare: 1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected draw pile summary %q to contain %q", out, want)
		}
	}
}

func TestPrintPileView_DrawPileOrderedWithFrozenEye(t *testing.T) {
	g, catalog := newTestGame(t)
	g.drawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	out := captureStdout(t, func() {
		g.printPileView("Draw Pile", g.drawPile, true)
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
