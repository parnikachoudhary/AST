package ast

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/cpp"
	"github.com/smacker/go-tree-sitter/golang"
)


func languageFor(path string) *sitter.Language {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		return golang.GetLanguage()
	default:
		return cpp.GetLanguage()
	}
}

func DumpTree(filePath string) (string, error) {
	src, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	parser := sitter.NewParser()
	defer parser.Close()
	parser.SetLanguage(languageFor(filePath))

	tree, err := parser.ParseCtx(context.Background(), nil, src)
	if err != nil {
		return "", err
	}
	defer tree.Close()

	var sb strings.Builder
	var walk func(n *sitter.Node, depth int)
	walk = func(n *sitter.Node, depth int) {
		fmt.Fprintf(&sb, "%s%s", strings.Repeat("  ", depth), n.Type())
		if n.NamedChildCount() == 0 {
			fmt.Fprintf(&sb, "  %q", n.Content(src))
		}
		sb.WriteString("\n")
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i), depth+1)
		}
	}
	walk(tree.RootNode(), 0)
	return sb.String(), nil
}