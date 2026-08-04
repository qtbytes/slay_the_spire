package game

import (
	"strings"
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/cards"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// TestPowerStacksAndTurnHooks verifies the power system's core contract:
// applying the same power stacks its amount, and the start-of-turn hook fires.
func TestPowerStacksAndTurnHooks(t *testing.T) {
	g, _ := newTestGame(t)

	g.player.AddPower(core.PowerDemonForm, 2)
	g.player.AddPower(core.PowerDemonForm, 3) // stacks to 5
	if got := g.player.PowerAmount(core.PowerDemonForm); got != 5 {
		t.Fatalf("expected Demon Form to stack to 5, got %d", got)
	}

	strBefore := g.player.Strength
	g.player.TickPowersStartOfTurn(g)
	if got := g.player.Strength - strBefore; got != 5 {
		t.Fatalf("expected Demon Form to grant 5 Strength on turn start, got %d", got)
	}
}

// TestExhaustBroadcastsToMultiplePowers proves the hook bus lets more than one
// power react to the same event — the single-slot OnCardExhausted closure could
// not scale to a second class's exhaust-reactive power without being edited.
func TestExhaustBroadcastsToMultiplePowers(t *testing.T) {
	g, catalog := newTestGame(t)

	g.player.AddPower(core.PowerDarkEmbrace, 1) // draw 1 on exhaust
	g.player.AddPower(core.PowerFeelNoPain, 3)  // gain 3 Block on exhaust
	g.player.Block = 0
	g.player.DrawPile = []*core.Card{mustIroncladCard(t, catalog, "Strike")}

	handBefore := len(g.player.Hand)
	g.player.TriggerCardExhausted(g)

	if g.player.Block != 3 {
		t.Fatalf("expected Feel No Pain to grant 3 Block on exhaust, got %d", g.player.Block)
	}
	if got := len(g.player.Hand) - handBefore; got != 1 {
		t.Fatalf("expected Dark Embrace to draw 1 card on the same exhaust event, got %d", got)
	}
}

// TestJuggernautFiresFromCoreGainBlock proves a core-fired hook (OnGainBlock,
// dispatched from Role.GainRawBlock) reaches combat ops via the stored
// PowerContext — installCombatHooks called SetPowerContext.
func TestJuggernautFiresFromCoreGainBlock(t *testing.T) {
	g, _ := newTestGame(t)
	target := newDummyEnemy(20)
	g.foes = []*en.Enemy{target}

	g.player.AddPower(core.PowerJuggernaut, 5)
	g.player.GainRawBlock(1) // any Block gain should trigger Juggernaut

	if target.HP != 15 {
		t.Fatalf("expected Juggernaut to deal 5 damage on Block gain (20 -> 15), got HP %d", target.HP)
	}
}

// TestRuptureFiresOncePerCardHPLoss verifies Rupture grants Strength exactly
// once per card-caused HP loss (the old dual-path implementation double-fired).
func TestRuptureFiresOncePerCardHPLoss(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerRupture, 2)

	before := g.player.Strength
	g.RecordLoseHPFromCard(3) // the single "lost HP from a card" signal

	if got := g.player.Strength - before; got != 2 {
		t.Fatalf("expected Rupture to grant 2 Strength once, got %d", got)
	}
}

// Rupture counts HP the player's own deck takes off, whatever shape it arrives
// in: a card played, a card sitting in hand, a power a card left behind, and the
// damage a Burn deals for whatever gets past Block. The two powers were the
// reported gap — a Brutality and a Combust cut you every turn and the Strength
// never came.
func TestRupture_CountsEveryWayYourOwnDeckCutsYou(t *testing.T) {
	for _, tc := range []struct {
		name string
		cut  func(t *testing.T, g *Game)
	}{
		{"Brutality, at the start of the turn", func(t *testing.T, g *Game) {
			g.player.AddPower(core.PowerBrutality, 1)
			g.player.TickPowersStartOfTurn(g)
		}},
		{"Combust, at the end of it", func(t *testing.T, g *Game) {
			g.player.AddPower(core.PowerCombust, 5)
			g.player.TickPowersEndOfTurn(g)
		}},
		{"a Regret left in hand", func(t *testing.T, g *Game) {
			g.player.Hand = []*core.Card{mustCurseCard(t, g.catalog, "Regret")}
			g.endOfTurnHandEffects()
		}},
		{"a Burn's damage, for what gets past Block", func(t *testing.T, g *Game) {
			g.player.Hand = []*core.Card{core.MakeBurn()}
			g.endOfTurnHandEffects()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newTestGame(t)
			g.player.AddPower(core.PowerRupture, 2)
			g.player.HP = 60
			before := g.player.Strength

			captureStdout(t, func() { tc.cut(t, g) })

			if g.player.HP >= 60 {
				t.Fatalf("precondition: expected the HP to be lost, got %d", g.player.HP)
			}
			if got := g.player.Strength - before; got != 2 {
				t.Fatalf("expected Rupture to answer with 2 Strength, got %d", got)
			}
		})
	}
}

// A Burn a Block eats whole costs no HP, so there is nothing for Rupture to
// answer — the wiki draws that line itself.
func TestRupture_IgnoresABurnTheBlockAte(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerRupture, 2)
	g.player.Block = 20
	g.player.Hand = []*core.Card{core.MakeBurn()}
	before := g.player.Strength

	captureStdout(t, func() { g.endOfTurnHandEffects() })

	if got := g.player.Strength; got != before {
		t.Fatalf("expected no Strength for damage that never reached HP, got %d -> %d", before, got)
	}
}

// And what the fight takes off is the fight's, not the deck's: a Thorns answering
// your attack is not a card cutting you.
func TestRupture_IgnoresHPTheFightTakes(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerRupture, 2)
	g.player.HP = 60
	before := g.player.Strength

	captureStdout(t, func() { g.player.TakeRawDamage(5) })

	if g.player.HP != 55 {
		t.Fatalf("precondition: expected 5 HP taken, got %d", g.player.HP)
	}
	if got := g.player.Strength; got != before {
		t.Fatalf("expected no Strength from damage the deck did not deal, got %d -> %d", before, got)
	}
}

// TestRageIsTurnScoped verifies Rage grants Block per Attack played and then
// expires at end of turn via the zero-and-prune mechanism.
func TestRageIsTurnScoped(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerRage, 3)
	g.player.Block = 0

	g.player.TriggerCardPlayed(g, core.TypeAttack)
	if g.player.Block != 3 {
		t.Fatalf("expected Rage to grant 3 Block on an Attack, got %d", g.player.Block)
	}
	g.player.TriggerCardPlayed(g, core.TypeSkill)
	if g.player.Block != 3 {
		t.Fatalf("expected Rage not to trigger on a Skill, got %d", g.player.Block)
	}

	g.player.TickPowersEndOfTurn(g)
	if g.player.HasPower(core.PowerRage) {
		t.Fatalf("expected Rage to expire (be pruned) at end of turn")
	}
}

// TestCombustDamageStacks proves the migration fixed the old overwrite bug:
// two Combusts now deal summed damage to all enemies at end of turn.
func TestCombustDamageStacks(t *testing.T) {
	g, _ := newTestGame(t)
	target := newDummyEnemy(20)
	g.foes = []*en.Enemy{target}

	g.player.AddPower(core.PowerCombust, 5)
	g.player.AddPower(core.PowerCombust, 5) // stacks to 10, not overwrites

	g.player.TickPowersEndOfTurn(g)

	if target.HP != 10 {
		t.Fatalf("expected Combust to deal 10 stacked damage (20 -> 10), got HP %d", target.HP)
	}
}

// TestFlameBarrierIsTurnScopedButThornsIsPermanent proves the timing fix:
// Flame Barrier reflects for the whole enemy turn (it must survive to the
// start of the player's next turn, where it then expires), whereas Thorns
// from Bronze Scales persists across turns.
func TestFlameBarrierIsTurnScopedButThornsIsPermanent(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(20)
	g.foes = []*en.Enemy{attacker}
	g.currentEnemyAttacker = attacker

	g.player.AddPower(core.PowerFlameBarrier, 4)
	g.player.AddPower(core.PowerThorns, 3)

	// Enemy attacks during its turn: both reflect (4 + 3 = 7).
	g.player.TriggerAttacked(&attacker.Combatant)
	if got := attacker.HP; got != 13 {
		t.Fatalf("expected Flame Barrier + Thorns to reflect 7 (20 -> 13), got HP %d", got)
	}

	// Player's next turn begins: Flame Barrier expires, Thorns stays.
	g.player.TickPowersStartOfTurn(g)
	if g.player.HasPower(core.PowerFlameBarrier) {
		t.Fatalf("expected Flame Barrier to expire at start of next turn")
	}
	if got := g.player.PowerAmount(core.PowerThorns); got != 3 {
		t.Fatalf("expected Thorns to persist across turns, got %d", got)
	}

	// A later attack now reflects only the permanent Thorns (3).
	g.player.TriggerAttacked(&attacker.Combatant)
	if got := attacker.HP; got != 10 {
		t.Fatalf("expected only Thorns (3) to reflect after Flame Barrier expiry (13 -> 10), got HP %d", got)
	}
}

