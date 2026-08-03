package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

func (g *Game) relicPotionHealAmount() int {
	if g == nil || g.player == nil {
		return 0
	}
	if core.HasRelic(g.player.Relics, "Toy Ornithopter") {
		return 5
	}
	return 0
}

func (g *Game) CurrentPotions() []core.Potion {
	if g == nil || g.player == nil {
		return nil
	}
	return g.player.Potions
}

// maxPotionSlots is the potion belt capacity: 3, plus 2 with the Potion Belt relic.
func (g *Game) maxPotionSlots() int {
	slots := 3
	if g != nil && g.player != nil && core.HasRelic(g.player.Relics, "Potion Belt") {
		slots += 2
	}
	return slots
}

func (g *Game) PotionSummary() string {
	slots := g.maxPotionSlots()
	potions := g.CurrentPotions()

	parts := make([]string, 0, len(potions))
	for _, potion := range potions {
		if potion.Name == "" {
			continue
		}
		parts = append(parts, potion.Name)
	}
	if len(parts) == 0 {
		return fmt.Sprintf("0/%d", slots)
	}
	return fmt.Sprintf("%d/%d [%s]", len(potions), slots, strings.Join(parts, ", "))
}

// AddPotion adds a potion to the belt, offering the swap when it is full, and
// reports whether the potion ended up on it.
func (g *Game) AddPotion(potion core.Potion) bool {
	taken, _ := g.addPotion(potion)
	return taken
}

// potionOffer is what became of a potion offered to a full belt. Skipping and
// backing out are the same for the belt and not for whoever was holding the
// potion out: a reward screen keeps what was set aside and drops what was given
// up, which is the difference between the two keys that answer the prompt.
type potionOffer int

const (
	potionTaken potionOffer = iota
	potionSkipped
	potionSetAside
)

// addPotion is AddPotion with the extra bit a reward screen needs: whether the
// offer still stands.
func (g *Game) addPotion(potion core.Potion) (taken bool, offerStands bool) {
	if g == nil || g.player == nil || potion.Name == "" {
		return false, false
	}
	if core.HasRelic(g.player.Relics, "Sozu") {
		fmt.Printf("  Sozu drains the %s away.\n", potion.Name)
		return false, false
	}
	if len(g.player.Potions) >= g.maxPotionSlots() {
		switch g.offerPotionSwap(potion) {
		case potionTaken:
			return true, false
		case potionSetAside:
			return false, true
		default:
			return false, false
		}
	}
	g.player.Potions = append(g.player.Potions, potion)
	fmt.Printf("  Obtained potion: %v.\n", potion)
	return true, false
}

// claimPotionReward hands a reward potion over and reports whether the reward is
// spent by it.
//
// Skipping the swap spends it: the potion was given up, and the screen has
// nothing left to offer. Backing out does not — the potion goes back on the
// screen, to be claimed once something else there has freed a slot, or left
// behind with everything else unclaimed at the end. A Sozu draining it is
// neither: the relic takes the potion whatever the player wanted.
func (g *Game) claimPotionReward(potion core.Potion) (spent bool) {
	if g == nil || g.player == nil {
		return true
	}
	_, offerStands := g.addPotion(potion)
	return !offerStands
}

// offerPotionSwap prompts the player to discard a held potion to make room for
// incoming, and reports what they did about it.
//
// The last row and Esc are two answers rather than one. The row gives the potion
// up — it is the Skip every reward screen offers, and it means "no, not this
// one" — while Esc backs out of the prompt without answering it, which leaves
// the potion wherever it was offered from.
func (g *Game) offerPotionSwap(incoming core.Potion) potionOffer {
	fmt.Printf("  Potion belt is full. Discard a potion to make room for %s?\n", incoming.Name)
	for i, potion := range g.player.Potions {
		fmt.Printf("    %d. Discard %s\n", i+1, potion.Name)
	}
	skip := len(g.player.Potions) + 1
	fmt.Printf("    %d. Skip (give up the %s)\n", skip, incoming.Name)

	choice := int(g.ReadCancellable(uint8(skip)))
	switch {
	case choice == 0:
		fmt.Printf("  Left the %s where it was.\n", incoming.Name)
		return potionSetAside
	case choice < 1 || choice > len(g.player.Potions):
		fmt.Printf("  Gave up the %s.\n", incoming.Name)
		return potionSkipped
	}
	discarded := g.player.Potions[choice-1]
	g.player.Potions[choice-1] = incoming
	fmt.Printf("  Discarded %s and obtained %v.\n", discarded.Name, incoming)
	return potionTaken
}

