package graph

import (
	"encoding/json"
	"fmt"
	"os"
)

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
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

	for _, neighbor := range g.AdjacencyList[from]{
		if neighbor == to {
			return
		}
	}
	g.AdjacencyList[from] = append(g.AdjacencyList[from], to)
}


type GraphJSON struct {
	Nodes []string `json:"nodes"`
	Edges []Edge   `json:"edges"`
}


func (g *Graph) ExportToJSON(outputPath string) error {
	var nodes []string
	var edges []Edge

	nodeMap := make(map[string]bool)

	for from, neighbors := range g.AdjacencyList {
		if !nodeMap[from] {
			nodeMap[from] = true
			nodes = append(nodes, from)
		}
		for _, to := range neighbors {
			if !nodeMap[to] {
				nodeMap[to] = true
				nodes = append(nodes, to)
			}
			edges = append(edges, Edge{From: from, To: to})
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
			
			//FORWARD EDGES (DOWNSTREAM CALLS)
			if neighbors, exists := g.AdjacencyList[curr]; exists {
				for _, neighbor := range neighbors {
					subG.AddEdge(curr, neighbor)
					bfs(neighbor, currDepth+1)
				}
			}

			//BACKWARD SEARCH FOR CALLERS (UPSTREAM CALLS)
			for parent, neighbors := range g.AdjacencyList {
				for _, child := range neighbors {
					if child == curr {
						subG.AddEdge(parent, curr)
						bfs(parent, currDepth+1)
					}
				}
			}
		}
		bfs(targetNode, 0)
		return subG
	}

