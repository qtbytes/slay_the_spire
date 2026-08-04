package game

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// Everything the player reads and types: the combat screen, the overlays over
// it, the enemy roster, the previews on the hand, and the prompts between rooms.

func TestActiveBuffSummary_IncludesUsedPowerCards(t *testing.T) {
	g, _ := newTestGame(t)

	g.player.AddPower(core.PowerCombust, 5)
	g.player.AddPower(core.PowerDarkEmbrace, 1)
	g.player.AddPower(core.PowerMetallicize, 3)
	g.player.AddPower(core.PowerJuggernaut, 5)
	g.player.Barricade = true
	g.player.Corruption = true

	got := g.activeBuffSummary()

	for _, want := range []string{
		"Combust 5",
		"Dark Embrace 1",
		"Metallicize 3",
		"Juggernaut 5",
		"Barricade",
		"Corruption",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected buff summary %q to contain %q", got, want)
		}
	}
	if debuffs := g.activeDebuffSummary(); debuffs != "" {
		t.Fatalf("expected nothing working against a player carrying only buffs, got %q", debuffs)
	}
}

// The two lists are two lists: what is working for the player and what is
// working against it, each in its own place. They used to share one "Powers:"
// line, where a Hex read as one more thing going right.
func TestCombatPanel_SplitsBuffsFromDebuffs(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.AddPower(core.PowerDemonForm, 2)
	g.player.AddPower(core.PowerHex, 1)
	g.player.AddPower(core.PowerWeak, 3)

	out := captureStdout(t, func() { g.printCombatState() })

	buffs, debuffs := "", ""
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(strings.TrimSpace(line), "Buffs:"):
			buffs = line
		case strings.HasPrefix(strings.TrimSpace(line), "Debuffs:"):
			debuffs = line
		}
	}
	if !strings.Contains(buffs, "Demon Form 2") {
		t.Fatalf("expected Demon Form on the buff line, got %q", buffs)
	}
	if !strings.Contains(debuffs, "Hex 1") || !strings.Contains(debuffs, "Weak 3") {
		t.Fatalf("expected Hex and Weak on the debuff line, got %q", debuffs)
	}
	if strings.Contains(buffs, "Hex") || strings.Contains(buffs, "Weak") {
		t.Fatalf("expected no debuff on the buff line, got %q", buffs)
	}

	// The header carries the vitals only, or the statuses would be printed twice.
	header := strings.SplitN(out, "\n", 3)[1]
	if strings.Contains(header, "Weak") || strings.Contains(header, "Hex") {
		t.Fatalf("expected the statuses to have left the header, got %q", header)
	}
	if !strings.Contains(header, "Ironclad HP:") {
		t.Fatalf("expected the header to keep the vitals, got %q", header)
	}
}

// A turn that cannot draw is something done to the player, so it is listed with
// the other things done to the player rather than wedged into the vitals between
// the Strength and the Energy.
func TestCombatPanel_NoDrawIsADebuff(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.CannotDrawThisTurn = true

	out := captureStdout(t, func() { g.printCombatState() })

	header := strings.SplitN(out, "\n", 3)[1]
	if strings.Contains(header, "No Draw") {
		t.Fatalf("expected the vitals to carry vitals only, got %q", header)
	}

	debuffs := ""
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "Debuffs:") {
			debuffs = line
		}
	}
	if !strings.Contains(debuffs, "No Draw") {
		t.Fatalf("expected No Draw on the debuff line, got %q", debuffs)
	}
	// And it says what it means, as the debuffs beside it do.
	if !strings.Contains(debuffs, "cannot draw") {
		t.Fatalf("expected the line to say what No Draw does, got %q", debuffs)
	}

	// A turn that can draw says nothing at all.
	g.player.CannotDrawThisTurn = false
	out = captureStdout(t, func() { g.printCombatState() })
	if strings.Contains(out, "No Draw") {
		t.Fatalf("expected no mention of it once the turn can draw, got:\n%s", out)
	}
}

// The combat screen is where colour is densest, so it is where the layout is
// most worth proving untouched: paint it, strip the escapes, and it has to be
// the plain screen character for character. The two sorted lines are painted the
// way they are sorted — green for what is working for the player, red for what
// is working against.
func TestPrintCombatState_ColourSaysWhichWayEachStatusCuts(t *testing.T) {
	screen := func(t *testing.T) string {
		t.Helper()
		g, _ := newTestGame(t)
		g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
		g.player.HP = 12 // low enough to be painted
		g.player.Block = 9
		g.player.AddPower(core.PowerDemonForm, 2)
		g.player.AddPower(core.PowerWeak, 3)
		return captureStdout(t, func() { g.printCombatState() })
	}

	plain := screen(t)

	core.EnableColor(true)
	defer core.EnableColor(false)
	painted := screen(t)

	if painted == plain {
		t.Fatal("expected the combat screen to be painted once colour is on")
	}
	if got := stripANSI(painted); got != plain {
		t.Fatalf("colour changed more than the colour:\n--- plain ---\n%s\n--- painted, stripped ---\n%s", plain, got)
	}

	for _, tc := range []struct {
		line  string
		color core.Color
	}{{"Buffs:", core.BuffColor}, {"Debuffs:", core.DebuffColor}} {
		for _, line := range strings.Split(painted, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), tc.line) {
				continue
			}
			if !strings.Contains(line, "\x1b["+string(tc.color)+"m") {
				t.Fatalf("expected the %s line in its own colour, got %q", tc.line, line)
			}
		}
	}
}

// The hand's cards are left plain and the figure at the end of each row is
// not: what a card will hit for is what the row is read for, and a hand of
// coloured names competed with it.
func TestPrintCombatState_PaintsThePreviewsAndNotTheCards(t *testing.T) {
	screen := func(t *testing.T) string {
		t.Helper()
		g, catalog := newTestGame(t)
		g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
		g.player.Hand = []*core.Card{
			mustIroncladCard(t, catalog, "Strike"),
			mustIroncladCard(t, catalog, "Defend"),
			mustIroncladCard(t, catalog, "Inflame"),
			core.MakeWound(),
			mustCurseCard(t, catalog, "Regret"),
		}
		return captureStdout(t, func() { g.printCombatState() })
	}

	plain := screen(t)

	core.EnableColor(true)
	defer core.EnableColor(false)
	painted := screen(t)

	if got := stripANSI(painted); got != plain {
		t.Fatalf("colour changed the hand's layout:\n--- plain ---\n%s\n--- painted, stripped ---\n%s", plain, got)
	}

	// The figures carry their colour: damage the red damage wears everywhere,
	// Block the cyan Block wears everywhere. The arrow belongs to neither and is
	// left plain, which is what lets a card that does both put them under one.
	for _, want := range []string{
		"→ \x1b[" + string(core.DamageColor) + "m6 dmg",
		"→ \x1b[" + string(core.BlockColor) + "m5 block",
	} {
		if !strings.Contains(painted, want) {
			t.Fatalf("expected the preview %q, got:\n%s", want, painted)
		}
	}

	// And the cards themselves carry none: every escape on a hand row belongs to
	// the preview after the description.
	for _, line := range strings.Split(painted, "\n") {
		if !strings.Contains(line, ". [") || !strings.Contains(line, "\x1b[") {
			continue
		}
		if arrow := strings.Index(line, "→"); arrow < 0 || strings.Index(line, "\x1b[") < arrow {
			t.Fatalf("expected a hand row to be painted only at its preview, got %q", line)
		}
	}
}

