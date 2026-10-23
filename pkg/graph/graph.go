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


func (g *Graph) SortedEdges() []Edge {
	var edges []Edge
	for _, n := range g.sortedNodes() {
		nb := append([]string(nil), g.AdjacencyList[n]...)
		sort.Strings(nb)
		for _, to := range nb {
			edges = append(edges, Edge{From: n, To: to})
		}
	}
	return edges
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

func (g *Graph) ExtractSubGraph(target string, depth int) *Graph {
	sub := NewGraph()
	sub.AdjacencyList[target] = []string{} 

	rev := make(map[string][]string)
	for from, tos := range g.AdjacencyList {
		for _, to := range tos {
			rev[to] = append(rev[to], from)
		}
	}

	type item struct {
		name string
		dist int
	}

	visited := map[string]bool{target: true}
	queue := []item{{target, 0}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.dist == depth {
			continue
		}
		for _, next := range g.AdjacencyList[cur.name] {
			sub.AddEdge(cur.name, next)
			if !visited[next] {
				visited[next] = true
				queue = append(queue, item{next, cur.dist + 1})
			}
		}
	}
	visitedUp := map[string]bool{target: true}
	queueUp := []item{{target, 0}}

	for len(queueUp) > 0 {
		cur := queueUp[0]
		queueUp = queueUp[1:]

		if cur.dist == depth {
			continue
		}
		for _, next := range rev[cur.name] {
			sub.AddEdge(next, cur.name)
			if !visitedUp[next] {
				visitedUp[next] = true
				queueUp = append(queueUp, item{next, cur.dist + 1})
			}
		}
	}
	return sub
}