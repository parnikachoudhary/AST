package ast

import "testing"

func TestGoNoFalseEdges(t *testing.T) {
	syms, rels, err := NewGoParser().ParseFile("../../test_go/chilike/chi_like.go")
	if err != nil {
		t.Fatal(err)
	}
	r := NewResolver(syms)

	got := map[string]bool{}
	for _, rel := range rels {
		if q, out := r.ResolveCall(rel); out == Resolved {
			got[rel.Caller+"->"+q] = true
		}
	}

	for _, w := range []string{
		"chi::Mux::ServeHTTP->chi::Mux::helper",
		"chi::Mux::ServeHTTP->chi::setup",
	} {
		if !got[w] {
			t.Errorf("missing %q (got %v)", w, got)
		}
	}
	for _, w := range []string{
		"chi::Mux::ServeHTTP->chi::Mux::Get",
		"chi::Mux::ServeHTTP->chi::Mux::Put",
		"chi::Mux::ServeHTTP->chi::WithValue",
		"chi::Mux::ServeHTTP->chi::Mux::ServeHTTP",
	} {
		if got[w] {
			t.Errorf("false edge %q", w)
		}
	}
}