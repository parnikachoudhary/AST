package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestVersionFlag(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "ast-engine.exe")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	const want = "AST Codebase Mapper v0.1.0 (supported: Go, C++)\n"
	for _, arg := range []string{"-version", "--version"} {
		t.Run(arg, func(t *testing.T) {
			output, err := exec.Command(binary, arg).CombinedOutput()
			if err != nil {
				t.Fatalf("%s failed: %v\n%s", arg, err, output)
			}
			if string(output) != want {
				t.Errorf("output = %q, want %q", output, want)
			}
		})
	}
}
