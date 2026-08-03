package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The rooms between the fights: the rest site, the treasure chest, and the map's
// boss row.

// The rest site: resting, smithing, and the upgrade menu the smith opens.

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
		g.chooseDeckCard("  Choose a card to upgrade:", "", upgradeableDeckCards)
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
		g.chooseDeckCard("  Choose a card to upgrade:", "", upgradeableDeckCards)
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
		g.chooseDeckCard("  Choose a card to remove:", "", removableDeckCards)
	})

	if strings.Contains(out, "→") {
		t.Fatalf("remove menu must not show an upgrade preview, got:\n%s", out)
	}
}

// A headless game answers the quit key rather than a row, which the prompt used
// to index the list with — a panic in any test that reached a deck menu without
// scripting one. It takes the first card listed instead, as the other headless
// prompts do.
func TestChooseDeckCard_HeadlessReadTakesTheFirstCard(t *testing.T) {
	g, catalog := newTestGame(t)
	first := mustIroncladCard(t, catalog, "Strike")
	g.player.Deck = []*core.Card{first, mustIroncladCard(t, catalog, "Bash")}

	var idx int
	captureStdout(t, func() {
		idx = g.chooseDeckCard("  Choose a card to remove:", "", removableDeckCards)
	})

	if idx != 0 {
		t.Fatalf("expected the first card, got index %d", idx)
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

func TestRunRestSite_RegalPillowAddsExtraRestHealing(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Regal Pillow",
		Desc: "Whenever you Rest, heal an additional 15 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 30
	g.queuedInputs = []uint{1}

	g.runRestSite()

	if got := g.player.HP; got != 69 {
		t.Fatalf("expected Regal Pillow to increase rest healing to 69 HP, got %d", got)
	}
}

func TestRunRestSite_DreamCatcherOffersCardRewardAfterRest(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Dream Catcher",
		Desc: "Whenever you Rest, you may add a card into your deck.",
	})
	beforeDeck := len(g.player.Deck)
	g.queuedInputs = []uint{1, 4}

	g.runRestSite()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping Dream Catcher reward to keep deck size %d, got %d", beforeDeck, got)
	}
}

func TestRunRestSite_DreamCatcherWithQuestionCardOffersFourCards(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{
			Name: "Dream Catcher",
			Desc: "Whenever you Rest, you may add a card into your deck.",
		},
		core.Relic{
			Name: "Question Card",
			Desc: "Future card rewards have 1 additional card to choose from.",
		},
	)
	beforeDeck := len(g.player.Deck)
	g.queuedInputs = []uint{1, 5}

	g.runRestSite()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping Dream Catcher + Question Card reward to keep deck size %d, got %d", beforeDeck, got)
	}
}

func TestEnterRoom_AncientTeaSetReadiesExtraCombatEnergyAtRestSite(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Ancient Tea Set",
		Desc: "Whenever you enter a Rest Site, start the next combat with [E] [E].",
	})
	g.queuedInputs = []uint{3}

	g.enterRoom(&actmap.MapNode{Type: actmap.RoomRest})

	if got := g.player.CombatStartEnergy; got != 2 {
		t.Fatalf("expected Ancient Tea Set to ready 2 extra combat energy after entering a rest site, got %d", got)
	}
}

func TestEnterRoom_EternalFeatherHealsBasedOnDeckSizeAtRestSite(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Eternal Feather",
		Desc: "For every 5 cards in your deck, heal 3 HP whenever you enter a Rest Site.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 50
	g.player.Deck = nil
	for range 10 {
		g.addCardToDeck(mustIroncladCard(t, catalog, "Strike"), "")
	}
	g.queuedInputs = []uint{3}

	g.enterRoom(&actmap.MapNode{Type: actmap.RoomRest})

	if got := g.player.HP; got != 56 {
		t.Fatalf("expected Eternal Feather to heal to 56 HP on rest-site entry, got %d", got)
	}
}

func TestChestSpecForRoll_SizeThresholds(t *testing.T) {
	cases := []struct {
		roll int
		name string
	}{
		{0, "small"}, {49, "small"},
		{50, "medium"}, {82, "medium"},
		{83, "large"}, {99, "large"},
	}
	for _, c := range cases {
		if got := chestSpecForRoll(c.roll).name; got != c.name {
			t.Errorf("chestSpecForRoll(%d).name = %q, want %q", c.roll, got, c.name)
		}
	}
}

