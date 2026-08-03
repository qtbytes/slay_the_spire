package core

// The universal basic cards, shared by every class. Registering them once here
// (rather than in each class file) keeps a class from re-declaring Strike and
// Defend and colliding in the registry.
func init() {
	RegisterCardEffects(map[string]CardEffect{
		"Strike": MakeAttackEffect(6, 9),
	})
	RegisterBlockCards(map[string]BlockCard{
		"Defend": {5, 8},
	})
}
