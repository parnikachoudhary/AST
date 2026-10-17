package ast_test

import (
	"os"
	"path/filepath"
	"testing"

	"ast-engine/pkg/ast"
)

func TestTreeSitterParser_ScopeAndCalls(t *testing.T) {
	
	testCode := `
namespace Engine {
    class Physics {
    public:
        void Initialize() {
            SetupWorld();
        }
        void SetupWorld() {}
    };
}

int main() {
    Engine::Physics p;
    p.Initialize();
    return 0;
}
`
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "sample.cpp")
	if err := os.WriteFile(tmpFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}


	parser := ast.NewTreeSitterParser()
	symbols, relations, err := parser.ParseFile(tmpFile)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	
	t.Logf("=== EXTRACTED SYMBOLS (%d) ===", len(symbols))
	for _, s := range symbols {
		t.Logf("  Symbol: %-30s | Line: %d", s.Name, s.LineNumber)
	}

	t.Logf("=== EXTRACTED CALL RELATIONS (%d) ===", len(relations))
	for _, r := range relations {
		t.Logf("  Caller: %-30s -> Callee: %s", r.Caller, r.Callee)
	}

	
	if len(symbols) == 0 {
		t.Errorf("Expected symbols to be extracted, got 0")
	}
}