package game

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
)

// The combat reward screen: what a fight pays out, and the relics that reshape
// it (combat.go's presentCombatRewards, relics.go's chooseCardReward).

// ─── The card rarity offset ──────────────────────────────────────────────────

// The bug this rules out: Blood for Blood, Offering and Infernal Blade offered
// on floor 1 — a Rare in the first card reward of a run. The offset starts at
// -5, which is more than the 3 a normal fight offers, so there is no rare chance
// left to roll against. Not unlikely: impossible.
func TestCardReward_NoRareInTheFirstRewardOfARun(t *testing.T) {
	for seed := range uint64(300) {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(seed)

		for _, cd := range g.rollCardReward(3, false) {
			if cd.Rarity == core.RarityRare {
				t.Fatalf("seed %d: %s, a Rare, in the first card reward of a run", seed, cd.Name)
			}
		}
	}
}

// An elite is a better table than a normal fight — and good enough that the
// opening offset only trims it rather than closing it.
func TestCardRewardOdds_EliteIsItsOwnTable(t *testing.T) {
	g, _ := newTestGame(t)

	normal, elite := g.cardRewardOdds(false), g.cardRewardOdds(true)
	if normal.Rare != 0 {
		t.Fatalf("expected no rare chance in a run's first normal reward, got %d", normal.Rare)
	}
	if elite.Rare == 0 || elite.Rare <= normal.Rare {
		t.Fatalf("expected an elite to offer more rares than a normal fight, got %d vs %d", elite.Rare, normal.Rare)
	}
	if elite.Uncommon <= normal.Uncommon {
		t.Fatalf("expected an elite to offer more uncommons too, got %d vs %d", elite.Uncommon, normal.Uncommon)
	}
}

// The offset walks: a Common moves it towards Rare, a Rare sends it back to the
// start, and it stops climbing at the cap.
func TestCardRarityOffset_WalksWithWhatIsRolled(t *testing.T) {
	g, _ := newTestGame(t)
	if got := g.cardRarityOffset(); got != cardOffsetStart {
		t.Fatalf("expected a run to open at %d, got %d", cardOffsetStart, got)
	}

	g.noteCardReward([]core.CardData{{Rarity: core.RarityCommon}, {Rarity: core.RarityCommon}})
	if got := g.cardRarityOffset(); got != cardOffsetStart+2 {
		t.Fatalf("expected two Commons to move the offset to %d, got %d", cardOffsetStart+2, got)
	}

	g.noteCardReward([]core.CardData{{Rarity: core.RarityUncommon}})
	if got := g.cardRarityOffset(); got != cardOffsetStart+2 {
		t.Fatalf("expected an Uncommon to leave the offset alone, got %d", got)
	}

	g.noteCardReward([]core.CardData{{Rarity: core.RarityRare}})
	if got := g.cardRarityOffset(); got != cardOffsetStart {
		t.Fatalf("expected a Rare to reset the offset to %d, got %d", cardOffsetStart, got)
	}

	for range 200 {
		g.noteCardReward([]core.CardData{{Rarity: core.RarityCommon}})
	}
	if got := g.cardRarityOffset(); got != cardOffsetMax {
		t.Fatalf("expected the offset to stop at %d, got %d", cardOffsetMax, got)
	}
}

// The boss's reward asks the offset nothing — it is rare all through whatever
// the run has been shown — but the Rares it hands over reset it like any other.
func TestBossCardReward_ResetsTheOffsetItDoesNotRead(t *testing.T) {
	g, _ := newTestGame(t)
	for range 20 {
		g.noteCardReward([]core.CardData{{Rarity: core.RarityCommon}})
	}
	before := g.cardRarityOffset()

	rewards := g.rollBossCardReward(3)
	if len(rewards) == 0 {
		t.Fatal("expected the boss to offer cards")
	}
	for _, cd := range rewards {
		if cd.Rarity != core.RarityRare {
			t.Fatalf("expected a boss reward of Rares, got %s (%s)", cd.Name, cd.Rarity)
		}
	}
	if before == cardOffsetStart {
		t.Fatal("precondition: the offset should have been away from its start")
	}
	if got := g.cardRarityOffset(); got != cardOffsetStart {
		t.Fatalf("expected the boss's Rares to reset the offset to %d, got %d", cardOffsetStart, got)
	}
}

// The merchant reads the offset and leaves it where it found it: a shelf is not
// a card reward, however many cards are on it.
func TestShop_ReadsTheRarityOffsetWithoutMovingIt(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 1000
	g.queuedInputs = []uint{15} // leave

	before := g.cardRarityOffset()
	captureStdout(t, func() { g.runShop() })

	if got := g.cardRarityOffset(); got != before {
		t.Fatalf("expected the shelf to leave the offset at %d, got %d", before, got)
	}
}

