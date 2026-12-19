package initw_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/initw"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

func project(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "store")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func read(t *testing.T, dir, file string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func write(t *testing.T, dir, file, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func apply(t *testing.T, dir string, a initw.Answers) initw.Report {
	t.Helper()
	r, err := initw.Apply(dir, a)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

type blueprint struct {
	Name        string            `json:"name"`
	ToolVersion string            `json:"tool_version"`
	Markers     map[string]string `json:"markers"`
	Agents      []struct {
		ID    string   `json:"id"`
		Types []string `json:"types"`
	} `json:"agents"`
}

func readBlueprint(t *testing.T, dir string) (b blueprint) {
	t.Helper()
	if err := json.Unmarshal([]byte(read(t, dir, "blueprint.json")), &b); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDefaultsCreateValidProjectWithExample(t *testing.T) {
	dir := project(t)
	apply(t, dir, initw.Defaults(dir))

	if result := repo.Load(os.DirFS(dir)); !result.Valid {
		t.Fatalf("invalid project: %v", result.Diagnostics)
	}
	b := readBlueprint(t, dir)
	if b.Name != "store" || b.ToolVersion != meta.PublishedVersion {
		t.Errorf("name %q, version %q", b.Name, b.ToolVersion)
	}
	if want := `@rule\s+(?<id>[\w.-]+)@(?<rev>\d+)`; b.Markers["rule"] != want {
		t.Errorf("marker %q", b.Markers["rule"])
	}
	if len(b.Agents) != 1 || !slices.Equal(b.Agents[0].Types, []string{"engine", "test"}) {
		t.Errorf("agents %v", b.Agents)
	}
	for _, f := range []string{
		".git", "governance/rulebook/policies.json", "governance/rulebook/RULEBOOK.md",
		"core/intent/manifest.json", "core/domain/demo/node/hit-counter/tests/scenarios/generated.json",
		"core/domain/demo/node/hit-counter/engine/ts/src/hit-counter.ts",
	} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	ignore := read(t, dir, ".gitignore")
	for _, line := range []string{"SPECS.md", "DIGEST.md", "dist/", ".cache/"} {
		if !strings.Contains(ignore, line+"\n") {
			t.Errorf(".gitignore without %s", line)
		}
	}
	engine := read(t, dir, "core/domain/demo/node/hit-counter/engine/ts/manifest.json")
	if !strings.Contains(engine, `"shipped": false`) {
		t.Error("the example must be marked as not shipped")
	}
	if _, err := os.Stat(filepath.Join(dir, "lock.json")); err == nil {
		t.Error("lock.json only appears at the first integration")
	}
}

func TestRerunChangesNothing(t *testing.T) {
	dir := project(t)
	apply(t, dir, initw.Defaults(dir))
	write(t, dir, "blueprint.json", "mine\n")
	if err := os.Remove(filepath.Join(dir, ".gitignore")); err != nil {
		t.Fatal(err)
	}

	r := apply(t, dir, initw.Defaults(dir))
	if !r.AlreadyInitialized || len(r.Created) != 0 {
		t.Errorf("report %+v", r)
	}
	if read(t, dir, "blueprint.json") != "mine\n" {
		t.Error("blueprint.json was overwritten")
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); err == nil {
		t.Error("running again created a file")
	}
}

func TestExistingFilesArePreserved(t *testing.T) {
	dir := project(t)
	write(t, dir, ".gitignore", "secret.env")
	if err := os.MkdirAll(filepath.Join(dir, "core/intent"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "core/intent/manifest.json", "mine\n")

	r := apply(t, dir, initw.Defaults(dir))
	if read(t, dir, "core/intent/manifest.json") != "mine\n" || !slices.Contains(r.Kept, "core/intent/manifest.json") {
		t.Error("an existing file was changed or not reported")
	}
	if got := read(t, dir, ".gitignore"); !strings.HasPrefix(got, "secret.env\n") || !strings.Contains(got, "SPECS.md\n") {
		t.Errorf(".gitignore: %q", got)
	}
}

func TestEnterOnEveryQuestionEqualsDefaults(t *testing.T) {
	dir := project(t)
	got := initw.Ask(strings.NewReader(strings.Repeat("\n", 20)), io.Discard, initw.Defaults(dir))
	want := initw.Defaults(dir)
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if !bytes.Equal(g, w) {
		t.Errorf("got %s\nwant %s", g, w)
	}
}

func TestCustomAnswers(t *testing.T) {
	dir := project(t)
	// name, subjects, environments, trail, agent, types (invalid then valid), tags (same), example
	in := "acme\nbackend, frontend\nqa, production\nlogs/\nbot\ncore/**\nengine, node\n@r\n// @req <id>#<rev>\nn\n"
	a := initw.Ask(strings.NewReader(in), io.Discard, initw.Defaults(dir))
	apply(t, dir, a)

	if result := repo.Load(os.DirFS(dir)); !result.Valid {
		t.Fatalf("invalid project: %v", result.Diagnostics)
	}
	b := readBlueprint(t, dir)
	if b.Name != "acme" || b.Agents[0].ID != "bot" || !slices.Equal(b.Agents[0].Types, []string{"engine", "node"}) {
		t.Errorf("blueprint %+v", b)
	}
	if want := `//\s+@req\s+(?<id>[\w.-]+)#(?<rev>\d+)`; b.Markers["rule"] != want {
		t.Errorf("marker %q", b.Markers["rule"])
	}
	if _, err := os.Stat(filepath.Join(dir, "core/domain/demo")); err == nil {
		t.Error("example created even though declined")
	}
	if _, err := os.Stat(filepath.Join(dir, "logs")); err != nil {
		t.Error("trail folder not created")
	}
}
