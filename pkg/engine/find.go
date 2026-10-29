package engine

import (
	"sort"
	"strings"

	"ast-engine/pkg/ast"
)

type Match struct {
	Name     string
	File     string
	Line     int
	Calls    int 
	CalledBy int 
}


func FindSymbols(res *AnalysisResult, text string, limit int) []Match {
	needle := strings.ToLower(text)

	
	calledBy := map[string]int{}
	for _, tos := range res.SymbolGraph.AdjacencyList {
		for _, to := range tos {
			calledBy[to]++
		}
	}

	
	best := map[string]Match{}
	for _, s := range res.SymbolTable.Symbols {
		if s.Type != ast.SymbolFunction || !strings.Contains(strings.ToLower(s.Name), needle) {
			continue
		}
		m := Match{Name: s.Name, File: s.SourceFile, Line: s.LineNumber}
		if cur, ok := best[s.Name]; !ok || m.File < cur.File || (m.File == cur.File && m.Line < cur.Line) {
			best[s.Name] = m
		}
	}

	var out []Match
	for name, m := range best {
		m.Calls = len(res.SymbolGraph.AdjacencyList[name])
		m.CalledBy = calledBy[name]
		out = append(out, m)
	}

	sort.Slice(out, func(i, j int) bool {
		di, dj := out[i].Calls+out[i].CalledBy, out[j].Calls+out[j].CalledBy
		if di != dj {
			return di > dj
		}
		return out[i].Name < out[j].Name
	})

	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// Hubs: mostCalled(CALLED MOST OF THE TIMES) & entryLike(NO ONE CALLS THEM, BUT THEY CALL OTHERS)
func Hubs(res *AnalysisResult, n int) (mostCalled, entryLike []Match) {
	all := FindSymbols(res, "", 1<<30) 

	mostCalled = append(mostCalled, all...)
	sort.Slice(mostCalled, func(i, j int) bool {
		if mostCalled[i].CalledBy != mostCalled[j].CalledBy {
			return mostCalled[i].CalledBy > mostCalled[j].CalledBy
		}
		return mostCalled[i].Name < mostCalled[j].Name
	})
	if len(mostCalled) > n {
		mostCalled = mostCalled[:n]
	}

	for _, m := range all {
		if m.CalledBy == 0 && m.Calls > 0 {
			entryLike = append(entryLike, m)
		}
	}
	sort.Slice(entryLike, func(i, j int) bool {
		if entryLike[i].Calls != entryLike[j].Calls {
			return entryLike[i].Calls > entryLike[j].Calls
		}
		return entryLike[i].Name < entryLike[j].Name
	})
	if len(entryLike) > n {
		entryLike = entryLike[:n]
	}
	return
}