// A potion the player will not make room for stays on the reward screen. The
// claim used to be spent whether or not the potion was taken, so backing out of
// the full-belt prompt threw the reward away.
func TestGrantCombatRewards_ADeclinedPotionStaysClaimable(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{{Name: "Block Potion"}, {Name: "Energy Potion"}, {Name: "Swift Potion"}}

	// A full belt, and the player backs out: the reward is not spent.
	g.testNoInput = false // so the queued Esc is what answers
	g.queuedKeys = []byte{keyEsc}
	if spent := g.claimPotionReward(core.Potion{Name: "Fire Potion"}); spent {
		t.Fatal("expected backing out to leave the reward unclaimed")
	}
	if len(g.player.Potions) != 3 || g.player.Potions[0].Name != "Block Potion" {
		t.Fatalf("expected the belt untouched, got %v", g.player.Potions)
	}

	// Room made, and the same reward can still be taken.
	g.player.Potions = g.player.Potions[:2]
	g.queuedKeys = nil
	g.testNoInput = true
	if spent := g.claimPotionReward(core.Potion{Name: "Fire Potion"}); !spent {
		t.Fatal("expected the reward to be claimable once there is room")
	}
	if got := len(g.player.Potions); got != 3 {
		t.Fatalf("expected the potion taken, holding %d", got)
	}
}

// Skipping the swap is the other answer: the potion was given up, so the reward
// screen has nothing left to offer.
func TestGrantCombatRewards_ASkippedPotionSpendsTheReward(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{{Name: "Block Potion"}, {Name: "Energy Potion"}, {Name: "Swift Potion"}}
	g.queuedInputs = []uint{4} // Skip

	var spent bool
	captureStdout(t, func() { spent = g.claimPotionReward(core.Potion{Name: "Fire Potion"}) })

	if !spent {
		t.Fatal("expected giving the potion up to spend the reward")
	}
	if len(g.player.Potions) != 3 || g.player.Potions[0].Name != "Block Potion" {
		t.Fatalf("expected the belt untouched, got %v", g.player.Potions)
	}
}

// A Sozu draining it is not the player declining it: there is nothing to come
// back for, so the reward is spent.
func TestGrantCombatRewards_SozuSpendsThePotionReward(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{Name: "Sozu", Desc: "You can no longer obtain potions."})

	var spent bool
	out := captureStdout(t, func() { spent = g.claimPotionReward(core.Potion{Name: "Fire Potion"}) })

	if !spent {
		t.Fatal("expected the Sozu's refusal to spend the reward")
	}
	if !strings.Contains(out, "Sozu") {
		t.Fatalf("expected the relic to say what it did, got:\n%s", out)
	}
	if len(g.player.Potions) != 0 {
		t.Fatalf("expected no potion held, got %v", g.player.Potions)
	}
}

func TestGrantCombatRewards_GoldenIdolAddsBonusToRewardGoldOnly(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = nil
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Golden Idol",
		Desc: "Enemies drop 25% more Gold.",
	})
	g.player.Gold = 100

	g.grantCombatRewards()

	if got := g.player.Gold; got != 113 {
		t.Fatalf("expected Golden Idol to raise gold to 113 from a seeded 11-gold reward plus 2 bonus, got %d", got)
	}
}

// ─── How many cards a reward shows ───────────────────────────────────────────

var (
	questionCard = core.Relic{Name: "Question Card", Desc: "Future card rewards have 1 additional card to choose from."}
	bustedCrown  = core.Relic{Name: "Busted Crown", Desc: "Gain [E] at the start of your turn. Future card rewards have 2 less cards to choose from."}
	dreamCatcher = core.Relic{Name: "Dream Catcher", Desc: "Whenever you Rest, you may add a card into your deck."}
	orrery       = core.Relic{Name: "Orrery", Desc: "Upon pickup, choose and add 5 cards to your deck."}
)

// cardRewardRow matches an offered card — the rows that name a card's type and
// cost, as against the Skip and Singing Bowl rows underneath them.
var cardRewardRow = regexp.MustCompile(`(?m)^\s+\d+\. .*\((Attack|Skill|Power|Status|Curse)\) \[`)

func countCardRewardRows(out string) int { return len(cardRewardRow.FindAllString(out, -1)) }