// Intangible cuts every damage source to 1, before Block, for as long as it
// lasts.
func TestIntangibleReducesAllDamageToOne(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(50)
	g.foes = []*en.Enemy{attacker}
	g.currentEnemyAttacker = attacker

	g.player.GainIntangible(1)
	startHP := g.player.HP

	// An attack: 30 damage becomes 1.
	attacker.DealDamage(&g.player.Combatant, 30)
	if got := startHP - g.player.HP; got != 1 {
		t.Fatalf("expected a 30-damage attack to cost 1 HP while Intangible, got %d", got)
	}

	// Direct HP loss (Burn, Brutality, Offering) is capped the same way.
	before := g.player.HP
	g.LoseHP(9)
	if got := before - g.player.HP; got != 1 {
		t.Fatalf("expected 9 direct HP loss to cost 1 HP while Intangible, got %d", got)
	}

	// Reflected/raw damage too.
	before = g.player.HP
	g.player.TakeRawDamage(7)
	if got := before - g.player.HP; got != 1 {
		t.Fatalf("expected 7 raw damage to cost 1 HP while Intangible, got %d", got)
	}
}

// The cap lands before Block, so any Block at all absorbs the single point.
func TestIntangibleCapsBeforeBlock(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(50)
	g.foes = []*en.Enemy{attacker}

	g.player.GainIntangible(1)
	g.player.GainBlock(1)
	startHP := g.player.HP

	attacker.DealDamage(&g.player.Combatant, 30)
	if g.player.HP != startHP {
		t.Fatalf("expected 1 Block to absorb the capped damage entirely, lost %d HP", startHP-g.player.HP)
	}
}

// "Gain 1 Intangible" covers the turn it lands on plus the enemy phase that
// follows, then expires at the next turn's tick — not the turn after that.
func TestIntangibleFromTurnStartExpiresAtTheNextTurn(t *testing.T) {
	g, _ := newTestGame(t)

	g.player.GainIntangible(1)
	if !g.player.HasPower(core.PowerIntangible) {
		t.Fatal("expected Intangible to be active on the turn it was gained")
	}

	// Next player turn begins: the duration tick spends it.
	g.player.TickDebuffDurationsPlayer()
	if g.player.HasPower(core.PowerIntangible) {
		t.Fatalf("expected Intangible to expire at the next turn's tick, still had %d", g.player.PowerAmount(core.PowerIntangible))
	}
}

// Malleable hardens its owner AFTER the hit that triggered it, so that hit
// lands in full and only the next one meets the new Block. The bug was the
// reverse: the Block appeared before absorption and ate 3 of the very hit that
// caused it, so an 8-damage Bash read as 5.
func TestMalleableBlocksTheNextAttackNotTheOneThatTriggeredIt(t *testing.T) {
	g, _ := newTestGame(t)
	target := newDummyEnemy(76)
	target.AddPower(core.PowerMalleable, 3)
	g.foes = []*en.Enemy{target}

	// First hit lands in full, then Malleable hardens for 3.
	g.player.DealDamage(&target.Combatant, 8)
	if got := target.HP; got != 68 {
		t.Fatalf("expected the first hit to land in full (76 -> 68), got HP %d", got)
	}
	if got := target.Block; got != 3 {
		t.Fatalf("expected Malleable to grant 3 Block after the hit, got %d", got)
	}

	// Second hit: the 3 Block absorbs, 9 of 12 reaches HP, then it ramps to 4.
	g.player.DealDamage(&target.Combatant, 12)
	if got := target.HP; got != 59 {
		t.Fatalf("expected 12 damage less 3 Block (68 -> 59), got HP %d", got)
	}
	if got := target.Block; got != 4 {
		t.Fatalf("expected Malleable to ramp to 4 Block, got %d", got)
	}
}

// The Block must be announced after the HP loss it follows, so the combat log
// reads in the order things actually happened.
func TestMalleableAnnouncesBlockAfterTheDamageLands(t *testing.T) {
	g, _ := newTestGame(t)
	target := newDummyEnemy(76)
	target.AddPower(core.PowerMalleable, 3)
	g.foes = []*en.Enemy{target}

	out := captureStdout(t, func() { g.player.DealDamage(&target.Combatant, 8) })

	loses := strings.Index(out, "Dummy loses 8 HP.")
	grants := strings.Index(out, "Malleable grants Dummy 3 Block.")
	if loses < 0 || grants < 0 {
		t.Fatalf("expected both the HP loss and the Malleable lines, got:\n%s", out)
	}
	if grants < loses {
		t.Fatalf("expected Malleable's Block to be announced after the HP loss, got:\n%s", out)
	}
}

// A reflect announces itself before it lands, so the "deals N damage" line
// reads above the "loses N HP" line it causes, as every other attack does.
func TestReflectAnnouncesDamageBeforeHPLoss(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(20)
	g.foes = []*en.Enemy{attacker}
	g.currentEnemyAttacker = attacker
	g.player.AddPower(core.PowerFlameBarrier, 4)

	out := captureStdout(t, func() { g.player.TriggerAttacked(&attacker.Combatant) })

	deals := strings.Index(out, "Flame Barrier deals 4 damage back to Dummy.")
	loses := strings.Index(out, "Dummy loses 4 HP.")
	if deals < 0 || loses < 0 {
		t.Fatalf("expected both reflect lines, got:\n%s", out)
	}
	if deals > loses {
		t.Fatalf("expected the damage line before the HP-loss line, got:\n%s", out)
	}
}

// Start-of-turn effects must log under the new turn's marker, not trail the
// enemy phase that preceded them.
func TestTurnStartEffectsLogAfterTurnMarker(t *testing.T) {
	g, _ := newTestGame(t)
	// A real enemy (not newDummyEnemy) so the combat screen can render an intent.
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.AddPower(core.PowerBrutality, 1)

	out := captureStdout(t, func() { g.HandleUserTurn() })

	marker := strings.Index(out, "── Your turn ──")
	brutality := strings.Index(out, "You lose 1 HP.")
	if marker < 0 || brutality < 0 {
		t.Fatalf("expected the turn marker and Brutality's HP loss, got:\n%s", out)
	}
	if marker > brutality {
		t.Fatalf("expected Brutality's HP loss under the turn marker, got:\n%s", out)
	}
}

// TestDebuffDurationArmedVsPlain locks in the asymmetric countdown that the
// debuff→power migration had to preserve. A player-owned debuff is "armed": it
// is not spent on the first turn-start after it lands (replacing the old
// Prev*Count gate), so Weak 2 stays active for two of the player's turns. An
// enemy-owned debuff ticks plainly at the end of the enemy's turn.
func TestDebuffDurationArmedVsPlain(t *testing.T) {
	g, _ := newTestGame(t)

	// Player side: armed decrement.
	g.player.AddPower(core.PowerWeak, 2)
	g.player.TickDebuffDurationsPlayer() // turn it lands: not spent
	if got := g.player.PowerAmount(core.PowerWeak); got != 2 {
		t.Fatalf("expected Weak to survive the first turn-start (armed), got %d", got)
	}
	g.player.TickDebuffDurationsPlayer()
	if got := g.player.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected Weak to decrement to 1 on the next turn, got %d", got)
	}
	g.player.TickDebuffDurationsPlayer()
	if g.player.HasPower(core.PowerWeak) {
		t.Fatalf("expected Weak to expire and be pruned, got %d", g.player.PowerAmount(core.PowerWeak))
	}

	// Enemy side: plain decrement, immediately at end of its turn.
	enemy := newDummyEnemy(30)
	enemy.AddPower(core.PowerVulnerable, 2)
	enemy.TickDebuffDurationsEnemy()
	if got := enemy.PowerAmount(core.PowerVulnerable); got != 1 {
		t.Fatalf("expected enemy Vulnerable to decrement plainly to 1, got %d", got)
	}
	enemy.TickDebuffDurationsEnemy()
	if enemy.HasPower(core.PowerVulnerable) {
		t.Fatalf("expected enemy Vulnerable to expire, got %d", enemy.PowerAmount(core.PowerVulnerable))
	}
}

// TestDebuffPowersModifyDamageAndBlock proves the calc sites read the debuff
// powers: Weak cuts the attacker's damage 25%, Vulnerable raises the target's
// damage taken 50%, and Frail cuts block from cards 25%.
func TestDebuffPowersModifyDamageAndBlock(t *testing.T) {
	g, _ := newTestGame(t)
	enemy := newDummyEnemy(100)

	// Vulnerable on target: 10 -> 15.
	enemy.AddPower(core.PowerVulnerable, 1)
	if got := g.player.CalcDamage(&enemy.Combatant, 10); got != 15 {
		t.Fatalf("expected Vulnerable to raise 10 damage to 15, got %d", got)
	}
	// Weak on attacker as well. Weak applies before Vulnerable:
	// floor(floor(10 * 0.75) * 1.5) = floor(7 * 1.5) = 10.
	g.player.AddPower(core.PowerWeak, 1)
	if got := g.player.CalcDamage(&enemy.Combatant, 10); got != 10 {
		t.Fatalf("expected Weak+Vulnerable to yield 10, got %d", got)
	}

	// Frail cuts block from cards: floor(8 * 0.75) = 6.
	g.player.Block = 0
	g.player.AddPower(core.PowerFrail, 1)
	g.player.GainBlock(8)
	if got := g.player.Block; got != 6 {
		t.Fatalf("expected Frail to cut 8 block to 6, got %d", got)
	}
}

