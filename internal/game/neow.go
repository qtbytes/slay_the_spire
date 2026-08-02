package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// Neow's offer at the foot of the Spire, in the two shapes the game gives it
// (https://slaythespire.wiki.gg/wiki/Neow).
//
//   - The **shortlist**, for a run whose predecessor never reached the
//     Exordium's boss: two fixed blessings, Max HP or Neow's Lament. It is the
//     offer a first run gets, and the one a run that died early gets again.
//   - The **standard four**, for everyone else: a card blessing, a plain
//     blessing, a bargain — a price paired with a bigger prize — and the boss
//     relic swap.
//
// Each of the first three rows is rolled from its own list, so the four are a
// different four every run. The last is always the swap.
//
// Which offer is made is the one thing this game remembers between runs; the
// mark it reads is at the bottom of this file.

// neowOffer is one row of the menu: everything taking it does, in order. A
// bargain holds two — its price first, then what the price buys — and reads as
// one sentence followed by the other.
type neowOffer struct{ actions []EventAction }

func offer(actions ...EventAction) neowOffer { return neowOffer{actions: actions} }

func (o neowOffer) String() string {
	parts := make([]string, 0, len(o.actions))
	for _, a := range o.actions {
		if a != nil {
			parts = append(parts, a.String())
		}
	}
	return strings.Join(parts, " ")
}

func (o neowOffer) Apply(g *Game) {
	for _, a := range o.actions {
		if a != nil {
			a.Apply(g)
		}
	}
}

// runNeow puts the offer on the table and applies what is taken. There is no
// way past her: every row is a blessing, so the only decision is which.
func (g *Game) runNeow() {
	offers := g.neowOffers()
	if len(offers) == 0 {
		return
	}

	fmt.Println("\n  ── Neow ──")
	fmt.Println("  Select a blessing:")
	for i, o := range offers {
		fmt.Printf("    %d. %s\n", i+1, o)
	}

	choice := int(g.Read(uint8(len(offers))))
	if choice < 1 || choice > len(offers) {
		// Only a headless read answers out of range. Take the first blessing, so
		// a scripted run starts the way a played one does rather than emptyhanded.
		choice = 1
	}
	offers[choice-1].Apply(g)
}

// neowOffers builds the menu: two rows or four, by what the last run managed.
func (g *Game) neowOffers() []neowOffer {
	if !g.neowStandard {
		return []neowOffer{
			offer(AddMaxHP{amount: g.neowMaxHP()}),
			offer(NeowsBlessing{}),
		}
	}
	return []neowOffer{
		g.neowCardBlessing(),
		g.neowGift(),
		g.neowBargain(),
		offer(BossRelicSwap{}),
	}
}

// neowCharacter is the class definition behind the player, for the numbers Neow
// states per class.
func (g *Game) neowCharacter() Character {
	if g == nil || g.player == nil {
		return ironcladCharacter
	}
	return characterByID(g.player.ID)
}

// neowMaxHP is what "Max HP +N" is worth to whoever is climbing, and
// neowMaxHPLoss what the bargain's price takes. The larger gain is twice the
// blessing's, which is how the wiki states it.
func (g *Game) neowMaxHP() uint     { return g.neowCharacter().NeowMaxHP }
func (g *Game) neowMaxHPLoss() uint { return g.neowCharacter().NeowMaxHPLoss }

// neowCardBlessing is the first row: something done to the deck, or a card put
// into it.
func (g *Game) neowCardBlessing() neowOffer {
	return g.pickOffer([]neowOffer{
		offer(RemoveChosenDeckCard{}),
		offer(TransformChosenDeckCard{}),
		offer(UpgradeChosenDeckCard{}),
		offer(DraftCardReward{count: 3}),
		offer(neowCardChoice{
			label:  "Choose an Uncommon Colorless card to obtain.",
			offers: colorlessOffersOfRarity(core.RarityUncommon, 3),
		}),
		offer(neowRandomRareCard{}),
	})
}

// neowGift is the second row: a plain upside, nothing asked for it.
func (g *Game) neowGift() neowOffer {
	return g.pickOffer([]neowOffer{
		offer(AddMaxHP{amount: g.neowMaxHP()}),
		offer(NeowsBlessing{}),
		offer(GainRandomRelicOfTier{tier: "common"}),
		offer(GainGold{amount: 100}),
		offer(GainRandomPotions{count: 3}),
	})
}