// Question Card and Busted Crown answer at every card reward, not just at the
// combat screen. The Dream Catcher used to work its own count out and got it
// half right — a Question Card was honoured and a Busted Crown was not — and the
// Orrery asked for neither.
func TestRewardCardCount_HoldsAtEveryCardReward(t *testing.T) {
	for _, tc := range []struct {
		name   string
		relics []core.Relic
		want   int
	}{
		{"plain", nil, 3},
		{"question card", []core.Relic{questionCard}, 4},
		{"busted crown", []core.Relic{bustedCrown}, 1},
		{"both", []core.Relic{questionCard, bustedCrown}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The Dream Catcher's, after a rest. One reward, one screen.
			g, _ := newTestGame(t)
			g.player.HP = 10
			g.player.Relics = append(append(g.player.Relics, dreamCatcher), tc.relics...)
			g.queuedInputs = []uint{1} // Rest; the reward below it is then skipped

			out := captureStdout(t, func() { g.runRestSite() })
			if got := countCardRewardRows(out); got != tc.want {
				t.Errorf("Dream Catcher offered %d cards, want %d:\n%s", got, tc.want, out)
			}

			// The Orrery's five, which are five card rewards in a row.
			g2, _ := newTestGame(t)
			g2.player.Relics = append(g2.player.Relics, tc.relics...)

			out = captureStdout(t, func() { g2.obtainRelic(orrery) })
			if got, want := countCardRewardRows(out), tc.want*5; got != want {
				t.Errorf("the Orrery offered %d cards over its five picks, want %d:\n%s", got, want, out)
			}
		})
	}
}

// ─── Prismatic Shard ─────────────────────────────────────────────────────────

var prismaticShard = core.Relic{
	Name: "Prismatic Shard",
	Desc: "Combat reward screens now contain Colorless cards and cards from other colors.",
}

// cardColour names the catalog group a card came from, which is the only way to
// tell a Silent card from an Ironclad one from the outside.
func cardColour(catalog *cards.Catalog, name string) string {
	for _, group := range []struct {
		colour string
		cards  []core.CardData
	}{
		{"Ironclad", catalog.Ironclad},
		{"Silent", catalog.Silent},
		{"Defect", catalog.Defect},
		{"Watcher", catalog.Watcher},
		{"Colorless", catalog.Colorless},
	} {
		for _, cd := range group.cards {
			if cd.Name == name {
				return group.colour
			}
		}
	}
	return "unknown"
}

func TestGrantCombatRewards_PrismaticShardRewardCanStillBeSkipped(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, prismaticShard)

	beforeDeck := len(g.player.Deck)
	g.grantCombatRewards()

	if len(g.player.Deck) != beforeDeck {
		t.Fatalf("expected skipping Prismatic Shard reward to keep deck size %d, got %d", beforeDeck, len(g.player.Deck))
	}
}

// The Shard widens what a reward may contain, to every colour and the colorless
// cards, with the run's own class still among them.
func TestPrismaticShard_DrawsRewardsFromEveryColour(t *testing.T) {
	seenColours := func(withShard bool) map[string]bool {
		g, catalog := newTestGame(t)
		if withShard {
			g.player.Relics = append(g.player.Relics, prismaticShard)
		}
		seen := map[string]bool{}
		for range 200 {
			for _, cd := range g.rollCardReward(3, false) {
				seen[cardColour(catalog, cd.Name)] = true
			}
		}
		return seen
	}

	for _, colour := range []string{"Ironclad", "Silent", "Defect", "Watcher", "Colorless"} {
		if !seenColours(true)[colour] {
			t.Errorf("expected the Shard to reach %s cards", colour)
		}
	}

	plain := seenColours(false)
	if len(plain) != 1 || !plain["Ironclad"] {
		t.Fatalf("expected a reward without the Shard to be the class's own, got %v", plain)
	}
}

// The Shard changes what a reward may contain and nothing about how it is
// rolled: the rarity table is still the encounter's, still shifted by the run's
// offset. It used to draw flat across every colour, which handed out Rares on
// floor 1 — a pool that size is a third Rares.
func TestPrismaticShard_LeavesTheRarityRulesAlone(t *testing.T) {
	for seed := range uint64(100) {
		g, _ := newTestGame(t)
		g.rng = core.NewRng(seed)
		g.player.Relics = append(g.player.Relics, prismaticShard)

		for _, cd := range g.rollCardReward(3, false) {
			if cd.Rarity == core.RarityRare {
				t.Fatalf("seed %d: %s, a Rare, in the first card reward of a run", seed, cd.Name)
			}
		}
	}

	// And what it rolls still moves the offset, so a Shard run is not a run
	// without a drought counter.
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, prismaticShard)
	before := g.cardRarityOffset()
	for range 20 {
		g.rollCardReward(3, false)
	}
	if g.cardRarityOffset() == before {
		t.Fatal("expected the Shard's rewards to move the rarity offset like any other")
	}
}

