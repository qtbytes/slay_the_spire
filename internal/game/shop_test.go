package game

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The merchant purges one card per visit. Once it has been used the row leaves
// the shelf, rather than reappearing at the next price up the ramp.
func TestRunShop_CardRemovalIsOfferedOnlyOnce(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 1000
	beforeDeck := len(g.player.Deck)
	// 14 = "Remove a card", 1 = the first deck card, then 14 = "Leave", which
	// has moved up a slot now that the removal row is gone.
	g.queuedInputs = []uint{14, 1, 14}

	out := captureStdout(t, func() { g.runShop() })

	if got := len(g.player.Deck); got != beforeDeck-1 {
		t.Fatalf("expected one card removed, got deck %d -> %d", beforeDeck, got)
	}
	if got := strings.Count(out, ". Remove a card"); got != 1 {
		t.Fatalf("expected the removal row to be listed once, got %d times:\n%s", got, out)
	}
	if !strings.Contains(out, "14. Leave") {
		t.Fatalf("expected Leave to move up a slot after the removal row went away:\n%s", out)
	}
	if !strings.Contains(out, "You leave the shop.") {
		t.Fatalf("expected the shop to close on the reused index, not to re-run removal:\n%s", out)
	}
}

// A removal that the player cannot afford leaves the offer standing.
func TestRunShop_FailedRemovalKeepsTheOffer(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 10 // below the 75 gold removal cost
	beforeDeck := len(g.player.Deck)
	g.queuedInputs = []uint{14, 15} // try to remove, then leave

	out := captureStdout(t, func() { g.runShop() })

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected no card removed, got deck %d -> %d", beforeDeck, got)
	}
	if got := strings.Count(out, ". Remove a card"); got != 2 {
		t.Fatalf("expected the removal row to survive a failed purchase, got %d listings:\n%s", got, out)
	}
}

// The shelf's one name column is measured on the plain names and painted after,
// so rarity colour cannot skew the gold prices out of line. Strip the escapes
// back out of a painted shelf and it is the plain one, character for character —
// the check that catches a "%-*s" handed a painted string.
func TestRunShop_ColourDoesNotSkewTheGoldColumn(t *testing.T) {
	shelf := func(t *testing.T) string {
		t.Helper()
		g, _ := newTestGame(t)
		g.player.Gold = 1000
		g.queuedInputs = []uint{15} // leave
		return captureStdout(t, func() { g.runShop() })
	}

	plain := shelf(t)

	core.EnableColor(true)
	defer core.EnableColor(false)
	painted := shelf(t)

	if painted == plain {
		t.Fatal("expected the shelf to be painted once colour is on")
	}
	if got := stripANSI(painted); got != plain {
		t.Fatalf("colour changed more than the colour:\n--- plain ---\n%s\n--- painted, stripped ---\n%s", plain, got)
	}
}

// The same for every other column that shows a painted name: the card menus'
// twenty-column name field, and the relic view sized to its widest relic.
func TestPaintedColumns_KeepTheirWidth(t *testing.T) {
	for _, tc := range []struct {
		name  string
		print func(t *testing.T, g *Game)
	}{
		{"card menu", func(t *testing.T, g *Game) { printCardMenu(g.player.Deck, false) }},
		{"relic view", func(t *testing.T, g *Game) { g.printRelicView() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			render := func(t *testing.T) string {
				t.Helper()
				g, _ := newTestGame(t)
				giveCombatRelic(t, g, "Bag of Marbles") // Common, unpainted
				giveCombatRelic(t, g, "Pear")           // Uncommon
				giveCombatRelic(t, g, "Mango")          // Rare
				// The starting deck is Basic all through, and nothing Basic is
				// painted, so the menu needs one of each rarity that is.
				for _, cd := range []core.CardData{g.player.Pool.Uncommon[0], g.player.Pool.Rare[0]} {
					g.player.Deck = append(g.player.Deck, core.NewCard(cd, core.ResolveCardEffect(cd.Name)))
				}
				return captureStdout(t, func() { tc.print(t, g) })
			}

			plain := render(t)

			core.EnableColor(true)
			defer core.EnableColor(false)
			painted := render(t)

			if painted == plain {
				t.Fatalf("expected the %s to be painted once colour is on", tc.name)
			}
			if got := stripANSI(painted); got != plain {
				t.Fatalf("colour changed the %s's layout:\n--- plain ---\n%s\n--- painted, stripped ---\n%s", tc.name, plain, got)
			}
		})
	}
}

