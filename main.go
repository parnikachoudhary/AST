package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"ast-engine/pkg/ast"
	"ast-engine/pkg/engine"
	"ast-engine/pkg/graph"
)


type countedName struct {
	Name  string
	Count int
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func printTopUnresolved(title string, m map[string]int, n int) {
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

	fmt.Println(title)
	if len(list) == 0 {
		fmt.Println("  (none)")
		return
	}
	for _, e := range list {
		fmt.Printf("  %4d  %s\n", e.Count, e.Name)
	}
}

func where(info map[string]graph.NodeInfo, name string) string {
	if ni, ok := info[name]; ok {
		return fmt.Sprintf("%s (%s:%d)", name, ni.File, ni.Line)
	}
	return name
}

func printMatches(ms []engine.Match) {
	if len(ms) == 0 {
		fmt.Println("  (none)")
		return
	}
	for _, m := range ms {
		fmt.Printf("  %-45s %s:%d   calls %d | called by %d\n", m.Name, m.File, m.Line, m.Calls, m.CalledBy)
	}
}

func main() {
	dir := flag.String("d", "", "C++ repo directory to analyze")
	file := flag.String("f", "", "single file (prints symbols and calls)")
	out := flag.String("o", "", "output file: .json or .dot")
	symbol := flag.String("symbol", "", "extract sub-graph around this symbol")
	depth := flag.Int("depth", 2, "hops for -symbol")
	which := flag.String("parser", "auto", "auto (by file extension), treesitter (C++ only) or regex")
	verbose := flag.Bool("v", false, "print top unresolved calls")
	tree := flag.Bool("tree", false, "with -f: print the syntax tree")
	skipFlag := flag.String("skip", "", "comma-separated folder names to skip, e.g. examples,testdata")
	find := flag.String("find", "", "list functions whose name contains this text (then use -symbol with the exact name)")
	hubs := flag.Bool("hubs", false, "onboarding view: most-called functions and entry-like functions")
	version := flag.Bool("version", false, "print version and supported languages")
	flag.Parse()

	if *version {
		fmt.Println("AST Codebase Mapper v0.1.0 (supported: Go, C++)")
		return
	}

	var p ast.Parser
	switch *which {
	case "regex":
		p = ast.NewRegexParser()
	case "treesitter":
		p = ast.NewTreeSitterParser()
	default:
		p = ast.NewMultiParser()
	}

	if *file != "" {

		if *tree {
			out, err := ast.DumpTree(*file)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Print(out)
			return
		}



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

	start := time.Now()
	res, err := engine.AnalyzeRepo(*dir, p, 4, splitList(*skipFlag))
	elapsed := time.Since(start).Round(time.Millisecond)
	if err != nil {
		log.Fatal(err)
	}


	edges := 0
	for _, n := range res.SymbolGraph.AdjacencyList {
		edges += len(n)
	}
	fmt.Printf("Files: %d | Symbols: %d | Edges: %d | Unresolved calls: %d | Time: %s\n",
		res.FileCount, len(res.SymbolTable.Symbols), edges, res.Unresolved, elapsed)

	if *verbose {
		printTopUnresolved("Not defined in repo (builtin/library calls):", res.ExternalByName, 10)
		printTopUnresolved("Ambiguous (defined in several places, tool cannot pick):", res.AmbiguousByName, 10)
		printTopUnresolved("Defined in repo, but receiver type unknown (tool cannot pick):", res.UnknownByName, 10)
	}

	if *hubs {
		most, entry := engine.Hubs(res, 10)
		fmt.Println("Most called (the repo's building blocks):")
		printMatches(most)
		fmt.Println("\nCalled by nobody here, but they call others (entry points, public API, or functions passed as values):")
		printMatches(entry)
		return
	}

	if *find != "" {
		matches := engine.FindSymbols(res, *find, 15)
		if len(matches) == 0 {
			fmt.Printf("No function name contains %q.\n", *find)
			return
		}
		printMatches(matches)
		return
	}

	g := res.SymbolGraph
	info := buildNodeInfo(res.SymbolTable)

	if *symbol != "" {
		name, candidates := resolveSymbol(res.SymbolTable, *symbol)
		if name == "" {
			if len(candidates) == 0 {
				fmt.Printf("Symbol %q not found.\n", *symbol)
			} else {
				fmt.Printf("Symbol %q not found exactly. Did you mean:\n", *symbol)
				for _, c := range candidates {
					fmt.Println("  ", c)
				}
			}
			os.Exit(1)
		}
		g = g.ExtractSubGraph(name, *depth)
		edges := g.SortedEdges()
		if len(edges) == 0 {
			fmt.Printf("%s has no calls in or out.\n", name)
		} else if *out == "" {
			for _, e := range edges {
				fmt.Printf("  %s  ===>  %s\n", where(info, e.From), where(info, e.To))
			}
		}
	}

	if *out != "" {
		if strings.HasSuffix(*out, ".dot") {
			err = g.ExportToDOT(*out, info)
		} else {
			err = g.ExportToJSON(*out, info)
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Written:", *out)
	}
}

func buildNodeInfo(table *ast.SymbolTable) map[string]graph.NodeInfo {
	info := make(map[string]graph.NodeInfo)
	for _, s := range table.Symbols {
		if s.Type != ast.SymbolFunction {
			continue
		}
		cur, ok := info[s.Name]
		if !ok || s.SourceFile < cur.File ||
			(s.SourceFile == cur.File && s.LineNumber < cur.Line) {
			info[s.Name] = graph.NodeInfo{File: s.SourceFile, Line: s.LineNumber}
		}
	}
	return info
}

func resolveSymbol(table *ast.SymbolTable, query string) (string, []string) {
	seen := map[string]bool{}
	var suffix, similar []string
	for _, s := range table.Symbols {
		if s.Type != ast.SymbolFunction || seen[s.Name] {
			continue
		}
		seen[s.Name] = true
		switch {
		case s.Name == query:
			return s.Name, nil
		case strings.HasSuffix(s.Name, "::"+query):
			suffix = append(suffix, s.Name)
		case strings.Contains(s.Name, query):
			similar = append(similar, s.Name)
		}
	}
	sort.Strings(suffix)
	sort.Strings(similar)
	if len(suffix) == 1 {
		return suffix[0], nil
	}
	if len(suffix) > 1 {
		return "", suffix
	}
	return "", similar
}