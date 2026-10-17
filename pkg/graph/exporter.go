package graph

import (
	"fmt"
	"os"
)

func (g *Graph) ExportToDOT(filename string) error {
	
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	
	defer file.Close()

	file.WriteString("digraph CallGraph {\n")
	file.WriteString("  node [shape=box, fontname=\"Helvetica\", style=filled, fillcolor=\"#f4f4f4\"];\n")

	for u, neighbors := range g.AdjacencyList {
		for _, v := range neighbors {
			line := fmt.Sprintf("  \"%s\" -> \"%s\";\n", u, v)
			file.WriteString(line)
		}
	}

	file.WriteString("}\n")
	return nil
}