// The colorless shelf is a separate heading, not a separate format: those cards
// cost energy to play like any other, so the row names their type and cost too.
func TestRunShop_ColorlessRowsShowTypeAndCost(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 1000
	g.queuedInputs = []uint{15} // leave

	out := captureStdout(t, func() { g.runShop() })

	_, after, ok := strings.Cut(out, "  Colorless:\n")
	if !ok {
		t.Fatalf("expected a Colorless section in the shop, got:\n%s", out)
	}
	rows, _, ok := strings.Cut(after, "  Potions:")
	if !ok {
		t.Fatalf("expected a Potions section after the colorless one, got:\n%s", out)
	}
	labelled := regexp.MustCompile(`^\s+\d+\. \S.*\((Attack|Skill|Power)\) \[[^\]]+\] +\d+ gold — `)
	listed := 0
	for _, row := range strings.Split(strings.TrimRight(rows, "\n"), "\n") {
		if !labelled.MatchString(row) {
			t.Fatalf("expected the colorless row to name its type and cost, got %q", row)
		}
		listed++
	}
	if listed != 2 {
		t.Fatalf("expected 2 colorless cards on the shelf, got %d:\n%s", listed, out)
	}
}

// The removal menu lists each card's cost and text, like every other card
// prompt — a bare list of names is not enough to choose from.
func TestShopRemoveCard_ShowsCostAndDescription(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Flex"),
	}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.shopRemoveCard() })

	for _, want := range []string{
		"Remove a card for",
		"Bash", "Deal 8 damage. Apply 2 Vulnerable.",
		"Flex", "Gain 2 Strength.",
		"[2]", // Bash's cost
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected the removal menu to show %q, got:\n%s", want, out)
		}
	}
}

// The shop must not offer to remove a card that can never leave the deck.
func TestShopRemoveCard_HidesUnremovableCards(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		core.NewCard(curse, core.ResolveCardEffect(curse.Name)),
	}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.shopRemoveCard() })

	if strings.Contains(out, "Necronomicurse") {
		t.Fatalf("expected the shop not to offer the unremovable curse, got:\n%s", out)
	}
	// The removable card is the one that went.
	if len(g.player.Deck) != 1 || g.player.Deck[0].Name != "Necronomicurse" {
		t.Fatalf("expected Bash to be removed and the curse to stay, deck: %v", g.player.Deck)
	}
}

// A deck of nothing but unremovable cards charges nothing.
func TestShopRemoveCard_ChargesNothingWhenNothingCanGo(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	curse, ok := catalog.FindCardData("Necronomicurse")
	if !ok {
		t.Fatal("catalog has no Necronomicurse")
	}
	g.player.Deck = []*core.Card{core.NewCard(curse, core.ResolveCardEffect(curse.Name))}

	var removed bool
	captureStdout(t, func() { removed = g.shopRemoveCard() })

	if removed {
		t.Fatal("expected the removal to report failure")
	}
	if g.player.Gold != 500 {
		t.Fatalf("expected no gold to be spent, got %d", g.player.Gold)
	}
	if len(g.player.Deck) != 1 {
		t.Fatalf("expected the deck untouched, got %v", g.player.Deck)
	}
}

// Backing out of the removal costs nothing and leaves the deck alone.
func TestShopRemoveCard_CancelChargesNothing(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	g.player.Deck = []*core.Card{
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Flex"),
	}
	g.queuedInputs = []uint{3} // the Cancel row, after the two cards

	var removed bool
	out := captureStdout(t, func() { removed = g.shopRemoveCard() })

	if !strings.Contains(out, "3. Cancel") {
		t.Fatalf("expected a Cancel row after the cards, got:\n%s", out)
	}
	if removed {
		t.Fatal("expected Cancel to report that nothing was removed")
	}
	if g.player.Gold != 500 {
		t.Fatalf("expected no gold spent on Cancel, got %d", g.player.Gold)
	}
	if len(g.player.Deck) != 2 {
		t.Fatalf("expected the deck untouched, got %v", g.player.Deck)
	}
}