// TestArtifactNegatesNextDebuff proves Artifact (now a power) is consumed to
// block the next debuff application, then lets later debuffs through.
func TestArtifactNegatesNextDebuff(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerArtifact, 1)

	// First debuff is negated and consumes the Artifact charge.
	g.player.ApplyBuff(&g.player.Combatant, core.BuffWeak, 2)
	if g.player.HasPower(core.PowerWeak) {
		t.Fatalf("expected Artifact to negate Weak, got %d", g.player.PowerAmount(core.PowerWeak))
	}
	if g.player.HasPower(core.PowerArtifact) {
		t.Fatalf("expected Artifact charge to be consumed, got %d", g.player.PowerAmount(core.PowerArtifact))
	}

	// With no charge left, the next debuff applies.
	g.player.ApplyBuff(&g.player.Combatant, core.BuffWeak, 2)
	if got := g.player.PowerAmount(core.PowerWeak); got != 2 {
		t.Fatalf("expected Weak to apply once Artifact is gone, got %d", got)
	}
}

// Hex shuffles in one Dazed per stack, and the Chosen applies one stack — so a
// non-Attack costs one Dazed, not the three it used to.
// https://slay-the-spire.fandom.com/wiki/Chosen
func TestHexShufflesOneDazedPerStack(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.AddPower(core.PowerHex, 1)
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Defend"),
		mustIroncladCard(t, catalog, "Strike"),
	}

	captureStdout(t, func() { g.playCard(0) })
	if got := countDazed(g.player.DrawPile); got != 1 {
		t.Fatalf("expected one Hex stack to shuffle in 1 Dazed, got %d", got)
	}

	// An Attack is what Hex leaves alone.
	captureStdout(t, func() { g.playCard(0) })
	if got := countDazed(g.player.DrawPile); got != 1 {
		t.Fatalf("expected an Attack to shuffle in no Dazed, got %d", got)
	}

	// A second stack is a second Dazed per non-Attack, not a second multiplier.
	g.player.AddPower(core.PowerHex, 1)
	g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
	captureStdout(t, func() { g.playCard(0) })
	if got := countDazed(g.player.DrawPile); got != 3 {
		t.Fatalf("expected Hex 2 to add 2 more Dazed (3 in total), got %d", got)
	}
}

func countDazed(pile []*core.Card) int {
	n := 0
	for _, c := range pile {
		if c != nil && c.Name == "Dazed" {
			n++
		}
	}
	return n
}

// Hex is a debuff like any other, so an Artifact charge absorbs it. It used to
// bypass Artifact entirely by calling AddPower directly instead of ApplyBuff.
func TestArtifactNegatesHex(t *testing.T) {
	g, _ := newTestGame(t)
	chosen := en.NewChosen(core.NewRng(1))
	g.foes = []*en.Enemy{chosen}
	g.player.AddPower(core.PowerArtifact, 1)

	// The charge eats the Hex.
	chosen.ApplyBuff(&g.player.Combatant, core.BuffHex, 1)
	if g.player.HasPower(core.PowerHex) {
		t.Fatalf("expected Artifact to negate Hex, got %d", g.player.PowerAmount(core.PowerHex))
	}
	if g.player.HasPower(core.PowerArtifact) {
		t.Fatalf("expected Artifact charge to be consumed, got %d", g.player.PowerAmount(core.PowerArtifact))
	}

	// With no charge left, the next Hex lands.
	chosen.ApplyBuff(&g.player.Combatant, core.BuffHex, 1)
	if got := g.player.PowerAmount(core.PowerHex); got != 1 {
		t.Fatalf("expected Hex to apply once Artifact is gone, got %d", got)
	}
}

// The Chosen's Hex action itself must route through ApplyBuff, and must not
// announce a hex that Artifact absorbed.
func TestChosenHexActionRespectsArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	chosen := en.NewChosen(core.NewRng(1))
	g.foes = []*en.Enemy{chosen}
	g.player.AddPower(core.PowerArtifact, 1)

	// The Chosen opens Poke, then Hex on its second turn.
	out := captureStdout(t, func() {
		chosen.TakeTurn(g.player, g.rng)
		chosen.TakeTurn(g.player, g.rng)
	})

	if g.player.HasPower(core.PowerHex) {
		t.Fatalf("expected the Chosen's Hex to be absorbed by Artifact, got %d", g.player.PowerAmount(core.PowerHex))
	}
	if !strings.Contains(out, "Artifact absorbs") {
		t.Fatalf("expected the Artifact absorption to be announced, got:\n%s", out)
	}
	if strings.Contains(out, "hexes") {
		t.Fatalf("expected no hex announcement when Artifact absorbed it, got:\n%s", out)
	}
}

// Ritual is a power, fired by the end-of-turn tick like Metallicize and the rest:
// the Cultist's Incantation grants 3 Ritual on turn 1 and withholds that turn's
// payout, then pays 3 Strength at the end of every turn after.
func TestCultistRitualGrantsStrength(t *testing.T) {
	g, _ := newTestGame(t)
	cultist := en.NewCultist(g.rng)
	g.foes = []*en.Enemy{cultist}
	g.initCombat()
	g.player.HP = 200 // long enough to watch the Ritual stack

	runEnemyPhase(t, g) // Incantation: gain 3 Ritual
	if got := cultist.PowerAmount(core.PowerRitual); got != 3 {
		t.Fatalf("expected Cultist to gain 3 Ritual, got %d", got)
	}
	if cultist.Strength != 0 {
		t.Fatalf("expected no Strength on the turn Ritual is gained, got %d", cultist.Strength)
	}

	runEnemyPhase(t, g)
	if cultist.Strength != 3 {
		t.Fatalf("expected 3 Strength from Ritual on the next turn, got %d", cultist.Strength)
	}
	runEnemyPhase(t, g)
	if cultist.Strength != 6 {
		t.Fatalf("expected Ritual to keep paying every turn, got %d Strength", cultist.Strength)
	}
}

// A second Incantation stacks onto Ritual that is already ticking; it does not
// buy the enemy another turn of grace.
func TestRitual_SecondApplicationDoesNotSkipATurn(t *testing.T) {
	g, _ := newTestGame(t)
	cultist := en.NewCultist(g.rng)
	g.foes = []*en.Enemy{cultist}
	g.initCombat()
	g.player.HP = 200

	runEnemyPhase(t, g) // 3 Ritual, no payout yet
	cultist.ApplyBuff(&cultist.Combatant, core.BuffRitual, 1)
	if got := cultist.PowerAmount(core.PowerRitual); got != 4 {
		t.Fatalf("expected the stacks to add up to 4, got %d", got)
	}

	runEnemyPhase(t, g)
	if cultist.Strength != 4 {
		t.Fatalf("expected all 4 stacks to pay out, got %d Strength", cultist.Strength)
	}
}

// Sentries are innately Artifact 1, so the first debuff aimed at one is eaten.
func TestSentry_StartsWithArtifactThatAbsorbsFirstDebuff(t *testing.T) {
	g, _ := newTestGame(t)
	sentry := en.NewSentry(core.NewRng(1), true)

	if got := sentry.PowerAmount(core.PowerArtifact); got != 1 {
		t.Fatalf("expected a Sentry to start with 1 Artifact, got %d", got)
	}

	g.player.ApplyBuff(&sentry.Combatant, core.BuffVulnerable, 2)
	if sentry.HasPower(core.PowerVulnerable) {
		t.Fatalf("expected the Sentry's Artifact to absorb Vulnerable, got %d", sentry.PowerAmount(core.PowerVulnerable))
	}
	if sentry.HasPower(core.PowerArtifact) {
		t.Fatal("expected the Artifact charge to be spent")
	}

	g.player.ApplyBuff(&sentry.Combatant, core.BuffVulnerable, 2)
	if got := sentry.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected Vulnerable to land once Artifact is gone, got %d", got)
	}
}

func TestThreeSentries_AllStartWithArtifact(t *testing.T) {
	for i, sentry := range en.NewThreeSentries(core.NewRng(3)) {
		if got := sentry.PowerAmount(core.PowerArtifact); got != 1 {
			t.Fatalf("expected Sentry %d to start with 1 Artifact, got %d", i+1, got)
		}
	}
}

// Strength reduction from another combatant (Disarm, Dark Shackles) is a debuff,
// so Artifact absorbs it instead of letting the Strength drop.
func TestArtifactAbsorbsStrengthReductionFromAnother(t *testing.T) {
	g, _ := newTestGame(t)
	sentry := en.NewSentry(core.NewRng(1), true)
	sentry.Strength = 3

	g.player.ApplyBuff(&sentry.Combatant, core.BuffStrength, -2)
	if got := sentry.Strength; got != 3 {
		t.Fatalf("expected Artifact to absorb the Strength loss, got Strength %d", got)
	}
	if sentry.HasPower(core.PowerArtifact) {
		t.Fatal("expected the Artifact charge to be spent")
	}

	g.player.ApplyBuff(&sentry.Combatant, core.BuffStrength, -2)
	if got := sentry.Strength; got != 1 {
		t.Fatalf("expected the Strength loss to land once Artifact is gone, got %d", got)
	}
}

