package ast

import "testing"

func countName(syms []Symbol, name string) int {
	n := 0
	for _, s := range syms {
		if s.Name == name {
			n++
		}
	}
	return n
}

func TestGaps(t *testing.T) {
	p := NewTreeSitterParser()
	syms, rels, err := p.ParseFile("../../test_gaps/gaps.cpp")
	if err != nil {
		t.Fatal(err)
	}

	have := map[string]bool{}
	for _, s := range syms {
		have[s.Name] = true
	}
	for _, want := range []string{
		"helper", "add", "makePtr", "getRef", "log", "main",
		"Engine", "Engine::Physics",
		"Engine::Physics::Physics", "Engine::Physics::~Physics",
		"Engine::Physics::operator==", "Engine::Physics::Run",
	} {
		if !have[want] {
			t.Errorf("missing symbol %q", want)
		}
	}

	if n := countName(syms, "log"); n != 2 {
		t.Errorf("want 2 log overloads, got %d", n)
	}
	if n := countName(syms, "Engine::Physics::Run"); n != 1 {
		t.Errorf("Run should appear once, got %d", n)
	}

	haveRel := map[string]bool{}
	for _, r := range rels {
		haveRel[r.Caller+"->"+r.Callee] = true
	}
	for _, want := range []string{
		"Engine::Physics::Physics->helper",
		"Engine::Physics::Run->add",
		"Engine::Physics::Run->log",
		"Engine::Physics::Run->helper",
		"main->Run", "main->makePtr", "main->getRef",
	} {
		if !haveRel[want] {
			t.Errorf("missing relation %q", want)
		}
	}


	table := NewSymbolTable()
	for _, s := range syms {
		table.AddSymbol(s)
	}
	if len(table.Symbols) != len(syms) {
		t.Errorf("table lost symbols: %d stored, %d parsed", len(table.Symbols), len(syms))
	}
}