package initw

import (
	"os"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

func TestVersionIsChosenFromThePublishedList(t *testing.T) {
	a := Defaults("x")
	a.Versions = []string{"0.3.0", "0.2.0"}
	// Eight questions, "no" to AI and the repository model (defaults), then the version.
	for input, want := range map[string]string{"": "0.3.0", "2\n": "0.2.0", "0.2.0\n": "0.2.0", "9\n1\n": "0.3.0"} {
		var out strings.Builder
		got := Ask(strings.NewReader(strings.Repeat("\n", 10)+input), &out, a)
		if got.ToolVersion != want || !strings.Contains(out.String(), "0.2.0") {
			t.Errorf("%q: %q", input, got.ToolVersion)
		}
	}
}

func TestApplyWritesTheChosenVersion(t *testing.T) {
	dir := t.TempDir()
	a := Defaults(dir)
	a.ToolVersion = "0.7.0"
	if _, err := Apply(dir, a); err != nil {
		t.Fatal(err)
	}
	if r := repo.Load(os.DirFS(dir)); !r.Valid {
		t.Fatal(r.Diagnostics)
	}
	data, _ := os.ReadFile(dir + "/blueprint.json")
	if !strings.Contains(string(data), `"tool_version": "0.7.0"`) {
		t.Errorf("%s", data)
	}
}