func TestChestSpec_GoldRangesNonEmpty(t *testing.T) {
	// Every size must offer a valid, non-degenerate gold range so the amount roll
	// (goldMin + Intn(goldMax-goldMin+1)) is well-formed.
	for _, roll := range []int{0, 50, 83} {
		s := chestSpecForRoll(roll)
		if s.goldMax < s.goldMin {
			t.Fatalf("%s chest: goldMax %d < goldMin %d", s.name, s.goldMax, s.goldMin)
		}
		if s.goldChance <= 0 || s.goldChance > 100 {
			t.Fatalf("%s chest: goldChance %d out of range", s.name, s.goldChance)
		}
	}
}

func TestRunTreasure_LeaveTakesNothing(t *testing.T) {
	g, _ := newTestGame(t)
	beforeRelics := len(g.player.Relics)
	beforeGold := g.player.Gold
	g.queuedInputs = []uint{2} // choose "Leave it"

	g.runTreasure()

	if got := len(g.player.Relics); got != beforeRelics {
		t.Fatalf("leaving the chest should grant no relic: %d -> %d", beforeRelics, got)
	}
	if got := g.player.Gold; got != beforeGold {
		t.Fatalf("leaving the chest should grant no gold: %d -> %d", beforeGold, got)
	}
}

func TestGenerateAct1_AssignsKnownBoss(t *testing.T) {
	for seed := uint64(0); seed < 200; seed++ {
		m := actmap.GenerateAct1(core.NewRng(seed))
		if actmap.BossIcon(m.Boss) == "B" {
			t.Fatalf("seed %d: unknown/unassigned boss %q", seed, m.Boss)
		}
	}
}

func TestActMapPrint_RevealsBossMarkerAndName(t *testing.T) {
	m := actmap.GenerateAct1(core.NewRng(1))
	icon := actmap.BossIcon(m.Boss)

	out := captureStdout(t, func() {
		m.Print(map[[2]int]bool{}, -1, nil)
	})

	// The boss row shows the boss's initial, and the legend names it.
	if !strings.Contains(out, "Boss │") {
		t.Fatalf("map missing boss row:\n%s", out)
	}
	if want := "  Boss: " + icon + " = " + m.Boss; !strings.Contains(out, want) {
		t.Fatalf("map legend missing %q:\n%s", want, out)
	}
	// The old hardcoded generic marker should be gone (bosses use S/H/G).
	if strings.Contains(out, " B \n") {
		t.Fatalf("boss row still shows generic 'B' marker:\n%s", out)
	}
}

// The boss is never walked into automatically: the act loop stops at a prompt
// first, which is the last point a quick restart still rewinds to the rest site.
func TestChooseBossRoom_PromptsWithTheBossName(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct1(core.NewRng(1))
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.chooseBossRoom() })

	if !strings.Contains(out, "1. Boss — "+g.actMap.Boss) {
		t.Fatalf("expected a Boss entry option naming %q, got:\n%s", g.actMap.Boss, out)
	}
	if len(g.queuedInputs) != 0 {
		t.Fatal("expected the prompt to consume an input rather than auto-entering")
	}
}

// The Secret Portal is the one way to the boss that asks nothing: it has
// already said the boss is waiting, so the map and the one-option prompt would
// be a keypress between the player and a door they have gone through.
func TestApproachBoss_ThePortalGoesStraightIn(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct1(core.NewRng(1))

	out := captureStdout(t, func() { g.approachBoss(true) })

	if out != "" {
		t.Fatalf("expected the portal to walk straight in, got:\n%s", out)
	}

	// Walking the act up to it is still asked.
	g.queuedInputs = []uint{1}
	out = captureStdout(t, func() { g.approachBoss(false) })
	if !strings.Contains(out, "Choose your path to the Boss:") {
		t.Fatalf("expected the ordinary approach to prompt, got:\n%s", out)
	}
	if len(g.queuedInputs) != 0 {
		t.Fatal("expected the prompt to consume an input")
	}
}

func TestBossIcon(t *testing.T) {
	cases := map[string]string{
		"Slime Boss":   "S",
		"Hexaghost":    "H",
		"The Guardian": "G",
		"":             "B",
		"Unknown":      "B",
	}
	for name, want := range cases {
		if got := actmap.BossIcon(name); got != want {
			t.Errorf("actmap.BossIcon(%q) = %q, want %q", name, got, want)
		}
	}
}
