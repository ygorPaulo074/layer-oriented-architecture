package graph

import (
	"reflect"
	"testing"
)

func TestCycles(t *testing.T) {
	cases := []struct {
		name string
		in   map[string][]string
		want [][]string
	}{
		{"acíclico", map[string][]string{"a": {"b", "c"}, "b": {"c"}}, nil},
		{"laço próprio", map[string][]string{"a": {"a"}}, [][]string{{"a"}}},
		{"dois ciclos", map[string][]string{"d": {"c"}, "c": {"d"}, "b": {"a"}, "a": {"b", "c"}}, [][]string{{"a", "b"}, {"c", "d"}}},
	}
	for _, c := range cases {
		if got := Cycles(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: obtido %v, esperado %v", c.name, got, c.want)
		}
	}
}

func TestNewIsDeterministic(t *testing.T) {
	got := New([]string{"b", "a"}, []Edge{{"b", "a", Uses}, {"a", "b", Member}, {"a", "b", Member}})
	want := Graph{Units: []string{"a", "b"}, Edges: []Edge{{"a", "b", Member}, {"b", "a", Uses}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("obtido %v, esperado %v", got, want)
	}
}
