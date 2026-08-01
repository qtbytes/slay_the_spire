package game

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// shopCardOffer is a purchasable card entry in the merchant inventory.
type shopCardOffer struct {
	card  core.CardData
	price int
	// colorless records which shelf the card is on, so a sale is restocked from
	// the shelf it emptied (The Courier).
	colorless bool
}

// shopRelicOffer is a purchasable relic entry in the merchant inventory.
type shopRelicOffer struct {
	relic core.Relic
	price int
}

type shopPotionOffer struct {
	potion core.Potion
	price  int
}

func (g *Game) shopCardBasePrice(card core.CardData, colorless bool) int {
	base := 50
	switch card.Rarity {
	case core.RarityUncommon:
		base = 75
	case core.RarityRare:
		base = 150
	}
	if colorless {
		base = base * 120 / 100
	}
	return base
}

// relicTier is a relic's shop pricing tier. The merchant charges by tier
// (Merchant wiki): Common 150, Uncommon 250, Rare 300, shop-exclusive 150.
type relicTier int

const (
	relicTierCommon relicTier = iota
	relicTierUncommon
	relicTierRare
	relicTierShop
)

func (g *Game) shopRelicBasePrice(tier relicTier) int {
	switch tier {
	case relicTierUncommon:
		return 250
	case relicTierRare:
		return 300
	default:
		return 150
	}
}

// shopPotionBasePrice charges by tier: 50 Common, 75 Uncommon, 100 Rare
// (global_statistics.md).
func (g *Game) shopPotionBasePrice(potion core.Potion) int {
	switch potion.Rarity {
	case core.PotionUncommon:
		return 75
	case core.PotionRare:
		return 100
	default:
		return 50
	}
}

// shopPriceWithVariance is the list price: the tier's base jittered by ±percent,
// before any discount. It is rolled once, when the stock is generated, and what
// is stored against an offer is this number — never a discounted one, or the
// shelf would be frozen at the discount that happened to be in force when the
// merchant laid it out.
func (g *Game) shopPriceWithVariance(base int, percent int) int {
	if base <= 0 {
		return 0
	}
	span := base * percent / 100
	if span <= 0 {
		return base
	}
	return base - span + g.rng.Intn(span*2+1)
}

// shopAskingPrice is what the merchant wants for a listed price right now. The
// discounts are read here, at the moment the price is shown or paid, so a
// Membership Card bought at this counter takes half off everything still on the
// shelf — which is the whole reason to buy it first.
func (g *Game) shopAskingPrice(list int) int {
	if list <= 0 || g.player == nil {
		return max(list, 0)
	}
	if core.HasRelic(g.player.Relics, "Membership Card") {
		list /= 2
	}
	// Stacks with the Card, and after it: the Courier's cut is 20% of whatever
	// the shelf is asking by then.
	if core.HasRelic(g.player.Relics, "The Courier") {
		list = list * (100 - courierDiscountPercent) / 100
	}
	return list
}

func (g *Game) shopCardPrice(card core.CardData, colorless bool) int {
	return g.shopPriceWithVariance(g.shopCardBasePrice(card, colorless), 10)
}

func (g *Game) shopRelicPrice(tier relicTier) int {
	return g.shopPriceWithVariance(g.shopRelicBasePrice(tier), 5)
}

func (g *Game) shopPotionPrice(potion core.Potion) int {
	return g.shopPriceWithVariance(g.shopPotionBasePrice(potion), 5)
}

// smilingMaskRemovalCost is what the Smiling Mask fixes the purge at. It is a
// flat price rather than a discount, so it is the last word on what the service
// costs: the shop's own reductions do not compound with it.
const smilingMaskRemovalCost = 50

