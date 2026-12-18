// Package graph monta o grafo de unidades. Ele é sempre derivado, nunca digitado.
package graph

import (
	"cmp"
	"slices"
)

// Tipos de ligação. Só "uses" é dependência e precisa ser acíclica.
const (
	Contains = "contains"
	Member   = "member"
	Uses     = "uses"
)

// Edge é uma ligação entre duas unidades.
type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"`
}

// Graph é o grafo em ordem determinística.
type Graph struct {
	Units []string `json:"units"`
	Edges []Edge   `json:"edges"`
}

// New ordena e remove repetições.
func New(units []string, edges []Edge) Graph {
	u := append([]string{}, units...)
	slices.Sort(u)
	e := append([]Edge{}, edges...)
	slices.SortFunc(e, func(a, b Edge) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To), cmp.Compare(a.Type, b.Type))
	})
	return Graph{Units: slices.Compact(u), Edges: slices.Compact(e)}
}

// Cycles devolve os grupos de nós que se alcançam mutuamente (Tarjan), cada um
// ordenado, e a lista ordenada pelo primeiro elemento.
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
