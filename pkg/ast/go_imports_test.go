package ast

import "testing"

func TestGoImports(t *testing.T) {
	syms, rels, err := NewGoParser().ParseFile("../../test_go/imports/imports.go")
	if err != nil {
		t.Fatal(err)
	}
	r := NewResolver(syms)

	want := map[string]string{"Println": "fmt", "Background": "context", "StatusText": "nethttp"}
	for _, rel := range rels {
		pkg, ok := want[rel.Callee]
		if !ok {
			continue
		}
		if rel.Kind != CallPkg || rel.Recv != pkg {
			t.Errorf("%s: kind %q recv %q, want pkg %q", rel.Callee, rel.Kind, rel.Recv, pkg)
		}
		if _, out := r.ResolveCall(rel); out != External {
			t.Errorf("%s should be External, got %v", rel.Callee, out)
		}
		delete(want, rel.Callee)
	}
	for name := range want {
		t.Errorf("call %s not found", name)
	}
}