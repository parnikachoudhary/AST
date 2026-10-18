package graph

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type NodeInfo struct {
	File string
	Line int
}

type NodeJSON struct {
	ID   string `json:"id"`
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
}

type GraphJSON struct {
	Nodes []NodeJSON `json:"nodes"` 
	Edges []Edge     `json:"edges"`
}

type Graph struct {
	AdjacencyList map[string][]string
}

func NewGraph() *Graph {
	return &Graph{
		AdjacencyList: make(map[string][]string),
	}
}

func (g *Graph) AddEdge(from, to string) {
	if g.AdjacencyList[from] == nil {
		g.AdjacencyList[from] = []string{}
	}

	for _, neighbor := range g.AdjacencyList[from] {
		if neighbor == to {
			return
		}
	}
	g.AdjacencyList[from] = append(g.AdjacencyList[from], to)
}

func (g *Graph) sortedNodes() []string {
	seen := map[string]bool{}
	var names []string
	add := func(n string) {
		if !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	for from, neighbors := range g.AdjacencyList {
		add(from)
		for _, to := range neighbors {
			add(to)
		}
	}
	sort.Strings(names)
	return names
}

func (g *Graph) ExportToJSON(outputPath string, info map[string]NodeInfo) error {
	names := g.sortedNodes()

	nodes := make([]NodeJSON, 0, len(names))
	var edges []Edge

	for _, n := range names {
		ni := info[n]
		nodes = append(nodes, NodeJSON{ID: n, File: ni.File, Line: ni.Line})

		nb := append([]string(nil), g.AdjacencyList[n]...)
		sort.Strings(nb)
		for _, to := range nb {
			edges = append(edges, Edge{From: n, To: to})
		}
	}

	graphData := GraphJSON{
		Nodes: nodes,
		Edges: edges,
	}

	jsonData, err := json.MarshalIndent(graphData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize graph to JSON: %w", err)
	}

	return os.WriteFile(outputPath, jsonData, 0644)
}

func (g *Graph) ExtractSubGraph(targetNode string, depth int) *Graph {
	subG := NewGraph()

	visited := make(map[string]bool)
	var bfs func(curr string, currDepth int)

	bfs = func(curr string, currDepth int) {
		if currDepth > depth || visited[curr] {
			return
		}
		visited[curr] = true

		// FORWARD EDGES (DOWNSTREAM CALLS)
		if neighbors, exists := g.AdjacencyList[curr]; exists {
			for _, neighbor := range neighbors {
				subG.AddEdge(curr, neighbor)
				if currDepth < depth {
					bfs(neighbor, currDepth+1)
				}
			}
		}

		// BACKWARD SEARCH FOR CALLERS (UPSTREAM CALLS)
		for parent, neighbors := range g.AdjacencyList {
			for _, child := range neighbors {
				if child == curr {
					subG.AddEdge(parent, curr)
					if currDepth < depth {
						bfs(parent, currDepth+1)
					}
				}
			}
		}
	}

	bfs(targetNode, 0)
	return subG
}