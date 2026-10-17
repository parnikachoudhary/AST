package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"

	"ast-engine/pkg/ast"
	"ast-engine/pkg/engine"
)


type countedName struct {
	Name  string
	Count int
}

func printTopUnresolved(m map[string]int, n int) {
	var list []countedName
	for name, count := range m {
		list = append(list, countedName{name, count})
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].Count != list[j].Count {
			return list[i].Count > list[j].Count
		}
		return list[i].Name < list[j].Name
	})

	if len(list) > n {
		list = list[:n]
	}

	fmt.Println("Top unresolved calls:")
	if len(list) == 0 {
		fmt.Println("  (none)")
		return
	}
	for _, e := range list {
		fmt.Printf("  %4d  %s\n", e.Count, e.Name)
	}
}

func main() {
	dir := flag.String("d", "", "C++ repo directory to analyze")
	file := flag.String("f", "", "single file (prints symbols and calls)")
	out := flag.String("o", "", "output file: .json or .dot")
	symbol := flag.String("symbol", "", "extract sub-graph around this symbol")
	depth := flag.Int("depth", 2, "hops for -symbol")
	which := flag.String("parser", "treesitter", "treesitter or regex")
	verbose := flag.Bool("v", false, "print top unresolved calls")
	flag.Parse()

	var p ast.Parser = ast.NewTreeSitterParser()
	if *which == "regex" {
		p = ast.NewRegexParser()
	}

	if *file != "" {
		syms, rels, err := p.ParseFile(*file)
		if err != nil {
			log.Fatal(err)
		}
		for _, s := range syms {
			fmt.Printf("[%s] %s (line %d)\n", s.Type, s.Name, s.LineNumber)
		}
		for _, r := range rels {
			fmt.Printf("%s ===> %s\n", r.Caller, r.Callee)
		}
		return
	}

	if *dir == "" {
		fmt.Println("Usage: go run . -d <repo> [-o out.json|out.dot] [-symbol X -depth N] [-parser regex]")
		os.Exit(1)
	}


	res, err := engine.AnalyzeRepo(*dir, p, 4)
	if err != nil {
		log.Fatal(err)
	}

	edges := 0
	for _, n := range res.SymbolGraph.AdjacencyList {
		edges += len(n)
	}
	fmt.Printf("Files: %d | Symbols: %d | Edges: %d | Unresolved calls: %d\n",
		res.FileCount, len(res.SymbolTable.Symbols), edges, res.Unresolved)

	g := res.SymbolGraph
	if *symbol != "" {
		g = g.ExtractSubGraph(*symbol, *depth)
	}

	if *verbose {
		printTopUnresolved(res.UnresolvedByName, 10)
	}

	if *out != "" {
		if len(*out) > 4 && (*out)[len(*out)-4:] == ".dot" {
			err = g.ExportToDOT(*out)
		} else {
			err = g.ExportToJSON(*out)
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Written:", *out)
	}

}