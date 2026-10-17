package graph

// HasPathWithoutEdge runs a DFS to check if 'target' is reachable from 'start'

func (g *Graph) HasPathWithoutEdge(start, target, disabledFrom, disabledTo string) bool {

	visited := make(map[string]bool)

	stack := []string{start}

	for len(stack) > 0 {
	
		curr := stack[len(stack)-1]
		stack = stack[:len(stack)-1]


		if curr == target && curr != start {
			return true
		}

		if !visited[curr] {
			visited[curr] = true

		
			for _, neighbor := range g.AdjacencyList[curr] {
			
				if curr == disabledFrom && neighbor == disabledTo {
					continue
				}
				if !visited[neighbor] {
					stack = append(stack, neighbor)
				}
			}
		}
	}

	return false
}

// TransitiveReduction creates a new reduced Graph removing redundant edges.
func (g *Graph) TransitiveReduction() *Graph {
	reducedGraph := NewGraph()

	for u, neighbors := range g.AdjacencyList {
		for _, v := range neighbors {
			// If no alternative path exists, this edge must be added.
			if !g.HasPathWithoutEdge(u, v, u, v) {
				reducedGraph.AddEdge(u, v)
			}
		}
	}

	return reducedGraph
}