// Flex lends Strength for the turn and collects at the end of it. The payback is
// a real Strength loss landing on the player, so an Artifact charge answers it —
// and the lent Strength stays.
func TestArtifactAbsorbsFlexsStrengthPayback(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.AddPower(core.PowerArtifact, 1)
	flex := mustIroncladCard(t, catalog, "Flex")

	flex.Effect(g, g.player, nil, flex)
	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected Flex to grant 2 Strength, got %d", got)
	}

	captureStdout(t, func() { g.endPlayerTurn() })

	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected Artifact to absorb the payback and the Strength to stay, got %d", got)
	}
	if g.player.HasPower(core.PowerArtifact) {
		t.Fatalf("expected the Artifact charge to be spent")
	}
	if g.player.HasPower(core.PowerLoseStrength) {
		t.Fatalf("expected the debt to be settled by the Artifact, not carried over")
	}
}

// Without an Artifact the debt is paid: the lent Strength is gone at end of turn
// and does not come off twice.
func TestFlexStrengthExpiresAtEndOfTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	flex := mustIroncladCard(t, catalog, "Flex")

	flex.Effect(g, g.player, nil, flex)
	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected Flex's Strength to expire at end of turn, got %d", got)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected the payback to be collected once, got %d", got)
	}
}

// The rule is not about who inflicted it: a Strength loss you bring on yourself
// is a debuff too, which is what lets an Artifact charge answer a relic's lent
// Strength expiring (Mutagenic Strength) as readily as an enemy's Disarm.
func TestArtifactAbsorbsASelfInflictedStrengthLoss(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerArtifact, 1)
	g.player.Strength = 3

	captureStdout(t, func() { g.player.ApplyBuff(&g.player.Combatant, core.BuffStrength, -3) })

	if got := g.player.Strength; got != 3 {
		t.Fatalf("expected Artifact to absorb the loss, got Strength %d", got)
	}
	if g.player.HasPower(core.PowerArtifact) {
		t.Fatalf("expected the Artifact charge to be spent")
	}
}

// A blocked hit used to read as "deals 8 damage" and then nothing, leaving the
// player unable to tell the Block worked. Absorption is logged with the Block
// left over.
func TestDealDamage_LogsBlockAbsorption(t *testing.T) {
	g, _ := newTestGame(t)
	foe := en.NewJawWorm(core.NewRng(1))
	g.foes = []*en.Enemy{foe}
	g.player.GainRawBlock(5)

	out := captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 8) })

	if !strings.Contains(out, "Ironclad's Block absorbs 5 damage. (Block 0)") {
		t.Fatalf("expected the absorbed damage and remaining Block to be logged, got:\n%s", out)
	}
	if !strings.Contains(out, "Ironclad loses 3 HP.") {
		t.Fatalf("expected the unblocked remainder to still cost HP, got:\n%s", out)
	}
}

func TestDealDamage_FullyBlockedHitLogsAbsorptionAndNoHPLoss(t *testing.T) {
	g, _ := newTestGame(t)
	foe := en.NewJawWorm(core.NewRng(1))
	g.foes = []*en.Enemy{foe}
	g.player.GainRawBlock(20)

	out := captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 8) })

	if !strings.Contains(out, "Ironclad's Block absorbs 8 damage. (Block 12)") {
		t.Fatalf("expected a fully blocked hit to log its absorption, got:\n%s", out)
	}
	if strings.Contains(out, "loses") {
		t.Fatalf("expected no HP loss from a fully blocked hit, got:\n%s", out)
	}
}

// Enemy Block reads the same way, so an attack that fizzles against a blocking
// enemy explains itself.
func TestDealDamage_LogsEnemyBlockAbsorption(t *testing.T) {
	g, _ := newTestGame(t)
	foe := en.NewJawWorm(core.NewRng(1))
	foe.Block = 4
	g.foes = []*en.Enemy{foe}

	out := captureStdout(t, func() { g.player.DealDamage(&foe.Combatant, 6) })

	if !strings.Contains(out, "Jaw Worm's Block absorbs 4 damage. (Block 0)") {
		t.Fatalf("expected enemy Block absorption to be logged, got:\n%s", out)
	}
}

// An unblocked hit says nothing about Block.
func TestDealDamage_NoBlockLineWhenThereIsNoBlock(t *testing.T) {
	g, _ := newTestGame(t)
	foe := en.NewJawWorm(core.NewRng(1))
	g.foes = []*en.Enemy{foe}

	out := captureStdout(t, func() { foe.DealDamage(&g.player.Combatant, 8) })

	if strings.Contains(out, "Block absorbs") {
		t.Fatalf("expected no absorption line without Block, got:\n%s", out)
	}
}

// Entangle locks Attacks for the turn, so the hand shows them as unplayable
// rather than as a price the player is free to pay.
func TestEntangle_MarksAttackCardsUnplayableInHand(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.player.Hand = []*core.Card{
		mustIroncladCard(t, catalog, "Ghostly Armor"),
		mustIroncladCard(t, catalog, "Bash"),
	}
	g.player.Energy = 3

	before := captureStdout(t, func() { g.printCombatState() })
	if !strings.Contains(before, "[2] Bash") {
		t.Fatalf("expected Bash to show its cost while unentangled, got:\n%s", before)
	}

	g.player.AddPower(core.PowerEntangle, 1)
	after := captureStdout(t, func() { g.printCombatState() })

	if !strings.Contains(after, "! 2. [U] Bash") {
		t.Fatalf("expected the Attack to read as unplayable while Entangled, got:\n%s", after)
	}
	if !strings.Contains(after, "1. [1] Ghostly Armor") {
		t.Fatalf("expected non-Attacks to be unaffected, got:\n%s", after)
	}
}

// Clash can only be played from an all-Attack hand, so while anything else is
// held it reads as unplayable instead of showing a cost it will refuse.
func TestClash_ReadsAsUnplayableWhileTheHandHoldsANonAttack(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	clash := mustIroncladCard(t, catalog, "Clash")
	g.player.Hand = []*core.Card{clash, mustIroncladCard(t, catalog, "Defend")}
	g.player.Energy = 3

	blocked := captureStdout(t, func() { g.printCombatState() })
	if !strings.Contains(blocked, "! 1. [U] Clash") {
		t.Fatalf("expected Clash to read as unplayable beside a Skill, got:\n%s", blocked)
	}

	// Drop the Skill and Clash becomes playable again, cost and all.
	g.player.Hand = []*core.Card{clash, mustIroncladCard(t, catalog, "Strike")}
	allAttacks := captureStdout(t, func() { g.printCombatState() })
	if !strings.Contains(allAttacks, "1. [0] Clash") {
		t.Fatalf("expected Clash to show its cost in an all-Attack hand, got:\n%s", allAttacks)
	}
}

// Berserk hands the player 2 Vulnerable mid-turn. That covers the enemy phase
// that follows plus one more — not three. Before the fix the arming rule, which
// exists so an enemy-applied debuff is not spent before it bites, also spared
// self-inflicted ones and gave them an extra turn.
func TestVulnerable_SelfInflictedMidTurnDecaysOnTheNextTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	berserk := mustIroncladCard(t, catalog, "Berserk")
	captureStdout(t, func() { g.initCombat() })

	captureStdout(t, func() { g.HandleUserTurn() })
	g.player.Hand = []*core.Card{berserk}
	g.player.Energy = 3
	captureStdout(t, func() { g.playCard(0) })

	if got := g.player.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected Berserk to apply 2 Vulnerable, got %d", got)
	}

	// It is live for the enemy phase of this turn, then decays.
	captureStdout(t, func() {
		g.endPlayerTurn()
		g.HandleUserTurn()
	})
	if got := g.player.PowerAmount(core.PowerVulnerable); got != 1 {
		t.Fatalf("expected Vulnerable to decay to 1 on the next turn, got %d", got)
	}

	captureStdout(t, func() {
		g.endPlayerTurn()
		g.HandleUserTurn()
	})
	if got := g.player.PowerAmount(core.PowerVulnerable); got != 0 {
		t.Fatalf("expected Vulnerable to be gone after 2 turns, got %d", got)
	}
}

// The arming rule still protects debuffs an enemy lands during its own phase:
// they must survive the player's next start-of-turn tick.
func TestVulnerable_EnemyAppliedSurvivesTheNextTurnTick(t *testing.T) {
	g, _ := newTestGame(t)
	foe := en.NewJawWorm(core.NewRng(1))
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })
	captureStdout(t, func() { g.HandleUserTurn() })
	captureStdout(t, func() { g.endPlayerTurn() })

	// Applied during the enemy phase, with the player's turn over.
	foe.ApplyBuff(&g.player.Combatant, core.BuffVulnerable, 2)

	captureStdout(t, func() { g.HandleUserTurn() })
	if got := g.player.PowerAmount(core.PowerVulnerable); got != 2 {
		t.Fatalf("expected an enemy-applied debuff to survive the next tick, got %d", got)
	}
	captureStdout(t, func() {
		g.endPlayerTurn()
		g.HandleUserTurn()
	})
	if got := g.player.PowerAmount(core.PowerVulnerable); got != 1 {
		t.Fatalf("expected it to decay on the turn after, got %d", got)
	}
}

// A combat-start debuff (Gremlin Visage's Weak) lands before the first tick, so
// it must still cover turn 1.
func TestWeak_CombatStartDebuffSurvivesTheFirstTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, core.Relic{
		Name: "Gremlin Visage",
		Desc: "Start each combat with 1 Weak.",
	})
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}

	captureStdout(t, func() {
		g.initCombat()
		g.HandleUserTurn()
	})

	if got := g.player.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected the combat-start Weak to still be on for turn 1, got %d", got)
	}
}

