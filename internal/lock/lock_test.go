package lock

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const node = "core/domain/d/node/n/manifest.json"
const user = "core/domain/d/node/u/manifest.json"

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const base = `{"schema_version":1,"id":"node.n","kind":"node","purpose":"n","version":"1.2.3",
  "catalog":{"states":["a"],"initial":"a","events":["x"],"transitions":[{"id":"t.x","from":"a","event":"x","to":"a","allowed":true}]},
  "rules":[
    {"id":"r.pub","text":"Texto público.","criticality":"business_rule","visibility":"public","reason":"m","events":[],"verification":["scenarios"]},
    {"id":"r.int","rev":3,"text":"Texto interno.","criticality":"business_rule","visibility":"internal","reason":"m","events":[],"verification":["scenarios"]}]}
`

func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "blueprint.json", `{"schema_version":1,"name":"x","tool_version":"0.1.0","layers":[{"id":"intent","governance":"human"},{"id":"domain","governance":"human"},{"id":"node","governance":"reinforced"},{"id":"engine","governance":"agents"}],"markers":{"rule":"@rule (?<id>[\\w.-]+)@(?<rev>\\d+)"}}`)
	write(t, dir, "core/domain/d/manifest.json", `{"schema_version":1,"id":"domain.d","kind":"domain","purpose":"d","members":["node.n","node.u"]}`)
	write(t, dir, node, base)
	write(t, dir, user, `{"schema_version":1,"id":"node.u","kind":"node","purpose":"u","version":"1.0.0","uses":["node.n"]}`)
	if _, err := Generate(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func change(t *testing.T, dir, old, new string) {
	t.Helper()
	text := read(t, dir, node)
	if !strings.Contains(text, old) {
		t.Fatalf("sem %q", old)
	}
	write(t, dir, node, strings.Replace(text, old, new, 1))
}

func findings(dir string, today time.Time) (codes []string) {
	for _, d := range CheckDir(dir, today) {
		codes = append(codes, d.Code+":"+d.Unit)
	}
	slices.Sort(codes)
	return codes
}

var today = time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

func suggestion(t *testing.T, dir string) string {
	t.Helper()
	for _, c := range Classify(dir) {
		if c.Unit == "node.n" {
			return c.Suggestion
		}
	}
	return ""
}

func TestLockIsDeterministicAndClean(t *testing.T) {
	dir := project(t)
	first := read(t, dir, "lock.json")
	if _, err := Generate(dir); err != nil {
		t.Fatal(err)
	}
	if read(t, dir, "lock.json") != first {
		t.Error("lock mudou sem mudança nos contratos")
	}
	if got := findings(dir, today); len(got) != 0 {
		t.Errorf("%v", got)
	}
}

func TestClassification(t *testing.T) {
	cases := []struct{ name, old, new, want string }{
		{"nada", "", "", ""},
		{"propósito", `"purpose":"n"`, `"purpose":"outro"`, "patch"},
		{"regra interna", "Texto interno.", "Outro interno.", "patch"},
		{"regra pública nova", `"rules":[`, `"rules":[{"id":"r.new","text":"Nova.","criticality":"preference","visibility":"public","reason":"m","events":[],"verification":["scenarios"]},`, "minor"},
		{"texto público", "Texto público.", "Outro texto.", "major"},
		{"regra pública removida", `"visibility":"public"`, `"visibility":"internal"`, "major"},
		{"estado novo", `"states":["a"]`, `"states":["a","b"]`, "major"},
	}
	for _, c := range cases {
		dir := project(t)
		if c.old != "" {
			change(t, dir, c.old, c.new)
		}
		if got := suggestion(t, dir); got != c.want {
			t.Errorf("%s: %q, esperado %q", c.name, got, c.want)
		}
	}
}

func TestTolerantConsumerMakesNewStateMinor(t *testing.T) {
	dir := project(t)
	write(t, dir, user, `{"schema_version":1,"id":"node.u","kind":"node","purpose":"u","version":"1.0.0","uses":["node.n"],"tolerates_new_states":["node.n"]}`)
	change(t, dir, `"states":["a"]`, `"states":["a","b"]`)
	if got := suggestion(t, dir); got != "minor" {
		t.Errorf("%q", got)
	}
}

func TestStaleRevAndInsufficientVersion(t *testing.T) {
	dir := project(t)
	change(t, dir, "Texto público.", "Outro texto.")
	want := []string{"rule_rev_stale:node.n", "version_bump_insufficient:node.n"}
	if got := findings(dir, today); !slices.Equal(got, want) {
		t.Fatalf("%v", got)
	}
	change(t, dir, `"version":"1.2.3"`, `"version":"2.0.0"`)
	if _, err := Revise(dir, "r.pub", nil); err != nil {
		t.Fatal(err)
	}
	if got := findings(dir, today); len(got) != 0 {
		t.Errorf("%v", got)
	}
}

func TestReviseChangesOnlyTheRev(t *testing.T) {
	dir := project(t)
	before := read(t, dir, node)
	if rev, err := Revise(dir, "r.int", nil); err != nil || rev != 4 {
		t.Fatal(rev, err)
	}
	if want := strings.Replace(before, `"rev":3`, `"rev":4`, 1); read(t, dir, node) != want {
		t.Errorf("%s", read(t, dir, node))
	}
	before = read(t, dir, node)
	if rev, err := Revise(dir, "r.pub", nil); err != nil || rev != 2 {
		t.Fatal(rev, err)
	}
	if want := strings.Replace(before, `"id":"r.pub"`, `"id":"r.pub", "rev": 2`, 1); read(t, dir, node) != want {
		t.Errorf("%s", read(t, dir, node))
	}
	if _, err := Revise(dir, "r.nao-existe", nil); err == nil {
		t.Error("aceitou regra inexistente")
	}
}

func TestEditorialKeepsRevAndDoesNotCascade(t *testing.T) {
	dir := project(t)
	change(t, dir, "Texto público.", "Texto público!")
	before := read(t, dir, node)
	if _, err := Revise(dir, "r.pub", &Editorial{}); err == nil {
		t.Error("editorial sem motivo e aprovador")
	}
	if rev, err := Revise(dir, "r.pub", &Editorial{Reason: "pontuação", ApprovedBy: "dev"}); err != nil || rev != 1 {
		t.Fatal(rev, err)
	}
	if read(t, dir, node) != before {
		t.Error("manifesto alterado")
	}
	if got := findings(dir, today); len(got) != 0 {
		t.Errorf("%v", got)
	}
	if got := suggestion(t, dir); got != "patch" {
		t.Errorf("%q", got)
	}
}

func TestCompatWindow(t *testing.T) {
	dir := project(t)
	change(t, dir, `"purpose":"n",`, `"purpose":"n","compat":[{"version":"0.x","until":"2026-12-17"}],`)
	if got := findings(dir, today); !slices.Contains(got, "compat_expired:node.n") {
		t.Errorf("%v", got)
	}
	if got := findings(dir, today.AddDate(0, 0, -1)); slices.Contains(got, "compat_expired:node.n") {
		t.Errorf("o último dia ainda vale: %v", got)
	}
}

func TestBrokenLockIsNotOverwritten(t *testing.T) {
	dir := project(t)
	write(t, dir, "lock.json", "meu")
	if _, err := Generate(dir); err == nil || read(t, dir, "lock.json") != "meu" {
		t.Error("lock ilegível foi sobrescrito")
	}
}
