package conform

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/lock"
)

func put(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const node = "core/domain/d/node/n"

func manifest(version string) string {
	return `{"schema_version":1,"id":"node.n","kind":"node","purpose":"p","version":"` + version + `"}`
}

// instance is a committed project with one agent.
func instance(t *testing.T, extra string) string {
	t.Helper()
	dir := t.TempDir()
	put(t, dir, "blueprint.json", `{"schema_version":1,"name":"x","tool_version":"0.1.0",
	"layers":[{"id":"intent","author":"human","approval":"human"},{"id":"domain","author":"human","approval":"human"},
	{"id":"node","author":"any","approval":"proposal"},{"id":"engine","author":"ai","approval":"none"}],
	"markers":{"rule":"@rule (?<id>[\\w.-]+)@(?<rev>\\d+)"},
	"agents":[{"id":"bot","areas":["core/**/node/n/**"],"propose_only":["core/**/manifest.json"]}]`+extra+`}`)
	put(t, dir, "core/domain/d/manifest.json", `{"schema_version":1,"id":"domain.d","kind":"domain","purpose":"d","members":["node.n"]}`)
	put(t, dir, node+"/manifest.json", manifest("1.0.0"))
	put(t, dir, node+"/engine/e/manifest.json", `{"schema_version":1,"id":"engine.e","kind":"engine","purpose":"e","language":"x"}`)
	put(t, dir, node+"/tests/manual/a.txt", "assert")
	put(t, dir, "lock.json", `{"schema_version":1,"tool_version":"0.1.0","units":{}}`)
	put(t, dir, ".gitignore", ".cache/\n")
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "base"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	return dir
}

func entry(t *testing.T, dir, lockHash string) {
	put(t, dir, "trail/agents/bot/changelog.jsonl", `{"schema_version":1,"id":"c1","agent":"bot","changes":["x"],"rules_covered":[],"lock_hash_start":"`+
		lockHash+`","lock_hash_end":"x","not_done":[],"not_verified":[],"task_origin":"self_declared"}`+"\n")
}

func verify(t *testing.T, dir string) (Report, []string) {
	t.Helper()
	r, err := Verify(dir, "HEAD", "bot")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range r.Diagnostics {
		got = append(got, d.Code+" "+d.Path)
	}
	return r, got
}

// Sections 11.1 to 11.3.
func TestPolicies(t *testing.T) {
	dir := instance(t, "")
	if _, got := verify(t, dir); len(got) != 0 {
		t.Fatal("untouched instance:", got)
	}
	put(t, dir, node+"/engine/e/src/a", "code")
	entry(t, dir, lockOf(t, dir))
	if _, got := verify(t, dir); len(got) != 0 {
		t.Fatal("work inside the area:", got)
	}

	put(t, dir, "core/domain/d/manifest.json", `{"schema_version":1,"id":"domain.d","kind":"domain","purpose":"changed","members":["node.n"]}`)
	put(t, dir, node+"/manifest.json", manifest("2.0.0"))
	os.Remove(filepath.Join(dir, filepath.FromSlash(node+"/tests/manual/a.txt")))
	put(t, dir, "trail/module/x", "y")
	entry(t, dir, "sha256:old")
	r, got := verify(t, dir)
	for _, want := range []string{
		"outside_area core/domain/d/manifest.json",
		"proposal_required " + node + "/manifest.json",
		"version_changed " + node + "/manifest.json",
		"test_weakened " + node + "/tests/manual/a.txt",
		"trail_modified trail/module/x",
		"lock_hash_stale trail/agents/bot/changelog.jsonl",
	} {
		if !slices.Contains(got, want) {
			t.Error("missing", want, got)
		}
	}
	// The default reaction only records; the trail always blocks.
	if r.Passed {
		t.Error("trail change accepted")
	}
}

func TestMissingChangelogAndReactions(t *testing.T) {
	dir := instance(t, `,"reactions":{"default":"block"}`)
	put(t, dir, node+"/engine/e/src/a", "code")
	// The change under review cannot lower its own level.
	data, _ := os.ReadFile(filepath.Join(dir, "blueprint.json"))
	put(t, dir, "blueprint.json", string(data[:len(data)-len(`"block"}}`)])+`"record"}}`)
	r, got := verify(t, dir)
	if r.Passed || !slices.Contains(got, "changelog_missing trail/agents/bot/changelog.jsonl") || !slices.Contains(got, "outside_area blueprint.json") {
		t.Error(r.Passed, got)
	}
}

func TestApprovedProposalCoversTheContract(t *testing.T) {
	dir := instance(t, "")
	put(t, dir, node+"/manifest.json", manifest("2.0.0"))
	quoted := `{\"schema_version\":1,\"id\":\"node.n\",\"kind\":\"node\",\"purpose\":\"p\",\"version\":\"2.0.0\"}`
	put(t, dir, "governance/proposals/prop.0001.json", `{"schema_version":1,"id":"prop.0001","status":"approved","author":"bot","summary":"s","reason":"r","files":[{"path":"`+node+`/manifest.json","content":"`+quoted+`"}]}`)
	entry(t, dir, lockOf(t, dir))
	_, got := verify(t, dir)
	// Approving it is not the agent's job: the record itself is outside the area.
	if !slices.Equal(got, []string{"outside_area governance/proposals/prop.0001.json"}) {
		t.Error(got)
	}
}

func TestAttemptCeiling(t *testing.T) {
	dir := instance(t, `,"attempts":2`)
	record := func(n string) string {
		return `{"schema":"trail/1.0","class":"audit","type":"build","id":"` + n + `","ts":"2026-12-18T10:00:0` + n +
			`Z","environment":"local","unit":"arch-lod","agent":"bot","data":{"passed":false,"findings":[{"signature":"abc"}]}}` + "\n"
	}
	put(t, dir, "trail/local/arch-lod/2026-12-18/build.jsonl", record("1")+record("2"))
	put(t, dir, ".git/info/exclude", "trail/local/\n")
	if _, got := verify(t, dir); !slices.Contains(got, "attempt_ceiling ") {
		t.Error(got)
	}
}

func lockOf(t *testing.T, dir string) string {
	t.Helper()
	return lock.Hash(os.DirFS(dir))
}
