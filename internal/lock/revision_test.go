package lock

import (
	"strings"
	"testing"
)

// A unit revision is a number that rises when its contract changes.
func TestUnitRevisionIsANumber(t *testing.T) {
	dir := project(t)
	want := func(revision string) {
		t.Helper()
		if _, err := Generate(dir); err != nil {
			t.Fatal(err)
		}
		if text := read(t, dir, "lock.json"); !strings.Contains(text, `"revision": `+revision+",") {
			t.Error(revision, text)
		}
	}
	want("1")
	want("1")
	change(t, dir, "Public text.", "Another text.")
	if got, err := Revision(dir, "node.n"); err != nil || got != 2 {
		t.Error(got, err)
	}
	want("2")
}
