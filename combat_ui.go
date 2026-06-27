package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/qtbytes/slay_the_spire/core"
)

// printCombatState renders the enemies (with intents), then the hand.
// Cards that cost more than the current energy are marked with '!'.
func (g *Game) printCombatState() {
	fmt.Printf("\n═══ Turn %d │ %v │ Energy %d/%d │ Gold %d │ Draw %d │ Discard %d │ Exhaust %d ═══\n",
		g.player.CombatTurnCount, g.player, g.player.Energy, g.player.MaxEnergy, g.player.Gold, len(g.player.DrawPile), len(g.player.DiscardPile), len(g.player.ExhaustPile))

	if powers := g.activePowerSummary(); powers != "" {
		fmt.Printf("  Powers: %s\n", powers)
	}
	fmt.Printf("  Potions: %s\n", g.PotionSummary())
	if len(g.player.Relics) > 0 {
		names := make([]string, 0, len(g.player.Relics))
		for _, relic := range g.player.Relics {
			names = append(names, relic.Name)
		}
		fmt.Printf("  Relics: %s\n", strings.Join(names, ", "))
	} else {
		fmt.Println("  Relics: none")
	}

	fmt.Println()
	for i, e := range g.foes {
		extra := ""
		if e.InnateDesc != "" {
			extra = fmt.Sprintf(" [%s]", e.InnateDesc)
		}
		if e.Name == "Gremlin Nob" && e.OnPlayerCardPlayed != nil {
			extra = " [Anger 2 (gains 2 Str per Skill)]"
		}
		if e.Name == "Looter" && e.GoldStolen > 0 {
			extra += fmt.Sprintf(" [Stolen Gold %d]", e.GoldStolen)
		}
		fmt.Printf("  Enemy %d: %v%s — %v\n", i+1, e, extra, e.Intent(g.player))
	}

	fmt.Println()
	for i, c := range g.player.Hand {
		name, cost, desc := c.Name, c.EffectiveCost(), c.Desc
		if c.Name == "Perfected Strike" {
			perStrike := 2
			if c.Upgraded || c.CombatUpgrade {
				perStrike = 3
			}
			count := 0
			for _, deckCard := range g.player.Deck {
				if deckCard != nil && strings.Contains(deckCard.Name, "Strike") {
					count++
				}
			}
			desc = fmt.Sprintf("Deal %d damage. Deals %d additional damage for ALL your cards containing \"Strike\".", 6+count*perStrike, perStrike)
		} else if c.Name == "Rampage" {
			combatMisc := 5
			if c.Upgraded || c.CombatUpgrade {
				combatMisc = 8
			}
			desc = fmt.Sprintf("Deal %d damage. Increase this card's damage by %d this combat.", 8+c.TotalMisc(), combatMisc)
		}
		if c.Upgraded || c.CombatUpgrade {
			name += "+"
			if c.DescPlus != "" {
				desc = c.DescPlus
			}
		}
		costLabel := fmt.Sprintf("%d", cost)
		if cost == CostX {
			costLabel = "X"
		} else if c.Unplayable {
			costLabel = "U"
		}
		affordable := " "
		clashBlocked := c.Name == "Clash" && !g.canPlayClash()
		if c.Type == core.TypeCurse || c.Unplayable || clashBlocked || (cost != CostX && cost > g.player.Energy) {
			affordable = "!"
		}
		fmt.Printf("  %s%d. [%s] %-20s %s\n", affordable, i+1, costLabel, name, desc)
	}

	fmt.Printf("\n  [1-%d] play card   [E] end turn   [M] show map   [D] deck   [P] draw   [I] discard   [X] exhaust\n", len(g.player.Hand))
}