// A boss chest is a card reward that names no colour, so the Shard reaches it —
// without touching the one thing a boss reward promises, which is Rares.
func TestPrismaticShard_BossRewardIsStillRareAllThrough(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, prismaticShard)

	foreign := false
	for range 100 {
		for _, cd := range g.rollBossCardReward(3) {
			if cd.Rarity != core.RarityRare {
				t.Fatalf("expected a boss reward of Rares, got %s (%s)", cd.Name, cd.Rarity)
			}
			if cardColour(catalog, cd.Name) != "Ironclad" {
				foreign = true
			}
		}
	}
	if !foreign {
		t.Fatal("expected the boss chest to reach other colours under the Shard")
	}
}

// A reward that asks for a colour by name is not the Shard's business: the
// Sensory Stone and the merchant's colorless shelf said colorless and get
// colorless.
func TestPrismaticShard_LeavesColorlessRewardsAlone(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, prismaticShard)

	for range 50 {
		for _, cd := range g.colorlessCardReward(3) {
			if colour := cardColour(catalog, cd.Name); colour != "Colorless" {
				t.Fatalf("expected a colorless reward to stay colorless, got %s (%s)", cd.Name, colour)
			}
		}
	}
}

func TestGrantCombatRewards_QuestionCardAddsOneRewardChoice(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Question Card",
		Desc: "Future card rewards have 1 additional card to choose from.",
	})

	beforeDeck := len(g.player.Deck)
	g.grantCombatRewards()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping Question Card reward to keep deck size %d, got %d", beforeDeck, got)
	}
}

func TestGrantCombatRewards_PrayerWheelGrantsTwoNormalCombatCardRewards(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Prayer Wheel",
		Desc: "Normal enemies drop an additional card reward.",
	})
	g.lastCombatWasElite = false

	beforeDeck := len(g.player.Deck)
	g.grantCombatRewards()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping both Prayer Wheel rewards to keep deck size %d, got %d", beforeDeck, got)
	}
}

func TestGrantCombatRewards_PrayerWheelDoesNotAffectEliteCombatRewards(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Prayer Wheel",
		Desc: "Normal enemies drop an additional card reward.",
	})
	g.lastCombatWasElite = true

	beforeDeck := len(g.player.Deck)
	g.grantCombatRewards()

	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected skipping elite Prayer Wheel reward to keep deck size %d, got %d", beforeDeck, got)
	}
}

func TestGrantCombatRewards_MeatOnTheBoneHealsWhenAtOrBelowHalfHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Meat on the Bone",
		Desc: "If your HP is at or below 50% at the end of combat, heal 12 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 40

	g.grantCombatRewards()

	if got := g.player.HP; got != 58 {
		t.Fatalf("expected Meat on the Bone plus Burning Blood to heal to 58 HP, got %d", got)
	}
}

func TestGrantCombatRewards_MeatOnTheBoneDoesNotHealAboveHalfHP(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Meat on the Bone",
		Desc: "If your HP is at or below 50% at the end of combat, heal 12 HP.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 41

	g.grantCombatRewards()

	if got := g.player.HP; got != 47 {
		t.Fatalf("expected only Burning Blood to heal above half HP, got %d", got)
	}
}

// The reward screen is not a fight, so 'v' opens the belt there as it does on
// the map — which is how a full belt makes room for the potion the screen is
// holding out. It used to be refused: the screen is presented from inside
// runCombat, and the combat flag was still raised over it.
func TestGrantCombatRewards_APotionCanBeDrunkAtTheRewardScreen(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "White Beast Statue",
		Desc: "Potions always appear in combat rewards.",
	})
	g.player.HP = 20
	g.player.Potions = []core.Potion{
		{Name: "Blood Potion", Desc: "Heal 20% of your Max HP."},
		{Name: "Fire Potion"},
		{Name: "Explosive Potion"},
	}

	// 'v' opens the belt and 1 drinks the Blood Potion; 2 then claims the potion
	// reward into the slot that freed, and 5 leaves the rest behind.
	g.testNoInput = false
	g.queuedKeys = []byte{keyPotion, '1', '2', '5'}

	out := captureStdout(t, func() { g.grantCombatRewards() })

	if !strings.Contains(out, "Use a potion:") {
		t.Fatalf("expected 'v' to open the belt at the reward screen, got:\n%s", out)
	}
	if len(g.queuedKeys) != 0 {
		t.Fatalf("expected every key to be answered, %q left", g.queuedKeys)
	}
	if g.inCombat {
		t.Fatal("expected the fight to be over by the reward screen")
	}
	if got := len(g.player.Potions); got != 3 {
		t.Fatalf("expected the freed slot to be filled by the reward, holding %v", g.player.Potions)
	}
	for _, p := range g.player.Potions {
		if p.Name == "Blood Potion" {
			t.Fatalf("expected the Blood Potion to have been drunk, holding %v", g.player.Potions)
		}
	}
	// 20, Burning Blood's 6, then a fifth of Max HP from the potion.
	if got := g.player.HP; got != 26+g.player.MAX_HP/5 {
		t.Fatalf("expected the potion to heal on top of Burning Blood, got %d", got)
	}
}