// A card that both hits and holds says so once: two arrows at the end of a row
// read as two cards, where "→ 5 dmg, 5 block" is one card saying what it does.
func TestHandRow_ACardThatHitsAndHoldsPutsBothUnderOneArrow(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Iron Wave"),
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Inflame"),
	}

	out := captureStdout(t, func() { g.printCombatState() })

	for _, want := range []string{
		"Iron Wave            Gain 5 Block. Deal 5 damage.  → 5 dmg, 5 block",
		"Strike               Deal 6 damage.  → 6 dmg",
		"Defend               Gain 5 Block.  → 5 block",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected a row reading %q, got:\n%s", want, out)
		}
	}
	// One arrow per row, and none at all on a card that promises no figure.
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, ". [") {
			continue
		}
		if got := strings.Count(line, "→"); got > 1 {
			t.Fatalf("expected at most one arrow on a row, got %d: %q", got, line)
		}
		if strings.Contains(line, "Inflame") && strings.Contains(line, "→") {
			t.Fatalf("expected no figure on a card that promises none, got %q", line)
		}
	}
}

// An intent is painted by what it promises, and a composite half by half, so
// "Attack/Defend" is the two things it says it is. The plain tag is what says
// which halves are there, so the check holds whatever the enemy lined up.
func TestEnemyIntent_ColourSaysWhatIsComing(t *testing.T) {
	core.EnableColor(true)
	defer core.EnableColor(false)

	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{
		en.NewJawWorm(core.NewRng(1)),
		en.NewCultist(core.NewRng(1)),
		en.NewAcidSlimeM(core.NewRng(2)),
		en.NewGremlinNob(core.NewRng(3)),
	}

	want := map[string]core.Color{
		"Attack": core.ColorRed,
		"Defend": core.BlockColor,
		"Buff":   core.BuffColor,
		"Debuff": core.ColorBrightMagenta,
	}
	tag := regexp.MustCompile(`\(([^)]*)\)`)

	seen := map[string]bool{}
	for range 3 {
		for _, foe := range g.foes {
			painted := foe.Intent(g.player)

			// The action's name is not painted — an escape before the tag would
			// mean the name had been swept into it.
			if open := strings.Index(painted, "("); open > 0 && strings.Contains(painted[:open], "\x1b[") {
				t.Fatalf("expected the action's name plain, got %q", painted)
			}

			match := tag.FindStringSubmatch(stripANSI(painted))
			if match == nil {
				continue // a Split, or a stun that names itself
			}
			for _, half := range strings.Split(match[1], "/") {
				color, ok := want[half]
				if !ok {
					continue // Unknown and Stunned promise nothing
				}
				seen[half] = true
				if !strings.Contains(painted, "\x1b["+string(color)+"m"+half) {
					t.Fatalf("expected %s painted in its own colour, got %q", half, painted)
				}
			}
		}
		for _, foe := range g.foes {
			foe.TakeTurn(g.player, g.rng)
		}
		g.player.HP = g.player.MAX_HP // the fight itself is not what is under test
	}

	// Three turns of four enemies has to have lined up one of each, or the test
	// proves nothing about the ones it missed.
	for _, half := range []string{"Attack", "Defend", "Buff", "Debuff"} {
		if !seen[half] {
			t.Errorf("no enemy lined up a %s, so its colour went unchecked", half)
		}
	}
}

func TestPrintPileView_DrawPileHiddenWithoutFrozenEye(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Inflame"),
		mustIroncladCard(t, catalog, "Barricade"),
	}

	out := captureStdout(t, func() {
		g.printPileView("Draw Pile", g.player.DrawPile, false)
	})

	if !strings.Contains(out, "Order hidden without Frozen Eye. Showing cards sorted by rarity.") {
		t.Fatalf("expected hidden draw pile message, got %q", out)
	}
	for _, want := range []string{
		"1. [3] Barricade",
		"2. [1] Inflame",
		"3. [1] Strike",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected draw pile listing %q to contain %q", out, want)
		}
	}
}

func TestPrintPileView_DrawPileOrderedWithFrozenEye(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.DrawPile = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Bash"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	out := captureStdout(t, func() {
		g.printPileView("Draw Pile", g.player.DrawPile, true)
	})

	if !strings.Contains(out, "1. [1] Defend") {
		t.Fatalf("expected Frozen Eye ordered draw pile to show top card first, got %q", out)
	}
	if !strings.Contains(out, "2. [2] Bash") {
		t.Fatalf("expected Frozen Eye ordered draw pile to show second card next, got %q", out)
	}
	if !strings.Contains(out, "3. [1] Strike") {
		t.Fatalf("expected Frozen Eye ordered draw pile to show bottom card last, got %q", out)
	}
}

func TestPrintCombatState_ShowsTurnCounter(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.CombatTurnCount = 3
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	out := captureStdout(t, func() {
		g.printCombatState()
	})

	if !strings.Contains(out, "═══ Turn 3 │") {
		t.Fatalf("expected combat UI to show turn counter, got %q", out)
	}
}

func TestShowOverlay_HeadlessRendersInline(t *testing.T) {
	g, _ := newTestGame(t) // testNoInput is set

	// In a headless game showOverlay must not emit escape codes or block on a
	// keypress; it renders the body inline.
	out := captureStdout(t, func() {
		g.showOverlay("Deck", func() { fmt.Print("MARKER") })
	})

	if strings.Contains(out, altScreenEnter) || strings.Contains(out, altScreenLeave) {
		t.Fatalf("headless overlay must not emit alt-screen escapes: %q", out)
	}
	if !strings.Contains(out, "MARKER") {
		t.Fatalf("headless overlay should render the body inline, got %q", out)
	}
}

