package ast

import "strings"

type Resolver struct {
	exact   map[string]bool
	byShort map[string][]string
	packages map[string]bool 
}

func (r *Resolver) Defs(callee string) int {
	short := callee
	if i := strings.LastIndex(short, "::"); i >= 0 {
		short = short[i+2:]
	}
	return len(r.byShort[short])
}

func NewResolver(syms []Symbol) *Resolver {
	r := &Resolver{exact: map[string]bool{}, byShort: map[string][]string{}, packages: map[string]bool{}}
	for _, s := range syms {
		if i := strings.Index(s.Name, "::"); i >= 0 {
			r.packages[s.Name[:i]] = true
		}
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

type Outcome int

const (
	Resolved    Outcome = iota
	External            
	Ambiguous           
	UnknownType        
)

func firstSegment(name string) string {
	if i := strings.Index(name, "::"); i >= 0 {
		return name[:i]
	}
	return name
}

func (r *Resolver) ResolveCall(rel CallRelation) (string, Outcome) {
	switch rel.Kind {
	case CallPlain:
		if q := firstSegment(rel.Caller) + "::" + rel.Callee; r.exact[q] {
			return q, Resolved
		}
		return "", External

	case CallOnType:
		if q := rel.Recv + "::" + rel.Callee; r.exact[q] {
			return q, Resolved
		}
		return "", External
	
	case CallPkg:
		if r.packages[rel.Recv] { 
			if q := rel.Recv + "::" + rel.Callee; r.exact[q] {
				return q, Resolved
			}
		}
		return "", External

	case CallSel:
		if r.packages[rel.Recv] {
			if q := rel.Recv + "::" + rel.Callee; r.exact[q] {
				return q, Resolved
			}
			return "", External
		}
		fallthrough 

	case CallOther:
		if r.Defs(rel.Callee) > 0 {
			return "", UnknownType
		}
		return "", External
	}

	if q, ok := r.Resolve(rel.Caller, rel.Callee); ok {
		return q, Resolved
	}
	if r.Defs(rel.Callee) > 0 {
		return "", Ambiguous
	}
	return "", External
}