// shopRemovalCost is what the merchant charges to purge a card. The escalating
// figure it climbs is a list price like any other, so the shop discounts apply
// to it — but the Smiling Mask's 50 is a price, not a reduction: it is what the
// service costs from then on, and nothing else in the shop moves it.
func (g *Game) shopRemovalCost() int {
	if core.HasRelic(g.player.Relics, "Smiling Mask") {
		return smilingMaskRemovalCost
	}
	if g.player.ShopRemoveCost <= 0 {
		g.player.ShopRemoveCost = 75
	}
	return g.shopAskingPrice(g.player.ShopRemoveCost)
}

func (g *Game) shopCardPool() []core.CardData {
	if g.player == nil || g.player.Pool == nil {
		return nil
	}
	pool := make([]core.CardData, 0, len(g.player.Pool.Common)+len(g.player.Pool.Uncommon)+len(g.player.Pool.Rare))
	pool = append(pool, g.player.Pool.Common...)
	pool = append(pool, g.player.Pool.Uncommon...)
	pool = append(pool, g.player.Pool.Rare...)
	filtered := make([]core.CardData, 0, len(pool))
	for _, card := range pool {
		if card.Name == "Ritual Dagger" {
			continue
		}
		filtered = append(filtered, card)
	}
	return filtered
}

func (g *Game) shopRollCard(cards []core.CardData) (core.CardData, bool) {
	if len(cards) == 0 {
		return core.CardData{}, false
	}
	// The merchant's shelf is not a card reward: the offset applies to it, but
	// nothing bought or passed over here moves it.
	target := core.RollRarity(g.rng, core.ShopCardOdds.WithOffset(g.cardRarityOffset()))

	var filtered []core.CardData
	for _, c := range cards {
		if c.Rarity == target {
			filtered = append(filtered, c)
		}
	}
	if len(filtered) == 0 {
		filtered = cards
	}
	return filtered[g.rng.Intn(len(filtered))], true
}

func (g *Game) shopGenerateCardOffers(cards []core.CardData, count int, colorless bool) []shopCardOffer {
	offers := make([]shopCardOffer, 0, count)
	used := make(map[string]bool)
	appendOffer := func(card core.CardData, price int) {
		if card.Name == "" || used[card.Name] {
			return
		}
		used[card.Name] = true
		// An egg hatches over the shelf too: the merchant prices the card as
		// printed and hands over the upgraded one.
		offers = append(offers, shopCardOffer{card: g.eggUpgradedOffer(card), price: price, colorless: colorless})
	}

	if colorless {
		var uncommonPool, rarePool []core.CardData
		for _, card := range cards {
			switch card.Rarity {
			case core.RarityUncommon:
				uncommonPool = append(uncommonPool, card)
			case core.RarityRare:
				rarePool = append(rarePool, card)
			}
		}
		if len(uncommonPool) > 0 {
			card := uncommonPool[g.rng.Intn(len(uncommonPool))]
			appendOffer(card, g.shopCardPrice(card, true))
		}
		if len(rarePool) > 0 {
			card := rarePool[g.rng.Intn(len(rarePool))]
			appendOffer(card, g.shopCardPrice(card, true))
		}
		return offers
	}

	byType := map[core.CardType][]core.CardData{}
	for _, card := range cards {
		byType[card.Type] = append(byType[card.Type], card)
	}
	for _, typ := range []core.CardType{core.TypeAttack, core.TypeAttack, core.TypeSkill, core.TypeSkill, core.TypePower} {
		pool := byType[typ]
		if len(pool) == 0 {
			continue
		}
		for tries := 0; tries < len(pool)*2; tries++ {
			card, ok := g.shopRollCard(pool)
			if !ok {
				break
			}
			if used[card.Name] {
				continue
			}
			appendOffer(card, g.shopCardPrice(card, false))
			break
		}
	}
	if len(offers) > 0 {
		saleIdx := g.rng.Intn(len(offers))
		offers[saleIdx].price /= 2
	}
	if len(offers) > count {
		return offers[:count]
	}
	return offers
}

