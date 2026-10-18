package graph

import (
	"fmt"
	"os"
	"sort"
)

func (g *Graph) ExportToDOT(filename string, info map[string]NodeInfo) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintln(file, "digraph CallGraph {")
	fmt.Fprintln(file, `  node [shape=box, fontname="Helvetica", style=filled, fillcolor="#f4f4f4"];`)

	names := g.sortedNodes()
	for _, n := range names {
		label := n
		if ni, ok := info[n]; ok {
			label = fmt.Sprintf("%s\\n%s:%d", n, ni.File, ni.Line)
		}
		fmt.Fprintf(file, "  \"%s\" [label=\"%s\"];\n", n, label)
	}

	for _, u := range names {
		nb := append([]string(nil), g.AdjacencyList[u]...)
		sort.Strings(nb)
		for _, v := range nb {
			fmt.Fprintf(file, "  \"%s\" -> \"%s\";\n", u, v)
		}
	}

	fmt.Fprintln(file, "}")
	return nil
}