func TestGrantCombatRewards_WhiteBeastStatueAddsPotionReward(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "White Beast Statue",
		Desc: "Potions always appear in combat rewards.",
	})
	g.player.Potions = nil
	g.potionDropChance = 40

	potion, ok := g.rollCombatPotionReward(true)
	if !ok {
		t.Fatal("expected White Beast Statue forced potion reward to roll successfully")
	}
	if !g.AddPotion(potion) {
		t.Fatal("expected forced potion reward to be addable")
	}

	if got := len(g.player.Potions); got != 1 {
		t.Fatalf("expected White Beast Statue to add 1 potion reward, got %d", got)
	}
	if g.player.Potions[0].Name == "" {
		t.Fatal("expected White Beast Statue potion reward to be non-empty")
	}
	if got := g.potionDropChance; got != 30 {
		t.Fatalf("expected forced White Beast Statue potion drop to reduce chance to 30, got %d", got)
	}
}

func TestGrantCombatRewards_CombatPotionDropChanceIncreasesWhenNoPotionDrops(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = nil
	g.potionDropChance = 20

	g.grantCombatRewards()

	if got := len(g.player.Potions); got != 0 {
		t.Fatalf("expected no potion reward from first seeded combat roll, got %d potions", got)
	}
	if got := g.potionDropChance; got != 30 {
		t.Fatalf("expected missed potion drop to increase chance to 30, got %d", got)
	}
}

// Four potions in a row walks the chance to nothing, and nothing is a place it
// is allowed to sit: the fight after them is dry for certain. A zero used to be
// read as an uninitialised chance and quietly restored to 40, so the run's
// faucet never actually throttled — the lowest chance ever rolled against was
// 10%, and a guaranteed dry fight could not happen.
func TestPotionDropChance_WalksDownToNothingAndStaysThere(t *testing.T) {
	g, _ := newTestGame(t)

	for drop := 1; drop <= 4; drop++ {
		if _, ok := g.rollCombatPotionReward(true); !ok {
			t.Fatalf("drop %d: expected a forced drop to hand a potion over", drop)
		}
	}
	if got := g.potionDropChance; got != 0 {
		t.Fatalf("expected four drops to leave no chance at all, got %d", got)
	}

	if _, ok := g.rollCombatPotionReward(false); ok {
		t.Fatal("expected no potion whatsoever from a chance of zero")
	}
	if got := g.potionDropChance; got != potionDropChanceStep {
		t.Fatalf("expected the dry fight to put %d back on, got %d", potionDropChanceStep, got)
	}
}

func TestGrantCombatRewards_CombatPotionDropChanceDecreasesWhenPotionDrops(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = nil
	g.potionDropChance = 100

	g.grantCombatRewards()

	if got := len(g.player.Potions); got != 1 {
		t.Fatalf("expected guaranteed potion drop to add 1 potion, got %d", got)
	}
	if got := g.potionDropChance; got != 90 {
		t.Fatalf("expected potion drop to reduce chance to 90, got %d", got)
	}
}

func TestGrantCombatRewards_EliteCombatOffersRelicReward(t *testing.T) {
	g, _ := newTestGame(t)
	g.lastCombatWasElite = true
	beforeRelics := len(g.player.Relics)

	g.grantCombatRewards()

	if got := len(g.player.Relics); got != beforeRelics+1 {
		t.Fatalf("expected elite combat reward to add 1 relic, got %d -> %d", beforeRelics, got)
	}
}

