package engine

import (
	"testing"
	"ast-engine/pkg/ast"
	"ast-engine/pkg/graph"
)

func TestFindSymbols(t *testing.T) {
	table := ast.NewSymbolTable()
	table.AddSymbol(ast.Symbol{Name: "chi::Mux::routeHTTP", Type: ast.SymbolFunction, SourceFile: "mux.go", LineNumber: 455})
	table.AddSymbol(ast.Symbol{Name: "chi::Context::RoutePattern", Type: ast.SymbolFunction, SourceFile: "context.go", LineNumber: 147})
	table.AddSymbol(ast.Symbol{Name: "chi::unrelated", Type: ast.SymbolFunction, SourceFile: "x.go", LineNumber: 1})

	g := graph.NewGraph() 
	g.AddEdge("chi::Mux::routeHTTP", "chi::Context::RoutePattern")
	res := &AnalysisResult{SymbolGraph: g, SymbolTable: table}


	got := FindSymbols(res, "route", 10)
	if len(got) != 2 {
		t.Fatalf("want 2 matches, got %d: %v", len(got), got)
	}

	by := map[string]Match{}
	for _, m := range got {
		by[m.Name] = m
	}

	if by["chi::Mux::routeHTTP"].Calls != 1 {
		t.Errorf("routeHTTP should call 1 function, got %d", by["chi::Mux::routeHTTP"].Calls)
	}
	if by["chi::Context::RoutePattern"].CalledBy != 1 {
		t.Errorf("RoutePattern should be called by 1, got %d", by["chi::Context::RoutePattern"].CalledBy)
	}
	if _, ok := by["chi::unrelated"]; ok {
		t.Errorf("unrelated should not match")
	}
	

}