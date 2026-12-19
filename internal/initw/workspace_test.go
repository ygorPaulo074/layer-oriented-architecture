package initw

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// Section 5.1: in a monorepo, workspace.json at the root lists the instances.
func TestMonorepoRegistersTheInstance(t *testing.T) {
	root := t.TempDir()
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, name := range []string{"store", "billing", "store2"} {
		dir := filepath.Join(root, "apps", name)
		a := Defaults(dir)
		a.Example, a.Repository = false, "monorepo"
		if r, err := Apply(dir, a); err != nil || r.Git != "existing" {
			t.Fatal(r.Git, err)
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	value, err := schema.Parse(data)
	if err == nil {
		err = schema.Validate("workspace", value)
	}
	if err != nil || strings.Count(string(data), "apps/") != 3 || !strings.Contains(string(data), `"apps/billing"`) {
		t.Error(err, string(data))
	}
}

func TestRepositoryModelQuestion(t *testing.T) {
	// The question comes right after the one about the AI.
	in := strings.Repeat("\n", 9) + "nonsense\nmonorepo\n"
	if a := Ask(strings.NewReader(in), &strings.Builder{}, Defaults(t.TempDir())); a.Repository != "monorepo" {
		t.Error(a.Repository)
	}
	if a := Defaults(t.TempDir()); a.Repository != "single" {
		t.Error(a.Repository)
	}
}
