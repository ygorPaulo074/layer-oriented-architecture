package catalog

import (
	"reflect"
	"testing"
)

func tr(from, event, to string, allowed bool) Transition {
	return Transition{From: from, Event: event, To: to, Allowed: allowed}
}

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		in   Catalog
		want []Finding
	}{
		{"completo", Catalog{States: []string{"a"}, Initial: "a", Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "a", true)}}, nil},
		{"vazio", Catalog{}, nil},
		{"par não declarado", Catalog{States: []string{"a"}, Initial: "a", Events: []string{"x", "y"},
			Transitions: []Transition{tr("a", "x", "a", true)}}, []Finding{{PairUndeclared, "a × y"}}},
		{"inalcançável: transição proibida não leva a lugar nenhum", Catalog{States: []string{"a", "b"}, Initial: "a", Final: []string{"b"}, Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "a", true), tr("b", "x", "b", false)}}, []Finding{{Unreachable, "b"}}},
		{"beco sem saída", Catalog{States: []string{"a", "b"}, Initial: "a", Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "b", true), tr("b", "x", "", false)}}, []Finding{{DeadEnd, "b"}}},
		{"estado final pode não ter saída", Catalog{States: []string{"a", "b"}, Initial: "a", Final: []string{"b"}, Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "b", true), tr("b", "x", "", false)}}, nil},
		{"sem estado inicial", Catalog{States: []string{"a"}, Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "a", true)}}, []Finding{{NoInitial, ""}}},
	}
	for _, c := range cases {
		if got := Check(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: obtido %v, esperado %v", c.name, got, c.want)
		}
	}
}
