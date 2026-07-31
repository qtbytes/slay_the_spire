package core

import "strings"

// AttackInfo previews an attack card's damage for the hand display. PerHit is
// the base damage handed to DealDamage (before the player's Strength/Weak);
// Hits is the number of strikes; AOE marks a hit-all-enemies card. The UI runs
// PerHit through CalcDamage so the shown number reflects Strength and Weak,
// exactly matching what the card will deal (target Vulnerable aside).
type AttackInfo struct {
	PerHit int
	Hits   int
	AOE    bool
}

type attackPreviewFunc func(r *Role, card *Card) AttackInfo

var attackPreviews = map[string]attackPreviewFunc{}

// RegisterAttackPreviews merges card damage previews into the registry,
// panicking on a duplicate name (like the card-effect registry).
func RegisterAttackPreviews(m map[string]attackPreviewFunc) {
	for name, f := range m {
		if _, dup := attackPreviews[name]; dup {
			panic("duplicate attack preview registered: " + name)
		}
		attackPreviews[name] = f
	}
}

// AttackPreview returns a card's damage preview, or false if the card has no
// registered attack damage (non-attacks and unregistered cards).
func AttackPreview(r *Role, card *Card) (AttackInfo, bool) {
	if card == nil {
		return AttackInfo{}, false
	}
	f, ok := attackPreviews[card.Name]
	if !ok {
		return AttackInfo{}, false
	}
	info := f(r, card)
	// Zero hits is a real answer, not a broken one: a Whirlwind thrown at an
	// empty energy pool swings no times. Only a negative count is nonsense.
	if info.Hits < 0 {
		info.Hits = 0
	}
	// The flat relic bonuses ride the card's damage, so the hand shows them:
	// CalcDamage adds the same figure when the card is in flight, and nothing is
	// counted twice because no card is in flight while a preview is drawn.
	//
	// Pen Nib's doubling is not applied here: it doubles the finished hit, after
	// Strength and Weak, and PerHit is all a preview has. The hand display
	// doubles the figure it computes instead (see Game.penNibPrimed), which is
	// the same number the swing lands for.
	info.PerHit += r.CardAttackBonus(card)
	return info, true
}

// PrintedAttackDamage is a card's damage per hit as printed on it: the preview
// taken against an empty Role, so nothing a fight would add is counted — no
// Strength, no relic bonus — and neither is anything the card works out for
// itself from the run (Perfected Strike's Strikes, Body Slam's Block, Mind
// Blast's draw pile), all of which read as their printed 0 or their printed
// base. Hits are not multiplied in: this is one swing.
//
// It is what the Wing Statue weighs its [Destroy] against, and it deliberately
// matches that rule — a Twin Strike is 5 damage twice, not 10.
func PrintedAttackDamage(card *Card) (int, bool) {
	info, ok := AttackPreview(&Role{}, card)
	if !ok {
		return 0, false
	}
	return info.PerHit, true
}

// hit builds a preview for a fixed-damage attack (base/upgraded, hit count, AOE).
func hit(base, plus, hits int, aoe bool) attackPreviewFunc {
	return func(_ *Role, card *Card) AttackInfo {
		return AttackInfo{PerHit: upgradedValue(card, base, plus), Hits: hits, AOE: aoe}
	}
}

func init() {
	RegisterAttackPreviews(map[string]attackPreviewFunc{
		// ── Single-hit ──
		"Strike":          hit(6, 9, 1, false),
		"Bash":            hit(8, 10, 1, false),
		"Anger":           hit(6, 8, 1, false),
		"Clothesline":     hit(12, 14, 1, false),
		"Headbutt":        hit(9, 12, 1, false),
		"Pommel Strike":   hit(9, 9, 1, false),
		"Wild Strike":     hit(12, 17, 1, false),
		"Dropkick":        hit(5, 8, 1, false),
		"Reckless Charge": hit(7, 10, 1, false),
		"Uppercut":        hit(13, 13, 1, false),
		"Bludgeon":        hit(32, 42, 1, false),
		"Feed":            hit(10, 12, 1, false),
		"Clash":           hit(14, 18, 1, false),
		"Iron Wave":       hit(5, 7, 1, false),
		"Blood for Blood": hit(18, 22, 1, false),
		"Carnage":         hit(20, 28, 1, false),
		"Hemokinesis":     hit(15, 20, 1, false),
		"Sever Soul":      hit(16, 22, 1, false),
		// The Vampires' replacement for every Strike they take.
		"Bite": hit(7, 8, 1, false),

		// ── Hits all enemies ──
		"Cleave":      hit(8, 11, 1, true),
		"Thunderclap": hit(4, 7, 1, true),
		"Immolate":    hit(21, 28, 1, true),
		"Reaper":      hit(4, 5, 1, true),

		// ── Multi-hit ──
		"Twin Strike": hit(5, 7, 2, false),
		"Sword Boomerang": func(_ *Role, card *Card) AttackInfo {
			return AttackInfo{PerHit: 3, Hits: upgradedValue(card, 3, 4)}
		},
		"Pummel": func(_ *Role, card *Card) AttackInfo {
			return AttackInfo{PerHit: 2, Hits: upgradedValue(card, 4, 5)}
		},

		// ── State-dependent ──
		"Body Slam": func(r *Role, _ *Card) AttackInfo {
			return AttackInfo{PerHit: int(r.Block), Hits: 1}
		},
		"Mind Blast": func(r *Role, _ *Card) AttackInfo {
			return AttackInfo{PerHit: len(r.DrawPile), Hits: 1}
		},
		"Heavy Blade": func(r *Role, card *Card) AttackInfo {
			mult := upgradedValue(card, 3, 5)
			return AttackInfo{PerHit: max(0, 14+r.Strength*(mult-1)), Hits: 1}
		},
		"Perfected Strike": func(r *Role, card *Card) AttackInfo {
			per := upgradedValue(card, 2, 3)
			count := 0
			for _, c := range r.Deck {
				if c != nil && strings.Contains(c.Name, "Strike") {
					count++
				}
			}
			return AttackInfo{PerHit: 6 + count*per, Hits: 1}
		},
		"Rampage": func(_ *Role, card *Card) AttackInfo {
			return AttackInfo{PerHit: max(0, 8+card.TotalMisc()), Hits: 1}
		},
		"Searing Blow": func(_ *Role, card *Card) AttackInfo {
			return AttackInfo{PerHit: SearingBlowDamage(card), Hits: 1}
		},
		"Whirlwind": func(r *Role, card *Card) AttackInfo {
			hits := r.Energy // X = current energy
			if HasRelic(r.Relics, "Chemical X") {
				hits += 2
			}
			return AttackInfo{PerHit: upgradedValue(card, 5, 8), Hits: max(0, hits), AOE: true}
		},
		"Fiend Fire": func(r *Role, card *Card) AttackInfo {
			return AttackInfo{PerHit: upgradedValue(card, 7, 10), Hits: max(1, len(r.Hand))}
		},
	})
}