// allEnemyBuilders is every single-enemy constructor, for invariants that must
// hold across the whole roster.
func allEnemyBuilders() map[string]func(*core.Rng) *en.Enemy {
	return map[string]func(*core.Rng) *en.Enemy{
		"Acid Slime (L)":   en.NewAcidSlimeL,
		"Acid Slime (M)":   en.NewAcidSlimeM,
		"Acid Slime (S)":   en.NewAcidSlimeS,
		"Bear":             en.NewBear,
		"Blue Slaver":      en.NewBlueSlaver,
		"Book of Stabbing": en.NewBookOfStabbing,
		"Bronze Automaton": en.NewBronzeAutomaton,
		"Bronze Orb":       en.NewBronzeOrb,
		"Byrd":             en.NewByrd,
		"Centurion":        en.NewCenturion,
		"Chosen":           en.NewChosen,
		"Cultist":          en.NewCultist,
		"Fat Gremlin":      en.NewFatGremlin,
		"Fungi Beast":      en.NewFungiBeast,
		"Green Louse":      en.NewGreenLouse,
		"Gremlin Leader":   en.NewGremlinLeader,
		"Gremlin Nob":      en.NewGremlinNob,
		"Gremlin Wizard":   en.NewGremlinWizard,
		"Guardian":         en.NewGuardian,
		"Hexaghost":        en.NewHexaghost,
		"Jaw Worm":         en.NewJawWorm,
		"Lagavulin":        en.NewLagavulin,
		"Looter":           en.NewLooter,
		"Mad Gremlin":      en.NewMadGremlin,
		"Mugger":           en.NewMugger,
		"Mystic":           en.NewMystic,
		"Pointy":           en.NewPointy,
		"Red Louse":        en.NewRedLouse,
		"Red Slaver":       en.NewRedSlaver,
		"Romeo":            en.NewRomeo,
		"Sentry":           func(rng *core.Rng) *en.Enemy { return en.NewSentry(rng, false) },
		"Shelled Parasite": en.NewShelledParasite,
		"Shield Gremlin":   en.NewShieldGremlin,
		"Slime Boss":       en.NewSlimeBoss,
		"Snake Plant":      en.NewSnakePlant,
		"Sneaky Gremlin":   en.NewSneakyGremlin,
		"Snecko":           en.NewSnecko,
		"Spheric Guardian": en.NewSphericGuardian,
		"Spike Slime (L)":  en.NewSpikeSlimeL,
		"Spike Slime (M)":  en.NewSpikeSlimeM,
		"Spike Slime (S)":  en.NewSpikeSlimeS,
		"Taskmaster":       en.NewTaskmaster,
		"The Champ":        en.NewChamp,
		"The Collector":    en.NewCollector,
		"Torch Head":       en.NewTorchHead,
	}
}

// An enemy's innate blurb must not name a power it actually carries, or the
// trait is printed twice — once as a frozen string and once live. That is how
// a Shelled Parasite came to show "[Plated Armor 14 (…)] [Plated Armor 13]".
func TestEnemyInnateDesc_DoesNotRepeatALivePower(t *testing.T) {
	for name, build := range allEnemyBuilders() {
		e := build(core.NewRng(1))
		if e.InnateDesc == "" {
			continue
		}
		for _, p := range e.Powers {
			if strings.Contains(e.InnateDesc, string(p.ID())) {
				t.Errorf("%s: innate blurb %q repeats its live %s power",
					name, e.InnateDesc, p.ID())
			}
		}
	}
}

// The reported line, end to end: a Shelled Parasite must show Plated Armor once,
// with the live value.
func TestPrintEnemyRoster_ShowsPlatedArmorOnce(t *testing.T) {
	g, _ := newTestGame(t)
	parasite := en.NewShelledParasite(core.NewRng(1))
	g.foes = []*en.Enemy{parasite}

	out := captureStdout(t, func() { g.printEnemyRoster() })

	if got := strings.Count(out, "Plated Armor"); got != 1 {
		t.Fatalf("expected Plated Armor to appear once, saw %d times in:\n%s", got, out)
	}
	if !strings.Contains(out, "Plated Armor 14 (blocks, and only HP damage dents it)") {
		t.Fatalf("expected the live Plated Armor with its explanation, got:\n%s", out)
	}
}

// And it tracks the real value as the armour is dented.
func TestPrintEnemyRoster_PlatedArmorShowsTheLiveValue(t *testing.T) {
	g, _ := newTestGame(t)
	parasite := en.NewShelledParasite(core.NewRng(1))
	g.foes = []*en.Enemy{parasite}

	parasite.AddPower(core.PowerPlatedArmor, -1) // 14 -> 13
	out := captureStdout(t, func() { g.printEnemyRoster() })

	if !strings.Contains(out, "Plated Armor 13") {
		t.Fatalf("expected the roster to show Plated Armor 13, got:\n%s", out)
	}
	if strings.Contains(out, "Plated Armor 14") {
		t.Fatalf("expected no stale Plated Armor 14, got:\n%s", out)
	}
}

// An intent is a promise about what the move does. Attack/Defend has to mean
// the enemy gains Block; a move that damages you and leaves a debuff behind is
// Attack/Debuff. The Mystic used to claim Attack/Defend while never blocking.
func TestEnemyIntents_AttackDebuffMovesAreLabelledAsSuch(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 100000, 100000

	for name, build := range allEnemyBuilders() {
		foe := build(core.NewRng(3))
		g.foes = []*en.Enemy{foe}
		foe.Allies = &g.foes

		captureStdout(t, func() {
			for range 10 {
				intent := foe.Intent(g.player)
				before := foe.Block

				beforeDebuffs := playerDebuffCount(g)
				foe.TakeTurn(g.player, g.rng)
				gainedBlock := foe.Block > before
				debuffed := playerDebuffCount(g) > beforeDebuffs

				if strings.Contains(intent, "Attack/Defend") && debuffed && !gainedBlock {
					t.Errorf("%s: %q debuffed without gaining Block — that is Attack/Debuff", name, intent)
					return
				}
				if strings.Contains(intent, "Attack/Debuff") && gainedBlock {
					t.Errorf("%s: %q gained Block — that is Attack/Defend", name, intent)
					return
				}
				foe.HP = foe.MAX_HP
				if len(g.foes) == 0 {
					return
				}
			}
		})
	}
}

