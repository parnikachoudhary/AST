package ast

import "testing"

func TestMultiParserDispatch(t *testing.T) {
	m := NewMultiParser()

	syms, _, err := m.ParseFile("../../test_go/hello.go")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range syms {
		if s.Name == "main::Server::Start" {
			found = true
		}
	}
	if !found {
		t.Errorf(".go file should go to GoParser, got %v", syms)
	}

	syms, _, err = m.ParseFile("../../test_gaps/gaps.cpp")
	if err != nil {
		t.Fatal(err)
	}
	found = false
	for _, s := range syms {
		if s.Name == "Engine::Physics::Run" {
			found = true
		}
	}
	if !found {
		t.Errorf(".cpp file should go to C++ parser, got %v", syms)
	}
}