// Doubt applies its Weak during end-of-turn processing, for the turn to come.
func TestDoubt_EndOfTurnWeakSurvivesIntoTheNextTurn(t *testing.T) {
	g, catalog := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	captureStdout(t, func() { g.initCombat() })
	captureStdout(t, func() { g.HandleUserTurn() })
	g.player.Hand = []*core.Card{mustCurseCard(t, catalog, "Doubt")}

	captureStdout(t, func() {
		g.endPlayerTurn()
		g.HandleUserTurn()
	})

	if got := g.player.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected Doubt's Weak to be live on the next turn, got %d", got)
	}
}

// Stacking more Weak on has to re-decide whether the debuff has had its turn.
// An enemy topping up a Weak that was about to tick must not have the fresh
// stacks spent at the player's next start of turn.
func TestWeak_EnemyRestackDoesNotSpendTheFreshStacks(t *testing.T) {
	g, _ := newTestGame(t)
	foe := en.NewJawWorm(core.NewRng(1))
	g.foes = []*en.Enemy{foe}
	captureStdout(t, func() { g.initCombat() })

	// Turn 1: an enemy-applied Weak from the phase before, now armed by the tick.
	foe.ApplyBuff(&g.player.Combatant, core.BuffWeak, 1)
	captureStdout(t, func() { g.HandleUserTurn() })
	if got := g.player.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected the first Weak to survive its landing turn, got %d", got)
	}

	// The enemy tops it up during its phase.
	captureStdout(t, func() { g.endPlayerTurn() })
	foe.ApplyBuff(&g.player.Combatant, core.BuffWeak, 2)

	captureStdout(t, func() { g.HandleUserTurn() })
	if got := g.player.PowerAmount(core.PowerWeak); got != 3 {
		t.Fatalf("expected the restacked Weak to keep all 3 stacks for this turn, got %d", got)
	}
	captureStdout(t, func() {
		g.endPlayerTurn()
		g.HandleUserTurn()
	})
	if got := g.player.PowerAmount(core.PowerWeak); got != 2 {
		t.Fatalf("expected Weak to decay to 2 on the turn after, got %d", got)
	}
}

// Weak the player inflicts on themselves mid-turn decays like Berserk's
// Vulnerable: it covers this turn's enemy phase and one more.
func TestWeak_SelfInflictedMidTurnDecaysOnTheNextTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	captureStdout(t, func() { g.initCombat() })
	captureStdout(t, func() { g.HandleUserTurn() })

	g.player.ApplyBuff(&g.player.Combatant, core.BuffWeak, 2)

	captureStdout(t, func() {
		g.endPlayerTurn()
		g.HandleUserTurn()
	})
	if got := g.player.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected self-inflicted Weak to decay to 1, got %d", got)
	}
	captureStdout(t, func() {
		g.endPlayerTurn()
		g.HandleUserTurn()
	})
	if got := g.player.PowerAmount(core.PowerWeak); got != 0 {
		t.Fatalf("expected self-inflicted Weak to be gone after 2 turns, got %d", got)
	}
}

// Enemy-owned Weak still ticks plainly at the end of the enemy's turn, so a
// Weak the player applies covers exactly its stack count of enemy turns.
func TestWeak_OnEnemiesStillTicksOncePerEnemyTurn(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(50)
	g.foes = []*en.Enemy{foe}

	g.player.ApplyBuff(&foe.Combatant, core.BuffWeak, 2)
	if got := foe.PowerAmount(core.PowerWeak); got != 2 {
		t.Fatalf("expected 2 Weak on the enemy, got %d", got)
	}

	foe.TickDebuffDurationsEnemy()
	if got := foe.PowerAmount(core.PowerWeak); got != 1 {
		t.Fatalf("expected the enemy's Weak to tick to 1 after its turn, got %d", got)
	}
	foe.TickDebuffDurationsEnemy()
	if got := foe.PowerAmount(core.PowerWeak); got != 0 {
		t.Fatalf("expected the enemy's Weak to be gone after 2 turns, got %d", got)
	}
}

// The Flex Potion lends Strength on the same terms as the card, and settles the
// same way: the debt is a power on the drinker, and an Artifact charge answers
// it.
func TestFlexPotion_StrengthIsLentForTheTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{{Name: "Flex Potion", Desc: "Gain 5 Strength. At the end of your turn, lose 5 Strength."}}

	captureStdout(t, func() { g.usePotion(0, true) })
	if got := g.player.Strength; got != 5 {
		t.Fatalf("expected the potion to grant 5 Strength, got %d", got)
	}
	if got := g.player.PowerAmount(core.PowerLoseStrength); got != 5 {
		t.Fatalf("expected a 5-Strength debt for the end of the turn, got %d", got)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.Strength; got != 0 {
		t.Fatalf("expected the potion's Strength to expire, got %d", got)
	}
}

func TestFlexPotion_PaybackIsAbsorbedByArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerArtifact, 1)
	g.player.Potions = []core.Potion{{Name: "Flex Potion", Desc: "Gain 5 Strength. At the end of your turn, lose 5 Strength."}}

	captureStdout(t, func() { g.usePotion(0, true) })
	captureStdout(t, func() { g.endPlayerTurn() })

	if got := g.player.Strength; got != 5 {
		t.Fatalf("expected Artifact to absorb the payback, got Strength %d", got)
	}
	if g.player.HasPower(core.PowerArtifact) {
		t.Fatalf("expected the Artifact charge to be spent")
	}
}

// The Speed Potion lends Dexterity the way the Flex Potion lends Strength.
func TestSpeedPotion_DexterityIsLentForTheTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Potions = []core.Potion{{Name: "Speed Potion", Desc: "Gain 5 Dexterity this turn."}}

	captureStdout(t, func() { g.usePotion(0, true) })
	if got := g.player.Dexterity; got != 5 {
		t.Fatalf("expected the potion to grant 5 Dexterity, got %d", got)
	}

	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.Dexterity; got != 0 {
		t.Fatalf("expected the potion's Dexterity to expire, got %d", got)
	}
}

// One Artifact charge and two debts: the charge is spent on the debt run up
// while it was standing (the potion's), and the one already owed (Flex's) is
// paid in full when the turn ends.
func TestOneArtifactPaysTheDebtRunUpUnderIt(t *testing.T) {
	g, catalog := newTestGame(t)
	flex := mustIroncladCard(t, catalog, "Flex")

	// Flex first, with nothing to absorb it: 2 Strength lent, 2 owed.
	captureStdout(t, func() { flex.Effect(g, g.player, nil, flex) })
	if got := g.player.PowerAmount(core.PowerLoseStrength); got != 2 {
		t.Fatalf("expected 2 Strength owed, got %d", got)
	}

	// Then the Artifact, then the potion — whose debt the charge tears up.
	g.player.AddPower(core.PowerArtifact, 1)
	g.player.Potions = []core.Potion{{Name: "Speed Potion", Desc: "Gain 5 Dexterity this turn."}}
	captureStdout(t, func() { g.usePotion(0, true) })

	if g.player.Strength != 2 || g.player.Dexterity != 5 {
		t.Fatalf("expected 2 Strength and 5 Dexterity in hand, got %d/%d", g.player.Strength, g.player.Dexterity)
	}
	if g.player.HasPower(core.PowerLoseDexterity) {
		t.Fatalf("expected the Dexterity debt to be absorbed as it was run up")
	}
	if g.player.HasPower(core.PowerArtifact) {
		t.Fatalf("expected the Artifact charge to be spent on it")
	}

	captureStdout(t, func() { g.endPlayerTurn() })

	if g.player.Strength != 0 {
		t.Fatalf("expected the Strength debt to be paid at end of turn, got %d", g.player.Strength)
	}
	if g.player.Dexterity != 5 {
		t.Fatalf("expected the Dexterity to stay, got %d", g.player.Dexterity)
	}
}

// Berserk's Vulnerable is something you do to yourself, and Artifact answers it
// the same way.
func TestArtifactAbsorbsBerserksSelfVulnerable(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.AddPower(core.PowerArtifact, 1)
	berserk := mustIroncladCard(t, catalog, "Berserk")

	captureStdout(t, func() { berserk.Effect(g, g.player, nil, berserk) })

	if got := g.player.PowerAmount(core.PowerVulnerable); got != 0 {
		t.Fatalf("expected Artifact to absorb the self-inflicted Vulnerable, got %d", got)
	}
	if got := g.player.PowerAmount(core.PowerBerserk); got != 1 {
		t.Fatalf("expected the Berserk itself to land, got %d", got)
	}
}

// The absorb line has to say what was absorbed: "absorbs the Strength" on a card
// that grants Strength reads as the opposite of what happened.
func TestArtifactAbsorbLineNamesWhatItAbsorbed(t *testing.T) {
	g, catalog := newTestGame(t)
	g.player.AddPower(core.PowerArtifact, 2)
	flex := mustIroncladCard(t, catalog, "Flex")
	foe := en.NewJawWorm(core.NewRng(1))

	owed := captureStdout(t, func() { flex.Effect(g, g.player, nil, flex) })
	if !strings.Contains(owed, "Artifact absorbs the end-of-turn loss of 2 Strength. (Artifact 1)") {
		t.Fatalf("expected the absorbed debt to be named with its size and what is left, got:\n%s", owed)
	}

	landed := captureStdout(t, func() { foe.ApplyBuff(&g.player.Combatant, core.BuffStrength, -3) })
	if !strings.Contains(landed, "Artifact absorbs the loss of 3 Strength. (Artifact 0)") {
		t.Fatalf("expected an inflicted Strength loss to read as a loss, got:\n%s", landed)
	}
}