// Cancelling leaves the removal on the shelf, so it can still be bought later.
func TestShopRemoveCard_CancelKeepsTheOptionAvailable(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Bash")}

	// Cancel, then actually remove.
	g.queuedInputs = []uint{2}
	var first bool
	captureStdout(t, func() { first = g.shopRemoveCard() })
	if first {
		t.Fatal("expected the first attempt to be cancelled")
	}

	g.queuedInputs = []uint{1}
	var second bool
	captureStdout(t, func() { second = g.shopRemoveCard() })
	if !second {
		t.Fatal("expected the removal to still be available after cancelling")
	}
	if len(g.player.Deck) != 0 {
		t.Fatalf("expected Bash to be removed, got %v", g.player.Deck)
	}
}

// Picking a card still works, and still charges.
func TestShopRemoveCard_ChoosingACardStillCharges(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Gold = 500
	g.player.Deck = []*core.Card{mustIroncladCard(t, catalog, "Bash")}
	g.queuedInputs = []uint{1}

	var removed bool
	captureStdout(t, func() { removed = g.shopRemoveCard() })

	if !removed || len(g.player.Deck) != 0 {
		t.Fatalf("expected Bash removed, removed=%v deck=%v", removed, g.player.Deck)
	}
	if g.player.Gold != 425 {
		t.Fatalf("expected 75 gold spent, got %d", g.player.Gold)
	}
}

// The merchant charges by tier: 50 Common, 75 Uncommon, 100 Rare.
func TestShopPotionBasePrice_ByRarity(t *testing.T) {
	g, _ := newTestGame(t)

	for rarity, want := range map[core.PotionRarity]int{
		core.PotionCommon:   50,
		core.PotionUncommon: 75,
		core.PotionRare:     100,
	} {
		if got := g.shopPotionBasePrice(core.Potion{Name: "x", Rarity: rarity}); got != want {
			t.Fatalf("expected a %v potion to cost %d, got %d", rarity, want, got)
		}
	}
}

func TestShopGeneratePotionOffers_UniqueAndRequestedCount(t *testing.T) {
	g, _ := newTestGame(t)

	offers := g.shopGeneratePotionOffers(3)
	if len(offers) != 3 {
		t.Fatalf("expected 3 potion offers, got %d", len(offers))
	}

	seen := make(map[string]bool)
	for _, offer := range offers {
		if seen[offer.potion.Name] {
			t.Fatalf("expected unique potion offers, found duplicate %q", offer.potion.Name)
		}
		seen[offer.potion.Name] = true
		if offer.price <= 0 {
			t.Fatalf("expected positive potion price for %q, got %d", offer.potion.Name, offer.price)
		}
	}
}

func TestShopBuyPotion_AddsPotionAndCostsGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99

	ok := g.shopBuyPotion(core.Potion{
		Name: "Attack Potion",
		Desc: "Choose 1 of 3 random Attack cards to add to your hand this turn. It costs 0 this turn.",
	}, 50)
	if !ok {
		t.Fatal("expected potion purchase to succeed")
	}
	if got := g.player.Gold; got != 49 {
		t.Fatalf("expected gold reduced to 49 after potion purchase, got %d", got)
	}
	if got := len(g.player.Potions); got != 1 {
		t.Fatalf("expected 1 potion after purchase, got %d", got)
	}
	if got := g.player.Potions[0].Name; got != "Attack Potion" {
		t.Fatalf("expected purchased potion Attack Potion, got %q", got)
	}
}

