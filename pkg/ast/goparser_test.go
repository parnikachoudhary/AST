package ast

import "testing"

func TestGoParser(t *testing.T) {
	p := NewGoParser()
	syms, rels, err := p.ParseFile("../../test_go/hello.go")
	if err != nil {
		t.Fatal(err)
	}

	have := map[string]SymbolType{}
	for _, s := range syms {
		have[s.Name] = s.Type
	}
	want := map[string]SymbolType{
		"main::Server":         SymbolStruct,
		"main::Server::Start":  SymbolFunction,
		"main::Server::listen": SymbolFunction,
		"main::main":           SymbolFunction,
	}
	for name, typ := range want {
		got, ok := have[name]
		if !ok {
			t.Errorf("missing symbol %q", name)
		} else if got != typ {
			t.Errorf("%q: type %s, want %s", name, got, typ)
		}
	}

	haveRel := map[string]bool{}
	for _, r := range rels {
		haveRel[r.Caller+"->"+r.Callee] = true
	}
	for _, w := range []string{
		"main::Server::Start->listen",
		"main::Server::listen->Println",
		"main::main->Start",
	} {
		if !haveRel[w] {
			t.Errorf("missing relation %q (got %v)", w, haveRel)
		}
	}
}