// Package graph builds the unit graph. It is always derived, never typed.
package graph

import (
	"cmp"
	"slices"
)

// Edge types. Only "uses" is a dependency and must be acyclic.
const (
	Contains = "contains"
	Member   = "member"
	Uses     = "uses"
)

// Edge is a link between two units.
type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"`
}

// Graph is the graph in deterministic order.
type Graph struct {
	Units []string `json:"units"`
	Edges []Edge   `json:"edges"`
}

// New sorts and removes repetitions.
func New(units []string, edges []Edge) Graph {
	u := append([]string{}, units...)
	slices.Sort(u)
	e := append([]Edge{}, edges...)
	slices.SortFunc(e, func(a, b Edge) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To), cmp.Compare(a.Type, b.Type))
	})
	return Graph{Units: slices.Compact(u), Edges: slices.Compact(e)}
}

// Cycles returns the groups of nodes that reach each other (Tarjan), each one
// sorted, and the list sorted by the first element.
func Cycles(adjacent map[string][]string) [][]string {
	var (
		index   = map[string]int{}
		low     = map[string]int{}
		onStack = map[string]bool{}
		stack   []string
		found   [][]string
		visit   func(string)
	)
	visit = func(v string) {
		index[v] = len(index) + 1
		low[v] = index[v]
		stack = append(stack, v)
		onStack[v] = true
		self := false
		for _, w := range adjacent[v] {
			self = self || w == v
			if index[w] == 0 {
				visit(w)
				low[v] = min(low[v], low[w])
			} else if onStack[w] {
				low[v] = min(low[v], index[w])
			}
		}
		if low[v] != index[v] {
			return
		}
		at := slices.Index(stack, v)
		group := slices.Clone(stack[at:])
		stack = stack[:at]
		for _, w := range group {
			onStack[w] = false
		}
		if len(group) > 1 || self {
			slices.Sort(group)
			found = append(found, group)
		}
	}
	keys := make([]string, 0, len(adjacent))
	for k := range adjacent {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if index[k] == 0 {
			visit(k)
		}
	}
	slices.SortFunc(found, func(a, b []string) int { return cmp.Compare(a[0], b[0]) })
	return found
}
