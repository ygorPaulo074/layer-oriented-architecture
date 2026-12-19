package repo

import (
	"slices"
	"testing"
	"testing/fstest"
)

// The adapter of the blueprint serves every engine without one of its own.
func TestDefaultAdapter(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	const engines = "core/domain/d/node/n/engine/"
	result := Load(fstest.MapFS{
		"blueprint.json":                     file(`{"adapter":["node","build/test.mjs","--flag"]}`),
		"build/test.mjs":                     file(""),
		"core/domain/d/manifest.json":        file(`{"id":"domain.d","kind":"domain"}`),
		"core/domain/d/node/n/manifest.json": file(`{"id":"node.n","kind":"node"}`),
		engines + "a/manifest.json":          file(`{"id":"engine.a","kind":"engine"}`),
		engines + "b/manifest.json":          file(`{"id":"engine.b","kind":"engine","adapter":["own"]}`),
	})
	want := map[string][]string{
		"engine.a": {"node", "../../../../../../../build/test.mjs", "--flag"}, // it runs in the engine folder
		"engine.b": {"own"},
		"node.n":   nil,
	}
	found := 0
	for _, u := range result.Units {
		if expected, listed := want[u.ID]; listed {
			found++
			if !slices.Equal(u.Adapter, expected) {
				t.Errorf("%s: %v, expected %v", u.ID, u.Adapter, expected)
			}
		}
	}
	if found != len(want) {
		t.Errorf("%d units read", found)
	}
}