func TestGrantCombatRewards_FaceOfClericRaisesMaxHPByOne(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Face Of Cleric",
		Desc: "At the end of combat, raise your Max HP by 1.",
	})
	g.player.MAX_HP = 80
	g.player.HP = 70

	g.grantCombatRewards()

	if got := g.player.MAX_HP; got != 81 {
		t.Fatalf("expected Face Of Cleric to raise max HP by 1, got %d", got)
	}
	// The Max HP brings its HP with it, as every other Max HP gain in the run
	// does: 70, plus Burning Blood's 6, plus the Cleric's 1.
	if got := g.player.HP; got != 77 {
		t.Fatalf("expected Burning Blood's 6 and the Cleric's 1, got %d", got)
	}
}

func TestGrantCombatRewards_BloodyIdolHealsWhenGainingCombatGold(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Bloody Idol",
		Desc: "Whenever you gain Gold, heal 5 HP.",
	})
	g.player.HP = 40
	g.player.MAX_HP = 80

	g.grantCombatRewards()

	if got := g.player.HP; got != 51 {
		t.Fatalf("expected HP to reflect Burning Blood plus Bloody Idol healing, got %d", got)
	}
}

// ─── Reward-shaping relics ───────────────────────────────────────────────────

// Singing Bowl stands beside every card reward: take the card, or take 2 Max HP
// instead.
func TestSingingBowl_TradesACardRewardForMaxHP(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Singing Bowl", Desc: "When adding cards into your deck, you may raise your Max HP by 2 instead.",
	})
	bash, ok := catalog.FindCardData("Bash")
	if !ok {
		t.Fatal("catalog has no Bash")
	}
	beforeMax, beforeHP, beforeDeck := g.player.MAX_HP, g.player.HP, len(g.player.Deck)
	g.queuedInputs = []uint{2} // the Bowl row, below the single card

	out := captureStdout(t, func() { g.chooseCardReward([]core.CardData{bash}, "  Card reward:") })

	if !strings.Contains(out, "(Singing Bowl)") {
		t.Fatalf("expected the Bowl to be offered on the reward, got:\n%s", out)
	}
	if g.player.MAX_HP != beforeMax+singingBowlMaxHP || g.player.HP != beforeHP+singingBowlMaxHP {
		t.Fatalf("expected +%d Max HP and HP, got %d/%d from %d/%d",
			singingBowlMaxHP, g.player.HP, g.player.MAX_HP, beforeHP, beforeMax)
	}
	if got := len(g.player.Deck); got != beforeDeck {
		t.Fatalf("expected no card added, deck %d -> %d", beforeDeck, got)
	}
}

// Without the relic the reward has no such row, and Skip is where it always was.
func TestSingingBowl_AbsentFromRewardsWithoutTheRelic(t *testing.T) {
	g, catalog := newTestGame(t)
	bash, ok := catalog.FindCardData("Bash")
	if !ok {
		t.Fatal("catalog has no Bash")
	}
	g.queuedInputs = []uint{2} // Skip

	out := captureStdout(t, func() { g.chooseCardReward([]core.CardData{bash}, "  Card reward:") })

	if strings.Contains(out, "Singing Bowl") {
		t.Fatalf("expected no Bowl row without the relic, got:\n%s", out)
	}
	if !strings.Contains(out, "2. Skip") {
		t.Fatalf("expected Skip to sit right below the card, got:\n%s", out)
	}
}

// A colorless reward is a card reward and reads the same table: the offset
// decides whether a rare is possible at all, and N'loth's Gift buys back some of
// what the opening offset takes away.
//
// The colorless pool holds no Commons, so nothing in a colorless reward can move
// the offset upwards — it is the class rewards a run collects that open this
// door. The offset is pinned here for that reason: a rare would otherwise reset
// it and the rest of the sample would be rolled at a different table.
func TestColorlessReward_ReadsTheCardRewardOdds(t *testing.T) {
	rares := func(commonsSinceRare int, withGift bool) int {
		g, _ := newTestGame(t)
		if withGift {
			g.player.Relics = append(g.player.Relics, nlothsGift)
		}
		count := 0
		for range 300 {
			g.commonCardsSinceRare = commonsSinceRare
			for _, cd := range g.colorlessCardReward(3) {
				if cd.Rarity == core.RarityRare {
					count++
				}
			}
		}
		return count
	}

	// At the start of a run there is no rare chance to spend, here or anywhere.
	if got := rares(0, false); got != 0 {
		t.Fatalf("expected no rare colorless cards at the opening offset, got %d", got)
	}
	// The Gift's tripled base outlives that offset, so some get through.
	if got := rares(0, true); got == 0 {
		t.Fatal("expected N'loth's Gift to buy back a rare chance at the opening offset")
	}
	// And a run that has gone a long way without a rare opens it wide.
	if short, long := rares(5, false), rares(45, false); long <= short {
		t.Fatalf("expected a drought to raise rare colorless cards, got %d then %d", short, long)
	}
}

