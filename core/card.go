package core

import "strings"

type CardType string

const (
	TypeAttack CardType = "Attack"
	TypeSkill  CardType = "Skill"
	TypePower  CardType = "Power"
	TypeStatus CardType = "Status"
	TypeCurse  CardType = "Curse"
)

type Rarity string

const (
	RarityBasic    Rarity = "Basic"
	RarityCommon   Rarity = "Common"
	RarityUncommon Rarity = "Uncommon"
	RarityRare     Rarity = "Rare"
)

// GameState is the minimal game-facing interface card effects need.
// The concrete game type in the main package should implement this.
type GameState interface {
	ChooseTarget() *Role
	ChooseHandCard(prompt string, allowSkip bool) int
	ChooseDiscardCard(prompt string, allowSkip bool) int
	ChooseExhaustCard(prompt string, allowSkip bool) int
	ChooseDrawPileCard(prompt string, allowSkip bool) int

	DrawCards(n int)
	GainEnergy(n int)
	LoseHP(amount int)
	Heal(amount int)

	AddCardToHand(card *Card)
	AddCardToDiscard(card *Card)
	AddCardToDrawTop(card *Card)
	AddCardToDrawBottom(card *Card)
	ShuffleCardIntoDraw(card *Card)
	MoveDiscardToDraw()
	ShuffleDraw()

	ExhaustHandCard(idx int) *Card
	ExhaustRandomHandCard() *Card
	MoveDiscardToDrawTop(idx int) *Card
	MoveHandToDrawTop(idx int) *Card
	MoveHandToDrawBottom(idx int) *Card
	MoveExhaustToHand(idx int) *Card
	MoveDrawTopToHand() *Card

	UpgradeHandCard(idx int)
	UpgradeAllHandCards()
	UpgradeDeckCard(idx int)

	ForEachEnemy(func(*Role))
	RandomEnemy() *Role
	EnemyCount() int
	EnemyIntendsToAttack(target *Role) bool

	CurrentEnergy() int
	SetCurrentEnergy(n int)

	CurrentHand() []*Card
	CurrentDiscard() []*Card
	CurrentExhaust() []*Card
	CurrentDrawPile() []*Card

	RecordCardPlayed(card *Card)
	RecordCardExhausted(card *Card)
	RecordLoseHPFromCard(amount int)
	RecordAttackResult(target *Role, hpBefore, hpAfter, blockBefore uint)
	LastAttackWasFatal() bool
	LastAttackUnblockedDamage() int

	RandomAttackCard() *Card
	RandomIndex(n int) int

	RandomColorlessCard() *Card
	RandomColorlessCards(n int) []*Card
	ChooseCardsFromHand(prompt string, max int) []int
}

// CardEffect is game-aware so cards can manipulate piles, energy, hooks, and combat state.
type CardEffect func(g GameState, r, target *Role, card *Card)

type CardData struct {
	Name     string
	Type     CardType
	Rarity   Rarity
	Desc     string
	DescPlus string
	Cost     int
	CostPlus int

	Upgraded   bool
	AOE        bool
	Random     bool
	Exhaust    bool
	Ethereal   bool
	Unplayable bool
}

type Card struct {
	CardData
	Effect CardEffect

	TempCost      *int
	CostForCombat *int
	Misc          int
}

func NewCard(data CardData, effect CardEffect) *Card {
	return &Card{CardData: data, Effect: effect}
}

func (c *Card) Clone() *Card {
	cp := *c
	if c.TempCost != nil {
		v := *c.TempCost
		cp.TempCost = &v
	}
	if c.CostForCombat != nil {
		v := *c.CostForCombat
		cp.CostForCombat = &v
	}
	return &cp
}

func (c *Card) EffectiveCost() int {
	if c.TempCost != nil {
		return *c.TempCost
	}
	if c.CostForCombat != nil {
		return *c.CostForCombat
	}
	if c.Upgraded {
		return c.CostPlus
	}
	return c.Cost
}

func (c *Card) SetTempCost(cost int) {
	c.TempCost = &cost
}

func (c *Card) SetCombatCost(cost int) {
	c.CostForCombat = &cost
}

func (c *Card) ClearTempCost() {
	c.TempCost = nil
}

func (c *Card) Upgrade() {
	c.Upgraded = true
}

// UpgradeBurns upgrades all Burn cards in the provided pile.
func UpgradeBurns(pile []*Card) {
	for _, c := range pile {
		if c != nil && c.Name == "Burn" {
			c.Upgrade()
		}
	}
}

func FindCard(cards []CardData, name string) (CardData, bool) {
	for _, c := range cards {
		if c.Name == name {
			return c, true
		}
	}
	return CardData{}, false
}

func MakeRitualDagger() *Card {
	return &Card{
		CardData: CardData{
			Name:     "Ritual Dagger",
			Type:     TypeAttack,
			Rarity:   RarityRare,
			Cost:     1,
			CostPlus: 1,
			Desc:     "Deal 15 damage. If Fatal, permanently increase this card's damage by 3. Exhaust.",
			DescPlus: "Deal 15 damage. If Fatal, permanently increase this card's damage by 5. Exhaust.",
			Exhaust:  true,
		},
		Effect: ResolveCardEffect("Ritual Dagger"),
	}
}

