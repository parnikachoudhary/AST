package ast

import (
	"path/filepath"
	"testing"
)

func TestGoParserFunctionPatterns(t *testing.T) {
	p := NewGoParser()
	table := NewSymbolTable()
	cases := []struct {
		file string
		want map[string]int
	}{
		{
			file: "first.go",
			want: map[string]int{
				"patterns::logAll": 7,
				"patterns::split":  13,
				"patterns::init":   3,
			},
		},
		{
			file: "second.go",
			want: map[string]int{"patterns::init": 3},
		},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			syms, _, err := p.ParseFile(filepath.Join("..", "..", "test_go", "function_patterns", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			seen := make(map[string]int)
			for _, s := range syms {
				line, ok := tc.want[s.Name]
				if !ok {
					t.Errorf("unexpected symbol %+v", s)
					continue
				}
				seen[s.Name]++
				if s.Type != SymbolFunction || s.SourceFile != tc.file || s.LineNumber != line {
					t.Errorf("%s: got (%s, %s:%d), want (%s, %s:%d)", s.Name, s.Type, s.SourceFile, s.LineNumber, SymbolFunction, tc.file, line)
				}
				table.AddSymbol(s)
			}
			for name := range tc.want {
				if seen[name] != 1 {
					t.Errorf("%s: got %d symbols, want exactly one", name, seen[name])
				}
			}
		})
	}

	// Both init functions have the same qualified name and line number but distinct files.
	// Ensure the symbol table preserves both rather than collapsing one into the other.
	inits := make(map[string]int)
	for _, s := range table.Symbols {
		if s.Name == "patterns::init" {
			inits[s.SourceFile]++
		}
	}
	if len(inits) != 2 || inits["first.go"] != 1 || inits["second.go"] != 1 {
		t.Errorf("init symbols by file: got %v, want one per fixture file", inits)
	}
}