func TestShopBuyPotion_FailsWhenPotionInventoryFull(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 99
	g.player.Potions = []core.Potion{
		{Name: "Attack Potion"},
		{Name: "Block Potion"},
		{Name: "Blood Potion"},
	}

	ok := g.shopBuyPotion(core.Potion{Name: "Energy Potion"}, 50)
	if ok {
		t.Fatal("expected potion purchase to fail when inventory is full")
	}
	if got := g.player.Gold; got != 99 {
		t.Fatalf("expected gold unchanged when potion purchase fails, got %d", got)
	}
	if got := len(g.player.Potions); got != 3 {
		t.Fatalf("expected potion inventory to remain full at 3, got %d", got)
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

func TestShopGenerateRelicOffers_SkipsOwnedShopRelics(t *testing.T) {
	g, _ := newTestGame(t)
	for _, relic := range g.shopExclusiveRelicPool() {
		if relic.Name == "Toolbox" {
			continue
		}
		g.player.Relics = append(g.player.Relics, relic)
	}

	offers := g.shopGenerateRelicOffers()
	if len(offers) != 3 {
		t.Fatalf("expected 3 relic offers (2 random + 1 shop), got %d", len(offers))
	}
	// The shop-exclusive relic is stocked last; only Toolbox is left unowned.
	if got := offers[2].relic.Name; got != "Toolbox" {
		t.Fatalf("expected remaining shop relic offer to be Toolbox, got %q", got)
	}
	for _, offer := range offers {
		if offer.price <= 0 {
			t.Fatalf("expected positive price for %s, got %d", offer.relic.Name, offer.price)
		}
	}
}

func TestShopGenerateRelicOffers_StocksDistinctRelics(t *testing.T) {
	g, _ := newTestGame(t)

	offers := g.shopGenerateRelicOffers()
	if len(offers) != 3 {
		t.Fatalf("expected 3 relic offers (2 random + 1 shop), got %d", len(offers))
	}

	shopOnly := make(map[string]bool)
	for _, relic := range g.shopExclusiveRelicPool() {
		shopOnly[relic.Name] = true
	}
	seen := make(map[string]bool)
	for i, offer := range offers {
		if seen[offer.relic.Name] {
			t.Fatalf("relic %s stocked twice", offer.relic.Name)
		}
		seen[offer.relic.Name] = true
		if isShopOnly := shopOnly[offer.relic.Name]; isShopOnly != (i == 2) {
			t.Fatalf("offer %d (%s): shop-exclusive=%v, want %v", i, offer.relic.Name, isShopOnly, i == 2)
		}
	}
}

func TestShopRelicPrice_ScalesWithTier(t *testing.T) {
	g, _ := newTestGame(t)

	tiers := []struct {
		tier relicTier
		want int
	}{
		{relicTierCommon, 150},
		{relicTierUncommon, 250},
		{relicTierRare, 300},
		{relicTierShop, 150},
	}
	for _, tc := range tiers {
		if got := g.shopRelicBasePrice(tc.tier); got != tc.want {
			t.Fatalf("tier %d: expected base price %d, got %d", tc.tier, tc.want, got)
		}
	}
}

func TestShopAskingPrice_MembershipCardHalvesBasePrice(t *testing.T) {
	g, _ := newTestGame(t)

	base := 150
	withoutMembership := g.shopAskingPrice(base)
	if withoutMembership != 150 {
		t.Fatalf("expected base price without Membership Card to stay 150, got %d", withoutMembership)
	}

	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Membership Card",
		Desc: "50% discount on all products!",
	})

	withMembership := g.shopAskingPrice(base)
	if withMembership != 75 {
		t.Fatalf("expected Membership Card to halve base price to 75, got %d", withMembership)
	}
}

