package game

import (
	"github.com/qtbytes/slay_the_spire/internal/actmap"
	"github.com/qtbytes/slay_the_spire/internal/core"
	en "github.com/qtbytes/slay_the_spire/internal/enemies"
)

// The encounter pools: which fight a monster or elite room opens, per act.
//
// A pool is a table of named entries rather than a switch, because the name is
// what the anti-repeat rule works on. Several encounters roll their own roster
// (a Louse is red or green, a Large Slime is Spike or Acid, a party of Shapes is
// dealt from a bag), so two fights can be the same *encounter* and still line up
// different enemies. Comparing rosters would call those two different and let
// "3 Louse" come up three rooms running; comparing the pool's name for them —
// what act1.md calls the encounter — is the comparison the rule wants.
//
// The rule itself is the game's: a normal fight is never one of the last two
// normal fights, and an elite is never the last elite. Both histories are act
// state, cleared by startActState, and both are saved with the run.

// encounterDef is one entry in a pool: the name the act's tables know the
// encounter by, its weight against the rest of the pool, and how to line it up.
type encounterDef struct {
	Name   string
	Weight int
	Spawn  func(g *Game) []*en.Enemy
}

// How much history each kind of fight avoids repeating.
const (
	normalEncounterMemory = 2
	eliteEncounterMemory  = 1
)

// rollEncounter picks one encounter from the pool, weighted, from the entries
// whose names are not in avoid. Dropping the avoided entries first and rolling
// on what is left gives the same distribution as rolling and re-rolling until
// the roll is allowed, and it terminates: if avoiding everything would leave the
// pool empty — the Ending has exactly one elite — the whole pool is rolled
// instead, because a fight has to happen.
func (g *Game) rollEncounter(pool []encounterDef, avoid []string) (string, []*en.Enemy) {
	if len(pool) == 0 {
		return "", nil
	}

	banned := make(map[string]bool, len(avoid))
	for _, name := range avoid {
		banned[name] = true
	}
	eligible := make([]encounterDef, 0, len(pool))
	for _, def := range pool {
		if !banned[def.Name] {
			eligible = append(eligible, def)
		}
	}
	if len(eligible) == 0 {
		eligible = pool
	}

	weights := make([]int, len(eligible))
	for i, def := range eligible {
		weights[i] = def.Weight
	}
	def := eligible[core.WeightedIndex(g.rng, weights)]
	return def.Name, def.Spawn(g)
}

// rememberEncounter appends a fought encounter to a history, keeping the last n.
func rememberEncounter(history []string, name string, n int) []string {
	if name == "" {
		return history
	}
	history = append(history, name)
	if len(history) > n {
		history = history[len(history)-n:]
	}
	return history
}

// nextNormalEncounter rolls the fight a monster room opens: from the act's
// opening pool while it applies, from the remaining pool after that, and never
// one of the last two.
func (g *Game) nextNormalEncounter() []*en.Enemy {
	pool := g.remainingEncounterPool()
	if g.shouldUseFirstThreeEncounterPool(false) {
		pool = g.openingEncounterPool()
	}
	name, foes := g.rollEncounter(pool, g.recentNormals)
	g.recentNormals = rememberEncounter(g.recentNormals, name, normalEncounterMemory)
	return foes
}

// nextEliteEncounter rolls the fight an elite room opens, never the last one.
func (g *Game) nextEliteEncounter() []*en.Enemy {
	name, foes := g.rollEncounter(g.eliteEncounterPool(), g.recentElites)
	g.recentElites = rememberEncounter(g.recentElites, name, eliteEncounterMemory)
	return foes
}

// The two normal pools and the elite pool, per act. The opening pool covers the
// first three encounters in the Exordium and the first two in every act after.

func (g *Game) openingEncounterPool() []encounterDef {
	switch {
	case g.act >= 3:
		return beyondFirstTwo()
	case g.act == 2:
		return cityFirstTwo()
	default:
		return exordiumFirstThree()
	}
}

func (g *Game) remainingEncounterPool() []encounterDef {
	switch {
	case g.act >= 3:
		return beyondRemaining()
	case g.act == 2:
		return cityRemaining()
	default:
		return exordiumRemaining()
	}
}