// neowPrice is the drawback half of the bargain.
type neowPrice int

const (
	priceMaxHP neowPrice = iota
	priceDamage
	priceCurse
	priceGold
)

// neowBargain is the third row: a price, then a prize worth more than the plain
// blessings above it. Any price can meet any prize but the three pairs that
// would cancel out — see neowPrizes.
func (g *Game) neowBargain() neowOffer {
	price := []neowPrice{priceMaxHP, priceDamage, priceCurse, priceGold}[g.neowRoll(4)]
	prize := g.pickOffer(g.neowPrizes(price))
	return neowOffer{actions: append([]EventAction{g.neowPriceAction(price)}, prize.actions...)}
}

func (g *Game) neowPriceAction(price neowPrice) EventAction {
	switch price {
	case priceDamage:
		return LoseHP{amount: neowDamage(g.player)}
	case priceCurse:
		return AddCurse{name: g.randomCurseName()}
	case priceGold:
		return neowLoseAllGold{}
	default:
		return LoseMaxHP{amount: g.neowMaxHPLoss()}
	}
}

// neowPrizes is what a price may buy. Three prizes are refused by the one price
// that would undo them: a Curse does not buy two removals, gold surrendered does
// not buy gold back, and Max HP given up does not buy Max HP.
func (g *Game) neowPrizes(price neowPrice) []neowOffer {
	prizes := []neowOffer{
		offer(RemoveChosenDeckCard{count: 2}),
		offer(TransformChosenDeckCard{count: 2}),
		offer(GainGold{amount: 250}),
		offer(neowCardChoice{
			label:  "Choose a Rare card to obtain.",
			offers: rareClassOffers(3),
		}),
		offer(neowCardChoice{
			label:  "Choose a Rare Colorless card to obtain.",
			offers: colorlessOffersOfRarity(core.RarityRare, 3),
		}),
		offer(GainRandomRelicOfTier{tier: "rare"}),
		offer(AddMaxHP{amount: 2 * g.neowMaxHP()}),
	}

	refused := -1
	switch price {
	case priceCurse:
		refused = 0
	case priceGold:
		refused = 2
	case priceMaxHP:
		refused = len(prizes) - 1
	}
	if refused < 0 {
		return prizes
	}
	return append(prizes[:refused:refused], prizes[refused+1:]...)
}

// pickOffer takes one row at random. Neow rolls from the run's own Rng, so a
// seed replays the offer it made the first time.
func (g *Game) pickOffer(options []neowOffer) neowOffer {
	if len(options) == 0 {
		return neowOffer{}
	}
	return options[g.neowRoll(len(options))]
}

func (g *Game) neowRoll(n int) int {
	if g == nil || g.rng == nil || n <= 1 {
		return 0
	}
	return g.rng.Intn(n)
}

// neowDamage is the price stated as "take X damage": three for every ten HP the
// player still has, rounded down, which is a tenth of their health at the foot
// of the Spire and 24 for a full Ironclad.
func neowDamage(player *core.Role) uint {
	if player == nil {
		return 0
	}
	return player.HP / 10 * 3
}

// ── The actions only Neow uses ────────────────────────────────────────────────

// neowLoseAllGold is the price the game states as "lose all your Gold" rather
// than as a number: what it costs is the run's whole purse, whatever that is by
// the time it is paid.
type neowLoseAllGold struct{}

func (neowLoseAllGold) String() string { return "Lose all your Gold." }

func (neowLoseAllGold) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	lost := g.player.Gold
	g.player.Gold = 0
	fmt.Printf("  Lost %d gold. (Gold: 0)\n", lost)
}

// neowCardChoice is "choose a card to obtain" over a bucket Neow names — three
// cards of one rarity, from the class pool or the colorless one. The label is
// hers rather than the draft's, because which bucket it is drawn from is the
// whole of what the blessing offers.
type neowCardChoice struct {
	label  string
	offers func(*Game) []core.CardData
}

func (c neowCardChoice) String() string { return c.label }

