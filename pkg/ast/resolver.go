package ast

import "strings"

type Resolver struct {
	exact   map[string]bool
	byShort map[string][]string
}

func (r *Resolver) Defs(callee string) int {
	short := callee
	if i := strings.LastIndex(short, "::"); i >= 0 {
		short = short[i+2:]
	}
	return len(r.byShort[short])
}

func NewResolver(syms []Symbol) *Resolver {
	r := &Resolver{exact: map[string]bool{}, byShort: map[string][]string{}}
	for _, s := range syms {
		if s.Type != SymbolFunction || r.exact[s.Name] {
			continue
		}
		r.exact[s.Name] = true
		short := s.Name
		if i := strings.LastIndex(short, "::"); i >= 0 {
			short = short[i+2:]
		}
		r.byShort[short] = append(r.byShort[short], s.Name)
	}
	return r
}


func (r *Resolver) Resolve(caller, callee string) (string, bool) {
	
	scope := caller
	for {
		i := strings.LastIndex(scope, "::")
		if i < 0 {
			break
		}
		scope = scope[:i]
		if q := scope + "::" + callee; r.exact[q] {
			return q, true
		}
	}
	
	if r.exact[callee] {
		return callee, true
	}
	
	short := callee
	if i := strings.LastIndex(short, "::"); i >= 0 {
		short = short[i+2:]
	}
	var m []string
	for _, c := range r.byShort[short] {
		if c == callee || strings.HasSuffix(c, "::"+callee) {
			m = append(m, c)
		}
	}
	if len(m) == 1 {
		return m[0], true
	}
	return "", false
}