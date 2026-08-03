package enemies

import (
	"testing"

	"github.com/qtbytes/slay_the_spire/internal/core"
)

// What each enemy promises before it acts, checked against the game's own move
// tables (slaythespire.wiki.gg, one page per enemy — the intent icon on each row
// is what these assertions encode).
//
// This test lives in the enemies package rather than with the rest of the suite
// because an enemy's actions are unexported: the table it checks is the table
// itself, not anything the driver can see.

// intentOf returns the intent an enemy's named move promises, or "" if the
// enemy has no such move.
func intentOf(e *Enemy, move string) IntentType {
	for _, a := range e.actions {
		if a.Name == move {
			return a.Intent
		}
	}
	return ""
}

// The whole roster, move by move. Five rows deliberately differ from the icon
// the game draws, and each says why: in every case the icon is hiding something
// this line has already given away by naming the move.
func TestEnemyIntentsMatchTheGame(t *testing.T) {
	sentry := func(rng *core.Rng) *Enemy { return NewSentry(rng, true) }
	darkling := func(rng *core.Rng) *Enemy { return NewDarkling(rng, true) }

	roster := []struct {
		name    string
		build   func(*core.Rng) *Enemy
		intents map[string]IntentType
	}{
		// ── The Exordium ────────────────────────────────────────────────────
		{"Cultist", NewCultist, map[string]IntentType{
			"Incantation": IntentBuff, "Dark Strike": IntentAttack}},
		{"Jaw Worm", NewJawWorm, map[string]IntentType{
			"Chomp": IntentAttack, "Thrash": IntentAttackDefend, "Bellow": IntentBuffDefend}},
		{"Red Louse", NewRedLouse, map[string]IntentType{
			"Grow": IntentBuff, "Bite": IntentAttack}},
		{"Green Louse", NewGreenLouse, map[string]IntentType{
			"Spit Web": IntentDebuff, "Bite": IntentAttack}},
		{"Acid Slime (S)", NewAcidSlimeS, map[string]IntentType{
			"Tackle": IntentAttack, "Lick": IntentDebuff}},
		{"Acid Slime (M)", NewAcidSlimeM, map[string]IntentType{
			"Corrosive Spit": IntentAttackDebuff, "Tackle": IntentAttack, "Lick": IntentDebuff}},
		{"Acid Slime (L)", NewAcidSlimeL, map[string]IntentType{
			"Corrosive Spit": IntentAttackDebuff, "Tackle": IntentAttack, "Lick": IntentDebuff}},
		{"Spike Slime (S)", NewSpikeSlimeS, map[string]IntentType{
			"Tackle": IntentAttack}},
		{"Spike Slime (M)", NewSpikeSlimeM, map[string]IntentType{
			"Flame Tackle": IntentAttackDebuff, "Lick": IntentDebuff}},
		{"Spike Slime (L)", NewSpikeSlimeL, map[string]IntentType{
			"Flame Tackle": IntentAttackDebuff, "Lick": IntentDebuff}},
		{"Fungi Beast", NewFungiBeast, map[string]IntentType{
			"Grow": IntentBuff, "Bite": IntentAttack}},
		{"Fat Gremlin", NewFatGremlin, map[string]IntentType{
			"Smash": IntentAttackDebuff}},
		{"Sneaky Gremlin", NewSneakyGremlin, map[string]IntentType{
			"Puncture": IntentAttack}},
		{"Mad Gremlin", NewMadGremlin, map[string]IntentType{
			"Scratch": IntentAttack}},
		{"Gremlin Wizard", NewGremlinWizard, map[string]IntentType{
			"Charging": IntentUnknown, "Ultimate Blast": IntentAttack}},
		{"Shield Gremlin", NewShieldGremlin, map[string]IntentType{
			"Protect": IntentDefend, "Shield Bash": IntentAttack}},
		{"Blue Slaver", NewBlueSlaver, map[string]IntentType{
			"Rake": IntentAttackDebuff, "Stab": IntentAttack}},
		{"Red Slaver", NewRedSlaver, map[string]IntentType{
			"Stab": IntentAttack, "Scrape": IntentAttackDebuff, "Entangle": IntentStrongDebuff}},
		{"Looter", NewLooter, map[string]IntentType{
			"Lunge": IntentAttack, "Mug": IntentAttack,
			"Smoke Bomb": IntentDefend, "Escape": IntentEscape}},
		{"Gremlin Nob", NewGremlinNob, map[string]IntentType{
			"Skull Bash": IntentAttackDebuff, "Rush": IntentAttack, "Bellow": IntentBuff}},
		{"Lagavulin", NewLagavulin, map[string]IntentType{
			"Sleep": IntentSleep, "Attack": IntentAttack,
			"Siphon Soul": IntentStrongDebuff, "Stunned": IntentStun}},
		{"Sentry", sentry, map[string]IntentType{
			"Beam": IntentAttack, "Bolt": IntentDebuff}},
		{"Slime Boss", NewSlimeBoss, map[string]IntentType{
			"Goop Spray": IntentStrongDebuff, "Preparing": IntentUnknown, "Slam": IntentAttack}},
		{"Hexaghost", NewHexaghost, map[string]IntentType{
			"Activate": IntentUnknown, "Divider": IntentAttack, "Inflame": IntentBuffDefend,
			"Sear": IntentAttackDebuff, "Tackle": IntentAttack, "Inferno": IntentAttackDebuff}},
		{"The Guardian", NewGuardian, map[string]IntentType{
			"Charging Up": IntentDefend, "Fierce Bash": IntentAttack,
			"Vent Steam": IntentStrongDebuff, "Whirlwind": IntentAttack,
			"Defensive Mode": IntentBuff, "Roll Attack": IntentAttack, "Twin Slam": IntentAttack}},

		// ── The City ────────────────────────────────────────────────────────
		{"Byrd", NewByrd, map[string]IntentType{
			"Peck": IntentAttack, "Caw": IntentBuff, "Swoop": IntentAttack,
			"Headbutt": IntentAttack, "Stunned": IntentStun,
			// The game draws Go Airborne as Unknown. It is a buff, and this line
			// has already named the move, so hiding what it does buys nothing.
			"Go Airborne": IntentBuff}},
		{"Chosen", NewChosen, map[string]IntentType{
			"Poke": IntentAttack, "Hex": IntentStrongDebuff,
			"Debilitate": IntentAttackDebuff, "Zap": IntentAttack,
			// The game draws Drain as Defend/Debuff, which is the closest icon it
			// has: the move gains Strength, not Block. Debuff alone promises no
			// Block that never comes.
			"Drain": IntentDebuff}},
		{"Shelled Parasite", NewShelledParasite, map[string]IntentType{
			"Double Strike": IntentAttack, "Life Suck": IntentAttackBuff,
			"Fell": IntentAttackDebuff, "Stunned": IntentStun}},
		{"Spheric Guardian", NewSphericGuardian, map[string]IntentType{
			"Activate": IntentDefend, "Attack-Debuff": IntentAttackDebuff,
			"Slam": IntentAttack, "Harden": IntentAttackDefend}},
		{"Snake Plant", NewSnakePlant, map[string]IntentType{
			"Chomp Chomp": IntentAttack, "Enfeebling Spores": IntentStrongDebuff}},
		{"Snecko", NewSnecko, map[string]IntentType{
			"Perplexing Glare": IntentStrongDebuff, "Bite": IntentAttack,
			"Tail Whip": IntentAttackDebuff}},
		{"Centurion", NewCenturion, map[string]IntentType{
			"Slash": IntentAttack, "Protect": IntentDefend, "Fury": IntentAttack}},
		{"Mystic", NewMystic, map[string]IntentType{
			"Attack": IntentAttackDebuff, "Buff": IntentBuff, "Heal": IntentBuff}},
		{"Mugger", NewMugger, map[string]IntentType{
			"Lunge": IntentAttack, "Mug": IntentAttack,
			"Smoke Bomb": IntentDefend, "Escape": IntentEscape}},
		{"Pointy", NewPointy, map[string]IntentType{
			"Pointy Special": IntentAttack}},
		{"Romeo", NewRomeo, map[string]IntentType{
			"Mock": IntentUnknown, "Agonizing Slash": IntentAttackDebuff,
			"Cross Slash": IntentAttack}},
		{"Bear", NewBear, map[string]IntentType{
			"Bear Hug": IntentDebuff, "Lunge": IntentAttackDefend, "Maul": IntentAttack}},
		{"Taskmaster", NewTaskmaster, map[string]IntentType{
			"Scouring Whip": IntentAttackDebuff}},
		{"Gremlin Leader", NewGremlinLeader, map[string]IntentType{
			"Encourage": IntentBuffDefend, "Stab": IntentAttack, "Rally!": IntentUnknown}},
		{"Book of Stabbing", NewBookOfStabbing, map[string]IntentType{
			"Multi Stab": IntentAttack, "Big Stab": IntentAttack}},
		{"Bronze Automaton", NewBronzeAutomaton, map[string]IntentType{
			"Spawn Orbs": IntentUnknown, "Flail": IntentAttack, "Boost": IntentBuffDefend,
			"HYPER BEAM": IntentAttack,
			// Drawn as Unknown in the game, where every other stunned enemy gets
			// the stun icon. It is a lost turn, and it says so.
			"Stunned": IntentStun}},
		{"Bronze Orb", NewBronzeOrb, map[string]IntentType{
			"Stasis": IntentStrongDebuff, "Support Beam": IntentDefend, "Beam": IntentAttack}},
		{"The Champ", NewChamp, map[string]IntentType{
			"Heavy Slash": IntentAttack, "Face Slap": IntentAttackDebuff,
			"Defensive Stance": IntentBuffDefend, "Gloat": IntentBuff,
			"Anger": IntentBuff, "Execute": IntentAttack,
			// Drawn as Unknown to keep the Taunt a surprise, which it cannot be
			// on a line that prints its name.
			"Taunt": IntentDebuff}},
		{"The Collector", NewCollector, map[string]IntentType{
			"Spawn": IntentUnknown, "Fireball": IntentAttack, "Buff": IntentBuffDefend,
			"Mega Debuff": IntentStrongDebuff, "Revive": IntentUnknown}},
		{"Torch Head", NewTorchHead, map[string]IntentType{
			"Tackle": IntentAttack}},

		// ── The Beyond ──────────────────────────────────────────────────────
		{"Darkling", darkling, map[string]IntentType{
			"Nip": IntentAttack, "Chomp": IntentAttack, "Harden": IntentDefend,
			"Half-Dead": IntentUnknown, "Reincarnate": IntentBuff}},
		{"Orb Walker", NewOrbWalker, map[string]IntentType{
			"Laser": IntentAttackDebuff, "Claw": IntentAttack}},
		{"Repulsor", NewRepulsor, map[string]IntentType{
			"Bash": IntentAttack, "Repulse": IntentDebuff}},
		{"Exploder", NewExploder, map[string]IntentType{
			"Slam": IntentAttack,
			// Drawn as Unknown in the game. It is an attack whose damage this
			// line already previews, so Unknown would contradict the number
			// printed beside it.
			"Explode": IntentAttack}},
		{"Spiker", NewSpiker, map[string]IntentType{
			"Cut": IntentAttack, "Spike": IntentBuff}},
		{"The Maw", NewMaw, map[string]IntentType{
			"Roar": IntentStrongDebuff, "Drool": IntentBuff,
			"Slam": IntentAttack, "Nom": IntentAttack}},
		{"Spire Growth", NewSpireGrowth, map[string]IntentType{
			"Quick Tackle": IntentAttack, "Smash": IntentAttack,
			"Constrict": IntentStrongDebuff}},
		{"Transient", NewTransient, map[string]IntentType{
			"Attack": IntentAttack}},
		{"Writhing Mass", NewWrithingMass, map[string]IntentType{
			"Implant": IntentStrongDebuff, "Flail": IntentAttackDefend,
			"Wither": IntentAttackDebuff, "Multi-Strike": IntentAttack,
			"Strong Strike": IntentAttack}},
		{"Giant Head", NewGiantHead, map[string]IntentType{
			"Count": IntentAttack, "Glare": IntentDebuff, "It Is Time": IntentAttack}},
		{"Nemesis", NewNemesis, map[string]IntentType{
			"Scorch": IntentDebuff, "Triple Attack": IntentAttack, "Scythe": IntentAttack}},
		{"Reptomancer", NewReptomancer, map[string]IntentType{
			"Snake Strike": IntentAttackDebuff, "Big Bite": IntentAttack,
			"Summon": IntentUnknown}},
		{"Dagger", NewDagger, map[string]IntentType{
			"Stab": IntentAttackDebuff, "Explode": IntentAttack}},
		{"Awakened One", NewAwakenedOne, map[string]IntentType{
			"Slash": IntentAttack, "Soul Strike": IntentAttack, "Rebirth": IntentUnknown,
			"Dark Echo": IntentAttack, "Sludge": IntentAttackDebuff, "Tackle": IntentAttack}},
		{"Donu", NewDonu, map[string]IntentType{
			"Circle of Power": IntentBuff, "Beam": IntentAttack}},
		{"Deca", NewDeca, map[string]IntentType{
			"Beam": IntentAttackDebuff, "Square of Protection": IntentDefend}},
		{"Time Eater", NewTimeEater, map[string]IntentType{
			"Ripple": IntentDebuffDefend, "Reverberate": IntentAttack,
			"Head Slam": IntentAttackDebuff, "Haste": IntentBuff}},

		// ── The Ending ──────────────────────────────────────────────────────
		{"Spire Shield", NewSpireShield, map[string]IntentType{
			"Bash": IntentAttackDebuff, "Fortify": IntentDefend, "Smash": IntentAttackDefend}},
		{"Spire Spear", NewSpireSpear, map[string]IntentType{
			"Burn Strike": IntentAttackDebuff, "Piercer": IntentBuff, "Skewer": IntentAttack}},
		{"Corrupt Heart", NewCorruptHeart, map[string]IntentType{
			"Blood Shots": IntentAttack, "Echo": IntentAttack,
			"Debilitate": IntentStrongDebuff, "Buff": IntentBuff}},
	}

	for _, tc := range roster {
		e := tc.build(core.NewRng(1))
		for move, want := range tc.intents {
			got := intentOf(e, move)
			if got == "" {
				t.Errorf("%s has no move named %q", tc.name, move)
				continue
			}
			if got != want {
				t.Errorf("%s's %s promises %q, want %q", tc.name, move, got, want)
			}
		}
		// Nothing may quietly grow a move the table does not know about.
		for _, a := range e.actions {
			if _, listed := tc.intents[a.Name]; !listed {
				t.Errorf("%s has an unlisted move %q (%s)", tc.name, a.Name, a.Intent)
			}
		}
	}
}

// A strong debuff renders as itself, and the word is what carries the
// difference — a terminal with no colour must still show which kind it is.
func TestStrongDebuffIntentReadsAsStrong(t *testing.T) {
	snecko := NewSnecko(core.NewRng(1))
	for i, a := range snecko.actions {
		if a.Name == "Perplexing Glare" {
			snecko.currentIdx = i
		}
	}
	player := &core.Role{Combatant: core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}}

	if got := snecko.Intent(player); got != "Perplexing Glare (Strong Debuff)" {
		t.Fatalf("expected the Glare to read as a strong debuff, got %q", got)
	}
}

// A turn spent asleep or stunned says so on its own: the intent adds nothing the
// move's name has not already said.
func TestLostTurnsReadAsTheirName(t *testing.T) {
	lagavulin := NewLagavulin(core.NewRng(1))
	player := &core.Role{Combatant: core.Combatant{Name: "Ironclad", HP: 80, MAX_HP: 80}}

	if got := lagavulin.Intent(player); got != "Sleep" {
		t.Fatalf("expected a sleeping Lagavulin to read as %q, got %q", "Sleep", got)
	}
}