// playerDebuffCount totals the debuff stacks on the player, so a move that
// leaves one behind can be spotted.
func playerDebuffCount(g *Game) int {
	total := 0
	for _, id := range []core.PowerID{
		core.PowerWeak, core.PowerVulnerable, core.PowerFrail,
		core.PowerEntangle, core.PowerHex, core.PowerConfused,
	} {
		total += g.player.PowerAmount(id)
	}
	return total
}

// The Mystic specifically: the move that started this.
func TestMystic_AttackIsLabelledAttackDebuff(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP, g.player.MAX_HP = 500, 500
	mystic := en.NewMystic(core.NewRng(1))
	g.foes = []*en.Enemy{mystic}
	mystic.Allies = &g.foes

	found := false
	captureStdout(t, func() {
		for range 8 {
			if strings.Contains(mystic.Intent(g.player), "Attack") {
				found = true
				if !strings.Contains(mystic.Intent(g.player), "Attack/Debuff") {
					t.Fatalf("expected the Mystic's attack to read Attack/Debuff, got %q", mystic.Intent(g.player))
				}
			}
			mystic.TakeTurn(g.player, g.rng)
		}
	})
	if !found {
		t.Fatal("the Mystic never lined up its attack")
	}
}

func mustBlockCard(t *testing.T, catalog *cards.Catalog, name string) *core.Card {
	t.Helper()
	if data, ok := core.FindCard(catalog.Ironclad, name); ok {
		return core.NewCard(data, core.ResolveCardEffect(name))
	}
	if data, ok := core.FindCard(catalog.Colorless, name); ok {
		return core.NewCard(data, core.ResolveCardEffect(name))
	}
	t.Fatalf("block card %q not found in catalog", name)
	return nil
}

// fixedBlockPattern reads the Block a card's own text promises. Capital G: a
// power's "gain 3 Block" clause ("Whenever a card is Exhausted, gain 3 Block")
// is not something the hand can preview, and neither is Second Wind's per-card
// gain, which the "for each" test below drops.
var fixedBlockPattern = regexp.MustCompile(`Gain (\d+) Block`)

func fixedBlockInDesc(desc string) (int, bool) {
	m := fixedBlockPattern.FindStringSubmatchIndex(desc)
	if m == nil || strings.HasPrefix(desc[m[1]:], " for each") {
		return 0, false
	}
	n, err := strconv.Atoi(desc[m[2]:m[3]])
	if err != nil {
		return 0, false
	}
	return n, true
}

// Every card that promises a fixed amount of Block must show it on the hand,
// and the number shown must be the number its effect grants (at Dexterity 0,
// no Frail) — otherwise the tag lies, or is missing where the player looks for
// it. The cards are read off the catalog rather than listed here: a list kept
// by hand is exactly what let Impervious ship with no tag at all.
func TestBlockPreview_EveryFixedBlockCardPreviewsWhatItGrants(t *testing.T) {
	_, catalog := newTestGame(t)

	pool := append(append([]core.CardData{}, catalog.Ironclad...), catalog.Colorless...)
	checked := 0
	for _, data := range pool {
		// The Special colourless cards (Safety, Miracle, the Shivs) are the ones
		// only another card can hand you, and none of them is implemented: they
		// have no effect to preview.
		if data.Rarity == core.RaritySpecial {
			continue
		}
		base, ok := fixedBlockInDesc(data.Desc)
		if !ok {
			continue
		}
		checked++
		assertPreviewMatchesGain(t, data.Name, false, base)
		if plus, ok := fixedBlockInDesc(data.DescPlus); ok && plus != base {
			assertPreviewMatchesGain(t, data.Name+"+", true, plus)
		}
	}
	if checked < 10 {
		t.Fatalf("expected the catalog scan to find the block cards, it found %d", checked)
	}
}

// assertPreviewMatchesGain runs one card: what the hand promises, then what the
// card does, in a fresh game because some of these set per-turn state.
func assertPreviewMatchesGain(t *testing.T, label string, upgraded bool, want int) {
	t.Helper()
	t.Run(label, func(t *testing.T) {
		g, catalog := newTestGame(t)
		name := strings.TrimSuffix(label, "+")
		card := mustBlockCard(t, catalog, name)
		if upgraded {
			card.Upgrade()
		}
		g.player.Hand = nil
		g.player.Block = 0
		g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

		info, ok := core.BlockPreview(g.player, card)
		if !ok {
			t.Fatalf("%s promises %d Block and previews none", label, want)
		}
		if info.Amount != want {
			t.Fatalf("%s previews %d Block, its text promises %d", label, info.Amount, want)
		}

		captureStdout(t, func() {
			card.Effect(g, g.player, &g.foes[0].Combatant, card)
		})
		if got := int(g.player.Block); got != want {
			t.Fatalf("%s granted %d Block, its text promises %d", label, got, want)
		}
	})
}

// The previewed tag runs through CalcBlock, so it reflects Dexterity and Frail
// exactly like the real gain.
func TestBlockPreview_TagReflectsDexterityAndFrail(t *testing.T) {
	g, catalog := newTestGame(t)
	defend := mustBlockCard(t, catalog, "Defend")

	info, _ := core.BlockPreview(g.player, defend)
	if got := g.player.CalcBlock(info.Amount); got != 5 {
		t.Fatalf("Defend at Dex 0: CalcBlock = %d, want 5", got)
	}

	g.player.Dexterity = 2
	if got := g.player.CalcBlock(info.Amount); got != 7 {
		t.Fatalf("Defend at Dex 2: CalcBlock = %d, want 7", got)
	}

	g.player.AddPower(core.PowerFrail, 1)
	if got := g.player.CalcBlock(info.Amount); got != 5 { // floor((5+2)*0.75)=5
		t.Fatalf("Defend at Dex 2 + Frail: CalcBlock = %d, want 5", got)
	}
}

// Playing a block card logs the Block gained (after Dexterity), and the log
// value matches the Block actually added.
func TestPlayCard_LogsBlockGainedWithDexterity(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Dexterity = 2
	defend := mustBlockCard(t, catalog, "Defend")
	g.player.Hand = []*core.Card{defend}
	g.player.Energy = 3
	g.player.Block = 0
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	out := captureStdout(t, func() { g.playCard(0) })

	if !strings.Contains(out, "gains 7 Block. (7)") {
		t.Fatalf("expected block-gain log 'gains 7 Block. (7)', got:\n%s", out)
	}
	if g.player.Block != 7 {
		t.Fatalf("expected 7 Block gained, got %d", g.player.Block)
	}
}