// shopExclusiveRelicPool is the Shop-tier relic pool: relics the merchant is
// the only source for. Class-specific entries (Brimstone) come from classRelics
// like every other class relic.
func (g *Game) shopExclusiveRelicPool() []core.Relic {
	return g.withClassRelics(relicPoolShop, []core.Relic{
		{Name: "Cauldron", Desc: "When you obtain this relic, brew 5 random potions."},
		{Name: "Chemical X", Desc: "The effects of your cost X cards are increased by 2."},
		{Name: "Clockwork Souvenir", Desc: "Start each combat with 1 Artifact."},
		{Name: "Dolly's Mirror", Desc: "Upon pickup, obtain an additional copy of a card in your deck."},
		{Name: "Frozen Eye", Desc: "When viewing your Draw Pile, the cards are now shown in order."},
		{Name: "Hand Drill", Desc: "Whenever you break an enemy's Block, apply 2 Vulnerable."},
		{Name: "Lee's Waffle", Desc: "Upon pickup, raise your Max HP by 7 and heal all of your HP."},
		{Name: "Medical Kit", Desc: "Unplayable Status cards can now be played. Whenever you play a Status card, Exhaust it."},
		{Name: "Membership Card", Desc: "50% discount on all products!"},
		{Name: "Orange Pellets", Desc: "Whenever you play a Power, Attack, and Skill in the same turn, remove all of your debuffs."},
		{Name: "Orrery", Desc: "Upon pickup, choose and add 5 cards to your deck."},
		{Name: "Prismatic Shard", Desc: "Combat reward screens now contain Colorless cards and cards from other colors."},
		{Name: "Sling of Courage", Desc: "Start each Elite combat with 2 Strength."},
		{Name: "Strange Spoon", Desc: "Cards which Exhaust when played will instead discard 50% of the time."},
		{Name: "The Abacus", Desc: "Whenever you shuffle your draw pile, gain 6 Block."},
		{Name: "Toolbox", Desc: "At the start of each combat, choose 1 of 3 random Colorless cards and add the chosen card into your hand."},
	})
}

// shopGeneratePotionOffers stocks the shelf at the tier odds, each potion priced
// by the tier it came from — the merchant is one of the sources rarity applies to.
func (g *Game) shopGeneratePotionOffers(count int) []shopPotionOffer {
	pool := g.potionPool()
	offers := make([]shopPotionOffer, 0, count)
	used := make(map[string]bool)
	for len(offers) < count && len(used) < len(pool) {
		potion := core.RandomPotionFrom(g.rng, pool)
		if potion.Name == "" || used[potion.Name] {
			continue
		}
		used[potion.Name] = true
		offers = append(offers, shopPotionOffer{
			potion: potion,
			price:  g.shopPotionPrice(potion),
		})
	}
	return offers
}

// shopMayStockCampfireRelic reports whether the shelf has room for another Rest
// Site relic. The cap counts the ones held, and a whole shelf is stocked before
// anything on it is bought, so the ones already on it have to count too: without
// this a run carrying one could buy the other two off a single visit and walk
// out with all three.
func (g *Game) shopMayStockCampfireRelic(stocked map[string]bool) bool {
	held := g.campfireRelicsHeld()
	for name := range stocked {
		if campfireRelics[name] {
			held++
		}
	}
	return held < maxCampfireRelics
}

// shopStockRelic draws one relic from a pool for the merchant's shelf, on the
// shop's own conditions: nothing already on this shelf, none of the handful
// relics.md says a shop never sells, and no more Rest Site relics than the run
// may still hold. None of them takes the relic out of the run — a relic the
// merchant will not sell is still there for a chest — but the one stocked is
// drawn like any other, so the shelf and every other source share the one pool.
//
// Every shelf goes through here — the opening stock and The Courier's restocks —
// so it is the one place the shop's own conditions have to hold.
func (g *Game) shopStockRelic(poolKey string, stocked map[string]bool) (core.Relic, bool) {
	relic, ok := g.drawRelic(poolKey, func(r core.Relic) bool {
		if stocked[r.Name] || relicsNeverSoldInShops[r.Name] {
			return false
		}
		return !campfireRelics[r.Name] || g.shopMayStockCampfireRelic(stocked)
	})
	if !ok {
		return core.Relic{}, false
	}
	stocked[relic.Name] = true
	return relic, true
}

