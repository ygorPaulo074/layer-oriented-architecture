package dist

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Upgrading past 0.1.0 turns the default areas into types (section 11.2).
func TestUpgradeConvertsAreas(t *testing.T) {
	const agents = `{"tool_version": "0.1.0", "agents": [
  {"id": "a", "areas": ["core/**/engine/**", "core/**/tests/manual/**"]},
  {"id": "b", "areas": ["core/**/engine/**", "docs/**"]},
  {"id": "c", "areas": ["core/**/engine/**"], "propose_only": ["core/**/manifest.json"]},
  {"id": "d", "types": ["node"]}
], "name": "x"}`
	dir := t.TempDir()
	file := filepath.Join(dir, "blueprint.json")
	upgrade := func(to string) (Change, string) {
		if err := os.WriteFile(file, []byte(agents), 0o644); err != nil {
			t.Fatal(err)
		}
		r, err := Upgrade(dir, to)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(file)
		return r, string(got)
	}
	r, got := upgrade("0.2.0")
	want := strings.Replace(agents, `"areas": ["core/**/engine/**", "core/**/tests/manual/**"]`, `"types": ["engine", "test"]`, 1)
	if want = strings.Replace(want, "0.1.0", "0.2.0", 1); got != want {
		t.Errorf("%s", got)
	}
	if !slices.Equal(r.Converted, []string{"a"}) || !slices.Equal(r.Unconverted, []string{"b", "c"}) {
		t.Errorf("%+v", r)
	}
	// 0.1.0 does not know types.
	if r, got := upgrade("0.1.0"); got != agents || len(r.Converted)+len(r.Unconverted) != 0 {
		t.Errorf("%+v %s", r, got)
	}
}