func (g *Game) eliteEncounterPool() []encounterDef {
	switch {
	case g.act >= actmap.FinalAct:
		return endingElites()
	case g.act >= 3:
		return beyondElites()
	case g.act == 2:
		return cityElites()
	default:
		return exordiumElites()
	}
}

// ── The Exordium's encounters (act1.md) ───────────────────────────────────────

// exordiumFirstThree is the First Three Encounters pool, all of equal weight.
func exordiumFirstThree() []encounterDef {
	return []encounterDef{
		{"Cultist", 2, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewCultist(g.rng)}
		}},
		{"Jaw Worm", 2, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewJawWorm(g.rng)}
		}},
		// 2 Louse — each independently 50 % Red / 50 % Green.
		{"2 Louse", 2, func(g *Game) []*en.Enemy {
			return []*en.Enemy{
				en.NewRedOrGreenLouse(g.rng),
				en.NewRedOrGreenLouse(g.rng),
			}
		}},
		// Small Slimes — either Spike(M)+Acid(S) or Acid(M)+Spike(S).
		{"Small Slimes", 2, func(g *Game) []*en.Enemy {
			if g.rng.Intn(2) == 0 {
				return []*en.Enemy{en.NewSpikeSlimeM(g.rng), en.NewAcidSlimeS(g.rng)}
			}
			return []*en.Enemy{en.NewAcidSlimeM(g.rng), en.NewSpikeSlimeS(g.rng)}
		}},
	}
}

// exordiumRemaining is the Remaining Encounters pool. Fractional weights (1.5)
// are doubled so all weights are integers.
func exordiumRemaining() []encounterDef {
	return []encounterDef{
		// Gremlin Gang — 4 random gremlins from the 8-member pool.
		{"Gremlin Gang", 2, func(g *Game) []*en.Enemy {
			return en.NewGremlinGang(g.rng)
		}},
		// Large Slime — Spike(L) or Acid(L).
		{"Large Slime", 4, func(g *Game) []*en.Enemy {
			if g.rng.Intn(2) == 0 {
				return []*en.Enemy{en.NewSpikeSlimeL(g.rng)}
			}
			return []*en.Enemy{en.NewAcidSlimeL(g.rng)}
		}},
		// Lots of Slimes — 3×Spike(S) + 2×Acid(S).
		{"Lots of Slimes", 2, func(g *Game) []*en.Enemy {
			return []*en.Enemy{
				en.NewSpikeSlimeS(g.rng),
				en.NewSpikeSlimeS(g.rng),
				en.NewSpikeSlimeS(g.rng),
				en.NewAcidSlimeS(g.rng),
				en.NewAcidSlimeS(g.rng),
			}
		}},
		{"Blue Slaver", 4, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewBlueSlaver(g.rng)}
		}},
		{"Red Slaver", 2, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewRedSlaver(g.rng)}
		}},
		// 3 Louse — each independently 50 % Red / 50 % Green.
		{"3 Louse", 4, func(g *Game) []*en.Enemy {
			return []*en.Enemy{
				en.NewRedOrGreenLouse(g.rng),
				en.NewRedOrGreenLouse(g.rng),
				en.NewRedOrGreenLouse(g.rng),
			}
		}},
		{"2 Fungi Beasts", 4, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewFungiBeast(g.rng), en.NewFungiBeast(g.rng)}
		}},
		{"Exordium Thugs", 3, (*Game).spawnExordiumThugs},
		{"Exordium Wildlife", 3, (*Game).spawnExordiumWildlife},
		{"Looter", 4, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewLooter(g.rng)}
		}},
	}
}

// exordiumElites is the Exordium's three Elite encounters, of equal weight.
func exordiumElites() []encounterDef {
	return []encounterDef{
		{"Gremlin Nob", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewGremlinNob(g.rng)}
		}},
		{"Lagavulin", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewLagavulin(g.rng)}
		}},
		{"3 Sentries", 1, func(g *Game) []*en.Enemy {
			return en.NewThreeSentries(g.rng)
		}},
	}
}