// shopRollTierRelic stocks one relic from the normal Common/Uncommon/Rare pools
// (50/33/17, falling through to the neighbouring tiers when one is exhausted),
// skipping anything already on the shelf.
func (g *Game) shopRollTierRelic(stocked map[string]bool) (shopRelicOffer, bool) {
	tiers := []relicTier{relicTierCommon, relicTierUncommon, relicTierRare}
	rarity := core.WeightedIndex(g.rng, []int{50, 33, 17})
	for _, idx := range []int{rarity, (rarity + 1) % 3, (rarity + 2) % 3} {
		relic, ok := g.shopStockRelic(combatRelicTiers[idx], stocked)
		if !ok {
			continue
		}
		return shopRelicOffer{relic: relic, price: g.shopRelicPrice(tiers[idx])}, true
	}
	return shopRelicOffer{}, false
}

// shopGenerateRelicOffers stocks the merchant's relic shelf the way the wiki
// describes it: two relics rolled from the normal Common/Uncommon/Rare pools
// plus one Shop-tier relic the merchant alone sells.
func (g *Game) shopGenerateRelicOffers() []shopRelicOffer {
	offers := make([]shopRelicOffer, 0, 3)
	stocked := make(map[string]bool)
	for range 2 {
		if offer, ok := g.shopRollTierRelic(stocked); ok {
			offers = append(offers, offer)
		}
	}
	if relic, ok := g.shopStockRelic(relicPoolShop, stocked); ok {
		offers = append(offers, shopRelicOffer{relic: relic, price: g.shopRelicPrice(relicTierShop)})
	}
	return offers
}

// ─── The Courier ─────────────────────────────────────────────────────────────

// courierDiscountPercent is what the Courier takes off every price.
const courierDiscountPercent = 20

// hasCourier reports whether the merchant is restocking behind the player.
func (g *Game) hasCourier() bool {
	return g != nil && g.player != nil && core.HasRelic(g.player.Relics, "The Courier")
}

// courierRestocksCard rolls a replacement for a card just bought off the shelf,
// skipping what is still on it. The rarity roll is the shelf's own, so a restock
// is as likely to be a Rare as the slot it fills was.
func (g *Game) courierRestocksCard(pool []core.CardData, colorless bool, shelf []shopCardOffer) (shopCardOffer, bool) {
	onShelf := make(map[string]bool, len(shelf))
	for _, offer := range shelf {
		onShelf[offer.card.Name] = true
	}
	for range len(pool) + 1 {
		card, ok := g.shopRollCard(pool)
		if !ok {
			return shopCardOffer{}, false
		}
		if onShelf[card.Name] {
			continue
		}
		return shopCardOffer{card: card, price: g.shopCardPrice(card, colorless), colorless: colorless}, true
	}
	return shopCardOffer{}, false
}

// courierRestocksPotion rolls a potion the shelf is not already holding.
func (g *Game) courierRestocksPotion(shelf []shopPotionOffer) (shopPotionOffer, bool) {
	onShelf := make(map[string]bool, len(shelf))
	for _, offer := range shelf {
		onShelf[offer.potion.Name] = true
	}
	pool := g.potionPool()
	candidates := make([]core.Potion, 0, len(pool))
	for _, potion := range pool {
		if !onShelf[potion.Name] {
			candidates = append(candidates, potion)
		}
	}
	if len(candidates) == 0 {
		return shopPotionOffer{}, false
	}
	// Restocked at the tier odds like the rest of the shelf, out of what is not
	// already on it.
	potion := core.RandomPotionFrom(g.rng, candidates)
	if potion.Name == "" {
		return shopPotionOffer{}, false
	}
	return shopPotionOffer{potion: potion, price: g.shopPotionPrice(potion)}, true
}

