package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"log"
	

	"ast-engine/pkg/ast"
	"ast-engine/pkg/graph"
	"ast-engine/pkg/parser"
)

type AnalysisResult struct {
	FileGraph   *graph.Graph
	SymbolGraph *graph.Graph
	SymbolTable *ast.SymbolTable
	FileCount int
	Unresolved int
	UnresolvedByName map[string]int
	
}


func isSourceFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".cpp" || ext == ".hpp" || ext == ".cc" || ext == ".c" || ext == ".h"
}

func AnalyzeRepo(targetDir string, p ast.Parser, workers int) (*AnalysisResult, error) {
	fileG, err := parser.ScanDirectoryConcurrent(targetDir)
	if err != nil {
		return nil, fmt.Errorf("file scan failed: %w", err)
	}

	var files []string
	err = filepath.WalkDir(targetDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "build", "venv", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if isSourceFile(path) {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	type parsed struct {
		syms []ast.Symbol
		rels []ast.CallRelation
	}
	jobs := make(chan string)
	results := make(chan parsed)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range jobs {
				s, r, err := p.ParseFile(f)
				if err != nil {
					log.Printf("skip %s: %v", f, err)
					continue
				}
				results <- parsed{s, r}
			}
		}()
	}
	go func() {
		for _, f := range files {
			jobs <- f
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	
	table := ast.NewSymbolTable()
	var allSyms []ast.Symbol
	var allRels []ast.CallRelation
	for r := range results {
		for _, s := range r.syms {
			table.AddSymbol(s)
		}
		allSyms = append(allSyms, r.syms...)
		allRels = append(allRels, r.rels...)
	}

	res := ast.NewResolver(allSyms)
	symG := graph.NewGraph()
	unresolvedNames := make(map[string]int)
	unresolved := 0
	for _, rel := range allRels {
		if q, ok := res.Resolve(rel.Caller, rel.Callee); ok {
			symG.AddEdge(rel.Caller, q)
		} else {
			unresolved++
			unresolvedNames[rel.Callee]++
		}
	}

	return &AnalysisResult{
		FileGraph: fileG, SymbolGraph: symG, SymbolTable: table,
		FileCount: len(files), Unresolved: unresolved, UnresolvedByName: unresolvedNames,
	}, nil
}