func TestMembershipCard_AppliesToCardRelicAndPotionPrices(t *testing.T) {
	g, catalog := newTestGame(t)
	g.catalog = catalog

	common, ok := core.FindCard(catalog.Ironclad, "Clothesline")
	if !ok {
		t.Fatal("missing common ironclad card")
	}
	colorless, ok := core.FindCard(catalog.Colorless, "Deep Breath")
	if !ok {
		t.Fatal("missing colorless card")
	}

	classBase := g.shopCardBasePrice(common, false)
	colorlessBase := g.shopCardBasePrice(colorless, true)
	relicBase := g.shopRelicBasePrice(relicTierCommon)
	potionBase := g.shopPotionBasePrice(core.Potion{Name: "Fire Potion"})

	if got := g.shopAskingPrice(classBase); got != classBase {
		t.Fatalf("expected deterministic class card price %d, got %d", classBase, got)
	}
	if got := g.shopAskingPrice(colorlessBase); got != colorlessBase {
		t.Fatalf("expected deterministic colorless card price %d, got %d", colorlessBase, got)
	}
	if got := g.shopAskingPrice(relicBase); got != relicBase {
		t.Fatalf("expected deterministic relic price %d, got %d", relicBase, got)
	}
	if got := g.shopAskingPrice(potionBase); got != potionBase {
		t.Fatalf("expected deterministic potion price %d, got %d", potionBase, got)
	}

	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Membership Card",
		Desc: "50% discount on all products!",
	})

	if got := g.shopAskingPrice(classBase); got != classBase/2 {
		t.Fatalf("expected Membership Card to halve class card price from %d to %d, got %d", classBase, classBase/2, got)
	}
	if got := g.shopAskingPrice(colorlessBase); got != colorlessBase/2 {
		t.Fatalf("expected Membership Card to halve colorless card price from %d to %d, got %d", colorlessBase, colorlessBase/2, got)
	}
	if got := g.shopAskingPrice(relicBase); got != relicBase/2 {
		t.Fatalf("expected Membership Card to halve relic price from %d to %d, got %d", relicBase, relicBase/2, got)
	}
	if got := g.shopAskingPrice(potionBase); got != potionBase/2 {
		t.Fatalf("expected Membership Card to halve potion price from %d to %d, got %d", potionBase, potionBase/2, got)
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

// The Courier takes 20% off, and stacks with the Membership Card's half price:
// 50 → 25 → 20.
func TestTheCourier_DiscountsAndStacksWithMembershipCard(t *testing.T) {
	base := 50

	g, _ := newTestGame(t)
	if got := g.shopAskingPrice(base); got != 50 {
		t.Fatalf("expected the undiscounted price to be 50, got %d", got)
	}

	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "The Courier",
		Desc: "The Merchant restocks cards, relics, and potions. All prices are reduced by 20%.",
	})
	if got := g.shopAskingPrice(base); got != 40 {
		t.Fatalf("expected the Courier to charge 40 of 50, got %d", got)
	}

	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Membership Card", Desc: "50% discount on all products!"})
	if got := g.shopAskingPrice(base); got != 20 {
		t.Fatalf("expected the Card and the Courier to stack to 20 of 50, got %d", got)
	}
}

// Buying anything off a shelf refills that shelf, so the row count the player
// reads is the same before and after the sale.
func TestTheCourier_RestocksTheShelfAfterASale(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "The Courier",
		Desc: "The Merchant restocks cards, relics, and potions. All prices are reduced by 20%.",
	})
	g.player.Gold = 5000
	// Buy the first card, the first potion and the first relic, then leave. The
	// menu is renumbered after each sale, and a restocked shelf keeps the count.
	g.queuedInputs = []uint{1, 8, 11, 15}

	out := captureStdout(t, func() { g.runShop() })

	if got := strings.Count(out, "The Courier restocks:"); got != 3 {
		t.Fatalf("expected a restock after each of the three sales, got %d:\n%s", got, out)
	}
	if !strings.Contains(out, "You leave the shop.") {
		t.Fatalf("expected the shelves to keep their numbering to the Leave row, got:\n%s", out)
	}
}

// Without the relic a sold slot stays empty.
func TestShop_SoldSlotStaysEmptyWithoutTheCourier(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 5000
	g.queuedInputs = []uint{1, 14}

	out := captureStdout(t, func() { g.runShop() })

	if strings.Contains(out, "restocks") {
		t.Fatalf("expected no restocking without the Courier, got:\n%s", out)
	}
	// One row fewer after the sale, so Leave moves up from 15 to 14 — which is
	// the input that closed the shop.
	if !strings.Contains(out, "14. Leave") || !strings.Contains(out, "You leave the shop.") {
		t.Fatalf("expected the sold slot to leave the shelf a row shorter, got:\n%s", out)
	}
}

