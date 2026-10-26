package ast

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
)

type GoParser struct{}

func NewGoParser() *GoParser { return &GoParser{} }

// builtin functions of Go and type conversions: 
var goBuiltins = map[string]bool{
	"append": true, "cap": true, "clear": true, "close": true, "copy": true,
	"delete": true, "len": true, "make": true, "max": true, "min": true,
	"new": true, "panic": true, "print": true, "println": true, "recover": true,
	"string": true, "int": true, "int32": true, "int64": true, "uint": true,
	"uint32": true, "uint64": true, "float32": true, "float64": true,
	"bool": true, "byte": true, "rune": true, "error": true, "any": true,
}


func importName(path string) string {
	parts := strings.Split(path, "/")
	last := parts[len(parts)-1]
	if len(parts) > 1 && len(last) >= 2 && last[0] == 'v' {
		if _, err := strconv.Atoi(last[1:]); err == nil {
			last = parts[len(parts)-2]
		}
	}
	return last
}

// baseTypeName: 
func baseTypeName(t *sitter.Node, src []byte) string {
	if t == nil {
		return ""
	}
	switch t.Type() {
	case "pointer_type":
		return baseTypeName(t.NamedChild(0), src)
	case "type_identifier":
		return t.Content(src)
	}
	return ""
}

// typeOfExpr: 
func typeOfExpr(e *sitter.Node, src []byte) string {
	if e == nil {
		return ""
	}
	switch e.Type() {
	case "unary_expression": // &Server{...}
		return typeOfExpr(e.ChildByFieldName("operand"), src)
	case "composite_literal": // Server{...}
		return baseTypeName(e.ChildByFieldName("type"), src)
	case "type_assertion_expression": // x.(*Server)
		return baseTypeName(e.ChildByFieldName("type"), src)
	}
	return ""
}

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
	vars := map[string]string{} 
	imports := map[string]bool{} 

	
	addParams := func(list *sitter.Node) {
		if list == nil {
			return
		}
		for i := 0; i < int(list.NamedChildCount()); i++ {
			pd := list.NamedChild(i)
			if pd.Type() != "parameter_declaration" {
				continue
			}
			tn := baseTypeName(pd.ChildByFieldName("type"), src)
			if tn == "" {
				continue
			}
			for j := 0; j < int(pd.NamedChildCount()); j++ { 
				if c := pd.NamedChild(j); c.Type() == "identifier" {
					vars[c.Content(src)] = pkg + "::" + tn
				}
			}
		}
	}

	var walk func(n *sitter.Node)
	walkChildren := func(n *sitter.Node) {
		for i := 0; i < int(n.ChildCount()); i++ {
			walk(n.Child(i))
		}
	}



	enterFunc := func(n *sitter.Node, full string) {
		prevFunc, prevVars := currentFunc, vars
		currentFunc = full
		vars = map[string]string{}
		addParams(n.ChildByFieldName("receiver")) 
		addParams(n.ChildByFieldName("parameters"))
		walkChildren(n)
		currentFunc, vars = prevFunc, prevVars
	}

	walk = func(n *sitter.Node) {
		switch n.Type() {

		case "package_clause":
			if c := n.NamedChild(0); c != nil {
				pkg = c.Content(src)
			}

		case "import_spec":
			path, alias := "", ""
			for i := 0; i < int(n.NamedChildCount()); i++ {
				c := n.NamedChild(i)
				switch c.Type() {
				case "interpreted_string_literal", "raw_string_literal":
					path = strings.Trim(c.Content(src), "\"`")
				case "package_identifier":
					alias = c.Content(src)
				case "dot", "blank_identifier":
					alias = "_" 
				}
			}
			if path != "" {
				name := alias
				if name == "" {
					name = importName(path)
				}
				if name != "_" {
					imports[name] = true
				}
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
				enterFunc(n, full)
				return
			}

		case "method_declaration":
			if nameNode := n.ChildByFieldName("name"); nameNode != nil {
				recvType := "Unknown"
				if recv := n.ChildByFieldName("receiver"); recv != nil {
					for i := 0; i < int(recv.NamedChildCount()); i++ {
						child := recv.NamedChild(i)
						if child.Type() == "parameter_declaration" {
							if tn := baseTypeName(child.ChildByFieldName("type"), src); tn != "" {
								recvType = tn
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
				enterFunc(n, full)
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

		case "short_var_declaration": // s := &Server{}   OR   rctx, _ := x.(*Context)
			left := n.ChildByFieldName("left")
			right := n.ChildByFieldName("right")
			if left != nil && right != nil && left.NamedChildCount() >= 1 && right.NamedChildCount() == 1 {
				if name := left.NamedChild(0); name.Type() == "identifier" {
					if tn := typeOfExpr(right.NamedChild(0), src); tn != "" {
						vars[name.Content(src)] = pkg + "::" + tn
					}
				}
			}

		case "var_spec": // var s Server
			nameNode := n.ChildByFieldName("name")
			typeNode := n.ChildByFieldName("type")
			if nameNode != nil && typeNode != nil {
				if tn := baseTypeName(typeNode, src); tn != "" {
					vars[nameNode.Content(src)] = pkg + "::" + tn
				}
			}

		case "call_expression":
			if currentFunc != "" {
				if fn := n.ChildByFieldName("function"); fn != nil {
					switch fn.Type() {

					case "identifier": // foo()
						name := fn.Content(src)
						if !goBuiltins[name] {
							relations = append(relations, CallRelation{
								Caller: currentFunc, Callee: name, Kind: CallPlain,
							})
						}

					case "selector_expression": // x.Foo()
						field := fn.ChildByFieldName("field")
						operand := fn.ChildByFieldName("operand")
						if field != nil && operand != nil {
							rel := CallRelation{Caller: currentFunc, Callee: field.Content(src)}
							if operand.Type() == "identifier" {
								name := operand.Content(src)
								if q, ok := vars[name]; ok {
									rel.Kind, rel.Recv = CallOnType, q
								} else if imports[name] {
									rel.Kind, rel.Recv = CallPkg, name
								} else {
									rel.Kind, rel.Recv = CallSel, name
								}
							} else {
								rel.Kind = CallOther
							}
							relations = append(relations, rel)
						}
					}
				}
			}
		}

		walkChildren(n)
	}

	walk(tree.RootNode())
	return symbols, relations, nil
}