// The relic view is the only place a relic's description can be read after the
// moment it was picked up, so it must show every relic with its text.
func TestPrintRelicView_ShowsEveryRelicWithItsDescription(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{
		{Name: "Burning Blood", Desc: "At the end of combat, heal 6 HP."},
		{Name: "Torii", Desc: "Whenever you would receive 5 or less unblocked Attack damage, reduce it to 1."},
	}

	out := captureStdout(t, func() { g.printRelicView() })

	for _, want := range []string{
		"Burning Blood", "At the end of combat, heal 6 HP.",
		"Torii", "reduce it to 1.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected the relic view to contain %q, got:\n%s", want, out)
		}
	}
}

// A counter relic shows its progress, the same way the status line does.
func TestPrintRelicView_ShowsCounterProgress(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{
		{Name: "Happy Flower", Desc: "Every 3 turns, gain [E]."},
	}
	g.player.RestorePersistentRelicCounters(map[string]int{"Happy Flower": 2})

	out := captureStdout(t, func() { g.printRelicView() })

	if !strings.Contains(out, "Happy Flower 2/3") {
		t.Fatalf("expected the counter in the relic view, got:\n%s", out)
	}
}

// With no relics it says so rather than printing an empty list.
func TestPrintRelicView_HandlesAnEmptyCollection(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = nil

	out := captureStdout(t, func() { g.printRelicView() })

	if !strings.Contains(out, "(none)") {
		t.Fatalf("expected the empty relic view to say so, got:\n%s", out)
	}
}

// The status line and the relic view name relics identically — they share one
// helper, and this pins that they cannot drift apart.
func TestRelicDisplayName_MatchesTheStatusLine(t *testing.T) {
	g, _ := newTestGame(t)
	plain := core.Relic{Name: "Anchor", Desc: "Start each combat with 10 Block."}
	counter := core.Relic{Name: "Happy Flower", Desc: "Every 3 turns, gain [E]."}
	g.player.Relics = []core.Relic{plain, counter}
	g.player.RestorePersistentRelicCounters(map[string]int{"Happy Flower": 1})

	if got := g.relicDisplayName(plain); got != "Anchor" {
		t.Errorf("expected a plain relic to render as its name, got %q", got)
	}
	if got := g.relicDisplayName(counter); got != "Happy Flower 1/3" {
		t.Errorf("expected the counter appended, got %q", got)
	}
}

// Pressing 'l' at any prompt opens the view, the way 'd' opens the deck.
func TestRelicKey_OpensTheRelicView(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{
		{Name: "Burning Blood", Desc: "At the end of combat, heal 6 HP."},
	}

	var handled bool
	out := captureStdout(t, func() { handled = g.handleGlobalKey(keyRelics) })

	if !handled {
		t.Fatal("expected 'l' to be handled as a global shortcut")
	}
	if !strings.Contains(out, "At the end of combat, heal 6 HP.") {
		t.Fatalf("expected the relic view to be rendered, got:\n%s", out)
	}
}

// ...including inside combat, the one prompt that advertises the key and the
// one that used to swallow it: the turn loop kept its own copy of the shortcut
// list, and 'l' was never added to the copy.
func TestRelicKey_OpensTheRelicViewInCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = []core.Relic{
		{Name: "Burning Blood", Desc: "At the end of combat, heal 6 HP."},
	}
	g.foes = []*en.Enemy{en.NewJawWorm(g.rng)}
	g.queuedKeys = []byte{keyRelics, keyEndTurn}

	out := captureStdout(t, func() { g.HandleUserTurn() })

	if !strings.Contains(out, "At the end of combat, heal 6 HP.") {
		t.Fatalf("expected 'l' to open the relic view mid-combat, got:\n%s", out)
	}
	// The overlay is a look, not a move: the turn ran on to the 'e' that follows.
	if len(g.queuedKeys) != 0 {
		t.Fatalf("expected the turn to consume both keys, %q left", g.queuedKeys)
	}
}

// Every other overlay key reaches the combat loop through the same door, so a
// future one cannot go missing there the way the relic key did.
func TestCombatLoop_RoutesEveryOverlayKeyThroughTheGlobalHandler(t *testing.T) {
	for _, tc := range []struct {
		key  byte
		want string
	}{
		{keyDeck, "Deck"},
		{keyDrawPile, "Draw Pile"},
		{keyDiscardPile, "Discard Pile"},
		{keyExhaustPile, "Exhaust Pile"},
		{keyRelics, "Relics"},
	} {
		g, _ := newTestGame(t)
		g.foes = []*en.Enemy{en.NewJawWorm(g.rng)}
		g.queuedKeys = []byte{tc.key, keyEndTurn}

		out := captureStdout(t, func() { g.HandleUserTurn() })

		if !strings.Contains(out, tc.want) {
			t.Fatalf("expected %q in combat to show the %s view, got:\n%s", tc.key, tc.want, out)
		}
	}
}

// The key must not collide with the ones already bound.
func TestRelicKey_DoesNotCollide(t *testing.T) {
	bound := map[byte]string{
		keyEndTurn: "end turn", keyQuit: "quit", keyMap: "map", keyDeck: "deck",
		keyDrawPile: "draw", keyDiscardPile: "discard", keyExhaustPile: "exhaust",
		keyPotion: "potion", keyRestart: "restart",
	}
	if what, taken := bound[keyRelics]; taken {
		t.Fatalf("the relic key %q is already bound to %s", keyRelics, what)
	}
}

// The prompt advertises the new key.
func TestCombatPrompt_AdvertisesTheRelicKey(t *testing.T) {
	g, _ := newTestGame(t)
	out := captureStdout(t, func() { g.printCombatState() })

	if !strings.Contains(out, "[L] relics") {
		t.Fatalf("expected the prompt to list the relic key, got:\n%s", out)
	}
}

// withPotion gives the player a potion that is usable on the map.
func withPotion(g *Game) {
	g.player.Potions = []core.Potion{{Name: "Fruit Juice", Desc: "Raise your Max HP by 5."}}
}

// The path prompt lists rooms and nothing else. 'v' still works, it is just not
// advertised — the same as [M] map and [D] deck.
func TestChooseNextRoom_DoesNotAdvertiseThePotionKey(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct1(core.NewRng(1))
	withPotion(g)
	if !g.hasOutOfCombatPotion() {
		t.Fatal("precondition: the potion should be usable on the map")
	}
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.chooseNextRoom(0, g.actMap.StartingCols()) })

	if strings.Contains(out, "use a potion") {
		t.Fatalf("expected no potion hint in the path prompt, got:\n%s", out)
	}
	if !strings.Contains(out, "Choose your path to Floor 1:") {
		t.Fatalf("expected the path prompt itself, got:\n%s", out)
	}
}