// spawnExordiumThugs builds the Exordium Thugs two-enemy encounter.
//   - First : 50 % Louse (any) | 50 % Medium Slime (any)
//   - Second: 1/3 Slaver (any) | 1/3 Cultist | 1/3 Looter
func (g *Game) spawnExordiumThugs() []*en.Enemy {
	var first *en.Enemy
	if g.rng.Intn(2) == 0 {
		first = en.NewRedOrGreenLouse(g.rng)
	} else if g.rng.Intn(2) == 0 {
		first = en.NewSpikeSlimeM(g.rng)
	} else {
		first = en.NewAcidSlimeM(g.rng)
	}

	var second *en.Enemy
	switch g.rng.Intn(3) {
	case 0: // Slaver (any)
		if g.rng.Intn(2) == 0 {
			second = en.NewBlueSlaver(g.rng)
		} else {
			second = en.NewRedSlaver(g.rng)
		}
	case 1:
		second = en.NewCultist(g.rng)
	default:
		second = en.NewLooter(g.rng)
	}
	return []*en.Enemy{first, second}
}

// spawnExordiumWildlife builds the Exordium Wildlife two-enemy encounter.
//   - First : 50 % Fungi Beast | 50 % Jaw Worm
//   - Second: 50 % Louse (any) | 50 % Medium Slime (any)
func (g *Game) spawnExordiumWildlife() []*en.Enemy {
	var first *en.Enemy
	if g.rng.Intn(2) == 0 {
		first = en.NewFungiBeast(g.rng)
	} else {
		first = en.NewJawWorm(g.rng)
	}

	var second *en.Enemy
	if g.rng.Intn(2) == 0 {
		second = en.NewRedOrGreenLouse(g.rng)
	} else if g.rng.Intn(2) == 0 {
		second = en.NewSpikeSlimeM(g.rng)
	} else {
		second = en.NewAcidSlimeM(g.rng)
	}
	return []*en.Enemy{first, second}
}

// ── The City's encounters (act2.md) ───────────────────────────────────────────

// cityFirstTwo is the City's First Two Encounters pool, all of equal weight.
func cityFirstTwo() []encounterDef {
	return []encounterDef{
		{"Spheric Guardian", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewSphericGuardian(g.rng)}
		}},
		{"Chosen", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewChosen(g.rng)}
		}},
		{"Shelled Parasite", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewShelledParasite(g.rng)}
		}},
		{"3 Byrds", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewByrd(g.rng), en.NewByrd(g.rng), en.NewByrd(g.rng)}
		}},
		// 2 Thieves — Looter on the left, Mugger on the right.
		{"2 Thieves", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewLooter(g.rng), en.NewMugger(g.rng)}
		}},
	}
}

// cityRemaining is the City's Remaining Encounters pool.
func cityRemaining() []encounterDef {
	return []encounterDef{
		{"Chosen and Byrds", 2, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewChosen(g.rng), en.NewByrd(g.rng)}
		}},
		{"Cultist and Chosen", 3, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewChosen(g.rng), en.NewCultist(g.rng)}
		}},
		{"Sentry and Sphere", 2, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewSentry(g.rng, true), en.NewSphericGuardian(g.rng)}
		}},
		{"Snake Plant", 6, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewSnakePlant(g.rng)}
		}},
		{"Snecko", 4, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewSnecko(g.rng)}
		}},
		{"Centurion and Healer", 6, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewCenturion(g.rng), en.NewMystic(g.rng)}
		}},
		{"3 Cultists", 3, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewCultist(g.rng), en.NewCultist(g.rng), en.NewCultist(g.rng)}
		}},
		{"Shelled Parasite and Fungi", 3, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewShelledParasite(g.rng), en.NewFungiBeast(g.rng)}
		}},
	}
}

// cityElites is the City's three Elite encounters, of equal weight.
func cityElites() []encounterDef {
	return []encounterDef{
		{"Gremlin Leader", 1, func(g *Game) []*en.Enemy {
			return en.NewGremlinLeaderEncounter(g.rng)
		}},
		{"Slavers", 1, func(g *Game) []*en.Enemy {
			return en.NewSlaversEncounter(g.rng)
		}},
		{"Book of Stabbing", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewBookOfStabbing(g.rng)}
		}},
	}
}