func (g *Game) activePowerSummary() string {
	var parts []string
	if g.player.CombustDamage > 0 {
		parts = append(parts, fmt.Sprintf("Combust %d", g.player.CombustDamage))
	}
	if g.player.DarkEmbrace > 0 {
		parts = append(parts, fmt.Sprintf("Dark Embrace %d", g.player.DarkEmbrace))
	}
	if g.player.Metallicize > 0 {
		parts = append(parts, fmt.Sprintf("Metallicize %d", g.player.Metallicize))
	}
	if g.player.FeelNoPain > 0 {
		parts = append(parts, fmt.Sprintf("Feel No Pain %d", g.player.FeelNoPain))
	}
	if g.player.FireBreathing > 0 {
		parts = append(parts, fmt.Sprintf("Fire Breathing %d", g.player.FireBreathing))
	}
	if g.player.Rage > 0 {
		parts = append(parts, fmt.Sprintf("Rage %d", g.player.Rage))
	}
	if g.player.Rupture > 0 {
		parts = append(parts, fmt.Sprintf("Rupture %d", g.player.Rupture))
	}
	if g.player.Evolve > 0 {
		parts = append(parts, fmt.Sprintf("Evolve %d", g.player.Evolve))
	}
	if g.player.Juggernaut > 0 {
		parts = append(parts, fmt.Sprintf("Juggernaut %d", g.player.Juggernaut))
	}
	if g.player.DemonForm > 0 {
		parts = append(parts, fmt.Sprintf("Demon Form %d", g.player.DemonForm))
	}
	if g.player.Berserk > 0 {
		parts = append(parts, fmt.Sprintf("Berserk %d", g.player.Berserk))
	}
	if g.player.DoubleTapCharges > 0 {
		parts = append(parts, fmt.Sprintf("Double Tap %d", g.player.DoubleTapCharges))
	}
	if g.player.Barricade {
		parts = append(parts, "Barricade")
	}
	if g.player.Brutality {
		parts = append(parts, "Brutality")
	}
	if g.player.Corruption {
		parts = append(parts, "Corruption")
	}
	return strings.Join(parts, " │ ")
}

func (g *Game) printDeckView() {
	fmt.Println("  [Shortcut] Showing deck.")
	g.player.PrintDeck()
}

func (g *Game) printPileView(name string, pile []*core.Card, ordered bool) {
	fmt.Printf("  [Shortcut] Showing %s.\n", name)
	fmt.Printf("=== %s (%d cards) ===\n", name, len(pile))
	if len(pile) == 0 {
		fmt.Println("  (empty)")
		return
	}

	view := pile
	if name == "Draw Pile" && !ordered {
		fmt.Printf("  Order hidden without Frozen Eye. Showing cards sorted by rarity.\n")
		view = make([]*core.Card, 0, len(pile))
		for _, c := range pile {
			if c != nil {
				view = append(view, c)
			}
		}
		rarityRank := func(r core.Rarity) int {
			switch r {
			case core.RarityRare:
				return 0
			case core.RarityUncommon:
				return 1
			case core.RarityCommon:
				return 2
			case core.RarityBasic:
				return 3
			default:
				return 4
			}
		}
		slices.SortStableFunc(view, func(a, b *core.Card) int {
			if diff := rarityRank(a.Rarity) - rarityRank(b.Rarity); diff != 0 {
				return diff
			}
			if a.Name < b.Name {
				return -1
			}
			if a.Name > b.Name {
				return 1
			}
			return 0
		})
	} else if name == "Draw Pile" && ordered {
		view = make([]*core.Card, len(pile))
		for i := range pile {
			view[i] = pile[len(pile)-1-i]
		}
	}

	for i, c := range view {
		if c == nil {
			continue
		}
		cardName := c.Name
		desc := c.Desc
		cost := c.EffectiveCost()
		if c.Upgraded {
			cardName += "+"
			desc = c.DescPlus
		}
		fmt.Printf("  %2d. [%d] %-20s %s\n", i+1, cost, cardName, desc)
	}
}

// chooseTarget asks the player to pick one of the living enemies and
// returns a pointer to its embedded Role. Skipped when only one enemy remains.
// Press ESC to cancel target selection.
func (g *Game) chooseTarget() *core.Role {
	if len(g.foes) == 1 {
		return &g.foes[0].Role
	}
	fmt.Println("  Choose target:")
	for i, e := range g.foes {
		fmt.Printf("    %d. %v\n", i+1, e)
	}

	for {
		key := g.ReadKey()
		switch {
		case g.handleGlobalKey(key):
			continue
		case key == keyEsc:
			return nil
		case key < '1' || key > byte('0'+len(g.foes)):
			fmt.Fprintf(os.Stderr, "(press 1–%d, or ESC to cancel)\n", len(g.foes))
			continue
		default:
			return &g.foes[int(key-'1')].Role
		}
	}
}