// presentPotionRewards opens a reward screen holding potions: each row claims
// one, and the screen can be walked away from with any of them still on it.
//
// This is what separates potions that are *offered* from potions that are
// *given*. A blessing or an event that hands you one pours it straight into the
// belt and asks what to discard when there is no room; a reward screen shows
// what is there and lets you take none of it. The Lab is the second kind — three
// potions on a shelf, and a full belt is a reason to leave them where they are
// rather than a prompt to throw something away.
//
// A headless game answers no menu, so it claims what it can, the way the combat
// reward screen resolves itself without input.
func (g *Game) presentPotionRewards(header string, potions []core.Potion) {
	if g == nil || g.player == nil || len(potions) == 0 {
		return
	}
	remaining := append([]core.Potion(nil), potions...)

	if g.testNoInput {
		for _, potion := range remaining {
			g.AddPotion(potion)
		}
		return
	}

	for len(remaining) > 0 {
		fmt.Println(header)
		for i, potion := range remaining {
			fmt.Printf("    %d. Claim %s — %s\n", i+1,
				core.Paint(potion.Rarity.Color(), potion.Name), core.NormalizeEnergy(potion.Desc))
		}
		leave := len(remaining) + 1
		fmt.Printf("    %d. Leave\n", leave)

		choice := int(g.Read(uint8(leave)))
		if choice < 1 || choice >= leave {
			fmt.Println("  You leave the rest of the potions behind.")
			return
		}
		// A potion the belt could not take is off the screen too — given up at the
		// swap prompt, or drained by a Sozu. Only backing out of that prompt
		// leaves the offer standing, which is what claimPotionReward reports.
		if g.claimPotionReward(remaining[choice-1]) {
			remaining = append(remaining[:choice-1], remaining[choice:]...)
		}
	}
}

// discardPotionFromBelt pours one potion out, chosen from the belt.
//
// A potion you will not drink still takes a slot, and the slot is worth more
// than the potion the moment something you do want is offered — a combat drop, a
// shop shelf, the Lab's. Drinking a Fire Potion into a corpse to make room is
// not what the belt is for, so the belt can be emptied deliberately.
//
// read is the caller's own: the map's menu is opened from inside another prompt
// and must read a single digit (see readSingleDigit), while the combat menu is
// free to take two. Nothing is poured out when the read answers no row, which is
// what a headless game answers — a prompt that destroys something is not one to
// resolve on the player's behalf.
func (g *Game) discardPotionFromBelt(read func(limit uint8) uint) {
	if g == nil || g.player == nil || len(g.player.Potions) == 0 {
		return
	}
	fmt.Println("  Pour out which potion?")
	for i, potion := range g.player.Potions {
		fmt.Printf("    %d. %s\n", i+1, potion)
	}
	cancel := len(g.player.Potions) + 1
	fmt.Printf("    %d. Cancel\n", cancel)

	choice := int(read(uint8(cancel)))
	if choice < 1 || choice > len(g.player.Potions) {
		return
	}
	potion := g.player.Potions[choice-1]
	if !g.RemovePotionAt(choice - 1) {
		return
	}
	fmt.Printf("  You pour out the %s. (%s)\n", potion.Name, g.PotionSummary())
}