// The prompt names the floor the map above it names. The City's first row is
// floor 18 and the Beyond's is 35; the prompt counted from 1 every act, so a
// player standing on floor 18 was asked for their path to floor 1.
func TestChooseNextRoom_NamesTheRunsFloorNotTheActsRow(t *testing.T) {
	for _, tc := range []struct {
		act, row, want int
	}{
		{act: 1, row: 0, want: 1},
		{act: 2, row: 0, want: 18},
		{act: 2, row: 5, want: 23},
		{act: 3, row: 0, want: 35},
	} {
		g, _ := newTestGame(t)
		g.act = tc.act
		g.actMap = actmap.GenerateAct(core.NewRng(1), tc.act)
		g.queuedInputs = []uint{1}

		cols := g.actMap.StartingCols()
		if tc.row > 0 {
			cols = nil
			for col := range g.actMap.Cols {
				if g.actMap.NodeAt(tc.row, col) != nil {
					cols = append(cols, col)
				}
			}
		}
		out := captureStdout(t, func() { g.chooseNextRoom(tc.row, cols) })

		want := fmt.Sprintf("Choose your path to Floor %d:", tc.want)
		if !strings.Contains(out, want) {
			t.Fatalf("act %d row %d: expected %q, got:\n%s", tc.act, tc.row, want, out)
		}
	}
}

// Same for the step into the boss.
func TestChooseBossRoom_DoesNotAdvertiseThePotionKey(t *testing.T) {
	g, _ := newTestGame(t)
	g.actMap = actmap.GenerateAct1(core.NewRng(1))
	withPotion(g)
	g.queuedInputs = []uint{1}

	out := captureStdout(t, func() { g.chooseBossRoom() })

	if strings.Contains(out, "use a potion") {
		t.Fatalf("expected no potion hint at the boss prompt, got:\n%s", out)
	}
}

// The key still opens the potion menu from a map prompt.
func TestPotionKey_StillWorksOutOfCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.inCombat = false
	withPotion(g)
	g.queuedInputs = []uint{2} // Cancel

	var handled bool
	out := captureStdout(t, func() { handled = g.handleGlobalKey(keyPotion) })

	if !handled {
		t.Fatal("expected 'v' to remain a global shortcut out of combat")
	}
	if !strings.Contains(out, "Use a potion:") {
		t.Fatalf("expected the potion menu to open, got:\n%s", out)
	}
}

// readSingleDigit takes exactly one keypress, whatever the surrounding prompt
// is doing — a menu reached mid-way through a two-digit choice must not leave a
// digit behind for that choice to swallow.
func TestReadSingleDigit_ConsumesExactlyOneDigit(t *testing.T) {
	g, _ := newTestGame(t)
	g.testNoInput = false
	// Two keys queued: the menu must take the first and leave the second.
	g.queuedKeys = []byte{'2', '7'}

	if got := g.readSingleDigit(4); got != 2 {
		t.Fatalf("expected the first digit, got %d", got)
	}
	if len(g.queuedKeys) != 1 || g.queuedKeys[0] != '7' {
		t.Fatalf("expected the second key to be left untouched, got %q", g.queuedKeys)
	}
}

// The contrast that matters: given the same two keys, Read on a big menu takes
// both as one two-digit choice, while readSingleDigit takes only the first.
// That is exactly why the potion menu cannot share Read — the shop's prompt is
// big enough to extend, and would eat the potion's digit.
func TestReadSingleDigit_TakesOneKeyWhereReadWouldTakeTwo(t *testing.T) {
	big, _ := newTestGame(t)
	big.testNoInput = false
	big.queuedKeys = []byte{'1', '2'}
	if got := big.Read(12); got != 12 {
		t.Fatalf("expected Read on a 12-option menu to build 12 from both keys, got %d", got)
	}
	if len(big.queuedKeys) != 0 {
		t.Fatalf("expected Read to consume both keys, %q left", big.queuedKeys)
	}

	small, _ := newTestGame(t)
	small.testNoInput = false
	small.queuedKeys = []byte{'1', '2'}
	if got := small.readSingleDigit(9); got != 1 {
		t.Fatalf("expected readSingleDigit to take only the first key, got %d", got)
	}
	if len(small.queuedKeys) != 1 || small.queuedKeys[0] != '2' {
		t.Fatalf("expected the second key to survive for the outer prompt, got %q", small.queuedKeys)
	}
}

// Reading the player's keys (input.go).

func TestRead_QueuedInputsSupportsMultiDigitChoices(t *testing.T) {
	g, _ := newTestGame(t)
	g.queuedInputs = []uint{12}

	if got := g.Read(15); got != 12 {
		t.Fatalf("expected queued multi-digit choice 12, got %d", got)
	}
}

// A full hand is ten cards and ten keys: '1'–'9' and then '0'. Every one of them
// resolves on the keypress — no card needs two, and none waits to find out
// whether a second digit is coming.
func TestReadHandSelection_TenthCardIsTheZeroKey(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < 10; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}

	// No queued keys anywhere: a second one would be read if any of these waited.
	if idx, ok := g.readHandSelection('1'); !ok || idx != 0 {
		t.Fatalf("'1': got idx=%d ok=%v, want idx=0 ok=true", idx, ok)
	}
	if idx, ok := g.readHandSelection('9'); !ok || idx != 8 {
		t.Fatalf("'9': got idx=%d ok=%v, want idx=8 ok=true", idx, ok)
	}
	if idx, ok := g.readHandSelection('0'); !ok || idx != 9 {
		t.Fatalf("'0': got idx=%d ok=%v, want idx=9 ok=true", idx, ok)
	}
}

// The tenth key is nothing when there is no tenth card.
func TestReadHandSelection_ZeroIsRefusedByAShortHand(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}

	captureStdout(t, func() {
		if idx, ok := g.readHandSelection('0'); ok {
			t.Fatalf("'0' on a 1-card hand: expected rejection, got idx=%d", idx)
		}
	})
}

