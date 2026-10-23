package ast

import (
	"path/filepath"
	"strings"
)

type MultiParser struct {
	cpp *TreeSitterParser
	gop *GoParser
}

func NewMultiParser() *MultiParser {
	return &MultiParser{cpp: NewTreeSitterParser(), gop: NewGoParser()}
}

func (m *MultiParser) ParseFile(filePath string) ([]Symbol, []CallRelation, error) {
	if strings.ToLower(filepath.Ext(filePath)) == ".go" {
		return m.gop.ParseFile(filePath)
	}
	return m.cpp.ParseFile(filePath)
}