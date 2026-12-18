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

	"arch-lod/internal/initw"
	"arch-lod/internal/meta"
	"arch-lod/internal/repo"
)

func project(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "loja")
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
		Areas []string `json:"areas"`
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
		t.Fatalf("projeto inválido: %v", result.Diagnostics)
	}
	b := readBlueprint(t, dir)
	if b.Name != "loja" || b.ToolVersion != meta.Version {
		t.Errorf("nome %q, versão %q", b.Name, b.ToolVersion)
	}
	if want := `@rule\s+(?<id>[\w.-]+)@(?<rev>\d+)`; b.Markers["rule"] != want {
		t.Errorf("marcador %q", b.Markers["rule"])
	}
	if len(b.Agents) != 1 || !slices.Contains(b.Agents[0].Areas, "core/**/engine/**") {
		t.Errorf("agentes %v", b.Agents)
	}
	for _, f := range []string{
		".git", "governance/rulebook/policies.json", "governance/rulebook/RULEBOOK.md",
		"core/intent/manifest.json", "core/domain/demo/node/hit-counter/tests/scenarios/generated.json",
		"core/domain/demo/node/hit-counter/engine/ts/src/hit-counter.ts",
	} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("faltou %s", f)
		}
	}
	ignore := read(t, dir, ".gitignore")
	for _, line := range []string{"SPECS.md", "DIGEST.md", "dist/", ".cache/"} {
		if !strings.Contains(ignore, line+"\n") {
			t.Errorf(".gitignore sem %s", line)
		}
	}
	engine := read(t, dir, "core/domain/demo/node/hit-counter/engine/ts/manifest.json")
	if !strings.Contains(engine, `"shipped": false`) {
		t.Error("exemplo precisa ser marcado como não enviado")
	}
	if _, err := os.Stat(filepath.Join(dir, "lock.json")); err == nil {
		t.Error("lock.json só nasce na primeira integração")
	}
}

func TestRerunChangesNothing(t *testing.T) {
	dir := project(t)
	apply(t, dir, initw.Defaults(dir))
	write(t, dir, "blueprint.json", "meu\n")
	if err := os.Remove(filepath.Join(dir, ".gitignore")); err != nil {
		t.Fatal(err)
	}

	r := apply(t, dir, initw.Defaults(dir))
	if !r.AlreadyInitialized || len(r.Created) != 0 {
		t.Errorf("relatório %+v", r)
	}
	if read(t, dir, "blueprint.json") != "meu\n" {
		t.Error("blueprint.json foi sobrescrito")
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); err == nil {
		t.Error("reexecução criou arquivo")
	}
}

func TestExistingFilesArePreserved(t *testing.T) {
	dir := project(t)
	write(t, dir, ".gitignore", "segredo.env")
	if err := os.MkdirAll(filepath.Join(dir, "core/intent"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "core/intent/manifest.json", "meu\n")

	r := apply(t, dir, initw.Defaults(dir))
	if read(t, dir, "core/intent/manifest.json") != "meu\n" || !slices.Contains(r.Kept, "core/intent/manifest.json") {
		t.Error("arquivo existente foi alterado ou não foi relatado")
	}
	if got := read(t, dir, ".gitignore"); !strings.HasPrefix(got, "segredo.env\n") || !strings.Contains(got, "SPECS.md\n") {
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
		t.Errorf("obtido %s\nesperado %s", g, w)
	}
}

func TestCustomAnswers(t *testing.T) {
	dir := project(t)
	// nome, assuntos, ambientes, trail, agente, áreas, tags (inválida e depois válida), exemplo
	in := "acme\nbackend, frontend\nqa, production\nlogs/\nbot\ncore/**\n@r\n// @regra <id>#<rev>\nn\n"
	a := initw.Ask(strings.NewReader(in), io.Discard, initw.Defaults(dir))
	apply(t, dir, a)

	if result := repo.Load(os.DirFS(dir)); !result.Valid {
		t.Fatalf("projeto inválido: %v", result.Diagnostics)
	}
	b := readBlueprint(t, dir)
	if b.Name != "acme" || b.Agents[0].ID != "bot" || !slices.Equal(b.Agents[0].Areas, []string{"core/**"}) {
		t.Errorf("blueprint %+v", b)
	}
	if want := `//\s+@regra\s+(?<id>[\w.-]+)#(?<rev>\d+)`; b.Markers["rule"] != want {
		t.Errorf("marcador %q", b.Markers["rule"])
	}
	if _, err := os.Stat(filepath.Join(dir, "core/domain/demo")); err == nil {
		t.Error("exemplo criado mesmo recusado")
	}
	if _, err := os.Stat(filepath.Join(dir, "logs")); err != nil {
		t.Error("pasta da trail não criada")
	}
}