// ChooseTarget implements the card engine interface.
func (g *Game) ChooseTarget() *core.Role {
	return g.chooseTarget()
}

func (g *Game) ChooseCardFromSlice(prompt string, cards []*core.Card, allowSkip bool) int {
	if len(cards) == 0 {
		return -1
	}
	fmt.Println("  " + prompt)
	for i, c := range cards {
		name := c.Name
		desc := c.Desc
		cost := c.EffectiveCost()
		if c.Upgraded {
			name += "+"
			desc = c.DescPlus
		}
		if c.Name == "Ritual Dagger" {
			base := 15 + c.TotalMisc()
			growth := 3
			if c.Upgraded {
				growth = 5
			}
			desc = fmt.Sprintf("Deal %d damage. If Fatal, permanently increase this card's damage by %d. Exhaust.", base, growth)
		}
		if c.Name == "Searing Blow" {
			upgradeCount := 0
			if c.Upgraded {
				upgradeCount = 1
			}
			if c.Misc > 0 {
				upgradeCount = 1
				remaining := c.Misc
				step := 4
				for remaining >= step {
					remaining -= step
					upgradeCount++
					step++
				}
			}
			desc = fmt.Sprintf("Deal %d damage.", 12+c.TotalMisc())
			if upgradeCount > 0 {
				name = fmt.Sprintf("Searing Blow +%d", upgradeCount)
			}
		}
		fmt.Printf("    %d. [%d] %-20s %s\n", i+1, cost, name, desc)
	}
	limit := len(cards)
	if allowSkip {
		limit++
		fmt.Printf("    %d. Skip\n", limit)
	}
	choice := int(g.Read(uint8(limit))) - 1
	if allowSkip && choice == len(cards) {
		return -1
	}
	return choice
}

func (g *Game) ChooseCardsFromHand(prompt string, max int) []int {
	if max <= 0 || len(g.player.Hand) == 0 {
		return nil
	}

	selected := make([]int, 0, min(max, len(g.player.Hand)))
	chosen := make(map[int]bool)

	for len(selected) < max && len(chosen) < len(g.player.Hand) {
		remaining := make([]*core.Card, 0, len(g.player.Hand)-len(chosen))
		indexMap := make([]int, 0, len(g.player.Hand)-len(chosen))
		for i, c := range g.player.Hand {
			if chosen[i] {
				continue
			}
			remaining = append(remaining, c)
			indexMap = append(indexMap, i)
		}
		if len(remaining) == 0 {
			break
		}

		choice := g.ChooseCardFromSlice(prompt, remaining, true)
		if choice < 0 {
			break
		}

		idx := indexMap[choice]
		chosen[idx] = true
		selected = append(selected, idx)
	}

	return selected
}

func (g *Game) ChooseHandCard(prompt string, allowSkip bool) int {
	return g.ChooseCardFromSlice(prompt, g.player.Hand, allowSkip)
}

func (g *Game) ChooseDiscardCard(prompt string, allowSkip bool) int {
	return g.ChooseCardFromSlice(prompt, g.player.DiscardPile, allowSkip)
}

func (g *Game) ChooseExhaustCard(prompt string, allowSkip bool) int {
	return g.ChooseCardFromSlice(prompt, g.player.ExhaustPile, allowSkip)
}

func (g *Game) ChooseDrawPileCard(prompt string, allowSkip bool) int {
	if core.HasRelic(g.player.Relics, "Frozen Eye") {
		ordered := make([]*core.Card, len(g.player.DrawPile))
		for i := range g.player.DrawPile {
			ordered[i] = g.player.DrawPile[len(g.player.DrawPile)-1-i]
		}
		choice := g.ChooseCardFromSlice(prompt, ordered, allowSkip)
		if choice < 0 {
			return -1
		}
		return len(g.player.DrawPile) - 1 - choice
	}
	return g.ChooseCardFromSlice(prompt, g.player.DrawPile, allowSkip)
}
