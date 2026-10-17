package parser

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"ast-engine/pkg/graph"
)

var includeRegex = regexp.MustCompile(`^\s*#include\s*["<]([^">]+)[">]`)


type SafeGraph struct {
	Graph *graph.Graph
	mu    sync.Mutex
}

func NewSafeGraph() *SafeGraph {
	return &SafeGraph{
		Graph: graph.NewGraph(),
	}
}

func (sg *SafeGraph) AddEdgeSafe(from, to string) {
	sg.mu.Lock()
	defer sg.mu.Unlock()
	sg.Graph.AddEdge(from, to)
}


func ScanDirectoryConcurrent(rootDir string) (*graph.Graph, error) {
	safeG := NewSafeGraph()
	fileChan := make(chan string, 100)
	var wg sync.WaitGroup


	numWorkers := 4
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for filePath := range fileChan {
				parseFileIncludesConcurrent(filePath, safeG)
			}
		}()
	}


	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".cpp" || ext == ".c" || ext == ".h" || ext == ".hpp" {
			fileChan <- path
		}
		return nil
	})

	close(fileChan)
	wg.Wait()

	return safeG.Graph, err
}

func parseFileIncludesConcurrent(filePath string, safeG *SafeGraph) {
	f, err := os.Open(filePath)
	if err != nil {
		return
	}
	defer f.Close()

	sourceFile := filepath.Base(filePath)
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()
		matches := includeRegex.FindStringSubmatch(line)

		if len(matches) > 1 {
			targetFile := matches[1]
			if !strings.HasPrefix(line, "#include <") {
				safeG.AddEdgeSafe(sourceFile, filepath.Base(targetFile))
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return
	}
}