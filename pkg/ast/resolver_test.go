package ast

import "testing"

func TestResolver(t *testing.T) {
	syms := []Symbol{
		{Name: "Engine::Physics::Initialize", Type: SymbolFunction},
		{Name: "Engine::Physics::SetupWorld", Type: SymbolFunction},
		{Name: "main", Type: SymbolFunction},
	}
	r := NewResolver(syms)

	got, ok := r.Resolve("Engine::Physics::Initialize", "SetupWorld")
	if !ok || got != "Engine::Physics::SetupWorld" {
		t.Errorf("scoped call: got %q ok=%v", got, ok)
	}

	if _, ok := r.Resolve("main", "printf"); ok {
		t.Errorf("printf should be unresolved")
	}
}
