package graph

import (
	"testing"
)

func buildTestGraph() *Graph {
	g := NewGraph()
	g.AddEdge("main", "Initialize")
	g.AddEdge("main", "processData")
	g.AddEdge("Initialize",  "SetupWorld")
	g.AddEdge("processData", "getBufferSize")
	g.AddEdge("getBufferSize", "calculateHash")
	return g
}

func edgeSet(g *Graph) map[string]bool {
	s := map[string]bool{}
	for from, tos := range g.AdjacencyList {
		for _, to := range tos {
			s[from+"->"+to] = true
		}
	}
	return s
}

func TestExtractSubGraph(t *testing.T) {
	g := buildTestGraph()
	cases := []struct {
		target string
		depth int
		want []string
	}{
		{"main", 0, nil},
		{"main", 1, []string{"main->Initialize", "main->processData"}},
		{"Initialize", 1, []string{"main->Initialize", "Initialize->SetupWorld"}},
		{"Initialize", 2, []string{"main->Initialize", "Initialize->SetupWorld"}},
		{"processData", 1, []string{"main->processData", "processData->getBufferSize"}},
	}

	for _, c := range cases {
		got := edgeSet(g.ExtractSubGraph(c.target, c.depth))
		if len(got) != len(c.want) {
			t.Errorf("%s depth %d: got %v, want %v", c.target, c.depth, got, c.want)
			continue
		}
		for _, w := range c.want {
			if !got[w] {
				t.Errorf("%s depth %d: missing %s (got %v)", c.target, c.depth, w, got)
			}
		}
	}
}