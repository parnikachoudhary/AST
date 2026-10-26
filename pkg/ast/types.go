package ast

import (
	"sync"
	"fmt"
)

type SymbolType string

const (
	SymbolFunction SymbolType = "FUNCTION"
	SymbolStruct   SymbolType = "STRUCT"
	SymbolClass    SymbolType = "CLASS"
	SymbolNamespace SymbolType = "NAMESPACE"
	SymbolInterface SymbolType = "INTERFACE"
)

type Symbol struct {
	Name       string
	Type       SymbolType
	SourceFile string
	LineNumber int
}

type SymbolTable struct {
	mu sync.RWMutex
	Symbols map[string]Symbol
	names map[string]bool
}

type CallKind string

const (
	CallLegacy CallKind = ""     
	CallPlain  CallKind = "plain" 
	CallOnType CallKind = "type" 
	CallSel    CallKind = "sel" 
	CallOther  CallKind = "other" 
	CallPkg CallKind = "pkg"
)

func NewSymbolTable() *SymbolTable {
	return &SymbolTable{
		Symbols: make(map[string]Symbol),
		names: make(map[string]bool),
	}
}


func (st *SymbolTable) AddSymbol(sym Symbol) {
	st.mu.Lock()
	defer st.mu.Unlock()
	key := fmt.Sprintf("%s|%s|%s|%d", sym.Name, sym.Type, sym.SourceFile, sym.LineNumber)
	st.Symbols[key] = sym
	st.names[sym.Name] = true
}


func (st *SymbolTable) HasSymbol(name string) bool {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return st.names[name]
}

type CallRelation struct {
	Caller string `json:"caller"`
	Callee string `json:"callee"`
	Kind   CallKind `json:"kind,omitempty"`
	Recv   string   `json:"recv,omitempty"`
}

type Parser interface {
	ParseFile(filePath string) ([]Symbol, []CallRelation, error)
}