func TestFlameBarrier_DealsRawReflectedDamageThroughBlock(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(20)
	attacker.Block = 3
	g.foes = []*en.Enemy{attacker}
	g.currentEnemyAttacker = attacker
	g.player.AddPower(core.PowerFlameBarrier, 4)

	g.player.TriggerAttacked(&attacker.Combatant)

	if got := attacker.Block; got != 0 {
		t.Fatalf("expected Flame Barrier to remove attacker block first, got %d", got)
	}
	if got := attacker.HP; got != 19 {
		t.Fatalf("expected Flame Barrier to deal 1 raw HP damage after block, got %d", got)
	}
}

// Demon Form's Strength appeared on the header from nowhere: the power changed
// the board every turn without saying so.
func TestDemonForm_AnnouncesTheStrengthItGrants(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerDemonForm, 2)

	out := captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })

	if !strings.Contains(out, "Demon Form grants 2 Strength.") {
		t.Fatalf("expected Demon Form to announce its Strength, got:\n%s", out)
	}
	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected 2 Strength, got %d", got)
	}
	// The running total is what makes the header add up on later turns.
	if !strings.Contains(out, "(Str 2)") {
		t.Fatalf("expected the new Strength total in the line, got:\n%s", out)
	}
}

// It reports the total, not just the increment, as Strength accumulates.
func TestDemonForm_ReportsTheRunningStrengthTotal(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerDemonForm, 2)

	captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })
	out := captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })

	if !strings.Contains(out, "(Str 4)") {
		t.Fatalf("expected the second turn to report Str 4, got:\n%s", out)
	}
}

// Berserk was silent in the same way — the extra Energy simply appeared.
func TestBerserk_AnnouncesTheEnergyItGrants(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.AddPower(core.PowerBerserk, 1)
	g.player.Energy = 3
	g.player.MaxEnergy = 3

	out := captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })

	if !strings.Contains(out, "Berserk grants 1 Energy. (4/3)") {
		t.Fatalf("expected Berserk to announce its Energy, got:\n%s", out)
	}
}

// Every power that changes the board at the start of a turn should say so, so
// nothing on the header is unexplained.
func TestStartOfTurnPowers_AnnounceThemselves(t *testing.T) {
	for _, tc := range []struct {
		id   core.PowerID
		want string
	}{
		{id: core.PowerDemonForm, want: "Demon Form"},
		{id: core.PowerBerserk, want: "Berserk"},
	} {
		g, _ := newTestGame(t)
		g.player.AddPower(tc.id, 1)

		out := captureStdout(t, func() { g.player.TickPowersStartOfTurn(g) })

		if !strings.Contains(out, tc.want) {
			t.Errorf("expected %s to announce itself at turn start, got:\n%s", tc.id, out)
		}
	}
}

// TestConstrictedCostsHPEveryTurn proves the Spire Growth's grip does not count
// down: it takes the same HP at the end of every turn for the rest of the fight.
func TestConstrictedCostsHPEveryTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 60

	g.player.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 10)
	for turn := 1; turn <= 2; turn++ {
		g.player.TickPowersEndOfTurn(g)
		g.player.TickDebuffDurationsPlayer()
	}

	if g.player.HP != 40 {
		t.Fatalf("expected two turns of Constricted 10 to cost 20 HP (60 → 40), got %d", g.player.HP)
	}
	if got := g.player.PowerAmount(core.PowerConstricted); got != 10 {
		t.Fatalf("expected Constricted to stay at 10 stacks, got %d", got)
	}
}

// TestConstrictedIsDamageNotHPLoss proves Block soaks the grip: Constricted
// deals damage, so Block still standing at the end of the turn absorbs it and
// only the overflow costs HP.
func TestConstrictedIsDamageNotHPLoss(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.HP = 60
	g.player.Block = 6

	g.player.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 10)
	g.player.TickPowersEndOfTurn(g)

	if g.player.HP != 56 {
		t.Fatalf("expected Block 6 to soak 6 of Constricted 10 (60 → 56 HP), got %d", g.player.HP)
	}
	if g.player.Block != 0 {
		t.Fatalf("expected the Block to be spent, got %d", g.player.Block)
	}
}

// TestSlowScalesDamageWithCardsPlayed proves Slow reads the turn's card count,
// not a stack total, and that the count resets when the turn ends. It sits on
// the one being hit — the Giant Head's own — so what it scales is what the
// player's attacks do to it.
func TestSlowScalesDamageWithCardsPlayed(t *testing.T) {
	g, _ := newTestGame(t)
	slowed := newDummyEnemy(50)

	slowed.ApplyBuff(&slowed.Combatant, core.BuffSlow, 1)
	if got := g.player.CalcDamage(&slowed.Combatant, 10); got != 10 {
		t.Fatalf("expected Slow with no cards played to leave 10 damage alone, got %d", got)
	}

	for range 3 {
		slowed.TriggerCardPlayed(g, core.TypeAttack)
	}
	if got := g.player.CalcDamage(&slowed.Combatant, 10); got != 13 {
		t.Fatalf("expected 3 cards under Slow to raise 10 damage to 13, got %d", got)
	}

	slowed.TickPowersEndOfTurn(g)
	if got := g.player.CalcDamage(&slowed.Combatant, 10); got != 10 {
		t.Fatalf("expected Slow's tally to reset at end of turn, got %d damage", got)
	}
}

// TestDrawReductionCostsOneCardPerTurn proves Head Slam's debuff takes a card
// off the opening draw and expires on schedule.
func TestDrawReductionCostsOneCardPerTurn(t *testing.T) {
	g, _ := newTestGame(t)
	g.foes = []*en.Enemy{en.NewJawWorm(core.NewRng(1))}
	g.initCombat()

	foe := g.foes[0]
	foe.ApplyBuff(&g.player.Combatant, core.BuffDrawReduction, 2)
	if got := g.player.PowerAmount(core.PowerDrawReduction); got != 2 {
		t.Fatalf("expected 2 turns of Draw Reduction, got %d", got)
	}

	// The turn loop never discards here, so the hand is recycled by hand and each
	// turn's hand size is that turn's draw.
	drawnThisTurn := func() int {
		g.player.DiscardPile = append(g.player.DiscardPile, g.player.Hand...)
		g.player.Hand = nil
		captureStdout(t, func() { g.HandleUserTurn() })
		return len(g.player.Hand)
	}

	if got := drawnThisTurn(); got != 4 {
		t.Fatalf("expected Draw Reduction to deal 4 cards instead of 5, got %d", got)
	}
	if got := drawnThisTurn(); got != 4 {
		t.Fatalf("expected Draw Reduction to cost a card on its second turn too, got %d", got)
	}
	if got := drawnThisTurn(); got != 5 {
		t.Fatalf("expected a full 5-card hand once Draw Reduction expired, got %d", got)
	}
	if g.player.HasPower(core.PowerDrawReduction) {
		t.Fatalf("expected Draw Reduction to have expired after 2 turns")
	}
}

// TestFadingKillsItsOwner proves the Transient's timer, not its 999 HP, is what
// ends it.
func TestFadingKillsItsOwner(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(999)
	foe.AddPower(core.PowerFading, 2)

	foe.TickPowersEndOfTurn(g)
	if foe.HP == 0 {
		t.Fatalf("expected Fading 2 to survive its first tick")
	}
	foe.TickPowersEndOfTurn(g)
	if foe.HP != 0 {
		t.Fatalf("expected Fading to kill its owner on the second tick, HP %d", foe.HP)
	}
}

// TestRegenerateAndStrengthUpTickAtEndOfTurn covers the two traits that simply
// grow their owner every turn.
func TestRegenerateAndStrengthUpTickAtEndOfTurn(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(100)
	foe.HP = 80
	foe.AddPower(core.PowerRegenerate, 10)
	foe.AddPower(core.PowerStrengthUp, 3)

	foe.TickPowersEndOfTurn(g)
	if foe.HP != 90 {
		t.Fatalf("expected Regenerate 10 to heal 80 → 90, got %d", foe.HP)
	}
	if foe.Strength != 3 {
		t.Fatalf("expected Strength Up 3 to grant 3 Strength on its first turn, got %d", foe.Strength)
	}

	foe.TickPowersEndOfTurn(g)
	if foe.HP != 100 {
		t.Fatalf("expected Regenerate to cap at Max HP, got %d", foe.HP)
	}
	if foe.Strength != 6 {
		t.Fatalf("expected Strength Up to keep granting Strength, got %d", foe.Strength)
	}
}

