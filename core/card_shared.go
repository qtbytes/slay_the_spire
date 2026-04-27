package core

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
	case "Slimed", "Daze", "Wound", "Burn":
		return resolveStatusCardEffect(name)
	case "Injury", "Shame", "Writhe", "Decay":
		return resolveCurseCardEffect(name)
	default:
		return nil
	}
}

func ResolveCardEffect(name string) CardEffect {
	if effect := resolveCardEffectByName(name); effect != nil {
		return effect
	}
	return MakeNoOpEffect()
}
