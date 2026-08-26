package sensor

import (
	"fmt"
	"sort"
)

type ProvenanceNode struct {
	ID       string
	Physical bool
	Parents  []string
}

type ProvenanceGraph struct {
	nodes map[string]ProvenanceNode
}

type SourceSet struct {
	Physical []string
	Derived  []string
	Missing  []string
	Cycles   []string
}

func NewProvenanceGraph() *ProvenanceGraph {
	return &ProvenanceGraph{nodes: make(map[string]ProvenanceNode)}
}

func (g *ProvenanceGraph) Add(node ProvenanceNode) error {
	if node.ID == "" {
		return fmt.Errorf("provenance node identity is required")
	}
	if node.Physical && len(node.Parents) > 0 {
		return fmt.Errorf("physical provenance node cannot have parents")
	}
	if _, found := g.nodes[node.ID]; found {
		return fmt.Errorf("provenance node is duplicated")
	}
	node.Parents = append([]string(nil), node.Parents...)
	g.nodes[node.ID] = node
	return nil
}

func (g ProvenanceGraph) Resolve(ids []string) SourceSet {
	result := SourceSet{}
	physical := make(map[string]struct{})
	derived := make(map[string]struct{})
	missing := make(map[string]struct{})
	cycles := make(map[string]struct{})
	for _, id := range ids {
		g.walk(id, nil, physical, derived, missing, cycles)
	}
	for id := range physical {
		result.Physical = append(result.Physical, id)
	}
	for id := range derived {
		result.Derived = append(result.Derived, id)
	}
	for id := range missing {
		result.Missing = append(result.Missing, id)
	}
	for id := range cycles {
		result.Cycles = append(result.Cycles, id)
	}
	sort.Strings(result.Physical)
	sort.Strings(result.Derived)
	sort.Strings(result.Missing)
	sort.Strings(result.Cycles)
	return result
}

func (g ProvenanceGraph) walk(id string, path map[string]struct{}, physical, derived, missing, cycles map[string]struct{}) {
	if path == nil {
		path = make(map[string]struct{})
	}
	if _, found := path[id]; found {
		cycles[id] = struct{}{}
		return
	}
	node, found := g.nodes[id]
	if !found {
		missing[id] = struct{}{}
		return
	}
	if node.Physical {
		physical[id] = struct{}{}
		return
	}
	derived[id] = struct{}{}
	nextPath := make(map[string]struct{}, len(path)+1)
	for key := range path {
		nextPath[key] = struct{}{}
	}
	nextPath[id] = struct{}{}
	for _, parent := range node.Parents {
		g.walk(parent, nextPath, physical, derived, missing, cycles)
	}
}

func (s SourceSet) IndependentCount() int {
	return len(s.Physical)
}

func (s SourceSet) Valid() bool {
	return len(s.Missing) == 0 && len(s.Cycles) == 0 && len(s.Physical) > 0
}

func (s SourceSet) Summary() map[string]any {
	return map[string]any{"physical": append([]string(nil), s.Physical...), "derived": append([]string(nil), s.Derived...), "missing": append([]string(nil), s.Missing...), "cycles": append([]string(nil), s.Cycles...), "independent_count": s.IndependentCount(), "valid": s.Valid()}
}