// ── The Beyond's encounters (act3.md) ─────────────────────────────────────────

// newShape builds one of the Beyond's three Shapes by index.
func (g *Game) newShape(kind int) *en.Enemy {
	switch kind {
	case 0:
		return en.NewRepulsor(g.rng)
	case 1:
		return en.NewExploder(g.rng)
	default:
		return en.NewSpiker(g.rng)
	}
}

// drawShapes deals n Shapes out of a bag holding two of each kind, without
// replacement — act3.md's "3 from [2x Repulsor, 2x Exploder, 2x Spiker]". A
// party of Shapes therefore never doubles up more than twice on one kind.
func (g *Game) drawShapes(n int) []*en.Enemy {
	bag := []int{0, 0, 1, 1, 2, 2}
	out := make([]*en.Enemy, 0, n)
	for range n {
		if len(bag) == 0 {
			break
		}
		i := g.rng.Intn(len(bag))
		out = append(out, g.newShape(bag[i]))
		bag = append(bag[:i], bag[i+1:]...)
	}
	return out
}

// newDarklingTrio builds the three Darklings. The middle one has no Chomp, so
// where it stands in the line-up matters.
func (g *Game) newDarklingTrio() []*en.Enemy {
	return []*en.Enemy{
		en.NewDarkling(g.rng, true),
		en.NewDarkling(g.rng, false),
		en.NewDarkling(g.rng, true),
	}
}

// beyondFirstTwo is the Beyond's First Two Encounters pool, all of equal weight.
func beyondFirstTwo() []encounterDef {
	return []encounterDef{
		{"3 Darklings", 1, (*Game).newDarklingTrio},
		{"Orb Walker", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewOrbWalker(g.rng)}
		}},
		{"3 Shapes", 1, func(g *Game) []*en.Enemy { return g.drawShapes(3) }},
	}
}

// beyondRemaining is the Beyond's Remaining Encounters pool. Every entry carries
// the same weight (act3.md), so this is a flat roll of eight. "3 Darklings" is
// the one encounter the Beyond keeps in both pools, under the same name — so the
// opening fight it was counts against repeating it.
func beyondRemaining() []encounterDef {
	return []encounterDef{
		{"4 Shapes", 1, func(g *Game) []*en.Enemy { return g.drawShapes(4) }},
		{"Maw", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewMaw(g.rng)}
		}},
		// The two Shapes here are chosen independently, so this one can double up.
		{"Spheric Guardian and 2 Shapes", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{
				en.NewSphericGuardian(g.rng),
				g.newShape(g.rng.Intn(3)),
				g.newShape(g.rng.Intn(3)),
			}
		}},
		{"3 Darklings", 1, (*Game).newDarklingTrio},
		{"Spire Growth", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewSpireGrowth(g.rng)}
		}},
		{"Transient", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewTransient(g.rng)}
		}},
		// Jaw Worm Horde — three of the hard version.
		{"Jaw Worm Horde", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{
				en.NewJawWormHard(g.rng),
				en.NewJawWormHard(g.rng),
				en.NewJawWormHard(g.rng),
			}
		}},
		{"Writhing Mass", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewWrithingMass(g.rng)}
		}},
	}
}

// beyondElites is the Beyond's three Elite encounters, of equal weight: the
// Giant Head, the Nemesis, and the Reptomancer with its Daggers.
func beyondElites() []encounterDef {
	return []encounterDef{
		{"Giant Head", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewGiantHead(g.rng)}
		}},
		{"Nemesis", 1, func(g *Game) []*en.Enemy {
			return []*en.Enemy{en.NewNemesis(g.rng)}
		}},
		{"Reptomancer", 1, func(g *Game) []*en.Enemy {
			return en.NewReptomancerEncounter(g.rng)
		}},
	}
}

// ── The Ending's encounters ───────────────────────────────────────────────────

// endingElites is the Ending's one elite, and the only fight on the way to the
// Heart.
func endingElites() []encounterDef {
	return []encounterDef{
		{"Spire Shield and Spire Spear", 1, func(g *Game) []*en.Enemy {
			return en.NewSpireGuardiansEncounter(g.rng)
		}},
	}
}
