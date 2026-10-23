package ast

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
)

// Go builtin functions and type conversions:
var goBuiltins = map[string]bool{
	"append": true, "cap": true, "clear": true, "close": true, "copy": true,
	"delete": true, "len": true, "make": true, "max": true, "min": true,
	"new": true, "panic": true, "print": true, "println": true, "recover": true,
	"string": true, "int": true, "int32": true, "int64": true, "uint": true,
	"uint32": true, "uint64": true, "float32": true, "float64": true,
	"bool": true, "byte": true, "rune": true, "error": true, "any": true,
}

type GoParser struct{}

func NewGoParser() *GoParser { return &GoParser{} }

func (p *GoParser) ParseFile(filePath string) ([]Symbol, []CallRelation, error) {
	src, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("go parser failed to read file: %w", err)
	}

	parser := sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(golang.GetLanguage())

	tree, err := parser.ParseCtx(context.Background(), nil, src)
	if err != nil {
		return nil, nil, fmt.Errorf("go parse error: %w", err)
	}
	defer tree.Close()

	var symbols []Symbol
	var relations []CallRelation
	sourceFile := filepath.Base(filePath)

	pkg := ""         
	currentFunc := "" 

	var walk func(n *sitter.Node)
	walkChildren := func(n *sitter.Node) {
		for i := 0; i < int(n.ChildCount()); i++ {
			walk(n.Child(i))
		}
	}

	walk = func(n *sitter.Node) {
		switch n.Type() {

		case "package_clause":
			if c := n.NamedChild(0); c != nil {
				pkg = c.Content(src)
			}

		case "function_declaration": 
			if nameNode := n.ChildByFieldName("name"); nameNode != nil {
				full := pkg + "::" + nameNode.Content(src)
				symbols = append(symbols, Symbol{
					Name:       full,
					Type:       SymbolFunction,
					SourceFile: sourceFile,
					LineNumber: int(n.StartPoint().Row) + 1,
				})
				prev := currentFunc
				currentFunc = full

				walkChildren(n)
				currentFunc = prev
				return
			}

		case "method_declaration":
			nameNode := n.ChildByFieldName("name")
			recvNode := n.ChildByFieldName("receiver")

			if nameNode != nil {
				recvType := "Unknown"
				if recvNode != nil {
	
					for i := 0; i < int(recvNode.NamedChildCount()); i++ {
						child := recvNode.NamedChild(i)
						
						if child.Type() == "parameter_declaration" {
							if typeNode := child.ChildByFieldName("type"); typeNode != nil {
								
								if typeNode.Type() == "pointer_type" {
									if coreType := typeNode.NamedChild(0); coreType != nil {
										recvType = coreType.Content(src)
									}
								} else {
									recvType = typeNode.Content(src)
								}
							}
						}
					}
				}

				full := pkg + "::" + recvType + "::" + nameNode.Content(src)

				symbols = append(symbols, Symbol{
					Name:       full,
					Type:       SymbolFunction,
					SourceFile: sourceFile,
					LineNumber: int(n.StartPoint().Row) + 1,
				})
				prev := currentFunc
				currentFunc = full
				walkChildren(n)
				currentFunc = prev
				return
			}

		case "type_spec":
			nameNode := n.ChildByFieldName("name")
			typeNode := n.ChildByFieldName("type")
			if nameNode != nil && typeNode != nil {
				var kind SymbolType
				switch typeNode.Type() {
				case "struct_type":
					kind = SymbolStruct
				case "interface_type":
					kind = SymbolInterface
				}
				if kind != "" {
					symbols = append(symbols, Symbol{
						Name:       pkg + "::" + nameNode.Content(src),
						Type:       kind,
						SourceFile: sourceFile,
						LineNumber: int(n.StartPoint().Row) + 1,
					})
				}
			}
		case "call_expression":
			if currentFunc != "" {
				if fn := n.ChildByFieldName("function"); fn != nil {
					callee := fn.Content(src)
					isBuiltin := fn.Type() == "identifier" && goBuiltins[callee]
					if fn.Type() == "selector_expression" {
						if f := fn.ChildByFieldName("field"); f != nil {
							callee = f.Content(src)
						}
					}
					if !isBuiltin {
						relations = append(relations, CallRelation{Caller: currentFunc, Callee: callee})
					}
				}
			}
		}

		walkChildren(n)
	}

	walk(tree.RootNode())
	return symbols, relations, nil
}