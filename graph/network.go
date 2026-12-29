// Package graph lays out small directed networks as native buttons over
// an immutable canvas scene. All inputs remain owned by the caller.
package graph

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxNodes = 24
	MaxEdges = 64
)

// Node IDs are unique across the network. Labels can repeat.
type Node struct{ ID, Label string }
type Edge struct{ From, To string }
type Network struct {
	Nodes []Node
	Edges []Edge
}

// PlacedNode combines a logical rectangle with selection and degree data.
type PlacedNode struct {
	Node
	Caption            string
	X, Y, W, H         int
	In, Out            int
	Selected, Adjacent bool
}

// View is a self-contained snapshot for ui-graph or ui-diagram.
type View struct {
	Width, Height int
	Scene         string
	Nodes         []PlacedNode
}

func validText(s string, limit int, id bool) bool {
	if len(s) > limit || strings.TrimSpace(s) == "" || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || id && unicode.IsSpace(r) || r == 0xfffe || r == 0xffff {
			return false
		}
	}
	return true
}

// Validate rejects malformed endpoints, duplicate directed edges and self
// edges. Cycles through two or more nodes are valid in a general graph.
func (n Network) Validate() error {
	if len(n.Nodes) > MaxNodes || len(n.Edges) > MaxEdges {
		return errors.New("graph: network exceeds 24 nodes or 64 edges")
	}
	ids := make(map[string]bool, len(n.Nodes))
	for i, v := range n.Nodes {
		if !validText(v.ID, 64, true) || !validText(v.Label, 128, false) || ids[v.ID] {
			return fmt.Errorf("graph: invalid or duplicate node at %d", i)
		}
		ids[v.ID] = true
	}
	seen := make(map[Edge]bool, len(n.Edges))
	for i, e := range n.Edges {
		if e.From == e.To || !ids[e.From] || !ids[e.To] || seen[e] {
			return fmt.Errorf("graph: invalid or duplicate edge at %d", i)
		}
		seen[e] = true
	}
	return nil
}

// Path returns a shortest directed path including both endpoints. Edge
// order breaks ties. Invalid networks or unreachable pairs return nil.
func (n Network) Path(from, to string) []string {
	if n.Validate() != nil {
		return nil
	}
	found := false
	for _, v := range n.Nodes {
		if v.ID == from {
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	parent := map[string]string{from: ""}
	queue := []string{from}
	for i := 0; i < len(queue); i++ {
		if queue[i] == to {
			var path []string
			for id := to; id != ""; id = parent[id] {
				path = append(path, id)
			}
			for a, b := 0, len(path)-1; a < b; a, b = a+1, b-1 {
				path[a], path[b] = path[b], path[a]
			}
			return path
		}
		for _, e := range n.Edges {
			if _, ok := parent[e.To]; !ok && e.From == queue[i] {
				parent[e.To] = e.From
				queue = append(queue, e.To)
			}
		}
	}
	return nil
}
