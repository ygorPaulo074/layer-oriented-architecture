// Package catalog faz as checagens algorítmicas do catálogo de eventos (seção 4.2).
package catalog

import "slices"

// Códigos dos achados.
const (
	NoInitial      = "catalog_no_initial"
	PairUndeclared = "catalog_pair_undeclared"
	Unreachable    = "catalog_state_unreachable"
	DeadEnd        = "catalog_dead_end"
)

// Transition é uma transição declarada; só as permitidas mudam de estado.
type Transition struct {
	ID      string `json:"id"`
	From    string `json:"from"`
	Event   string `json:"event"`
	To      string `json:"to"`
	Allowed bool   `json:"allowed"`
}

// Catalog é o catálogo de eventos de uma unidade.
type Catalog struct {
	States      []string     `json:"states"`
	Initial     string       `json:"initial"`
	Final       []string     `json:"final"`
	Events      []string     `json:"events"`
	Transitions []Transition `json:"transitions"`
	Limits      []struct {
		ID    string `json:"id"`
		Input string `json:"input"`
		Error string `json:"error"`
	} `json:"limits"`
}

// Finding é um problema do catálogo; Subject diz o estado ou o par envolvido.
type Finding struct {
	Code    string
	Subject string
}

// Check devolve os achados na ordem de declaração dos estados e eventos.
func Check(c Catalog) []Finding {
	var found []Finding
	if len(c.States) == 0 {
		return nil
	}
	declared := map[[2]string]bool{}
	next := map[string][]string{}
	for _, t := range c.Transitions {
		declared[[2]string{t.From, t.Event}] = true
		if t.Allowed && slices.Contains(c.States, t.To) {
			next[t.From] = append(next[t.From], t.To)
		}
	}
	if c.Initial == "" {
		found = append(found, Finding{Code: NoInitial})
	}
	for _, s := range c.States {
		for _, e := range c.Events {
			if !declared[[2]string{s, e}] {
				found = append(found, Finding{PairUndeclared, s + " × " + e})
			}
		}
	}
	if slices.Contains(c.States, c.Initial) {
		reached := map[string]bool{c.Initial: true}
		for queue := []string{c.Initial}; len(queue) > 0; queue = queue[1:] {
			for _, to := range next[queue[0]] {
				if !reached[to] {
					reached[to] = true
					queue = append(queue, to)
				}
			}
		}
		for _, s := range c.States {
			if !reached[s] {
				found = append(found, Finding{Unreachable, s})
			}
		}
	}
	// Beco sem saída: estado não final sem nenhuma transição permitida.
	if len(c.Events) > 0 {
		for _, s := range c.States {
			if len(next[s]) == 0 && !slices.Contains(c.Final, s) {
				found = append(found, Finding{DeadEnd, s})
			}
		}
	}
	return found
}
