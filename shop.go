package main

import (
	"fmt"

	"github.com/qtbytes/slay_the_spire/core"
)

// shopCardOffer is a purchasable card entry in the merchant inventory.
type shopCardOffer struct {
	card  core.CardData
	price int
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

func (g *Game) shopRelicBasePrice() int {
	return 150
}

func (g *Game) shopPotionBasePrice() int {
	return 50
}

func (g *Game) shopPriceWithVariance(base int, percent int) int {
	if base <= 0 {
		return 0
	}
	if core.HasRelic(g.player.Relics, "Membership Card") {
		base /= 2
	}
	span := base * percent / 100
	if span <= 0 {
		return base
	}
	return base - span + g.rng.Intn(span*2+1)
}

func (g *Game) shopCardPrice(card core.CardData, colorless bool) int {
	return g.shopPriceWithVariance(g.shopCardBasePrice(card, colorless), 10)
}

func (g *Game) shopRelicPrice() int {
	return g.shopPriceWithVariance(g.shopRelicBasePrice(), 5)
}

func (g *Game) shopPotionPrice() int {
	return g.shopPriceWithVariance(g.shopPotionBasePrice(), 5)
}

func (g *Game) shopRemovalCost() int {
	if core.HasRelic(g.player.Relics, "Smiling Mask") {
		return 50
	}
	if g.player.ShopRemoveCost <= 0 {
		g.player.ShopRemoveCost = 75
	}
	return g.player.ShopRemoveCost
}

func (g *Game) shopCardPool() []core.CardData {
	if g.player == nil || g.player.Pool == nil {
		return nil
	}
	pool := make([]core.CardData, 0, len(g.player.Pool.Common)+len(g.player.Pool.Uncommon)+len(g.player.Pool.Rare))
	pool = append(pool, g.player.Pool.Common...)
	pool = append(pool, g.player.Pool.Uncommon...)
	pool = append(pool, g.player.Pool.Rare...)
	return pool
}

func (g *Game) shopRollCard(cards []core.CardData) (core.CardData, bool) {
	if len(cards) == 0 {
		return core.CardData{}, false
	}
	weights := []int{54, 37, 9}
	rarities := []core.Rarity{core.RarityCommon, core.RarityUncommon, core.RarityRare}
	target := rarities[core.WeightedIndex(g.rng, weights)]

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
	for len(offers) < count && len(used) < len(cards) {
		card, ok := g.shopRollCard(cards)
		if !ok {
			break
		}
		if used[card.Name] {
			continue
		}
		used[card.Name] = true
		offers = append(offers, shopCardOffer{
			card:  card,
			price: g.shopCardPrice(card, colorless),
		})
	}
	return offers
}

func (g *Game) shopRelicPool() []core.Relic {
	return []core.Relic{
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
	}
}

func (g *Game) shopGeneratePotionOffers(count int) []shopPotionOffer {
	pool := core.BasicPotionPool()
	offers := make([]shopPotionOffer, 0, count)
	used := make(map[string]bool)
	for len(offers) < count && len(used) < len(pool) {
		potion := pool[g.rng.Intn(len(pool))]
		if used[potion.Name] {
			continue
		}
		used[potion.Name] = true
		offers = append(offers, shopPotionOffer{
			potion: potion,
			price:  g.shopPotionPrice(),
		})
	}
	return offers
}

func (g *Game) shopGenerateRelicOffer() (shopRelicOffer, bool) {
	pool := g.shopRelicPool()
	if len(pool) == 0 {
		return shopRelicOffer{}, false
	}
	available := make([]core.Relic, 0, len(pool))
	for _, relic := range pool {
		if !core.HasRelic(g.player.Relics, relic.Name) {
			available = append(available, relic)
		}
	}
	if len(available) == 0 {
		return shopRelicOffer{}, false
	}
	relic := available[g.rng.Intn(len(available))]
	return shopRelicOffer{relic: relic, price: g.shopRelicPrice()}, true
}

func (g *Game) applyRelicPickupEffects(relic core.Relic) {
	switch relic.Name {
	case "Lee's Waffle":
		g.player.MAX_HP += 7
		g.player.HP = g.player.MAX_HP
		fmt.Printf("  Lee's Waffle raises your Max HP to %d and fully heals you.\n", g.player.MAX_HP)
	case "Strawberry":
		g.player.MAX_HP += 7
		g.player.HP += 7
		fmt.Printf("  Strawberry raises your Max HP to %d.\n", g.player.MAX_HP)
	case "Pear":
		g.player.MAX_HP += 10
		g.player.HP += 10
		fmt.Printf("  Pear raises your Max HP to %d.\n", g.player.MAX_HP)
	case "Mango":
		g.player.MAX_HP += 14
		g.player.HP += 14
		fmt.Printf("  Mango raises your Max HP to %d.\n", g.player.MAX_HP)
	case "Old Coin":
		g.player.Gold += 300
		fmt.Printf("  Old Coin grants 300 gold. (Gold: %d)\n", g.player.Gold)
	case "War Paint":
		skills := make([]int, 0, len(g.player.Deck))
		for i, c := range g.player.Deck {
			if c != nil && c.Type == core.TypeSkill && !c.Upgraded {
				skills = append(skills, i)
			}
		}
		for upgraded := 0; upgraded < 2 && len(skills) > 0; upgraded++ {
			choice := g.rng.Intn(len(skills))
			idx := skills[choice]
			g.UpgradeDeckCard(idx)
			skills = append(skills[:choice], skills[choice+1:]...)
		}
	case "Whetstone":
		attacks := make([]int, 0, len(g.player.Deck))
		for i, c := range g.player.Deck {
			if c != nil && c.Type == core.TypeAttack && !c.Upgraded {
				attacks = append(attacks, i)
			}
		}
		for upgraded := 0; upgraded < 2 && len(attacks) > 0; upgraded++ {
			choice := g.rng.Intn(len(attacks))
			idx := attacks[choice]
			g.UpgradeDeckCard(idx)
			attacks = append(attacks[:choice], attacks[choice+1:]...)
		}
	case "Dolly's Mirror":
		g.resolveDollysMirror()
	case "Orrery":
		g.resolveOrrery()
	}
}

func (g *Game) obtainRelic(relic core.Relic) {
	g.player.Relics = append(g.player.Relics, relic)
	g.applyRelicPickupEffects(relic)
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
	g.player.AddCard(core.NewCard(card, core.ResolveCardEffect(card.Name)))
	fmt.Printf("  Bought %s for %d gold. (Gold: %d)\n", card.Name, price, g.player.Gold)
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
	fmt.Printf("  Bought %s for %d gold. (Gold: %d)\n", potion.Name, price, g.player.Gold)
	return true
}

func (g *Game) toolboxGenerateOffers(count int) []core.CardData {
	if g.catalog == nil || len(g.catalog.Colorless) == 0 || count <= 0 {
		return nil
	}

	offers := make([]core.CardData, 0, count)
	used := make(map[string]bool)
	for len(offers) < count && len(used) < len(g.catalog.Colorless) {
		card := g.catalog.Colorless[g.rng.Intn(len(g.catalog.Colorless))]
		if used[card.Name] {
			continue
		}
		used[card.Name] = true
		offers = append(offers, card)
	}
	return offers
}

func (g *Game) resolveToolbox() {
	if g.catalog == nil || len(g.catalog.Colorless) == 0 {
		return
	}

	offers := g.toolboxGenerateOffers(3)
	if len(offers) == 0 {
		return
	}

	fmt.Println("  Toolbox offers a Colorless card:")
	for i, card := range offers {
		fmt.Printf("    %d. %s [%d] %s\n", i+1, card.Name, card.Cost, card.Desc)
	}
	choice := g.Read(uint8(len(offers)))
	card := core.NewCard(offers[choice-1], core.ResolveCardEffect(offers[choice-1].Name))
	g.AddCardToHand(card)
	fmt.Printf("  Toolbox adds %s to your hand.\n", card.Name)
	g.player.ToolboxPending = false
}

func (g *Game) resolveDollysMirror() {
	if len(g.player.Deck) == 0 {
		fmt.Println("  Dolly's Mirror finds no card to copy.")
		return
	}

	fmt.Println("  Dolly's Mirror: choose a card to duplicate:")
	for i, c := range g.player.Deck {
		name := c.Name
		if c.Upgraded {
			name += "+"
		}
		fmt.Printf("    %d. %s\n", i+1, name)
	}
	choice := g.Read(uint8(len(g.player.Deck)))
	copyCard := g.player.Deck[choice-1].Clone()
	g.player.AddCard(copyCard)
	fmt.Printf("  Dolly's Mirror duplicates %s.\n", copyCard.Name)
}

func (g *Game) resolveOrrery() {
	if g.player == nil || g.player.Pool == nil {
		return
	}

	fmt.Println("  Orrery reveals 5 cards to add to your deck:")
	for range 5 {
		rewards := g.player.GenCardReward(g.rng, 3)
		if len(rewards) == 0 {
			return
		}
		for i, c := range rewards {
			fmt.Printf("    %d. %s [%d] %s\n", i+1, c.Name, c.Cost, c.Desc)
		}
		choice := g.Read(uint8(len(rewards)))
		card := rewards[choice-1]
		g.player.AddCard(core.NewCard(card, core.ResolveCardEffect(card.Name)))
		fmt.Printf("  Orrery adds %s to your deck.\n", card.Name)
	}
}

func (g *Game) shopBuyRelic(relic core.Relic, price int) bool {
	if g.player.Gold < price {
		fmt.Printf("  Need %d gold, have %d.\n", price, g.player.Gold)
		return false
	}
	g.player.Gold -= price
	g.shopApplyRelic(relic)
	fmt.Printf("  Bought %s for %d gold. (Gold: %d)\n", relic.Name, price, g.player.Gold)
	return true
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

	fmt.Printf("\n  Remove a card for %d gold:\n", cost)
	for i, c := range g.player.Deck {
		name := c.Name
		if c.Upgraded {
			name += "+"
		}
		fmt.Printf("    %d. %s\n", i+1, name)
	}
	choice := g.Read(uint8(len(g.player.Deck)))
	removed := g.player.Deck[choice-1]
	g.player.Deck = append(g.player.Deck[:choice-1], g.player.Deck[choice:]...)
	g.player.Gold -= cost
	if core.HasRelic(g.player.Relics, "Smiling Mask") {
		g.player.ShopRemoveCost = 50
	} else {
		if g.player.ShopRemoveCost <= 0 {
			g.player.ShopRemoveCost = 75
		}
		g.player.ShopRemoveCost += 25
	}
	fmt.Printf("  Removed %s for %d gold. (Gold: %d)\n", removed.Name, cost, g.player.Gold)
	return true
}

// runShop runs a minimal merchant with cards, colorless cards, one relic, and card removal.
func (g *Game) runShop() {
	fmt.Println("\n  ── Shop ──")
	fmt.Printf("  %v │ Gold %d\n", g.player, g.player.Gold)

	if g.catalog == nil {
		fmt.Println("  The merchant shrugs. (No catalog loaded.)")
		return
	}

	classOffers := g.shopGenerateCardOffers(g.shopCardPool(), 3, false)
	colorlessOffers := g.shopGenerateCardOffers(g.catalog.Colorless, 2, true)
	potionOffers := g.shopGeneratePotionOffers(3)
	relicOffer, hasRelic := g.shopGenerateRelicOffer()

	for {
		fmt.Printf("\n  Gold: %d\n", g.player.Gold)
		option := uint(1)
		cardOptions := make(map[uint]shopCardOffer)
		potionOptions := make(map[uint]shopPotionOffer)
		relicOptions := make(map[uint]shopRelicOffer)
		removeOption := uint(0)

		fmt.Println("  Cards:")
		for _, offer := range classOffers {
			fmt.Printf("    %d. %-24s %3d gold — %s\n", option, offer.card.Name, offer.price, offer.card.Desc)
			cardOptions[option] = offer
			option++
		}

		fmt.Println("  Colorless:")
		for _, offer := range colorlessOffers {
			fmt.Printf("    %d. %-24s %3d gold — %s\n", option, offer.card.Name, offer.price, offer.card.Desc)
			cardOptions[option] = offer
			option++
		}

		fmt.Println("  Potions:")
		for _, offer := range potionOffers {
			fmt.Printf("    %d. %-24s %3d gold — %s\n", option, offer.potion.Name, offer.price, offer.potion.Desc)
			potionOptions[option] = offer
			option++
		}

		if hasRelic {
			fmt.Println("  Relic:")
			fmt.Printf("    %d. %-24s %3d gold — %s\n", option, relicOffer.relic.Name, relicOffer.price, relicOffer.relic.Desc)
			relicOptions[option] = relicOffer
			option++
		}

		removeOption = option
		fmt.Printf("    %d. Remove a card            %3d gold\n", removeOption, g.shopRemovalCost())
		fmt.Printf("    %d. Leave\n", removeOption+1)

		choice := g.Read(uint8(removeOption + 1))
		if choice == removeOption+1 {
			fmt.Println("  You leave the shop.")
			return
		}

		if offer, ok := cardOptions[choice]; ok {
			if g.shopBuyCard(offer.card, offer.price) {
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
			}
			continue
		}

		if offer, ok := potionOptions[choice]; ok {
			if g.shopBuyPotion(offer.potion, offer.price) {
				next := potionOffers[:0]
				for _, existing := range potionOffers {
					if existing.potion.Name != offer.potion.Name {
						next = append(next, existing)
					}
				}
				potionOffers = next
			}
			continue
		}

		if offer, ok := relicOptions[choice]; ok {
			if g.shopBuyRelic(offer.relic, offer.price) {
				hasRelic = false
			}
			continue
		}

		if choice == removeOption {
			g.shopRemoveCard()
		}
	}
}
