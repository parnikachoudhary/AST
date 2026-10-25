package ast

import "testing"

func TestGoLocalTypes(t *testing.T) {
	_, rels, err := NewGoParser().ParseFile("../../test_go/locals/locals.go")
	if err != nil {
		t.Fatal(err)
	}

	typed, fieldCallIsOther := 0, false
	for _, rel := range rels {
		if rel.Callee != "Start" {
			continue
		}
		if rel.Caller == "locals::demo" && rel.Kind == CallOnType && rel.Recv == "locals::Server" {
			typed++
		}
		if rel.Caller == "locals::Holder::run" && rel.Kind == CallOther {
			fieldCallIsOther = true
		}
	}
	if typed != 5 {
		t.Errorf("want 5 typed Start calls in demo, got %d", typed)
	}
	if !fieldCallIsOther {
		t.Errorf("h.srv.Start() should stay CallOther (field types are not tracked yet)")
	}
}