// The bug this pair guards: prices were discounted once, when the merchant laid
// the stock out, so a Membership Card bought at the counter left every price on
// the shelf exactly where it was and only ever paid off in the *next* shop.
//
// Stock is listed at full price and discounted as it is read, so the Card takes
// half off what is already on the shelf — the purge row included.
func TestMembershipCard_DiscountsStockAlreadyOnTheShelf(t *testing.T) {
	g, _ := newTestGame(t)
	offers := g.shopGenerateRelicOffers()
	if len(offers) == 0 {
		t.Fatal("expected the merchant to stock relics")
	}
	list := offers[0].price
	if got := g.shopAskingPrice(list); got != list {
		t.Fatalf("expected no discount before the Card, got %d of %d", got, list)
	}
	if got := g.shopRemovalCost(); got != 75 {
		t.Fatalf("expected the undiscounted purge to cost 75, got %d", got)
	}

	// Bought at this counter, after everything above was priced.
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Membership Card",
		Desc: "50% discount on all products!",
	})

	if got := g.shopAskingPrice(list); got != list/2 {
		t.Fatalf("expected the Card to halve the shelf's %d to %d, got %d", list, list/2, got)
	}
	if got := g.shopRemovalCost(); got != 37 {
		t.Fatalf("expected the Card to halve the purge to 37, got %d", got)
	}
}

// The Smiling Mask names a price rather than taking something off one: the
// service costs 50 from then on, and no other relic in the shop moves it —
// not the Membership Card, not the Courier, and not the ramp the purge climbs.
func TestSmilingMask_FixesTheRemovalCostAtFifty(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Smiling Mask", Desc: "Card removal service now always costs 50 Gold."},
	)
	if got := g.shopRemovalCost(); got != 50 {
		t.Fatalf("expected the Mask to fix the purge at 50, got %d", got)
	}

	g.player.Relics = append(g.player.Relics,
		core.Relic{Name: "Membership Card", Desc: "50% discount on all products!"},
		core.Relic{Name: "The Courier", Desc: "The Merchant restocks cards, relics, and potions. All prices are reduced by 20%."},
	)
	if got := g.shopRemovalCost(); got != 50 {
		t.Fatalf("expected the shop's discounts to leave the Mask's 50 alone, got %d", got)
	}

	// And the ramp underneath it is just as irrelevant: purges raise the price
	// for a run without the Mask, not for one with it.
	g.player.ShopRemoveCost = 175
	if got := g.shopRemovalCost(); got != 50 {
		t.Fatalf("expected the Mask to ignore the ramp, got %d", got)
	}
}

// And it reaches every row: same seed, same stock, every price halved.
func TestMembershipCard_HalvesEveryPriceOnTheShelf(t *testing.T) {
	plain, _ := newTestGame(t)
	member, _ := newTestGame(t)
	member.player.Relics = append(member.player.Relics, core.Relic{
		Name: "Membership Card",
		Desc: "50% discount on all products!",
	})

	plainOut := captureStdout(t, func() { plain.runShop() })
	memberOut := captureStdout(t, func() { member.runShop() })

	plainPrices := shopListedPrices(plainOut)
	memberPrices := shopListedPrices(memberOut)
	if len(plainPrices) == 0 {
		t.Fatalf("expected priced rows, got:\n%s", plainOut)
	}
	if len(plainPrices) != len(memberPrices) {
		t.Fatalf("expected the Card to change prices and not the stock: %d rows vs %d\n%s\n%s",
			len(plainPrices), len(memberPrices), plainOut, memberOut)
	}
	for i, full := range plainPrices {
		if got := memberPrices[i]; got != full/2 {
			t.Fatalf("row %d: expected %d halved to %d, got %d", i+1, full, full/2, got)
		}
	}
}

// shopListedPrices pulls the gold figures off a shop listing, in the order the
// rows were printed. The header's "Gold N" carries no "gold" suffix, so only
// priced rows match.
func shopListedPrices(out string) []int {
	var prices []int
	for _, m := range regexp.MustCompile(`(\d+) gold`).FindAllStringSubmatch(out, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		prices = append(prices, n)
	}
	return prices
}