// RemovePotionAt takes the potion at idx off the belt and says nothing about it.
// What became of it is the caller's to say: drunk, given away, poured out to
// make room for a better one — "removed" is none of those.
func (g *Game) RemovePotionAt(idx int) bool {
	if g == nil || g.player == nil {
		return false
	}
	next, ok := core.RemovePotionAt(g.player.Potions, idx)
	if !ok {
		return false
	}
	g.player.Potions = next
	return true
}

// potionPool is every potion this run can find: the whole list, minus the
// potions that belong to another character.
func (g *Game) potionPool() []core.Potion {
	if g == nil || g.player == nil {
		return core.BasicPotionPool()
	}
	return core.PotionsForClass(core.BasicPotionPool(), g.player.Name)
}

// rollWeightedPotion rolls a potion at the 65/25/10 tier odds — what a combat
// drop, the merchant's shelf and an Entropic Brew hand over.
func (g *Game) rollWeightedPotion() core.Potion {
	if g == nil || g.rng == nil {
		return core.Potion{}
	}
	return core.RandomPotionFrom(g.rng, g.potionPool())
}

// rollUniformPotion rolls a potion ignoring the tiers, which is how the Cauldron,
// Tiny House and the events that hand one over do it (global_statistics.md names
// those as the exceptions to the rarity odds).
func (g *Game) rollUniformPotion() core.Potion {
	if g == nil || g.rng == nil {
		return core.Potion{}
	}
	return core.UniformPotionFrom(g.rng, g.potionPool())
}

// What a combat's potion drop is worth, from global_statistics.md: every act
// opens at 40%, a combat that drops one takes 10% off, and a combat that does
// not puts 10% back on.
//
// Both ends are real states and are meant to be reachable. Four potions in a row
// walks the chance down to nothing, and the fight after that is dry for certain
// — which is the half of the rule that was missing while a zero chance was being
// read as an uninitialised one and quietly reset to 40.
const (
	potionDropChanceStart = 40
	potionDropChanceStep  = 10
	potionDropChanceMax   = 100
)

func (g *Game) rollCombatPotionReward(force bool) (core.Potion, bool) {
	if g == nil || g.rng == nil {
		return core.Potion{}, false
	}
	if !force && g.rng.Intn(100) >= g.potionDropChance {
		g.potionDropChance = min(g.potionDropChance+potionDropChanceStep, potionDropChanceMax)
		return core.Potion{}, false
	}
	g.potionDropChance = max(g.potionDropChance-potionDropChanceStep, 0)
	potion := g.rollWeightedPotion()
	if potion.Name == "" {
		return core.Potion{}, false
	}
	return potion, true
}

func (g *Game) randomPotionOffers(count int) []core.Potion {
	if g == nil || g.rng == nil || count <= 0 {
		return nil
	}
	pool := g.potionPool()
	if len(pool) == 0 {
		return nil
	}

	offers := make([]core.Potion, 0, count)
	used := make(map[string]bool, count)
	for len(offers) < count && len(used) < len(pool) {
		potion := pool[g.rng.Intn(len(pool))]
		if used[potion.Name] {
			continue
		}
		used[potion.Name] = true
		offers = append(offers, potion)
	}
	return offers
}

func (g *Game) choosePotionOffer(prompt string, offers []core.Potion, allowSkip bool) int {
	if len(offers) == 0 {
		return -1
	}
	fmt.Println(prompt)
	for i, potion := range offers {
		fmt.Printf("    %d. %s\n", i+1, potion)
	}
	limit := len(offers)
	read := g.Read
	if allowSkip {
		limit++
		fmt.Printf("    %d. Skip\n", limit)
		read = g.ReadCancellable
	}
	choice := int(read(uint8(limit))) - 1
	if allowSkip && (choice == len(offers) || choice < 0) {
		return -1
	}
	return choice
}