func MakeMadness() *Card {
	return &Card{
		CardData: CardData{
			Name:     "Madness",
			Type:     TypeSkill,
			Rarity:   RarityUncommon,
			Cost:     1,
			CostPlus: 0,
			Desc:     "A random card in your hand costs 0 for the rest of combat. Exhaust.",
			DescPlus: "A random card in your hand costs 0 for the rest of combat. Exhaust.",
			Exhaust:  true,
		},
		Effect: ResolveCardEffect("Madness"),
	}
}

func MakeInjury() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Injury",
			Type:       TypeCurse,
			Rarity:     RarityBasic,
			Cost:       -2,
			CostPlus:   -2,
			Desc:       "Unplayable.",
			DescPlus:   "Unplayable.",
			Unplayable: true,
		},
		Effect: MakeNoOpEffect(),
	}
}

func MakeShame() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Shame",
			Type:       TypeCurse,
			Rarity:     RarityBasic,
			Cost:       -2,
			CostPlus:   -2,
			Desc:       "Unplayable. At the end of your turn, gain 1 Frail.",
			DescPlus:   "Unplayable. At the end of your turn, gain 1 Frail.",
			Unplayable: true,
		},
		Effect: MakeNoOpEffect(),
	}
}

func MakeWrithe() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Writhe",
			Type:       TypeCurse,
			Rarity:     RarityBasic,
			Cost:       -2,
			CostPlus:   -2,
			Desc:       "Innate. Unplayable.",
			DescPlus:   "Innate. Unplayable.",
			Unplayable: true,
		},
		Effect: MakeNoOpEffect(),
	}
}

func MakeDecay() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Decay",
			Type:       TypeCurse,
			Rarity:     RarityBasic,
			Cost:       -2,
			CostPlus:   -2,
			Desc:       "Unplayable. At the end of your turn, lose 2 HP.",
			DescPlus:   "Unplayable. At the end of your turn, lose 2 HP.",
			Unplayable: true,
		},
		Effect: MakeNoOpEffect(),
	}
}

func MakeAttackEffect(base, plus int) CardEffect {
	return func(g GameState, r, target *Role, card *Card) {
		dmg := base
		if card != nil && card.Upgraded {
			dmg = plus
		}
		r.DealDamage(target, uint(dmg))
	}
}

func MakeBlockEffect(base, plus int) CardEffect {
	return func(g GameState, r, _ *Role, card *Card) {
		block := base
		if card != nil && card.Upgraded {
			block = plus
		}
		r.GainBlock(uint(block))
	}
}

func removeDrawPileCard(g GameState, idx int) *Card {
	if g == nil {
		return nil
	}
	draw := g.CurrentDrawPile()
	if idx < 0 || idx >= len(draw) {
		return nil
	}
	card := draw[idx]
	copy(draw[idx:], draw[idx+1:])
	draw[len(draw)-1] = nil
	draw = draw[:len(draw)-1]
	switch state := g.(type) {
	case interface{ SetDrawPile([]*Card) }:
		state.SetDrawPile(draw)
	}
	return card
}

func chooseDrawPileCardByType(g GameState, prompt string, allowSkip bool, want CardType) *Card {
	if g == nil || len(g.CurrentDrawPile()) == 0 {
		return nil
	}
	candidates := make([]*Card, 0, len(g.CurrentDrawPile()))
	indexes := make([]int, 0, len(g.CurrentDrawPile()))
	for i := range g.CurrentDrawPile() {
		c := g.CurrentDrawPile()[i]
		if c != nil && c.Type == want {
			candidates = append(candidates, c)
			indexes = append(indexes, i)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	choice := -1
	switch state := g.(type) {
	case interface {
		ChooseCardFromSlice(string, []*Card, bool) int
	}:
		choice = state.ChooseCardFromSlice(prompt, candidates, allowSkip)
	default:
		choice = g.ChooseDrawPileCard(prompt, allowSkip)
		for i, idx := range indexes {
			if idx == choice {
				choice = i
				break
			}
		}
	}
	if choice < 0 || choice >= len(indexes) {
		return nil
	}
	return removeDrawPileCard(g, indexes[choice])
}

func MakeSlimed() *Card {
	return &Card{
		CardData: CardData{
			Name:     "Slimed",
			Type:     TypeStatus,
			Rarity:   RarityBasic,
			Cost:     1,
			CostPlus: 1,
			Desc:     "Exhaust.",
			DescPlus: "Exhaust.",
			Exhaust:  true,
		},
		Effect: MakeNoOpEffect(),
	}
}

func MakeDaze() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Daze",
			Type:       TypeStatus,
			Rarity:     RarityBasic,
			Cost:       0,
			CostPlus:   0,
			Desc:       "Unplayable. Ethereal.",
			DescPlus:   "Unplayable. Ethereal.",
			Unplayable: true,
			Ethereal:   true,
		},
		Effect: MakeNoOpEffect(),
	}
}