// The act's upgrade roll marks the offer itself, so the row has to read as the
// upgraded card — name, cost and text — or the player cannot tell it apart from
// the plain copy and the upgrade goes unnoticed.
func TestCardReward_ShowsAnOfferThatArrivedUpgraded(t *testing.T) {
	g, catalog := newTestGame(t)
	bash, ok := catalog.FindCardData("Bash")
	if !ok {
		t.Fatal("catalog has no Bash")
	}
	bash.Upgraded = true
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.chooseCardReward([]core.CardData{bash}, "  Card reward:") })

	if !strings.Contains(out, "1. Bash+ (Attack)") {
		t.Fatalf("expected the offer to be named Bash+, got:\n%s", out)
	}
	if !strings.Contains(out, bash.DescPlus) {
		t.Fatalf("expected the upgraded text %q, got:\n%s", bash.DescPlus, out)
	}
	if !strings.Contains(out, "Added Bash+ to your deck.") {
		t.Fatalf("expected the upgrade named on pickup, got:\n%s", out)
	}
	if got := g.player.Deck[len(g.player.Deck)-1]; !got.IsUpgraded() {
		t.Fatalf("expected an upgraded Bash in the deck, got %s", got.Name)
	}
}

// The combat reward screen runs the offers past the eggs as well, so every
// Attack row a Molten Egg is holding reads as the upgraded card.
func TestCardReward_MoltenEggUpgradesTheCombatOffers(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Molten Egg", Desc: "Whenever you add an Attack into your deck, Upgrade it.",
	})

	out := captureStdout(t, func() { g.grantCombatRewards() })

	attacks := 0
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "(Attack)") {
			continue
		}
		attacks++
		if !strings.Contains(line, "+ (Attack)") {
			t.Fatalf("expected the Molten Egg to upgrade the offer, got: %s", line)
		}
	}
	if attacks == 0 {
		t.Fatal("expected the seeded combat reward to offer at least one Attack")
	}
}

// The chance itself: none in the Exordium, half the offers in the Beyond.
func TestCardReward_ActUpgradeChance(t *testing.T) {
	upgraded := func(act int) int {
		g, _ := newTestGame(t)
		g.act = act
		count := 0
		for range 200 {
			for _, cd := range g.applyActUpgradeChance(g.rollCardReward(3, false)) {
				if cd.Upgraded {
					count++
				}
			}
		}
		return count
	}

	if got := upgraded(1); got != 0 {
		t.Fatalf("expected no upgraded offers in the Exordium, got %d of 600", got)
	}
	city, beyond := upgraded(2), upgraded(3)
	if city == 0 || beyond <= city {
		t.Fatalf("expected the City to upgrade some offers and the Beyond more, got %d and %d of 600", city, beyond)
	}
}

// The reward screen can always be walked away from: without a Leave row, a
// potion there was no room for (or a relic better left alone) was the only way
// off the screen.
func TestCombatRewards_AlwaysOfferLeave(t *testing.T) {
	// The screen is interactive, so it needs a game that reads input, and two
	// identical runs: one to see where Leave sits, one to press it.
	rewardScreen := func(inputs []uint) (*Game, string) {
		g, _ := newTestGame(t)
		g.testNoInput = false
		g.queuedInputs = inputs
		return g, captureStdout(t, func() { g.presentCombatRewards() })
	}

	// Claim everything, one row at a time, just to see the first menu.
	_, menu := rewardScreen(slices.Repeat([]uint{1}, 20))
	leave := 0
	for _, line := range strings.Split(menu, "\n") {
		if _, err := fmt.Sscanf(strings.TrimSpace(line), "%d. Leave", &leave); err == nil {
			break
		}
	}
	if leave == 0 {
		t.Fatalf("expected a Leave row on the reward screen, got:\n%s", menu)
	}

	g, out := rewardScreen([]uint{uint(leave)})

	if !strings.Contains(out, "You leave the rest of the rewards behind.") {
		t.Fatalf("expected leaving to be reported, got:\n%s", out)
	}
	if g.player.Gold != 0 {
		t.Fatalf("expected the gold to be left behind, got %d", g.player.Gold)
	}
	fresh, _ := newTestGame(t)
	if len(g.player.Potions) != 0 || len(g.player.Deck) != len(fresh.player.Deck) {
		t.Fatalf("expected nothing claimed, got %d potions and %d cards", len(g.player.Potions), len(g.player.Deck))
	}
}