func (g *Game) choosePotionFromInventory(prompt string, allowSkip bool) int {
	if g == nil || g.player == nil || len(g.player.Potions) == 0 {
		return -1
	}
	fmt.Println(prompt)
	for i, potion := range g.player.Potions {
		fmt.Printf("    %d. %s\n", i+1, potion)
	}
	limit := len(g.player.Potions)
	read := g.Read
	if allowSkip {
		limit++
		fmt.Printf("    %d. Skip\n", limit)
		read = g.ReadCancellable
	}
	choice := int(read(uint8(limit))) - 1
	if allowSkip && (choice == len(g.player.Potions) || choice < 0) {
		return -1
	}
	return choice
}

// potionUsableOutsideCombat reports whether a potion can be used on the map /
// rest sites: the Blood Potion's healing, Fruit Juice's Max HP and an Entropic
// Brew's refill are worth having between fights. Every other potion is
// combat-only, and the Fairy in a Bottle is never drunk at all.
func potionUsableOutsideCombat(name string) bool {
	switch name {
	case "Blood Potion", "Fruit Juice", "Entropic Brew":
		return true
	}
	return false
}

// hasOutOfCombatPotion reports whether any held potion can be used on the map.
// Whether it is worth using is the player's call: a Blood Potion drunk at full
// HP is a potion thrown away, but so is one held to the end of the run, and it
// is not the game's business to hide the option.
func (g *Game) hasOutOfCombatPotion() bool {
	if g == nil || g.player == nil {
		return false
	}
	for _, p := range g.player.Potions {
		if potionUsableOutsideCombat(p.Name) {
			return true
		}
	}
	return false
}

// useOutOfCombatPotion lets the player pick and drink a map-usable potion.
//
// The whole belt is listed, not only what can be drunk here. Two reasons: the
// numbers then are the belt's own, the same ones the combat menu uses, and a
// potion being carried for the next fight is worth seeing while deciding whether
// to drink another. The ones the map will not take are dimmed and say why, and
// picking one is answered rather than ignored — which is how the hand treats a
// card it will not play.
// A belt holding nothing the map will take still opens: pouring one out is
// something that can be done here, and is most worth doing exactly then — the
// three combat potions being carried are the ones with no room for the fourth.
func (g *Game) useOutOfCombatPotion() {
	if len(g.player.Potions) == 0 {
		fmt.Println("  You have no potions.")
		return
	}
	fmt.Println("  Use a potion:")
	for i, potion := range g.player.Potions {
		if potionUsableOutsideCombat(potion.Name) {
			fmt.Printf("    %d. %s\n", i+1, potion)
			continue
		}
		row := fmt.Sprintf("%d. %s  (in combat only)", i+1, potion)
		fmt.Printf("    %s\n", core.Paint(core.UnavailableColor, row))
	}
	discard := len(g.player.Potions) + 1
	fmt.Printf("    %d. Pour one out — free a slot\n", discard)
	cancel := discard + 1
	fmt.Printf("    %d. Cancel\n", cancel)

	// One digit only: this menu is reached with 'v' from whatever prompt is
	// waiting, and must not feed a digit into that prompt's own numbering. Esc
	// answers the Cancel row.
	choice := int(g.readSingleDigitCancellable(uint8(cancel)))
	if choice == discard {
		g.discardPotionFromBelt(g.readSingleDigitCancellable)
		return
	}
	if choice < 1 || choice > len(g.player.Potions) {
		return
	}
	// usePotion answers a potion the map will not take, by name and with the
	// reason, so a dimmed row picked by mistake is told what it is.
	g.usePotion(choice-1, false)
}

// fairyRevivePercent is the share of Max HP a Fairy in a Bottle stands the player
// back up on.
const fairyRevivePercent = 30

