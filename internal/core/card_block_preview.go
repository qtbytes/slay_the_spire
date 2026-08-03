package core

// BlockInfo previews a block card's Block for the hand display. Amount is the
// base Block handed to GainBlock (before the player's Dexterity/Frail). The UI
// runs it through CalcBlock so the shown number reflects Dexterity, Frail, and
// the no-block lock — exactly matching what the card will add. This mirrors the
// attack-preview registry (see card_attack_preview.go).
type BlockInfo struct {
	Amount int
}

type blockPreviewFunc func(r *Role, card *Card) BlockInfo

var blockPreviews = map[string]blockPreviewFunc{}

// RegisterBlockPreviews merges card block previews into the registry, panicking
// on a duplicate name (like the card-effect and attack-preview registries).
func RegisterBlockPreviews(m map[string]blockPreviewFunc) {
	for name, f := range m {
		if _, dup := blockPreviews[name]; dup {
			panic("duplicate block preview registered: " + name)
		}
		blockPreviews[name] = f
	}
}

// BlockPreview returns a card's block preview, or false if the card grants no
// fixed Block (non-block cards, and dynamic ones like Second Wind whose Block
// depends on live hand state).
func BlockPreview(r *Role, card *Card) (BlockInfo, bool) {
	if card == nil {
		return BlockInfo{}, false
	}
	f, ok := blockPreviews[card.Name]
	if !ok {
		return BlockInfo{}, false
	}
	return f(r, card), true
}

// blk builds a preview for a fixed-Block card (base/upgraded). Values mirror the
// card's own effect so the tag equals what is gained.
//
// It is written out by hand only for the cards that do something else as well —
// a Shrug It Off's draw, an Iron Wave's damage — because their effect is a
// closure with the Block buried in it. A card whose whole play is Block gets its
// preview from the same pair of numbers as its effect (see RegisterBlockCards),
// and so cannot be added without one.
func blk(base, plus int) blockPreviewFunc {
	return func(_ *Role, card *Card) BlockInfo {
		return BlockInfo{Amount: upgradedValue(card, base, plus)}
	}
}

func init() {
	RegisterBlockPreviews(map[string]blockPreviewFunc{
		"Armaments":      blk(5, 5),
		"Iron Wave":      blk(5, 7),
		"Shrug It Off":   blk(8, 11),
		"True Grit":      blk(7, 9),
		"Flame Barrier":  blk(12, 16),
		"Power Through":  blk(15, 20),
		"Finesse":        blk(2, 4),
		"Good Instincts": blk(6, 9),
		"Panic Button":   blk(30, 40),
	})
}