func MakeWound() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Wound",
			Type:       TypeStatus,
			Rarity:     RarityBasic,
			Cost:       0,
			CostPlus:   0,
			Desc:       "Unplayable.",
			DescPlus:   "Unplayable.",
			Unplayable: true,
		},
		Effect: MakeNoOpEffect(),
	}
}

func MakeBurn() *Card {
	return &Card{
		CardData: CardData{
			Name:       "Burn",
			Type:       TypeStatus,
			Rarity:     RarityBasic,
			Cost:       0,
			CostPlus:   0,
			Desc:       "Unplayable. At the end of your turn, take 2 damage.",
			DescPlus:   "Unplayable. At the end of your turn, take 4 damage.",
			Unplayable: true,
		},
		Effect: MakeNoOpEffect(),
	}
}

func MakeNoOpEffect() CardEffect {
	return func(g GameState, r, target *Role, card *Card) {}
}

func resolveCardEffectByName(name string) CardEffect {
	switch name {
	case "Strike", "Defend", "Bash", "Anger", "Armaments", "Body Slam", "Clash", "Cleave", "Clothesline", "Flex",
		"Havoc", "Headbutt", "Heavy Blade", "Iron Wave", "Perfected Strike", "Pommel Strike", "Shrug It Off",
		"Sword Boomerang", "Thunderclap", "True Grit", "Twin Strike", "Warcry", "Wild Strike", "Battle Trance",
		"Blood for Blood", "Bloodletting", "Burning Pact", "Carnage", "Combust", "Dark Embrace", "Disarm",
		"Dropkick", "Dual Wield", "Entrench", "Evolve", "Feel No Pain", "Fire Breathing", "Flame Barrier",
		"Ghostly Armor", "Hemokinesis", "Infernal Blade", "Inflame", "Intimidate", "Metallicize", "Power Through",
		"Pummel", "Rage", "Rampage", "Reckless Charge", "Rupture", "Searing Blow", "Second Wind", "Seeing Red",
		"Sentinel", "Ritual Dagger", "Shockwave", "Spot Weakness", "Uppercut", "Whirlwind", "Barricade",
		"Berserk", "Bludgeon", "Brutality", "Corruption", "Demon Form", "Double Tap", "Exhume", "Feed",
		"Fiend Fire", "Immolate", "Impervious", "Juggernaut", "Limit Break", "Offering", "Reaper":
		return resolveIroncladCardEffect(name)
	case "Madness", "Bandage Up", "Blind", "Dark Shackles", "Deep Breath", "Discovery", "Dramatic Entrance",
		"Forethought", "Impatience", "Enlightenment", "Finesse", "Flash of Steel", "Good Instincts",
		"Jack of All Trades", "Panacea", "Panic Button", "Purity", "Swift Strike", "Trip", "Apotheosis",
		"Master of Strategy", "Secret Technique", "Secret Weapon":
		return resolveColorlessCardEffect(name)
	default:
		return nil
	}
}

func resolveIroncladCardEffect(name string) CardEffect {
	switch name {
	}

	return nil
}

func resolveColorlessCardEffect(name string) CardEffect {
	switch name {
	}

	return nil
}

func resolveStatusCardEffect(name string) CardEffect {
	switch name {
	}

	return nil
}

func resolveCurseCardEffect(name string) CardEffect {
	switch name {
	}

	return nil
}