// courierRestocksRelic rolls a replacement relic. It comes from the normal
// tiers: the Shop-exclusive slot is stocked once per visit, and a relic the run
// has already offered anywhere is no longer in the pool to restock with.
func (g *Game) courierRestocksRelic(shelf []shopRelicOffer) (shopRelicOffer, bool) {
	stocked := make(map[string]bool, len(shelf))
	for _, offer := range shelf {
		stocked[offer.relic.Name] = true
	}
	return g.shopRollTierRelic(stocked)
}

func (g *Game) shopApplyRelic(relic core.Relic) {
	g.obtainRelic(relic)
}

func (g *Game) shopBuyCard(card core.CardData, price int) bool {
	if g.player.Gold < price {
		fmt.Printf("  Need %d gold, have %d.\n", price, g.player.Gold)
		return false
	}
	g.player.Gold -= price
	g.player.Relics = core.RemoveRelic(g.player.Relics, "Maw Bank")
	g.addCardToDeck(core.NewCard(card, core.ResolveCardEffect(card.Name)),
		fmt.Sprintf("  Bought %s for %d gold. (Gold: %d)", cardOfferName(card), price, g.player.Gold))
	return true
}

func (g *Game) shopBuyPotion(potion core.Potion, price int) bool {
	if g.player.Gold < price {
		fmt.Printf("  Need %d gold, have %d.\n", price, g.player.Gold)
		return false
	}
	if !g.AddPotion(potion) {
		return false
	}
	g.player.Gold -= price
	g.player.Relics = core.RemoveRelic(g.player.Relics, "Maw Bank")
	fmt.Printf("  Bought %s for %d gold. (Gold: %d)\n", potion.Name, price, g.player.Gold)
	return true
}

func (g *Game) toolboxGenerateOffers(count int) []core.CardData {
	return g.colorlessCardReward(count)
}

func (g *Game) shopBuyRelic(relic core.Relic, price int) bool {
	if g.player.Gold < price {
		fmt.Printf("  Need %d gold, have %d.\n", price, g.player.Gold)
		return false
	}
	g.player.Gold -= price
	g.player.Relics = core.RemoveRelic(g.player.Relics, "Maw Bank")
	g.shopApplyRelic(relic)
	fmt.Printf("  Bought %s for %d gold. (Gold: %d)\n", relic.Name, price, g.player.Gold)
	return true
}

// hasRemovableCard reports whether the deck holds anything a removal could
// take, so the merchant can say so before opening an empty menu.
func (g *Game) hasRemovableCard() bool {
	if g == nil || g.player == nil {
		return false
	}
	for _, c := range g.player.Deck {
		if c != nil && !c.Unremovable && !c.Bottled {
			return true
		}
	}
	return false
}

func (g *Game) shopRemoveCard() bool {
	if len(g.player.Deck) == 0 {
		fmt.Println("  You have no cards to remove.")
		return false
	}
	cost := g.shopRemovalCost()
	if g.player.Gold < cost {
		fmt.Printf("  Card removal costs %d gold. You only have %d.\n", cost, g.player.Gold)
		return false
	}

	if !g.hasRemovableCard() {
		fmt.Println("  Nothing in your deck can be removed.")
		return false
	}

	// Through the shared chooser, so the menu shows each card's cost and text
	// like every other card prompt, and the cards that may never leave the deck
	// are not offered. Cancel costs nothing and leaves the row on the shelf.
	idx := g.chooseDeckCard(fmt.Sprintf("\n  Remove a card for %d gold:", cost), "Cancel", removableDeckCards)
	if idx < 0 {
		fmt.Println("  You keep your deck as it is.")
		return false
	}
	removed := g.player.Deck[idx]
	g.player.Deck = append(g.player.Deck[:idx], g.player.Deck[idx+1:]...)
	g.player.Gold -= cost
	g.player.Relics = core.RemoveRelic(g.player.Relics, "Maw Bank")
	if core.HasRelic(g.player.Relics, "Smiling Mask") {
		g.player.ShopRemoveCost = smilingMaskRemovalCost
	} else {
		if g.player.ShopRemoveCost <= 0 {
			g.player.ShopRemoveCost = 75
		}
		g.player.ShopRemoveCost += 25
	}
	fmt.Printf("  Removed %s for %d gold. (Gold: %d)\n", removed.Name, cost, g.player.Gold)
	return true
}