// A card menu numbers its rows the way the hand does: 1–9, then 0 for the
// tenth, so a card answers to the same key wherever it is offered. A full hand
// fills the digits, so its Skip takes the key it always answered to.
func TestChooseCardFromSlice_TenthRowIsTheZeroKey(t *testing.T) {
	g, catalog := newTestGame(t)
	g.testNoInput = false
	deal := func(n int) []*core.Card {
		out := make([]*core.Card, 0, n)
		for range n {
			out = append(out, mustIroncladCard(t, catalog, "Strike"))
		}
		return out
	}

	t.Run("ten cards, the tenth is 0", func(t *testing.T) {
		g.player.Hand = deal(10)
		g.queuedKeys = []byte{'0'}
		var idx int
		out := captureStdout(t, func() { idx = g.ChooseHandCard("Choose a card:", false) })
		if idx != 9 {
			t.Fatalf("expected '0' to choose the tenth card, got %d", idx)
		}
		if !strings.Contains(out, "    0. [1] Strike") {
			t.Fatalf("expected the tenth row numbered 0, got:\n%s", out)
		}
	})

	t.Run("nine cards and a Skip, the Skip is 0", func(t *testing.T) {
		g.player.Hand = deal(9)
		g.queuedKeys = []byte{'0'}
		var idx int
		out := captureStdout(t, func() { idx = g.ChooseHandCard("Choose a card:", true) })
		if idx != -1 {
			t.Fatalf("expected '0' to take the tenth row, the Skip, got %d", idx)
		}
		if !strings.Contains(out, "    0. Skip") {
			t.Fatalf("expected the Skip numbered 0, got:\n%s", out)
		}
	})

	t.Run("a full hand and a Skip, the Skip is Esc", func(t *testing.T) {
		g.player.Hand = deal(10)
		g.queuedKeys = []byte{'0'}
		var idx int
		out := captureStdout(t, func() { idx = g.ChooseHandCard("Choose a card:", true) })
		if idx != 9 {
			t.Fatalf("expected '0' to still be the tenth card, got %d", idx)
		}
		if !strings.Contains(out, "    [Esc] Skip") {
			t.Fatalf("expected the Skip to move to Esc, got:\n%s", out)
		}

		g.player.Hand = deal(10)
		g.queuedKeys = []byte{keyEsc}
		captureStdout(t, func() { idx = g.ChooseHandCard("Choose a card:", true) })
		if idx != -1 {
			t.Fatalf("expected Esc to skip, got %d", idx)
		}
	})

	// Beyond ten rows the digits cannot reach, so the old numbering stands.
	t.Run("a longer list keeps plain numbers", func(t *testing.T) {
		g.player.DiscardPile = deal(12)
		g.queuedInputs = []uint{12}
		var idx int
		out := captureStdout(t, func() { idx = g.ChooseDiscardCard("Choose a card:", false) })
		if idx != 11 {
			t.Fatalf("expected row 12 to be reachable, got %d", idx)
		}
		if !strings.Contains(out, "    10. [1] Strike") {
			t.Fatalf("expected a 12-row list to keep numbering row 10, got:\n%s", out)
		}
	})
}

// A leading digit that cannot begin a two-digit option resolves immediately
// (no wait), even with a 10-card hand.
func TestReadHandSelection_NonPrefixDigitResolvesImmediately(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = nil
	for i := 0; i < 10; i++ {
		g.player.Hand = append(g.player.Hand, mustIroncladCard(t, catalog, "Strike"))
	}

	// No queued keys: '5' must resolve without reading a second key.
	if idx, ok := g.readHandSelection('5'); !ok || idx != 4 {
		t.Fatalf("'5' on a 10-card hand: got idx=%d ok=%v, want idx=4 ok=true", idx, ok)
	}
}

// A digit that has to wait says so. Raw mode echoes nothing, so the wait used
// to be silent and unsigned — pressing '1' at a twelve-option menu looked like
// a missed keypress, and pressing it again to make sure chose option 11.
func TestRead_EchoesADigitThatIsStillWaiting(t *testing.T) {
	g, _ := newTestGame(t)
	g.testNoInput = false
	g.queuedKeys = []byte{'1', '\r'}

	var choice uint
	out := captureStdout(t, func() { choice = g.Read(12) })

	if choice != 1 {
		t.Fatalf("expected '1' + Enter to choose 1, got %d", choice)
	}
	if !strings.Contains(out, "Typed 1_") {
		t.Fatalf("expected the pending digit to be echoed, got:\n%s", out)
	}
	// And what it can still become: 10, 11 or 12, not 10–19.
	if !strings.Contains(out, "10–12") {
		t.Fatalf("expected the reachable options to be named, got:\n%s", out)
	}
}

// A digit typed by mistake can be taken back. Every other key either confirms
// it, extends it, or is ignored, so without this the only way out of a wrong
// first digit is to choose something.
func TestRead_EscClearsAPendingDigit(t *testing.T) {
	g, _ := newTestGame(t)
	g.testNoInput = false
	g.queuedKeys = []byte{'1', keyEsc, '3'}

	var choice uint
	out := captureStdout(t, func() { choice = g.Read(12) })

	if choice != 3 {
		t.Fatalf("expected Esc to clear the 1 and '3' to choose 3, got %d", choice)
	}
	if !strings.Contains(out, "Cleared.") {
		t.Fatalf("expected the clear to be announced, got:\n%s", out)
	}
}

// A small hand never waits and rejects out-of-range digits.
func TestReadHandSelection_SmallHandRejectsOutOfRange(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Strike"),
		mustIroncladCard(t, catalog, "Defend"),
	}

	if idx, ok := g.readHandSelection('2'); !ok || idx != 1 {
		t.Fatalf("'2' on a 2-card hand: got idx=%d ok=%v, want idx=1 ok=true", idx, ok)
	}
	captureStdout(t, func() {
		if idx, ok := g.readHandSelection('7'); ok {
			t.Fatalf("'7' on a 2-card hand: expected rejection, got idx=%d", idx)
		}
	})
}

// A choice that hands over cards says what they do underneath it. "Become
// Cursed: Pain" and "Obtain 5 Apparitions" name a card and stop there, which is
// no basis for a decision when the whole of a curse is its text.
func TestEventMenu_DescribesTheCardsAChoiceGrants(t *testing.T) {
	g, _ := newTestGame(t)

	rummage := EventChoice{
		Label:       "Rummage",
		Description: "Become Cursed: Pain. Obtain Warped Tongs.",
		Actions: []EventAction{
			AddCurse{name: "Pain"},
			AppendRelic{relic: core.Relic{Name: "Warped Tongs", Desc: "Upgrade a random card each turn."}},
		},
	}
	lines := g.grantedCardLines(rummage)
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "Pain — ") {
		t.Fatalf("expected one line describing Pain, got %v", lines)
	}

	// Five copies are one card to explain, not five.
	ghosts := EventChoice{
		Label:   "Accept",
		Actions: []EventAction{GainNamedCards{name: "Apparition", count: 5}},
	}
	lines = g.grantedCardLines(ghosts)
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "Apparition — ") {
		t.Fatalf("expected one line describing Apparition, got %v", lines)
	}

	// A choice that adds no cards adds no lines.
	if lines := g.grantedCardLines(EventChoice{
		Label:   "Forge",
		Actions: []EventAction{UpgradeChosenDeckCard{}},
	}); len(lines) != 0 {
		t.Fatalf("expected no card lines under a choice that grants none, got %v", lines)
	}
}