func (c neowCardChoice) Apply(g *Game) {
	if g == nil || c.offers == nil {
		return
	}
	g.draftFromOffers("  Choose a card to add to your deck:", c.offers(g))
}

// rareClassOffers rolls n distinct Rare cards of the player's own class — the
// same draw an act boss pays out.
func rareClassOffers(n int) func(*Game) []core.CardData {
	return func(g *Game) []core.CardData {
		if g == nil || g.player == nil {
			return nil
		}
		return g.noteCardReward(g.player.GenBossCardReward(g.rng, n))
	}
}

// colorlessOffersOfRarity rolls n distinct colorless cards of one rarity. The
// bucket is the shop's colorless shelf, not the whole catalog: the cards other
// cards conjure are not something Neow hands over.
func colorlessOffersOfRarity(rarity core.Rarity, n int) func(*Game) []core.CardData {
	return func(g *Game) []core.CardData {
		if g == nil || g.catalog == nil {
			return nil
		}
		pool := core.NewCardPool(g.catalog.ColorlessRewards())
		bucket := pool.Common
		switch rarity {
		case core.RarityRare:
			bucket = pool.Rare
		case core.RarityUncommon:
			bucket = pool.Uncommon
		}
		return g.noteCardReward(core.PickDistinctCards(g.rng, bucket, n))
	}
}

// neowRandomRareCard is the blessing that does not ask: a Rare of the player's
// class, straight into the deck.
type neowRandomRareCard struct{}

func (neowRandomRareCard) String() string { return "Obtain a random Rare card." }

func (neowRandomRareCard) Apply(g *Game) {
	if g == nil || g.player == nil {
		return
	}
	rewards := g.noteCardReward(g.player.GenBossCardReward(g.rng, 1))
	if len(rewards) == 0 {
		return
	}
	card := g.eggUpgradedOffers(rewards)[0]
	g.addCardToDeck(core.NewCard(card, core.ResolveCardEffect(card.Name)),
		fmt.Sprintf("  Added %s to your deck.", cardOfferName(card)))
}

// ── What outlives a run ───────────────────────────────────────────────────────
//
// Which offer Neow makes depends on the run before this one, so one bit has to
// survive a run ending: whether the Exordium's boss was reached. It is written
// when that boss is entered and cleared as the next run opens, which is what
// makes it always describe the previous climb and never this one.
//
// It lives beside the autosave rather than inside it: the autosave is deleted
// the moment a run ends, and this has to outlast exactly that.

const profileFile = "profile.json"

func profilePath() string { return filepath.Join(saveDir, profileFile) }

// runProfile is what carries across runs. One field today; the file exists so
// there is somewhere for the next one to go.
type runProfile struct {
	ReachedFirstBoss bool `json:"reachedFirstBoss"`
}

func readRunProfile() runProfile {
	var p runProfile
	data, err := os.ReadFile(profilePath())
	if err != nil {
		return p
	}
	// A profile that will not parse is a profile that says nothing, which is the
	// shortlist — never a reason to refuse to start a run.
	_ = json.Unmarshal(data, &p)
	return p
}

func writeRunProfile(p runProfile) {
	if err := os.MkdirAll(saveDir, 0o755); err != nil {
		return
	}
	data, err := json.Marshal(p)
	if err != nil {
		return
	}
	_ = os.WriteFile(profilePath(), data, 0o644)
}

// takeLastRunsBossMark reads the mark the last run left and clears it for this
// one, so a run that quits at the first room leaves the next one the shortlist.
//
// A headless game neither reads nor writes: tests answer no menu and must not
// depend on — or disturb — the player's files. They set neowStandard directly.
func (g *Game) takeLastRunsBossMark() bool {
	if g == nil || g.testNoInput {
		return false
	}
	reached := readRunProfile().ReachedFirstBoss
	writeRunProfile(runProfile{})
	return reached
}

// markReachedFirstBoss records that this run got as far as the Exordium's boss —
// what earns the next run the full four blessings. Only Act 1's boss counts;
// getting further is getting past it.
func (g *Game) markReachedFirstBoss() {
	if g == nil || g.testNoInput || g.act != 1 {
		return
	}
	writeRunProfile(runProfile{ReachedFirstBoss: true})
}