// shopCardLabel names a card on the shelf: what it is and what it will cost to
// play, which is as much a part of the buying decision as the price in gold.
// Colorless cards are shelved apart from the class ones but read the same way.
//
// The plain form is what the shelf's one name column is measured against; the
// painted form is what goes in it. The two must stay the same text apart from
// the colour, or the prices stop lining up.
func shopCardLabel(card core.CardData) string {
	return fmt.Sprintf("%s (%s) [%s]", cardOfferName(card), card.Type, core.FormatCost(cardOfferCost(card)))
}

func shopCardLabelPainted(card core.CardData) string {
	return fmt.Sprintf("%s (%s) [%s]", paintedOfferName(card), card.Type, core.FormatCost(cardOfferCost(card)))
}

// runShop runs a more STS-like merchant with 5 class cards, 2 colorless cards,
// 3 potions, 3 relics, and card removal.
func (g *Game) runShop() {
	fmt.Println("\n  ── Shop ──")

	if g.catalog == nil {
		fmt.Printf("  %v │ Gold %d\n", g.player, g.player.Gold)
		fmt.Println("  The merchant shrugs. (No catalog loaded.)")
		return
	}

	classOffers := g.shopGenerateCardOffers(g.shopCardPool(), 5, false)
	colorlessOffers := g.shopGenerateCardOffers(g.catalog.ColorlessRewards(), 2, true)
	potionOffers := g.shopGeneratePotionOffers(3)
	relicOffers := g.shopGenerateRelicOffers()
	removalUsed := false

	for {
		fmt.Printf("  %v │ Gold %d\n\n", g.player, g.player.Gold)
		option := uint(1)
		cardOptions := make(map[uint]shopCardOffer)
		potionOptions := make(map[uint]shopPotionOffer)
		relicOptions := make(map[uint]shopRelicOffer)
		removeOption := uint(0)

		// Every row shares one name column, sized to the widest entry on the
		// shelf so the gold prices stay aligned whatever is in stock.
		classLabels := make([]string, len(classOffers))
		for i, offer := range classOffers {
			classLabels[i] = shopCardLabel(offer.card)
		}
		colorlessLabels := make([]string, len(colorlessOffers))
		for i, offer := range colorlessOffers {
			colorlessLabels[i] = shopCardLabel(offer.card)
		}
		width := len("Remove a card")
		for _, label := range append(append([]string{}, classLabels...), colorlessLabels...) {
			width = max(width, len(label))
		}
		for _, offer := range potionOffers {
			width = max(width, len(offer.potion.Name))
		}
		for _, offer := range relicOffers {
			width = max(width, len(offer.relic.Name))
		}

		// The name column is painted by rarity and laid out against the plain
		// labels the width was measured from — see core.PadTo.
		fmt.Println("  Cards:")
		for i, offer := range classOffers {
			name := core.PadTo(shopCardLabelPainted(offer.card), classLabels[i], width)
			fmt.Printf("    %2d. %s %3d gold — %s\n", option, name, g.shopAskingPrice(offer.price), cardOfferDesc(offer.card))
			cardOptions[option] = offer
			option++
		}

		fmt.Println("  Colorless:")
		for i, offer := range colorlessOffers {
			name := core.PadTo(shopCardLabelPainted(offer.card), colorlessLabels[i], width)
			fmt.Printf("    %2d. %s %3d gold — %s\n", option, name, g.shopAskingPrice(offer.price), cardOfferDesc(offer.card))
			cardOptions[option] = offer
			option++
		}

		fmt.Println("  Potions:")
		for _, offer := range potionOffers {
			painted := core.Paint(offer.potion.Rarity.Color(), offer.potion.Name)
			name := core.PadTo(painted, offer.potion.Name, width)
			fmt.Printf("    %2d. %s %3d gold — %s\n", option, name, g.shopAskingPrice(offer.price), core.NormalizeEnergy(offer.potion.Desc))
			potionOptions[option] = offer
			option++
		}

		if len(relicOffers) > 0 {
			fmt.Println("  Relics:")
			for _, offer := range relicOffers {
				name := core.PadTo(g.paintedRelicName(offer.relic.Name), offer.relic.Name, width)
				fmt.Printf("    %2d. %s %3d gold — %s\n", option, name, g.shopAskingPrice(offer.price), core.NormalizeEnergy(offer.relic.Desc))
				relicOptions[option] = offer
				option++
			}
		}

		// The merchant purges one card per visit, so the row disappears once it
		// has been used — it is not a shelf that restocks at a higher price.
		if !removalUsed {
			removeOption = option
			fmt.Printf("    %2d. %-*s %3d gold\n", removeOption, width, "Remove a card", g.shopRemovalCost())
			option++
		}
		leaveOption := option
		fmt.Printf("    %2d. Leave\n", leaveOption)

		choice := g.Read(uint8(leaveOption))
		if choice == keyQuit {
			return
		}
		if choice == leaveOption {
			fmt.Println("  You leave the shop.")
			return
		}

		if offer, ok := cardOptions[choice]; ok {
			if g.shopBuyCard(offer.card, g.shopAskingPrice(offer.price)) {
				next := classOffers[:0]
				for _, existing := range classOffers {
					if existing.card.Name != offer.card.Name {
						next = append(next, existing)
					}
				}
				classOffers = next

				nextColorless := colorlessOffers[:0]
				for _, existing := range colorlessOffers {
					if existing.card.Name != offer.card.Name {
						nextColorless = append(nextColorless, existing)
					}
				}
				colorlessOffers = nextColorless

				// The Courier refills the slot the sale emptied, on whichever
				// shelf it came off.
				if g.hasCourier() {
					if offer.colorless {
						if restock, ok := g.courierRestocksCard(g.catalog.ColorlessRewards(), true, colorlessOffers); ok {
							colorlessOffers = append(colorlessOffers, restock)
							fmt.Printf("  The Courier restocks: %s.\n", restock.card.Name)
						}
					} else if restock, ok := g.courierRestocksCard(g.shopCardPool(), false, classOffers); ok {
						classOffers = append(classOffers, restock)
						fmt.Printf("  The Courier restocks: %s.\n", restock.card.Name)
					}
				}
			}
			continue
		}

		if offer, ok := potionOptions[choice]; ok {
			if g.shopBuyPotion(offer.potion, g.shopAskingPrice(offer.price)) {
				next := potionOffers[:0]
				for _, existing := range potionOffers {
					if existing.potion.Name != offer.potion.Name {
						next = append(next, existing)
					}
				}
				potionOffers = next
				if g.hasCourier() {
					if restock, ok := g.courierRestocksPotion(potionOffers); ok {
						potionOffers = append(potionOffers, restock)
						fmt.Printf("  The Courier restocks: %s.\n", restock.potion.Name)
					}
				}
			}
			continue
		}

		if offer, ok := relicOptions[choice]; ok {
			if g.shopBuyRelic(offer.relic, g.shopAskingPrice(offer.price)) {
				next := relicOffers[:0]
				for _, existing := range relicOffers {
					if existing.relic.Name != offer.relic.Name {
						next = append(next, existing)
					}
				}
				relicOffers = next
				if g.hasCourier() {
					if restock, ok := g.courierRestocksRelic(relicOffers); ok {
						relicOffers = append(relicOffers, restock)
						fmt.Printf("  The Courier restocks: %s.\n", restock.relic.Name)
					}
				}
			}
			continue
		}

		if removeOption != 0 && choice == removeOption {
			if g.shopRemoveCard() {
				removalUsed = true
			}
		}
	}
}
