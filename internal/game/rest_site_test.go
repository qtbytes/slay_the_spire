package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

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
		g.AddCardToDeck(mustIroncladCard(t, catalog, "Strike"))
	}
	g.queuedInputs = []uint{3}

	g.enterRoom(&actmap.MapNode{Type: actmap.RoomRest})

	if got := g.player.HP; got != 56 {
		t.Fatalf("expected Eternal Feather to heal to 56 HP on rest-site entry, got %d", got)
	}
}