// fairyInABottleRevive spends a Fairy in a Bottle to stand the player back up
// instead of dying. It is wired into core's SurviveLethalDamage as the player's
// SurviveLethal hook, so every path that can take the last HP off goes through
// it — and it runs before the Lizard Tail, being the cheaper save of the two.
//
// It is a heal, so Mark of the Bloom refuses it and a Magic Flower makes it worth
// more, exactly as they treat the tail's.
func (g *Game) fairyInABottleRevive() bool {
	if g == nil || g.player == nil {
		return false
	}
	idx := -1
	for i, p := range g.player.Potions {
		if p.Name == "Fairy in a Bottle" {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	if g.player.RefusesHealing() {
		fmt.Println("  Mark of the Bloom refuses the Fairy's healing.")
		return false
	}
	// Sacred Bark doubles the share of Max HP the Fairy brings back.
	revive := g.player.ScaleCombatHealing(int(g.player.MAX_HP) * fairyRevivePercent * g.potionPotency() / 100)
	g.player.HP = min(g.player.MAX_HP, uint(max(1, revive)))
	g.player.Potions = append(g.player.Potions[:idx], g.player.Potions[idx+1:]...)
	fmt.Printf("  The Fairy in a Bottle empties itself — you stand back up at %d/%d HP.\n",
		g.player.HP, g.player.MAX_HP)
	return true
}

// potionPotency is the multiplier Sacred Bark applies to everything a potion
// does: damage, Block, buff stacks, healing, cards drawn or offered.
func (g *Game) potionPotency() int {
	if g != nil && g.player != nil && core.HasRelic(g.player.Relics, "Sacred Bark") {
		return 2
	}
	return 1
}

func (g *Game) usePotion(idx int, inCombat bool) bool {
	if g == nil || g.player == nil || idx < 0 || idx >= len(g.player.Potions) {
		return false
	}

	potion := g.player.Potions[idx]
	if !inCombat && !potionUsableOutsideCombat(potion.Name) {
		fmt.Printf("  %s can only be used in combat.\n", potion.Name)
		return false
	}
	used := false
	// Sacred Bark doubles every number a potion produces.
	potency := g.potionPotency()
	if potency > 1 {
		fmt.Println("  Sacred Bark doubles the potion's effect.")
	}

	switch potion.Name {
	case "Blessing of the Forge":
		// The same upgrade Armaments+ makes: for this combat only, and only over
		// the cards an upgrade would do something to.
		upgraded := 0
		for _, c := range g.player.Hand {
			if core.CanUpgradeForCombat(c) {
				c.UpgradeForCombat()
				upgraded++
			}
		}
		if upgraded == 0 {
			fmt.Println("  Nothing in your hand can be upgraded.")
			return false
		}
		fmt.Printf("  Blessing of the Forge upgrades %d card(s) in your hand for this combat.\n", upgraded)
		used = true

	case "Block Potion":
		block := 12 * potency
		fmt.Printf("  Block Potion grants %d Block.\n", block)
		g.player.GainRawBlock(uint(block))
		used = true

	case "Blood Potion":
		g.Heal(max(1, int(g.player.MAX_HP)/5*potency)) // heal 20% of Max HP
		used = true

	case "Dexterity Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffDexterity, 2*potency)
		fmt.Printf("  Dexterity Potion grants %d Dexterity.\n", 2*potency)
		used = true

	case "Energy Potion":
		g.GainEnergy(2 * potency)
		used = true

	case "Explosive Potion":
		fmt.Printf("  Explosive Potion deals %d damage to all enemies.\n", 10*potency)
		for _, foe := range g.foes {
			g.dealRawDamageToEnemy(&foe.Combatant, 10*potency)
		}
		g.queueSplits()
		g.removeDead()
		used = true

	case "Fear Potion":
		target := g.chooseTarget()
		if target == nil {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		g.player.ApplyBuff(target, core.BuffVulnerable, 3*potency)
		fmt.Printf("  Fear Potion applies %d Vulnerable to %s.\n", 3*potency, target.Name)
		used = true

	case "Fire Potion":
		target := g.chooseTarget()
		if target == nil {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		fmt.Printf("  Fire Potion deals %d damage to %s.\n", 20*potency, target.Name)
		g.dealRawDamageToEnemy(target, 20*potency)
		g.queueSplits()
		g.removeDead()
		used = true

	case "Flex Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffStrength, 5*potency)
		fmt.Printf("  Flex Potion grants %d Strength this turn.\n", 5*potency)
		g.player.OweStatLoss(core.BuffStrength, 5*potency)
		used = true

	case "Speed Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffDexterity, 5*potency)
		fmt.Printf("  Speed Potion grants %d Dexterity this turn.\n", 5*potency)
		g.player.OweStatLoss(core.BuffDexterity, 5*potency)
		used = true

	case "Ancient Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffArtifact, 1*potency)
		fmt.Printf("  Ancient Potion grants %d Artifact.\n", 1*potency)
		used = true

	case "Distilled Chaos":
		// The top cards play themselves, in the order the pile hands them over,
		// and go to the discard like any card played. A fight that ends part-way
		// through stops the rest.
		played := 0
		for range 3 * potency {
			if len(g.player.DrawPile) == 0 {
				break
			}
			top := g.player.DrawPile[len(g.player.DrawPile)-1]
			if top != nil {
				fmt.Printf("  Distilled Chaos plays %s.\n", cardMenuName(top))
			}
			g.PlayTopDrawCardDirect(false)
			played++
			if len(g.foes) == 0 || g.player.HP == 0 {
				break
			}
		}
		if played == 0 {
			fmt.Println("  Your draw pile is empty.")
			return false
		}
		used = true

	case "Duplication Potion":
		g.player.AddPower(core.PowerDuplication, potency)
		if potency > 1 {
			fmt.Printf("  Duplication Potion: your next %d cards are played twice this turn.\n", potency)
		} else {
			fmt.Println("  Duplication Potion: your next card is played twice this turn.")
		}
		used = true

	case "Elixir":
		// Any number of cards, and nothing is forced: skipping the prompt leaves
		// the hand alone and the potion undrunk.
		if len(g.player.Hand) == 0 {
			fmt.Println("  You have no cards to exhaust.")
			return false
		}
		picks := g.ChooseCardsFromHand("Choose a card to exhaust (Skip to keep the rest):", len(g.player.Hand))
		if len(picks) == 0 {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		// Descending, so an exhaust cannot shift the index of one still to come.
		slices.SortFunc(picks, func(a, b int) int { return b - a })
		for _, idx := range picks {
			g.ExhaustHandCard(idx)
		}
		used = true

	case "Essence of Steel":
		g.player.AddPower(core.PowerPlatedArmor, 4*potency)
		fmt.Printf("  Essence of Steel grants %d Plated Armor.\n", 4*potency)
		used = true

	case "Gambler's Brew":
		if len(g.player.Hand) == 0 {
			fmt.Println("  You have no cards to discard.")
			return false
		}
		picks := g.ChooseCardsFromHand("Choose a card to discard (Skip to keep the rest):", len(g.player.Hand))
		if len(picks) == 0 {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		discarded := g.discardHandCards(picks)
		if len(discarded) == 0 {
			return false
		}
		names := make([]string, 0, len(discarded))
		for _, c := range discarded {
			names = append(names, cardMenuName(c))
		}
		fmt.Printf("  Gambler's Brew discards %s.\n", strings.Join(names, ", "))
		g.drawCards(len(discarded))
		used = true

	case "Liquid Bronze":
		g.player.AddPower(core.PowerThorns, 3*potency)
		fmt.Printf("  Liquid Bronze grants %d Thorns.\n", 3*potency)
		used = true

	case "Liquid Memories":
		if len(g.player.DiscardPile) == 0 {
			fmt.Println("  Your discard pile is empty.")
			return false
		}
		// Sacred Bark remembers one card more.
		for range potency {
			if len(g.player.DiscardPile) == 0 {
				break
			}
			pick := g.ChooseCardFromSlice("  Choose a card to return to your hand:", g.player.DiscardPile, true)
			if pick < 0 {
				break
			}
			card := g.player.DiscardPile[pick]
			g.player.DiscardPile = append(g.player.DiscardPile[:pick], g.player.DiscardPile[pick+1:]...)
			if card == nil {
				continue
			}
			card.SetTempCost(0)
			g.AddCardToHand(card)
			fmt.Printf("  Liquid Memories returns %s to your hand, free this turn.\n", cardMenuName(card))
			used = true
		}
		if !used {
			fmt.Println("  Cancelled potion use.")
			return false
		}

	case "Regen Potion":
		g.player.AddPower(core.PowerRegeneration, 5*potency)
		fmt.Printf("  Regen Potion grants %d Regeneration.\n", 5*potency)
		used = true

	case "Cultist Potion":
		// No turn of grace: the Strength lands at the end of the turn it is drunk
		// on, which is what separates the potion from a Cultist's Incantation.
		g.player.ApplyRitual(1*potency, false)
		fmt.Printf("  Cultist Potion grants %d Ritual.\n", 1*potency)
		used = true

	case "Heart of Iron":
		g.player.AddPower(core.PowerMetallicize, 6*potency)
		fmt.Printf("  Heart of Iron grants %d Metallicize.\n", 6*potency)
		used = true

	case "Snecko Oil":
		g.drawCards(5 * potency)
		randomized := 0
		for _, c := range g.player.Hand {
			if c == nil {
				continue
			}
			// Same roll Snecko Eye makes on every draw, but on the hand as it
			// stands and for the rest of the combat.
			c.RandomizeCostForCombat(g.rng.Intn(4))
			randomized++
		}
		fmt.Printf("  Snecko Oil randomizes the cost of %d card(s) in your hand.\n", randomized)
		used = true

	case "Smoke Bomb":
		if g.inBossCombat {
			fmt.Println("  There is no slipping away from a boss.")
			return false
		}
		fmt.Println("  The Smoke Bomb bursts.")
		g.escapedCombat = true
		used = true

	case "Fruit Juice":
		g.raiseMaxHP(5 * potency)
		fmt.Printf("  Fruit Juice raises your Max HP to %d.\n", g.player.MAX_HP)
		used = true

	case "Entropic Brew":
		// The brew's own slot is freed by drinking it, so it counts as one of the
		// empty ones it fills. The brews go straight onto the belt rather than
		// through AddPotion: there is no room to prompt about, and a Sozu could
		// never have let this potion in to begin with.
		room := g.maxPotionSlots() - len(g.player.Potions) + 1
		brewed := make([]string, 0, room)
		for range room {
			p := g.rollWeightedPotion()
			if p.Name == "" {
				break
			}
			g.player.Potions = append(g.player.Potions, p)
			brewed = append(brewed, p.Name)
		}
		if len(brewed) == 0 {
			fmt.Println("  There is nothing to brew.")
			return false
		}
		fmt.Printf("  Entropic Brew fills your belt: %s.\n", strings.Join(brewed, ", "))
		used = true

	case "Fairy in a Bottle":
		// The one potion that is never drunk: it empties itself the moment the
		// player would die. See fairyInABottleRevive.
		fmt.Println("  The Fairy in a Bottle cannot be drunk — it empties itself if you would die.")
		return false

	case "Strength Potion":
		g.player.ApplyBuff(&g.player.Combatant, core.BuffStrength, 2*potency)
		fmt.Printf("  Strength Potion grants %d Strength.\n", 2*potency)
		used = true

	case "Swift Potion":
		g.drawCards(3 * potency)
		used = true

	case "Weak Potion":
		target := g.chooseTarget()
		if target == nil {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		g.player.ApplyBuff(target, core.BuffWeak, 3*potency)
		fmt.Printf("  Weak Potion applies %d Weak to %s.\n", 3*potency, target.Name)
		used = true

	// The four potions that conjure a card: one type each, chosen from three.
	case "Attack Potion", "Power Potion", "Skill Potion", "Colorless Potion":
		var offers []*core.Card
		switch potion.Name {
		case "Attack Potion":
			offers = distinctCardOffers(cardPotionOffers, g.RandomAttackCard)
		case "Colorless Potion":
			offers = distinctCardOffers(cardPotionOffers, g.RandomColorlessCard)
		case "Power Potion":
			offers = distinctCardOffers(cardPotionOffers, g.RandomPowerCard)
		case "Skill Potion":
			offers = distinctCardOffers(cardPotionOffers, g.RandomSkillCard)
		}
		// Free for the turn, and priced that way on the menu below: what the
		// potion is promising is visible before the pick, not after it.
		for _, c := range offers {
			c.SetTempCost(0)
		}
		if len(offers) == 0 {
			fmt.Println("  No valid cards were generated.")
			return false
		}

		// One choice out of the three, however potent the potion: Sacred Bark
		// doubles the card that is handed over, not the pick. Skipping the menu
		// leaves the potion on the belt.
		fmt.Printf("  Choose 1 of %d cards from %s:\n", len(offers), potion.Name)
		for i, c := range offers {
			name := c.Name
			desc := c.Desc
			if c.Upgraded {
				name += "+"
				desc = c.DescPlus
			}
			fmt.Printf("    %d. [%s] %-20s %s\n", i+1, formatCost(c.EffectiveCost()), name, desc)
		}
		fmt.Printf("    %d. Skip\n", len(offers)+1)

		pick := int(g.Read(uint8(len(offers)+1))) - 1
		if pick < 0 || pick >= len(offers) {
			fmt.Println("  Cancelled potion use.")
			return false
		}
		chosen := offers[pick]
		for copies := 0; copies < potency; copies++ {
			// Each copy is its own card — the second is a clone, so playing one
			// does not disturb the other. The temp cost is copied with it.
			card := chosen
			if copies > 0 {
				card = chosen.Clone()
			}
			g.AddCardToHand(card)
			fmt.Printf("  %s adds %s to your hand.\n", potion.Name, cardMenuName(card))
		}
		used = true

	default:
		if strings.HasSuffix(potion.Name, "Potion") {
			fmt.Printf("  %s has no combat effect implemented yet.\n", potion.Name)
		} else {
			fmt.Println("  That potion has no combat effect implemented yet.")
		}
		return false
	}

	if !used {
		return false
	}

	if heal := g.relicPotionHealAmount(); heal > 0 {
		g.Heal(heal)
		fmt.Printf("  Toy Ornithopter heals %d HP.\n", heal)
	}

	// Named from the potion read before the belt was touched — removing by index
	// and then reading that index back names whatever slid into the gap, which
	// is how using the second of three potions announced the third.
	g.RemovePotionAt(idx)
	fmt.Printf("  (%s used.)\n", potion.Name)
	return true
}

// cardPotionOffers is how many cards the conjuring potions lay out to choose
// between.
const cardPotionOffers = 3

// distinctCardOffers rolls up to n cards with roll and refuses repeats. Three
// rolls of the same pool used to be taken as three offers, so a menu could list
// one card twice and ask the player to choose between it and itself.
//
// The pool has no memory, so a repeat is answered by rolling again rather than
// by taking the pool apart. The budget bounds that; a pool too small to fill the
// menu simply fills less of it, which every caller already handles by printing
// however many offers it was given.
func distinctCardOffers(n int, roll func() *core.Card) []*core.Card {
	if n <= 0 || roll == nil {
		return nil
	}
	offers := make([]*core.Card, 0, n)
	seen := make(map[string]bool, n)
	for tries := 0; len(offers) < n && tries < n*8; tries++ {
		card := roll()
		if card == nil {
			// An empty pool: rolling again will not fill it.
			break
		}
		key := card.Name
		if card.IsUpgraded() {
			key += "+"
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		offers = append(offers, card)
	}
	return offers
}
