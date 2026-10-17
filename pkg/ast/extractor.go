package ast

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"fmt"
)

type RegexParser struct {}

func NewRegexParser() *RegexParser {
	return &RegexParser{}
}



var (
	
	classDeclRegex = regexp.MustCompile(`\bclass\s+([a-zA-Z_][a-zA-Z0-9_]*)\s*([:\{]|$)`)
	
	structDeclRegex = regexp.MustCompile(`\bstruct\s+([a-zA-Z_][a-zA-Z0-9_]*)\s*([:\{]|$)`)
	
	funcDeclRegex = regexp.MustCompile(`\b(?:[a-zA-Z_][a-zA-Z0-9_]*::)?([a-zA-Z_][a-zA-Z0-9_]*)\s*\([^;]*\)\s*(?:const\s*)?\{`)

	funcCallRegex   = regexp.MustCompile(`([a-zA-Z_]\w*)\s*\(`)
)

		func ResolveScopedName(scope string, symbolName string) string {
			if scope != "" {
				return fmt.Sprintf("%s::%s", scope, symbolName)
			}
			return symbolName
		}

func (p *RegexParser) ParseFile(filePath string) ([]Symbol, []CallRelation ,error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()


	var symbols []Symbol
	var relations []CallRelation

	sourceFile := filepath.Base(filePath)
	scanner := bufio.NewScanner(f)
	lineNum := 0
	var currentScope string

	ignored := map[string]bool{
				"if": true, "for": true, "while": true, "switch": true,
				"catch": true, "erase": true, "find_if": true, "base": true,
				"length": true, "isspace": true, "explicit": true,
			}

	

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "/*") || strings.HasPrefix(line, "*") {
			continue
		}

		

		// 1. Detect Class Declarations
		if matches := classDeclRegex.FindStringSubmatch(line); len(matches) > 1 {
			className := matches[1]

			if className != "explicit" && className != "public" && className != "private" {
				
				symbols = append(symbols, Symbol{
					Name:       className,
					Type:       SymbolClass,
					SourceFile: sourceFile,
					LineNumber: lineNum,
				})
				continue
			}
		}

		// 2. Detect Struct Declarations
		if matches := structDeclRegex.FindStringSubmatch(line); len(matches) > 1 {
			symbols = append(symbols, Symbol{
				Name:       matches[1],
				Type:       SymbolStruct,
				SourceFile: sourceFile,
				LineNumber: lineNum,
			})
			continue
		}

		// 3. Detect Real Function Definitions (Ending with '{')
		if matches := funcDeclRegex.FindStringSubmatch(line); len(matches) > 1 {
			funcName := matches[1]
			
	
			

			if !ignored[funcName] {
			
				scopedName := ResolveScopedName(currentScope, funcName)
				currentScope = funcName
				symbols = append(symbols, Symbol{
					
					Name:       scopedName,
					Type:       SymbolFunction,
					SourceFile: sourceFile,
					LineNumber: lineNum,
				})
			}
		}

		if currentScope != "" {
			if matches := funcCallRegex.FindAllStringSubmatch(line, -1); matches != nil {
				for _, match := range matches {
					callee := match[1]
					if callee != currentScope && !ignored[callee] {
						relations = append(relations, CallRelation{
							Caller: currentScope,
							Callee: callee,
						})
					}
				}
			}
		}

		if strings.Contains(line, "}") {
			currentScope = ""
		}
	}
	return symbols, relations, scanner.Err()
}

func ExtractSymbols(filePath string, table *SymbolTable) error {
	parser := NewRegexParser()
	symbols, _, err := parser.ParseFile(filePath)

	if err != nil {
		return err
	}

	for _, sym := range symbols {
		table.AddSymbol(sym)
	}
	return nil

}