// TestTimeWarpEndsTheTurnOnTheTwelfthCard proves the counter trips exactly once
// per twelve cards and asks the driver to end the turn.
func TestTimeWarpEndsTheTurnOnTheTwelfthCard(t *testing.T) {
	g, _ := newTestGame(t)
	foe := newDummyEnemy(456)
	foe.AddPower(core.PowerTimeWarp, 1)

	for i := 1; i < 12; i++ {
		if foe.TickTimeWarp() {
			t.Fatalf("expected Time Warp to hold until the 12th card, tripped on %d", i)
		}
	}
	if !foe.TickTimeWarp() {
		t.Fatalf("expected the 12th card to trip Time Warp")
	}
	if foe.TickTimeWarp() {
		t.Fatalf("expected the counter to reset after tripping")
	}

	g.EndPlayerTurn()
	if !g.forcedTurnEnd {
		t.Fatalf("expected EndPlayerTurn to flag the turn for an early close")
	}
}

// TestVoidDrainsEnergyWhenDrawn proves the Void's cost lands as it enters the
// hand, and that an empty pool is not driven negative.
func TestVoidDrainsEnergyWhenDrawn(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Energy = 3
	g.player.Hand = nil
	g.player.DrawPile = []*core.Card{core.MakeVoid(), core.MakeVoid()}

	g.drawCards(1)
	if g.player.Energy != 2 {
		t.Fatalf("expected drawing a Void to cost 1 Energy (3 → 2), got %d", g.player.Energy)
	}

	g.player.Energy = 0
	g.drawCards(1)
	if g.player.Energy != 0 {
		t.Fatalf("expected an empty Energy pool to stay at 0, got %d", g.player.Energy)
	}
}

// TestCleanseStripsTheBeyondsDebuffs proves Orange Pellets and the like treat
// the new statuses as debuffs.
func TestCleanseStripsTheBeyondsDebuffs(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(10)

	attacker.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 8)
	attacker.ApplyBuff(&g.player.Combatant, core.BuffSlow, 1)
	attacker.ApplyBuff(&g.player.Combatant, core.BuffDrawReduction, 2)

	g.player.ClearDebuffs()
	for _, id := range []core.PowerID{core.PowerConstricted, core.PowerSlow, core.PowerDrawReduction} {
		if g.player.HasPower(id) {
			t.Fatalf("expected a cleanse to strip %s", id)
		}
	}
}

// TestArtifactAbsorbsTheBeyondsDebuffs proves they route through ApplyBuff
// rather than being poked straight onto the player.
func TestArtifactAbsorbsTheBeyondsDebuffs(t *testing.T) {
	g, _ := newTestGame(t)
	attacker := newDummyEnemy(10)
	g.player.AddPower(core.PowerArtifact, 1)

	attacker.ApplyBuff(&g.player.Combatant, core.BuffConstricted, 8)
	if g.player.HasPower(core.PowerConstricted) {
		t.Fatalf("expected Artifact to absorb Constricted")
	}
	if got := g.player.PowerAmount(core.PowerArtifact); got != 0 {
		t.Fatalf("expected the Artifact charge to be spent, %d left", got)
	}
}

// sneckoEye is the boss relic that confuses its own owner every combat.
var sneckoEye = core.Relic{
	Name: "Snecko Eye",
	Desc: "At the start of your turn, draw 2 additional cards. Start each combat Confused.",
}

// A Confusion an enemy inflicts is a debuff, so Artifact absorbs it.
func TestConfused_ArtifactAbsorbsTheSneckosGlare(t *testing.T) {
	g, _ := newTestGame(t)
	snecko := en.NewSnecko(core.NewRng(1))
	g.foes = []*en.Enemy{snecko}
	g.player.AddPower(core.PowerArtifact, 1)

	out := captureStdout(t, func() {
		snecko.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
	})

	if g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected Artifact to absorb the Snecko's Confusion")
	}
	if g.player.HasPower(core.PowerArtifact) {
		t.Fatal("expected the Artifact charge to be spent")
	}
	if !strings.Contains(out, "Artifact absorbs") {
		t.Fatalf("expected the absorption to be announced, got:\n%s", out)
	}

	// With no charge left it lands.
	snecko.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
	if !g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected Confusion to apply once Artifact is gone")
	}
}

// The Snecko's own action must respect a refusal and not announce a glare that
// never landed.
func TestConfused_SneckoGlareActionRespectsArtifact(t *testing.T) {
	g, _ := newTestGame(t)
	snecko := en.NewSnecko(core.NewRng(1))
	g.foes = []*en.Enemy{snecko}
	g.player.AddPower(core.PowerArtifact, 1)

	// The Snecko opens with Perplexing Glare.
	out := captureStdout(t, func() { snecko.TakeTurn(g.player, g.rng) })

	if g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected the glare to be absorbed")
	}
	if strings.Contains(out, "stares you down") {
		t.Fatalf("expected no glare announcement when Artifact absorbed it, got:\n%s", out)
	}
}

// Snecko Eye confuses its own owner, and your own Artifact must not eat that.
func TestConfused_ArtifactDoesNotAbsorbSneckoEye(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, sneckoEye)
	g.player.AddPower(core.PowerArtifact, 1)

	captureStdout(t, func() {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
	})

	if !g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected Snecko Eye's own Confusion to apply")
	}
	if !g.player.HasPower(core.PowerArtifact) {
		t.Fatal("expected the Artifact charge to survive a self-applied Confusion")
	}
}

// Confusion randomises card costs as they are drawn.
func TestConfused_RandomisesDrawnCardCosts(t *testing.T) {
	deckOfStrikes := func(t *testing.T, g *Game, catalog *cards.Catalog) {
		t.Helper()
		cd, ok := catalog.FindCardData("Strike")
		if !ok {
			t.Fatal("catalog has no Strike")
		}
		g.player.Deck = nil
		for range 12 {
			g.player.Deck = append(g.player.Deck, core.NewCard(cd, core.ResolveCardEffect(cd.Name)))
		}
	}

	// Unconfused, every Strike still costs 1.
	g, catalog := newTestGame(t)
	deckOfStrikes(t, g, catalog)
	captureStdout(t, func() {
		g.initCombat()
		g.drawCards(10)
	})
	for _, c := range g.player.Hand {
		if c.EffectiveCost() != 1 {
			t.Fatalf("expected an unconfused Strike to cost 1, got %d", c.EffectiveCost())
		}
	}

	// Confused, the costs vary.
	g, catalog = newTestGame(t)
	deckOfStrikes(t, g, catalog)
	costs := map[int]bool{}
	captureStdout(t, func() {
		g.initCombat()
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
		g.drawCards(10)
	})
	for _, c := range g.player.Hand {
		costs[c.EffectiveCost()] = true
	}
	if len(costs) < 2 {
		t.Fatalf("expected Confusion to vary the costs of 10 identical Strikes, saw only %v", costs)
	}
}

// Confusion is on or off, never stacked.
func TestConfused_DoesNotStack(t *testing.T) {
	g, _ := newTestGame(t)

	captureStdout(t, func() {
		for range 4 {
			g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
		}
	})

	if got := g.player.PowerAmount(core.PowerConfused); got != 1 {
		t.Fatalf("expected Confusion to sit at 1, got %d", got)
	}
}

// It is combat-scoped: a new fight starts clear unless something re-applies it.
func TestConfused_ClearsBetweenCombats(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
		g.initCombat()
	})

	if g.player.HasPower(core.PowerConfused) {
		t.Fatal("expected Confusion to be gone at the start of the next combat")
	}
}

// Snecko Eye brings it back every combat, though.
func TestConfused_SneckoEyeReappliesEachCombat(t *testing.T) {
	g, _ := newTestGame(t)
	g.player.Relics = append(g.player.Relics, sneckoEye)

	for fight := range 3 {
		captureStdout(t, func() { g.initCombat() })
		if !g.player.HasPower(core.PowerConfused) {
			t.Fatalf("fight %d: expected Snecko Eye to confuse you again", fight+1)
		}
	}
}

// Confusion is worth showing: it belongs in the powers list, since nothing
// else on screen explains why a Strike suddenly costs 3.
func TestConfused_IsShownInThePowersList(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
	})

	summaries := strings.Join(g.player.PowerSummaries(), " ")
	if !strings.Contains(summaries, "Confused") {
		t.Fatalf("expected Confused among the powers, got %q", summaries)
	}
}

// Orange Pellets removes all debuffs, and Confusion is one of them — it is the
// only way to shed a Snecko roll mid-combat.
func TestConfused_OrangePelletsRemovesIt(t *testing.T) {
	g, _ := newTestGame(t)
	captureStdout(t, func() {
		g.player.ApplyBuff(&g.player.Combatant, core.BuffConfused, 1)
		g.player.AddPower(core.PowerHex, 1)
		g.player.AddPower(core.PowerWeak, 2)
		g.player.AddPower(core.PowerArtifact, 1) // a charge, not a debuff
		g.player.ClearDebuffs()
	})

	for _, id := range []core.PowerID{core.PowerConfused, core.PowerHex, core.PowerWeak} {
		if g.player.HasPower(id) {
			t.Errorf("expected %s to be cleansed", id)
		}
	}
	if !g.player.HasPower(core.PowerArtifact) {
		t.Error("expected Artifact to survive a debuff cleanse")
	}
}