func ResolveCardEffect(name string) CardEffect {
	if effect := resolveCardEffectByName(name); effect != nil {
		return effect
	}
	if effect := resolveStatusCardEffect(name); effect != nil {
		return effect
	}
	if effect := resolveCurseCardEffect(name); effect != nil {
		return effect
	}
	switch name {
	case "Strike":
		return MakeAttackEffect(6, 9)
	case "Defend":
		return MakeBlockEffect(5, 8)
	case "Bash":
		return func(g GameState, r, target *Role, card *Card) {
			dmg, vuln := 8, 2
			if card != nil && card.Upgraded {
				dmg, vuln = 10, 3
			}
			r.DealDamage(target, uint(dmg))
			target.ApplyBuff(BuffVulnerable, vuln)
		}

	case "Anger":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 6
			if card != nil && card.Upgraded {
				dmg = 8
			}
			r.DealDamage(target, uint(dmg))
			if g != nil && card != nil {
				g.AddCardToDiscard(card.Clone())
			}
		}
	case "Armaments":
		return func(g GameState, r, _ *Role, card *Card) {
			r.GainBlock(5)
			if g == nil {
				return
			}
			if card != nil && card.Upgraded {
				g.UpgradeAllHandCards()
				return
			}
			idx := g.ChooseHandCard("Upgrade a card in your hand:", true)
			if idx >= 0 {
				g.UpgradeHandCard(idx)
			}
		}
	case "Body Slam":
		return func(g GameState, r, target *Role, card *Card) {
			r.DealDamage(target, r.Block)
		}
	case "Clash":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 14
			if card != nil && card.Upgraded {
				dmg = 18
			}
			r.DealDamage(target, uint(dmg))
		}
	case "Cleave":
		return func(g GameState, r, _ *Role, card *Card) {
			dmg := 8
			if card != nil && card.Upgraded {
				dmg = 11
			}
			if g != nil {
				g.ForEachEnemy(func(e *Role) {
					r.DealDamage(e, uint(dmg))
				})
			}
		}
	case "Clothesline":
		return func(g GameState, r, target *Role, card *Card) {
			dmg, weak := 12, 2
			if card != nil && card.Upgraded {
				dmg, weak = 14, 3
			}
			r.DealDamage(target, uint(dmg))
			target.ApplyBuff(BuffWeak, weak)
		}
	case "Flex":
		return func(g GameState, r, _ *Role, card *Card) {
			amt := 2
			if card != nil && card.Upgraded {
				amt = 4
			}
			r.ApplyBuff(BuffStrength, amt)
			r.TempStrengthLoss += amt
		}
	case "Havoc":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil || len(g.CurrentDrawPile()) == 0 {
				return
			}
			top := g.MoveDrawTopToHand()
			if top == nil {
				return
			}
			top.Exhaust = true
		}
	case "Headbutt":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 9
			if card != nil && card.Upgraded {
				dmg = 12
			}
			r.DealDamage(target, uint(dmg))
			if g == nil || len(g.CurrentDiscard()) == 0 {
				return
			}
			idx := g.ChooseDiscardCard("Put a discard card on top of your draw pile:", true)
			if idx >= 0 {
				g.MoveDiscardToDrawTop(idx)
			}
		}
	case "Heavy Blade":
		return func(g GameState, r, target *Role, card *Card) {
			base, mult := 14, 3
			if card != nil && card.Upgraded {
				mult = 5
			}
			dmg := max(0, base+r.Strength*mult)
			r.DealDamage(target, uint(dmg))
		}
	case "Iron Wave":
		return func(g GameState, r, target *Role, card *Card) {
			v := 5
			if card != nil && card.Upgraded {
				v = 7
			}
			r.GainBlock(uint(v))
			r.DealDamage(target, uint(max(0, v)))
		}
	case "Perfected Strike":
		return func(g GameState, r, target *Role, card *Card) {
			perStrike := 2
			if card != nil && card.Upgraded {
				perStrike = 3
			}
			count := 0
			for _, c := range r.Deck {
				if strings.Contains(c.Name, "Strike") {
					count++
				}
			}
			dmg := 6 + count*perStrike
			r.DealDamage(target, uint(dmg))
		}
	case "Pommel Strike":
		return func(g GameState, r, target *Role, card *Card) {
			dmg, draw := 9, 1
			if card != nil && card.Upgraded {
				dmg, draw = 10, 2
			}
			r.DealDamage(target, uint(dmg))
			if g != nil {
				g.DrawCards(draw)
			}
		}
	case "Shrug It Off":
		return func(g GameState, r, _ *Role, card *Card) {
			block := 8
			if card != nil && card.Upgraded {
				block = 11
			}
			r.GainBlock(uint(block))
			if g != nil {
				g.DrawCards(1)
			}
		}
	case "Sword Boomerang":
		return func(g GameState, r, _ *Role, card *Card) {
			hits := 3
			if card != nil && card.Upgraded {
				hits = 4
			}
			if g == nil {
				return
			}
			for range hits {
				target := g.RandomEnemy()
				if target == nil {
					return
				}
				r.DealDamage(target, 3)
			}
		}
	case "Thunderclap":
		return func(g GameState, r, _ *Role, card *Card) {
			dmg := 4
			if card != nil && card.Upgraded {
				dmg = 7
			}
			if g != nil {
				g.ForEachEnemy(func(e *Role) {
					r.DealDamage(e, uint(dmg))
					e.ApplyBuff(BuffVulnerable, 1)
				})
			}
		}
	case "True Grit":
		return func(g GameState, r, _ *Role, card *Card) {
			block := 7
			if card != nil && card.Upgraded {
				block = 9
			}
			r.GainBlock(uint(block))
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			if card != nil && card.Upgraded {
				idx := g.ChooseHandCard("Exhaust a card:", true)
				if idx >= 0 {
					g.ExhaustHandCard(idx)
				}
			} else {
				g.ExhaustRandomHandCard()
			}
		}
	case "Twin Strike":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 5
			if card != nil && card.Upgraded {
				dmg = 7
			}
			r.DealDamage(target, uint(dmg))
			r.DealDamage(target, uint(dmg))
		}
	case "Warcry":
		return func(g GameState, r, _ *Role, card *Card) {
			draw := 1
			if card != nil && card.Upgraded {
				draw = 2
			}
			if g == nil {
				return
			}
			g.DrawCards(draw)
			if len(g.CurrentHand()) == 0 {
				return
			}
			idx := g.ChooseHandCard("Put a card from your hand on top of your draw pile:", true)
			if idx >= 0 {
				g.MoveHandToDrawTop(idx)
			}
		}
	case "Wild Strike":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 12
			if card != nil && card.Upgraded {
				dmg = 17
			}
			r.DealDamage(target, uint(dmg))
			if g != nil {
				g.ShuffleCardIntoDraw(MakeWound())
			}
		}
	case "Battle Trance":
		return func(g GameState, r, _ *Role, card *Card) {
			draw := 3
			if card != nil && card.Upgraded {
				draw = 4
			}
			if g != nil {
				g.DrawCards(draw)
			}
			r.CannotDrawThisTurn = true
		}
	case "Blood for Blood":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 18
			if card != nil && card.Upgraded {
				dmg = 22
			}
			r.DealDamage(target, uint(dmg))
		}
	case "Bloodletting":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			g.LoseHP(3)
			g.RecordLoseHPFromCard(3)
			energy := 2
			if card != nil && card.Upgraded {
				energy = 3
			}
			g.GainEnergy(energy)
		}
	case "Burning Pact":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			idx := g.ChooseHandCard("Exhaust a card:", true)
			if idx < 0 {
				return
			}
			g.ExhaustHandCard(idx)
			draw := 2
			if card != nil && card.Upgraded {
				draw = 3
			}
			g.DrawCards(draw)
		}
	case "Carnage":
		return MakeAttackEffect(20, 28)
	case "Combust":
		return func(g GameState, r, _ *Role, card *Card) {
			amt := 5
			if card != nil && card.Upgraded {
				amt = 7
			}
			r.CombustDamage = amt
		}
	case "Dark Embrace":
		return func(g GameState, r, _ *Role, card *Card) {
			r.DarkEmbrace = 1
		}
	case "Disarm":
		return func(g GameState, r, target *Role, card *Card) {
			amt := 2
			if card != nil && card.Upgraded {
				amt = 3
			}
			target.ApplyBuff(BuffStrength, -amt)
		}
	case "Dropkick":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 5
			if card != nil && card.Upgraded {
				dmg = 8
			}
			r.DealDamage(target, uint(dmg))
			if g != nil && target.VulnerableCount > 0 {
				g.GainEnergy(1)
				g.DrawCards(1)
			}
		}
	case "Dual Wield":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			idx := g.ChooseHandCard("Choose an Attack or Power card:", true)
			if idx < 0 {
				return
			}
			src := g.CurrentHand()[idx]
			if src.Type != TypeAttack && src.Type != TypePower {
				return
			}
			copies := 1
			if card != nil && card.Upgraded {
				copies = 2
			}
			for range copies {
				g.AddCardToHand(src.Clone())
			}
		}
	case "Entrench":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Block *= 2
		}
	case "Evolve":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Evolve = 1
			if card != nil && card.Upgraded {
				r.Evolve = 2
			}
		}
	case "Feel No Pain":
		return func(g GameState, r, _ *Role, card *Card) {
			r.FeelNoPain = 3
			if card != nil && card.Upgraded {
				r.FeelNoPain = 4
			}
		}
	case "Fire Breathing":
		return func(g GameState, r, _ *Role, card *Card) {
			r.FireBreathing = 6
			if card != nil && card.Upgraded {
				r.FireBreathing = 10
			}
		}
	case "Flame Barrier":
		return func(g GameState, r, _ *Role, card *Card) {
			block, thorns := 12, 4
			if card != nil && card.Upgraded {
				block, thorns = 16, 6
			}
			r.GainBlock(uint(block))
			r.FlameBarrier = thorns
		}
	case "Ghostly Armor":
		return MakeBlockEffect(10, 13)
	case "Hemokinesis":
		return func(g GameState, r, target *Role, card *Card) {
			if g != nil {
				g.LoseHP(2)
				g.RecordLoseHPFromCard(2)
			}
			dmg := 15
			if card != nil && card.Upgraded {
				dmg = 20
			}
			r.DealDamage(target, uint(dmg))
		}
	case "Infernal Blade":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			attack := g.RandomAttackCard()
			if attack == nil {
				return
			}
			g.AddCardToHand(attack)
		}
	case "Inflame":
		return func(g GameState, r, _ *Role, card *Card) {
			amt := 2
			if card != nil && card.Upgraded {
				amt = 3
			}
			r.ApplyBuff(BuffStrength, amt)
		}
	case "Intimidate":
		return func(g GameState, r, _ *Role, card *Card) {
			amt := 1
			if card != nil && card.Upgraded {
				amt = 2
			}
			if g != nil {
				g.ForEachEnemy(func(e *Role) {
					e.ApplyBuff(BuffWeak, amt)
				})
			}
		}
	case "Metallicize":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Metallicize = 3
			if card != nil && card.Upgraded {
				r.Metallicize = 4
			}
		}
	case "Power Through":
		return func(g GameState, r, _ *Role, card *Card) {
			if g != nil {
				g.AddCardToHand(MakeWound())
				g.AddCardToHand(MakeWound())
			}
			block := 15
			if card != nil && card.Upgraded {
				block = 20
			}
			r.GainBlock(uint(block))
		}
	case "Pummel":
		return func(g GameState, r, target *Role, card *Card) {
			hits := 4
			if card != nil && card.Upgraded {
				hits = 5
			}
			for range hits {
				r.DealDamage(target, 2)
			}
		}
	case "Rage":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Rage = 3
			if card != nil && card.Upgraded {
				r.Rage = 5
			}
		}
	case "Rampage":
		return func(g GameState, r, target *Role, card *Card) {
			base := 8
			if card != nil {
				base += card.Misc
			}
			r.DealDamage(target, uint(max(0, base)))
			if card != nil {
				if card.Upgraded {
					card.Misc += 8
				} else {
					card.Misc += 5
				}
			}
		}
	case "Reckless Charge":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 7
			if card != nil && card.Upgraded {
				dmg = 10
			}
			r.DealDamage(target, uint(dmg))
			if g != nil {
				g.ShuffleCardIntoDraw(MakeDaze())
			}
		}
	case "Rupture":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Rupture = 1
			if card != nil && card.Upgraded {
				r.Rupture = 2
			}
		}
	case "Searing Blow":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 12
			if card != nil {
				dmg += card.Misc
			}
			r.DealDamage(target, uint(dmg))
		}
	case "Second Wind":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			exhausted := 0
			for i := len(g.CurrentHand()) - 1; i >= 0; i-- {
				if g.CurrentHand()[i].Type != TypeAttack {
					if g.ExhaustHandCard(i) != nil {
						exhausted++
					}
				}
			}
			per := 5
			if card != nil && card.Upgraded {
				per = 7
			}
			r.GainBlock(uint(exhausted * per))
		}
	case "Seeing Red":
		return func(g GameState, r, _ *Role, card *Card) {
			if g != nil {
				g.GainEnergy(2)
			}
		}
	case "Sentinel":
		return MakeBlockEffect(5, 8)
	case "Ritual Dagger":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 15
			if card != nil {
				dmg += card.Misc
			}
			hpBefore := target.HP
			blockBefore := target.Block
			r.DealDamage(target, uint(dmg))
			if g != nil {
				g.RecordAttackResult(target, hpBefore, target.HP, blockBefore)
			}
			if g != nil && g.LastAttackWasFatal() && card != nil {
				if card.Upgraded {
					card.Misc += 5
				} else {
					card.Misc += 3
				}
			}
		}
	case "Madness":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			candidates := make([]*Card, 0, len(g.CurrentHand()))
			for _, c := range g.CurrentHand() {
				if c != nil && c != card {
					candidates = append(candidates, c)
				}
			}
			if len(candidates) == 0 {
				return
			}

			target := candidates[g.RandomIndex(len(candidates))]
			target.SetCombatCost(0)
		}
	case "Bandage Up":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			heal := 4
			if card != nil && card.Upgraded {
				heal = 6
			}
			g.Heal(heal)
		}
	case "Blind":
		return func(g GameState, r, target *Role, card *Card) {
			if target == nil {
				return
			}
			amt := 2
			if card != nil && card.Upgraded {
				amt = 3
			}
			target.ApplyBuff(BuffWeak, amt)
		}
	case "Dark Shackles":
		return func(g GameState, r, target *Role, card *Card) {
			if target == nil {
				return
			}
			amt := -9
			if card != nil && card.Upgraded {
				amt = -15
			}
			target.ApplyBuff(BuffStrength, amt)
			target.TempStrengthLoss -= amt
		}
	case "Deep Breath":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			g.MoveDiscardToDraw()
			g.ShuffleDraw()
			draw := 1
			if card != nil && card.Upgraded {
				draw = 2
			}
			g.DrawCards(draw)
		}
	case "Discovery":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			offers := g.RandomColorlessCards(3)
			if len(offers) == 0 {
				return
			}
			choice := -1
			switch state := g.(type) {
			case interface {
				ChooseCardFromSlice(string, []*Card, bool) int
			}:
				choice = state.ChooseCardFromSlice("Choose 1 of 3 random cards to add into your hand:", offers, true)
			}
			if choice < 0 || choice >= len(offers) {
				return
			}
			selected := offers[choice]
			if selected == nil {
				return
			}
			selected.SetTempCost(0)
			if card != nil && card.Upgraded {
				selected.Upgrade()
			}
			g.AddCardToHand(selected)
		}
	case "Dramatic Entrance":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			dmg := 8
			if card != nil && card.Upgraded {
				dmg = 12
			}
			g.ForEachEnemy(func(e *Role) {
				r.DealDamage(e, uint(dmg))
			})
		}
	case "Forethought":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			apply := func(idx int) {
				hand := g.CurrentHand()
				if idx < 0 || idx >= len(hand) {
					return
				}
				target := hand[idx]
				if target == nil {
					return
				}
				target.SetCombatCost(0)
				g.MoveHandToDrawBottom(idx)
			}
			if card != nil && card.Upgraded {
				selected := g.ChooseCardsFromHand("Choose any number of cards to put on the bottom of your draw pile. They cost 0 until played.", len(g.CurrentHand()))
				for i := len(selected) - 1; i >= 0; i-- {
					apply(selected[i])
				}
				return
			}
			idx := g.ChooseHandCard("Choose a card to put on the bottom of your draw pile. It costs 0 until played.", true)
			if idx >= 0 {
				apply(idx)
			}
		}
	case "Impatience":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			for _, c := range g.CurrentHand() {
				if c != nil && c.Type == TypeAttack {
					return
				}
			}
			draw := 2
			if card != nil && card.Upgraded {
				draw = 3
			}
			g.DrawCards(draw)
		}
	case "Enlightenment":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			for _, c := range g.CurrentHand() {
				if c == nil || c.Unplayable {
					continue
				}
				cost := c.EffectiveCost()
				if cost > 1 {
					if card != nil && card.Upgraded {
						c.SetCombatCost(1)
					} else {
						c.SetTempCost(1)
					}
				}
			}
		}
	case "Finesse":
		return func(g GameState, r, _ *Role, card *Card) {
			if r != nil {
				r.GainBlock(2)
			}
			if g != nil {
				g.DrawCards(1)
			}
		}
	case "Flash of Steel":
		return func(g GameState, r, target *Role, card *Card) {
			r.DealDamage(target, 3)
			if g != nil {
				g.DrawCards(1)
			}
		}
	case "Good Instincts":
		return func(g GameState, r, _ *Role, card *Card) {
			block := 6
			if card != nil && card.Upgraded {
				block = 9
			}
			if r != nil {
				r.GainBlock(uint(block))
			}
		}
	case "Jack of All Trades":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			count := 1
			if card != nil && card.Upgraded {
				count = 2
			}
			for range count {
				random := g.RandomColorlessCard()
				if random == nil {
					continue
				}
				g.AddCardToHand(random)
			}
		}
	case "Panacea":
		return func(g GameState, r, _ *Role, card *Card) {
			amt := 1
			if card != nil && card.Upgraded {
				amt = 2
			}
			r.ApplyBuff(BuffArtifact, amt)
		}
	case "Panic Button":
		return func(g GameState, r, _ *Role, card *Card) {
			block := 30
			if card != nil && card.Upgraded {
				block = 40
			}
			r.GainBlock(uint(block))
			r.NoBlockFromCardsTurns = 2
		}
	case "Purity":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil || len(g.CurrentHand()) == 0 {
				return
			}
			limit := 3
			if card != nil && card.Upgraded {
				limit = 5
			}
			selected := g.ChooseCardsFromHand("Choose cards to Exhaust.", min(limit, len(g.CurrentHand())))
			for i := len(selected) - 1; i >= 0; i-- {
				g.ExhaustHandCard(selected[i])
			}
		}
	case "Swift Strike":
		return MakeAttackEffect(7, 10)
	case "Trip":
		return func(g GameState, r, target *Role, card *Card) {
			if g == nil {
				return
			}
			if card != nil && card.Upgraded {
				g.ForEachEnemy(func(e *Role) {
					e.ApplyBuff(BuffVulnerable, 2)
				})
				return
			}
			if target == nil {
				return
			}
			target.ApplyBuff(BuffVulnerable, 2)
		}
	case "Apotheosis":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			upgradeIfPlayable := func(c *Card) {
				if c == nil || c.Type == TypeStatus {
					return
				}
				c.Upgrade()
			}
			for _, c := range g.CurrentHand() {
				upgradeIfPlayable(c)
			}
			for _, c := range g.CurrentDrawPile() {
				upgradeIfPlayable(c)
			}
			for _, c := range g.CurrentDiscard() {
				upgradeIfPlayable(c)
			}
			for _, c := range g.CurrentExhaust() {
				upgradeIfPlayable(c)
			}
		}
	case "Master of Strategy":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			draw := 3
			if card != nil && card.Upgraded {
				draw = 4
			}
			g.DrawCards(draw)
		}
	case "Secret Technique":
		return func(g GameState, r, _ *Role, card *Card) {
			selected := chooseDrawPileCardByType(g, "Choose a Skill from your draw pile:", true, TypeSkill)
			if selected == nil {
				return
			}
			g.AddCardToHand(selected)
		}
	case "Secret Weapon":
		return func(g GameState, r, _ *Role, card *Card) {
			selected := chooseDrawPileCardByType(g, "Choose an Attack from your draw pile:", true, TypeAttack)
			if selected == nil {
				return
			}
			g.AddCardToHand(selected)
		}
	case "Sever Soul":
		return func(g GameState, r, target *Role, card *Card) {
			if g != nil {
				for i := len(g.CurrentHand()) - 1; i >= 0; i-- {
					if g.CurrentHand()[i].Type != TypeAttack {
						g.ExhaustHandCard(i)
					}
				}
			}
			dmg := 16
			if card != nil && card.Upgraded {
				dmg = 22
			}
			r.DealDamage(target, uint(dmg))
		}
	case "Shockwave":
		return func(g GameState, r, _ *Role, card *Card) {
			amt := 3
			if card != nil && card.Upgraded {
				amt = 5
			}
			if g != nil {
				g.ForEachEnemy(func(e *Role) {
					e.ApplyBuff(BuffWeak, amt)
					e.ApplyBuff(BuffVulnerable, amt)
				})
			}
		}
	case "Spot Weakness":
		return func(g GameState, r, target *Role, card *Card) {
			if g != nil && g.EnemyIntendsToAttack(target) {
				amt := 3
				if card != nil && card.Upgraded {
					amt = 4
				}
				r.ApplyBuff(BuffStrength, amt)
			}
		}
	case "Uppercut":
		return func(g GameState, r, target *Role, card *Card) {
			amt := 1
			if card != nil && card.Upgraded {
				amt = 2
			}
			r.DealDamage(target, 13)
			target.ApplyBuff(BuffWeak, amt)
			target.ApplyBuff(BuffVulnerable, amt)
		}
	case "Whirlwind":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			hits := g.CurrentEnergy()
			if r != nil && HasRelic(r.Relics, "Chemical X") {
				hits += 2
			}
			g.SetCurrentEnergy(0)
			dmg := 5
			if card != nil && card.Upgraded {
				dmg = 8
			}
			for range hits {
				g.ForEachEnemy(func(e *Role) {
					r.DealDamage(e, uint(dmg))
				})
			}
		}
	case "Barricade":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Barricade = true
		}
	case "Berserk":
		return func(g GameState, r, _ *Role, card *Card) {
			vuln := 2
			if card != nil && card.Upgraded {
				vuln = 1
			}
			r.ApplyBuff(BuffVulnerable, vuln)
			r.Berserk = 1
		}
	case "Bludgeon":
		return MakeAttackEffect(32, 42)
	case "Brutality":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Brutality = true
		}
	case "Corruption":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Corruption = true
		}
	case "Demon Form":
		return func(g GameState, r, _ *Role, card *Card) {
			r.DemonForm = 2
			if card != nil && card.Upgraded {
				r.DemonForm = 3
			}
		}
	case "Double Tap":
		return func(g GameState, r, _ *Role, card *Card) {
			r.DoubleTapCharges = 1
			if card != nil && card.Upgraded {
				r.DoubleTapCharges = 2
			}
		}
	case "Exhume":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil || len(g.CurrentExhaust()) == 0 {
				return
			}
			idx := g.ChooseExhaustCard("Put a card from your exhaust pile into your hand:", true)
			if idx >= 0 {
				g.MoveExhaustToHand(idx)
			}
		}
	case "Feed":
		return func(g GameState, r, target *Role, card *Card) {
			dmg := 10
			if card != nil && card.Upgraded {
				dmg = 12
			}
			r.DealDamage(target, uint(dmg))
			if g != nil && g.LastAttackWasFatal() {
				amt := uint(3)
				if card != nil && card.Upgraded {
					amt = 4
				}
				r.MAX_HP += amt
				r.HP = min(r.HP+amt, r.MAX_HP)
			}
		}
	case "Fiend Fire":
		return func(g GameState, r, target *Role, card *Card) {
			if g == nil {
				return
			}
			exhausted := len(g.CurrentHand())
			for i := len(g.CurrentHand()) - 1; i >= 0; i-- {
				g.ExhaustHandCard(i)
			}
			dmg := 7
			if card != nil && card.Upgraded {
				dmg = 10
			}
			for range exhausted {
				r.DealDamage(target, uint(max(0, dmg)))
			}
		}
	case "Immolate":
		return func(g GameState, r, _ *Role, card *Card) {
			dmg := 21
			if card != nil && card.Upgraded {
				dmg = 28
			}
			if g != nil {
				g.ForEachEnemy(func(e *Role) {
					r.DealDamage(e, uint(max(0, dmg)))
				})
				g.AddCardToDiscard(MakeBurn())
			}
		}
	case "Impervious":
		return MakeBlockEffect(30, 40)
	case "Juggernaut":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Juggernaut = 5
			if card != nil && card.Upgraded {
				r.Juggernaut = 7
			}
		}
	case "Limit Break":
		return func(g GameState, r, _ *Role, card *Card) {
			r.Strength *= 2
		}
	case "Offering":
		return func(g GameState, r, _ *Role, card *Card) {
			if g == nil {
				return
			}
			g.LoseHP(6)
			g.RecordLoseHPFromCard(6)
			g.GainEnergy(2)
			draw := 3
			if card != nil && card.Upgraded {
				draw = 5
			}
			g.DrawCards(draw)
		}
	case "Reaper":
		return func(g GameState, r, _ *Role, card *Card) {
			dmg := 4
			if card != nil && card.Upgraded {
				dmg = 5
			}
			if g == nil {
				return
			}
			totalHeal := 0
			g.ForEachEnemy(func(e *Role) {
				hpBefore, blockBefore := e.HP, e.Block
				r.DealDamage(e, uint(dmg))
				g.RecordAttackResult(e, hpBefore, e.HP, blockBefore)
				totalHeal += g.LastAttackUnblockedDamage()
			})
			g.Heal(totalHeal)
		}
	}

	return MakeNoOpEffect()
}
