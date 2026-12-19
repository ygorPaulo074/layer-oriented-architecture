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
    {"id":"r.pub","text":"Public text.","criticality":"business_rule","visibility":"public","reason":"r","events":[],"executable": {"form": "scenarios"}},
    {"id":"r.int","revision":3,"text":"Internal text.","criticality":"business_rule","visibility":"internal","reason":"r","events":[],"executable": {"form": "scenarios"}}]}
`

func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "blueprint.json", `{"schema_version":1,"name":"x","tool_version":"0.1.0","layers":[{"id":"intent","author": "human", "approval": "human"},{"id":"domain","author": "human", "approval": "human"},{"id":"node","author": "any", "approval": "proposal"},{"id":"engine","author": "ai", "approval": "none"}],"markers":{"rule":"@rule (?<id>[\\w.-]+)@(?<rev>\\d+)"}}`)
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
		t.Fatalf("missing %q", old)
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
		t.Error("the lock changed without a contract change")
	}
	if got := findings(dir, today); len(got) != 0 {
		t.Errorf("%v", got)
	}
}

func TestClassification(t *testing.T) {
	cases := []struct{ name, old, new, want string }{
		{"nothing", "", "", ""},
		{"purpose", `"purpose":"n"`, `"purpose":"other"`, "patch"},
		{"internal rule", "Internal text.", "Other internal.", "patch"},
		{"new public rule", `"rules":[`, `"rules":[{"id":"r.new","text":"New.","criticality":"preference","visibility":"public","reason":"r","events":[],"executable": {"form": "scenarios"}},`, "minor"},
		{"public text", "Public text.", "Other text.", "major"},
		{"public rule removed", `"visibility":"public"`, `"visibility":"internal"`, "major"},
		{"new state", `"states":["a"]`, `"states":["a","b"]`, "major"},
	}
	for _, c := range cases {
		dir := project(t)
		if c.old != "" {
			change(t, dir, c.old, c.new)
		}
		if got := suggestion(t, dir); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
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
	change(t, dir, "Public text.", "Other text.")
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
	if want := strings.Replace(before, `"revision":3`, `"revision":4`, 1); read(t, dir, node) != want {
		t.Errorf("%s", read(t, dir, node))
	}
	before = read(t, dir, node)
	if rev, err := Revise(dir, "r.pub", nil); err != nil || rev != 2 {
		t.Fatal(rev, err)
	}
	if want := strings.Replace(before, `"id":"r.pub"`, `"id":"r.pub", "revision": 2`, 1); read(t, dir, node) != want {
		t.Errorf("%s", read(t, dir, node))
	}
	if _, err := Revise(dir, "r.missing", nil); err == nil {
		t.Error("accepted a missing rule")
	}
}

func TestEditorialKeepsRevAndDoesNotCascade(t *testing.T) {
	dir := project(t)
	change(t, dir, "Public text.", "Public text!")
	before := read(t, dir, node)
	if _, err := Revise(dir, "r.pub", &Editorial{}); err == nil {
		t.Error("editorial without reason and approver")
	}
	if rev, err := Revise(dir, "r.pub", &Editorial{Reason: "punctuation", ApprovedBy: "dev"}); err != nil || rev != 1 {
		t.Fatal(rev, err)
	}
	if read(t, dir, node) != before {
		t.Error("manifest changed")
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
		t.Errorf("the last day still counts: %v", got)
	}
}

func TestBrokenLockIsNotOverwritten(t *testing.T) {
	dir := project(t)
	write(t, dir, "lock.json", "mine")
	if _, err := Generate(dir); err == nil || read(t, dir, "lock.json") != "mine" {
		t.Error("an unreadable lock was overwritten")
	}
}
