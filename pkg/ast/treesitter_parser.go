package ast

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/cpp"
)

type TreeSitterParser struct{}

func NewTreeSitterParser() *TreeSitterParser { return &TreeSitterParser{} }

func (p *TreeSitterParser) ParseFile(filePath string) ([]Symbol, []CallRelation, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("treesitter failed to read file: %w", err)
	}

	parser := sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(cpp.GetLanguage())

	tree, err := parser.ParseCtx(context.Background(), nil, content)
	if err != nil {
		return nil, nil, fmt.Errorf("treesitter parse error: %w", err)
	}
	defer tree.Close()

	var symbols []Symbol
	var relations []CallRelation
	sourceFile := filepath.Base(filePath)

	var scope []string  // namespaces + classes only
	currentFunc := ""   

	var walk func(n *sitter.Node)
	walkChildren := func(n *sitter.Node) {
		for i := 0; i < int(n.ChildCount()); i++ {
			walk(n.Child(i))
		}
	}

	walk = func(n *sitter.Node) {
		switch n.Type() {

		case "namespace_definition", "class_specifier", "struct_specifier":
			nameNode := n.ChildByFieldName("name")
		
			if nameNode != nil && n.ChildByFieldName("body") != nil {
				name := nameNode.Content(content)
				typ := SymbolClass
				switch n.Type() {
				case "struct_specifier":
					typ = SymbolStruct
				case "namespace_definition":
					typ = SymbolNamespace
				}
				symbols = append(symbols, Symbol{
					Name:       qualify(scope, name),
					Type:       typ,
					SourceFile: sourceFile,
					LineNumber: int(n.StartPoint().Row) + 1,
				})
				scope = append(scope, name)
				walkChildren(n)
				scope = scope[:len(scope)-1]
				return
			}

		case "function_definition":
			if d := n.ChildByFieldName("declarator"); d != nil {
				if name := declaratorName(d, content); name != "" {
					full := qualify(scope, name)
					symbols = append(symbols, Symbol{
						Name:       full,
						Type:       SymbolFunction,
						SourceFile: sourceFile,
						LineNumber: int(n.StartPoint().Row) + 1,
					})
					prev := currentFunc
					currentFunc = full
					walkChildren(n) // body + constructor initializer lists
					currentFunc = prev
					return
				}
			}

		case "call_expression":
			if currentFunc != "" {
				if fn := n.ChildByFieldName("function"); fn != nil {
					relations = append(relations, CallRelation{
						Caller: currentFunc,
						Callee: calleeName(fn, content),
					})
				}
			}
		}
		walkChildren(n) 
	}

	walk(tree.RootNode())
	return symbols, relations, nil
}

func qualify(scope []string, name string) string {
	if len(scope) == 0 {
		return name
	}
	return strings.Join(scope, "::") + "::" + name
}

func declaratorName(n *sitter.Node, src []byte) string {
	for n != nil {
		switch n.Type() {
		case "function_declarator", "pointer_declarator", "reference_declarator",
			"parenthesized_declarator", "array_declarator", "attributed_declarator":
			next := n.ChildByFieldName("declarator")
			if next == nil && n.NamedChildCount() > 0 {
				next = n.NamedChild(0) 
			}
			n = next
		default:
			return n.Content(src) 
		}
	}
	return ""
}

func calleeName(fn *sitter.Node, src []byte) string {
	switch fn.Type() {
	case "field_expression": 
		if f := fn.ChildByFieldName("field"); f != nil {
			return f.Content(src)
		}
	case "template_function": 
		if nm := fn.ChildByFieldName("name"); nm != nil {
			return nm.Content(src)
		}
	}
	return fn.Content(src)
}