// An act boss pays 95–105 gold and offers Rare cards, and the random relic drop
// belongs to elites alone — the Boss relic chest is the boss's own screen.
// Reference: https://slay-the-spire.fandom.com/wiki/Bosses, data/global_statistics.md.
func TestGrantCombatRewards_BossPaysBossGoldAndDropsNoRandomRelic(t *testing.T) {
	g, _ := newTestGame(t)
	g.inBossCombat = true
	g.lastCombatWasElite = true // stale flag left by the last elite fight

	beforeGold := g.player.Gold
	beforeRelics := len(g.player.Relics)

	captureStdout(t, func() { g.grantCombatRewards() })

	if gained := g.player.Gold - beforeGold; gained < 95 || gained > 105 {
		t.Fatalf("expected 95–105 boss gold, got %d", gained)
	}
	if got := len(g.player.Relics); got != beforeRelics {
		t.Fatalf("expected no random relic from the boss, relic count %d → %d", beforeRelics, got)
	}
}

func TestGrantCombatRewards_BossCardRewardIsAllRare(t *testing.T) {
	g, catalog := newTestGame(t)
	g.inBossCombat = true

	out := captureStdout(t, func() { g.grantCombatRewards() })

	start := strings.Index(out, "Card reward:")
	if start < 0 {
		t.Fatalf("expected the boss to offer a card reward, got:\n%s", out)
	}
	offered := 0
	for _, line := range strings.Split(out[start:], "\n") {
		// Reward rows read "    1. Name (Type) [cost] Desc".
		dot := strings.Index(line, ". ")
		open := strings.Index(line, " (")
		if dot < 0 || open < dot {
			continue
		}
		name := line[dot+2 : open]
		data, ok := catalog.FindCardData(name)
		if !ok {
			continue
		}
		offered++
		if data.Rarity != core.RarityRare {
			t.Fatalf("boss card reward offered %s card %q:\n%s", data.Rarity, name, out)
		}
	}
	if offered != 3 {
		t.Fatalf("expected 3 cards offered, counted %d in:\n%s", offered, out)
	}
}

// Normal and elite rewards keep rolling the weighted pool, so the boss's
// rare-only reward must not leak into them.
func TestGrantCombatRewards_NonBossCardRewardKeepsWeightedRarity(t *testing.T) {
	g, _ := newTestGame(t)
	g.inBossCombat = false

	rare, total := 0, 0
	for range 40 {
		for _, c := range g.rollCardReward(3, false) {
			total++
			if c.Rarity == core.RarityRare {
				rare++
			}
		}
	}
	if total == 0 || rare == total {
		t.Fatalf("expected the weighted pool to offer non-rare cards, got %d/%d rare", rare, total)
	}
}

func TestGenBossCardReward_OffersOnlyDistinctRares(t *testing.T) {
	g, _ := newTestGame(t)

	for range 20 {
		rewards := g.player.GenBossCardReward(g.rng, 3)
		if len(rewards) != 3 {
			t.Fatalf("expected 3 cards, got %d", len(rewards))
		}
		seen := make(map[string]bool, 3)
		for _, c := range rewards {
			if c.Rarity != core.RarityRare {
				t.Fatalf("expected only Rare cards, got %s card %q", c.Rarity, c.Name)
			}
			if seen[c.Name] {
				t.Fatalf("expected distinct cards, %q offered twice", c.Name)
			}
			seen[c.Name] = true
		}
	}
}

// An elite an event pays the relic for drops everything else it is worth: the
// Dead Adventurer's ambusher is still worth 25–35 gold and a card, and only the
// relic is withheld — the corpse holds exactly one, whoever hands it over.
func TestSuppressEliteRelicDrop_WithholdsTheRelicAndNothingElse(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Gold = 0
	g.lastCombatWasElite = true
	g.suppressEliteRelicDrop = true

	captureStdout(t, func() { g.grantCombatRewards() })

	if len(g.player.Relics) != 1 {
		t.Fatalf("expected no elite relic drop, relics: %v", g.player.Relics)
	}
	if g.player.Gold < 25 || g.player.Gold > 35 {
		t.Fatalf("expected the elite's 25–35 gold to be paid anyway, got %d", g.player.Gold)
	}

	// The same fight without the flag drops its relic as usual.
	other, _ := newTestGame(t)
	other.lastCombatWasElite = true
	captureStdout(t, func() { other.grantCombatRewards() })
	if len(other.player.Relics) != 2 {
		t.Fatalf("expected an ordinary elite to drop a relic, relics: %v", other.player.Relics)
	}
}
