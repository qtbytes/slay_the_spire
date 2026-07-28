package core

import "testing"

// TestRegisterCardEffects_PanicsOnDuplicate proves the registry catches a name
// collision at startup — a safety the fall-through switch never had.
func TestRegisterCardEffects_PanicsOnDuplicate(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected a panic when registering an already-registered card")
		}
	}()
	// "Strike" is registered by card_basic.go; re-registering must panic. The
	// dup check runs before insertion, so the registry is left unchanged.
	RegisterCardEffects(map[string]CardEffect{"Strike": MakeNoOpEffect()})
}

// TestResolveCardEffect_RegisteredAndUnknown checks a registered card resolves
// to its effect and an unknown name falls back to a runnable no-op.
func TestResolveCardEffect_RegisteredAndUnknown(t *testing.T) {
	if ResolveCardEffect("Bash") == nil {
		t.Fatal("expected Bash to resolve to a non-nil effect")
	}
	effect := ResolveCardEffect("No Such Card 12345")
	if effect == nil {
		t.Fatal("expected an unknown card to fall back to a non-nil no-op effect")
	}
	// The no-op must be safe to invoke with zero context.
	effect(nil, nil, nil, nil)
}
