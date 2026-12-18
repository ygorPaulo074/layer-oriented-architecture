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
		{"complete", Catalog{States: []string{"a"}, Initial: "a", Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "a", true)}}, nil},
		{"empty", Catalog{}, nil},
		{"undeclared pair", Catalog{States: []string{"a"}, Initial: "a", Events: []string{"x", "y"},
			Transitions: []Transition{tr("a", "x", "a", true)}}, []Finding{{PairUndeclared, "a × y"}}},
		{"unreachable: a forbidden transition leads nowhere", Catalog{States: []string{"a", "b"}, Initial: "a", Final: []string{"b"}, Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "a", true), tr("b", "x", "b", false)}}, []Finding{{Unreachable, "b"}}},
		{"dead end", Catalog{States: []string{"a", "b"}, Initial: "a", Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "b", true), tr("b", "x", "", false)}}, []Finding{{DeadEnd, "b"}}},
		{"a final state may have no exit", Catalog{States: []string{"a", "b"}, Initial: "a", Final: []string{"b"}, Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "b", true), tr("b", "x", "", false)}}, nil},
		{"no initial state", Catalog{States: []string{"a"}, Events: []string{"x"},
			Transitions: []Transition{tr("a", "x", "a", true)}}, []Finding{{NoInitial, ""}}},
	}
	for _, c := range cases {
		if got := Check(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