// The event menu describes a choice with its Description when it has one, and
// falls back to what its actions say they do — a fight or a card draft would
// otherwise be offered as "Nothing happens.". Never both: a choice carrying a
// Description that its actions repeat must not print the sentence twice.
func TestEventChoiceText_PrefersDescriptionThenActions(t *testing.T) {
	described := EventChoice{
		Label:       "Outrun",
		Description: "Obtain Golden Idol. Become Cursed: Injury.",
		Actions: []EventAction{
			GainSpecificRelic{relic: goldenIdol},
			AddCurse{name: "Injury"},
		},
	}
	if got := eventChoiceText(described); got != described.Description {
		t.Fatalf("expected the Description alone, got %q", got)
	}

	fight := EventChoice{Label: "Fight", Actions: []EventAction{maskedBanditsFight{}}}
	if got := eventChoiceText(fight); got != (maskedBanditsFight{}).String() {
		t.Fatalf("expected a described fight, got %q", got)
	}

	if got := eventChoiceText(EventChoice{Label: "Leave"}); got != "Nothing happens." {
		t.Fatalf("expected an empty choice to read as nothing happening, got %q", got)
	}
}

// The markers are the spine of the combat log: whose turn it is, and where it
// changed hands. Without the last two, everything the turn's end sets off —
// Orichalcum, Metallicize, a Burn — reads as a tail on the last card played.
func TestCombatLog_MarksEveryTurnBoundary(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.HP, g.player.MAX_HP = 400, 400
	g.queuedKeys = []byte{keyEndTurn, keyEndTurn}

	out := captureStdout(t, func() { g.runCombat() })

	at := 0
	for _, marker := range []string{
		"── Your turn ──",
		"── You end your turn ──",
		"── Enemy turn ──",
		"── Your turn ──",
	} {
		i := strings.Index(out[at:], marker)
		if i < 0 {
			t.Fatalf("expected %q after position %d, got:\n%s", marker, at, out)
		}
		at += i + len(marker)
	}
}

// Block is announced before it lands, so whatever answers the gain — Juggernaut
// throwing the Block straight back — reads under the line that caused it rather
// than above it.
func TestBlockIsAnnouncedBeforeWhatAnswersIt(t *testing.T) {
	t.Run("from a card", func(t *testing.T) {
		g, catalog := newTestGame(t)
		g.foes = []*en.Enemy{newDummyEnemy(50)}
		g.player.AddPower(core.PowerJuggernaut, 5)
		g.player.Hand = []*core.Card{mustBlockCard(t, catalog, "Defend")}
		g.player.Energy = 3

		out := captureStdout(t, func() { g.playCard(0) })

		gain := strings.Index(out, "gains 5 Block. (5)")
		answer := strings.Index(out, "Juggernaut deals 5 damage.")
		if gain < 0 || answer < 0 {
			t.Fatalf("expected the Block and Juggernaut's answer, got:\n%s", out)
		}
		if gain > answer {
			t.Fatalf("expected the Block line before Juggernaut's, got:\n%s", out)
		}
	})

	t.Run("from a power", func(t *testing.T) {
		g, _ := newTestGame(t)
		g.foes = []*en.Enemy{newDummyEnemy(50)}
		g.player.AddPower(core.PowerJuggernaut, 5)
		g.player.AddPower(core.PowerMetallicize, 4)

		out := captureStdout(t, func() { g.player.TickPowersEndOfTurn(g) })

		grant := strings.Index(out, "Metallicize grants 4 Block.")
		answer := strings.Index(out, "Juggernaut deals 5 damage.")
		if grant < 0 || answer < 0 {
			t.Fatalf("expected the Metallicize grant and Juggernaut's answer, got:\n%s", out)
		}
		if grant > answer {
			t.Fatalf("expected Metallicize's line before Juggernaut's, got:\n%s", out)
		}
	})
}

// ─── The two-space indent ────────────────────────────────────────────────────

// Everything the run says is indented two spaces. The exceptions are the
// banners that head a whole screen — the act, the boss, the turn, the defeat —
// and they are never printed by a card, a power, a potion or an event.
//
// unindentedLines is what a stretch of run output should have none of.
func unindentedLines(out string) []string {
	var stray []string
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !strings.HasPrefix(line, "  ") {
			stray = append(stray, line)
		}
	}
	return stray
}

// The event actions that answer with the player's own status line: it used to
// go out at column 0, so reading the Cursed Tome printed "Ironclad HP: 83/84"
// hard against the margin between two indented lines.
func TestEventActions_PrintTheStatusLineIndented(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action EventAction
	}{
		{"lose HP", LoseHP{amount: 3}},
		{"heal", Heal{amount: 3}},
		{"gain Max HP", AddMaxHP{amount: 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newTestGame(t)
			g.player.HP = 40

			out := captureStdout(t, func() { tc.action.Apply(g) })

			if !strings.Contains(out, "Ironclad HP:") {
				t.Fatalf("precondition: expected the status line, got:\n%s", out)
			}
			if stray := unindentedLines(out); len(stray) > 0 {
				t.Fatalf("expected every line indented, got %q in:\n%s", stray, out)
			}
		})
	}
}

// The same for the fight: the reshuffle note sits in the middle of a turn's log
// and was the one line in it starting at the margin.
func TestCombatLog_ReshuffleNoteIsIndented(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.DrawPile = nil
	g.player.DiscardPile = []*core.Card{mustIroncladCard(t, catalog, "Strike")}

	out := captureStdout(t, func() { g.DrawCards(1) })

	if !strings.Contains(out, "Reshuffled discard pile into draw pile.") {
		t.Fatalf("precondition: expected the reshuffle note, got:\n%s", out)
	}
	if stray := unindentedLines(out); len(stray) > 0 {
		t.Fatalf("expected every line indented, got %q in:\n%s", stray, out)
	}
}

// And the event that reported it: the whole reading, top to bottom, with
// nothing left at the margin.
func TestCursedTome_ReadsWithEveryLineIndented(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 80
	g.queuedInputs = []uint{1} // Stop

	out := captureStdout(t, func() { cursedTomeReading{}.Apply(g) })

	if stray := unindentedLines(out); len(stray) > 0 {
		t.Fatalf("expected every line of the reading indented, got %q in:\n%s", stray, out)
	}
}