// A Confusion roll is an offset from what the card is printed at, and an upgrade
// carries it across rather than throwing it away. Throwing it away turned a
// Bludgeon rolled at 1 into a Bludgeon+ at 3 — an Armaments that took the card
// away instead of improving it.
func TestConfused_UpgradingCarriesTheRandomisedCostAcross(t *testing.T) {
	_, catalog := newTestGame(t)
	rolled := func(t *testing.T, name string, roll int) (*core.Card, core.CardData) {
		t.Helper()
		cd, ok := catalog.FindCardData(name)
		if !ok {
			t.Fatalf("catalog has no %s", name)
		}
		card := core.NewCard(cd, core.ResolveCardEffect(cd.Name))
		card.RandomizeCostForCombat(roll)
		if got := card.EffectiveCost(); got != roll {
			t.Fatalf("expected the roll to price %s at %d, got %d", name, roll, got)
		}
		return card, cd
	}

	t.Run("an upgrade that does not change the cost keeps the roll", func(t *testing.T) {
		card, cd := rolled(t, "Bludgeon", 1)
		if cd.Cost != cd.CostPlus {
			t.Fatalf("precondition: Bludgeon's cost is meant to be the same upgraded, got %d -> %d", cd.Cost, cd.CostPlus)
		}

		card.UpgradeForCombat()

		if got := card.EffectiveCost(); got != 1 {
			t.Fatalf("expected the 1-energy Bludgeon to stay 1, got %d", got)
		}
	})

	t.Run("an upgrade that changes the cost moves the roll with it", func(t *testing.T) {
		card, cd := rolled(t, "Corruption", 2)
		if cd.CostPlus >= cd.Cost {
			t.Fatalf("precondition: Corruption is meant to get cheaper upgraded, got %d -> %d", cd.Cost, cd.CostPlus)
		}

		card.UpgradeForCombat()

		// The roll sat one under the printed cost, and still does.
		want := cd.CostPlus - (cd.Cost - 2)
		if got := card.EffectiveCost(); got != want {
			t.Fatalf("expected the roll to keep its offset (%d), got %d", want, got)
		}
	})

	t.Run("a roll of nothing stays nothing", func(t *testing.T) {
		card, _ := rolled(t, "Corruption", 0)

		card.UpgradeForCombat()

		if got := card.EffectiveCost(); got != 0 {
			t.Fatalf("expected a card the Snecko made free to stay free, got %d", got)
		}
	})
}

// A cost a card effect set is not a Confusion roll, so an upgrade must leave it
// alone — otherwise Armaments would undo Madness.
func TestConfused_UpgradingKeepsACostSetByACardEffect(t *testing.T) {
	_, catalog := newTestGame(t)
	cd, ok := catalog.FindCardData("Strike")
	if !ok {
		t.Fatal("catalog has no Strike")
	}
	card := core.NewCard(cd, core.ResolveCardEffect(cd.Name))

	card.SetCombatCost(0) // Madness
	card.UpgradeForCombat()

	if got := card.EffectiveCost(); got != 0 {
		t.Fatalf("expected the effect-set cost of 0 to survive an upgrade, got %d", got)
	}
}

// A Confusion roll is not re-rolled for a card put into hand rather than drawn,
// and X-cost cards are never priced at all.
func TestConfused_LeavesSentinelCostsAlone(t *testing.T) {
	_, catalog := newTestGame(t)
	cd, ok := catalog.FindCardData("Whirlwind") // an X-cost Attack
	if !ok {
		t.Skip("catalog has no X-cost card to check")
	}
	card := core.NewCard(cd, core.ResolveCardEffect(cd.Name))

	card.RandomizeCostForCombat(3)
	if got := card.EffectiveCost(); got != core.CostX {
		t.Fatalf("expected an X cost to survive Confusion, got %d", got)
	}
}

// A duplicate keeps the cost the original rolled.
func TestConfused_DuplicatesKeepTheRolledCost(t *testing.T) {
	_, catalog := newTestGame(t)
	cd, ok := catalog.FindCardData("Strike")
	if !ok {
		t.Fatal("catalog has no Strike")
	}
	card := core.NewCard(cd, core.ResolveCardEffect(cd.Name))
	card.RandomizeCostForCombat(2)

	if got := card.Clone().EffectiveCost(); got != 2 {
		t.Fatalf("expected the duplicate to keep the rolled cost 2, got %d", got)
	}
}

// The other half of the relic: two extra cards at the start of each turn.
func TestSneckoEye_DrawsTwoExtraCardsEachTurn(t *testing.T) {
	withRelic := func(hasEye bool) int {
		g, _ := newTestGame(t)
		if hasEye {
			g.player.Relics = append(g.player.Relics, sneckoEye)
		}
		captureStdout(t, func() {
			g.initCombat()
			g.HandleUserTurn()
		})
		return len(g.player.Hand)
	}

	plain, eye := withRelic(false), withRelic(true)
	if plain != 5 {
		t.Fatalf("expected a 5-card opening hand, got %d", plain)
	}
	if eye != 7 {
		t.Fatalf("expected Snecko Eye to draw 2 more (7 cards), got %d", eye)
	}
}

// Dexterity and Frail are the card's business. A power that hands out Block
// hands out the number it names, whatever the player's Dexterity — the
// Metallicize on the status bar and the Block on it must agree.
func TestPowerBlockIgnoresDexterityAndFrail(t *testing.T) {
	t.Run("Metallicize", func(t *testing.T) {
		g, _ := newTestGame(t)
		g.player.Dexterity = 2
		g.player.AddPower(core.PowerMetallicize, 4)
		g.player.Block = 0

		captureStdout(t, func() { g.player.TickPowersEndOfTurn(g) })

		if got := g.player.Block; got != 4 {
			t.Fatalf("expected Metallicize 4 to grant exactly 4 Block at Dex 2, got %d", got)
		}
	})

	t.Run("Feel No Pain", func(t *testing.T) {
		g, catalog := newTestGame(t)
		g.player.Dexterity = 2
		g.player.AddPower(core.PowerFeelNoPain, 3)
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Defend")}
		g.player.Block = 0

		captureStdout(t, func() { g.ExhaustHandCard(0) })

		if got := g.player.Block; got != 3 {
			t.Fatalf("expected Feel No Pain 3 to grant exactly 3 Block at Dex 2, got %d", got)
		}
	})

	t.Run("Rage", func(t *testing.T) {
		g, catalog := newTestGame(t)
		g.player.Dexterity = 2
		g.player.AddPower(core.PowerRage, 3)
		g.foes = []*en.Enemy{newDummyEnemy(50)}
		g.player.Hand = []*core.Card{mustIroncladCard(t, catalog, "Strike")}
		g.player.Energy = 3
		g.player.Block = 0

		captureStdout(t, func() { g.playCard(0) })

		if got := g.player.Block; got != 3 {
			t.Fatalf("expected Rage 3 to grant exactly 3 Block at Dex 2, got %d", got)
		}
	})

	// Frail is the same rule from the other side: it cuts a card's Block, not a
	// power's.
	t.Run("Frail", func(t *testing.T) {
		g, _ := newTestGame(t)
		g.player.AddPower(core.PowerFrail, 2)
		g.player.AddPower(core.PowerMetallicize, 4)
		g.player.Block = 0

		captureStdout(t, func() { g.player.TickPowersEndOfTurn(g) })

		if got := g.player.Block; got != 4 {
			t.Fatalf("expected Frail to leave Metallicize's 4 Block alone, got %d", got)
		}
	})
}

// A stat lent for the turn is a debt, and a debt reads as a debuff: it belongs
// on the line that says what is working against you, not among the Thorns and
// the Demon Forms. It used to sit under Buffs, which read as though 5 Dexterity
// were being handed over rather than taken back.
func TestLentStat_ReadsAsADebuff(t *testing.T) {
	for _, tc := range []struct {
		name string
		buff core.BuffType
		want string
	}{
		{"Strength", core.BuffStrength, "Lose Strength 5"},
		{"Dexterity", core.BuffDexterity, "Lose Dexterity 5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := newTestGame(t)
			g.player.ApplyBuff(&g.player.Combatant, tc.buff, 5)
			g.player.OweStatLoss(tc.buff, 5)

			if debuffs := g.activeDebuffSummary(); !strings.Contains(debuffs, tc.want) {
				t.Fatalf("expected the debt on the debuff line, got %q", debuffs)
			}
			if buffs := g.activeBuffSummary(); strings.Contains(buffs, tc.want) {
				t.Fatalf("expected the debt off the buff line, got %q", buffs)
			}
		})
	}
}

// Being a debuff, a cleanse tears the debt up — and the stat that was only lent
// stays. It is the Artifact interaction one step later: the charge answers the
// debt as it is run up, Orange Pellets answer it after.
func TestLentStat_ACleanseTearsUpTheDebt(t *testing.T) {
	g, catalog := newTestGame(t)
	flex := mustIroncladCard(t, catalog, "Flex")

	captureStdout(t, func() { flex.Effect(g, g.player, nil, flex) })
	if got := g.player.PowerAmount(core.PowerLoseStrength); got != 2 {
		t.Fatalf("precondition: expected 2 Strength owed, got %d", got)
	}

	g.player.ClearDebuffs()

	if g.player.HasPower(core.PowerLoseStrength) {
		t.Fatal("expected the cleanse to take the debt with the rest of the debuffs")
	}
	captureStdout(t, func() { g.endPlayerTurn() })
	if got := g.player.Strength; got != 2 {
		t.Fatalf("expected the lent Strength to stay once the debt was cleansed, got %d", got)
	}
}
