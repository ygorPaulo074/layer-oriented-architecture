package conform

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// assigned is the test instance with a second domain and an agent by type (section 11.2).
func assigned(t *testing.T, agent string) string {
	t.Helper()
	dir := instance(t, "")
	data, err := os.ReadFile(filepath.Join(dir, "blueprint.json"))
	if err != nil {
		t.Fatal(err)
	}
	old := `{"id":"bot","areas":["core/**/node/n/**"],"propose_only":["core/**/manifest.json"]}`
	if !strings.Contains(string(data), old) {
		t.Fatal("the test instance changed")
	}
	put(t, dir, "blueprint.json", strings.Replace(string(data), old, agent, 1))
	put(t, dir, "core/domain/o/manifest.json", `{"schema_version":1,"id":"domain.o","kind":"domain","purpose":"o","members":["node.o"]}`)
	put(t, dir, "core/domain/o/node/o/manifest.json", `{"schema_version":1,"id":"node.o","kind":"node","purpose":"o","version":"1.0.0"}`)
	put(t, dir, "core/intent/manifest.json", `{"schema_version":1,"id":"intent.main","kind":"intent","purpose":"i"}`)
	put(t, dir, "periphery/externals/x/manifest.json", `{"schema_version":1,"id":"external.x","kind":"external","purpose":"x","verified_against_real":"never"}`)
	for _, args := range [][]string{{"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "agents"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	return dir
}

// reported returns the paths found with the code.
func reported(got []string, code string) (paths []string) {
	for _, line := range got {
		if name, found := strings.CutPrefix(line, code+" "); found {
			paths = append(paths, name)
		}
	}
	return paths
}

func TestAgentByType(t *testing.T) {
	flow := "core/domain/d/flow/f/manifest.json"
	everything := []string{
		"README.md", "build/check.mjs", "core/domain/d/manifest.json", "core/intent/manifest.json", flow,
		node + "/data/schema.json", node + "/engine/e/manifest.json", node + "/engine/e/src/a", node + "/engine/e/tests/manual/b.txt",
		node + "/manifest.json", node + "/state.json", node + "/tests/manual/b.txt", node + "/tests/scenarios/generated.json",
		"periphery/externals/x/fake/x.mjs", "periphery/satellites/s/watch.mjs",
	}
	// Generated files belong to no type, so they are always outside.
	cases := map[string][]string{
		"engine":        {node + "/engine/e/manifest.json", node + "/engine/e/src/a"},
		"test":          {node + "/engine/e/tests/manual/b.txt", node + "/tests/manual/b.txt"},
		"node":          {node + "/data/schema.json", node + "/manifest.json"},
		"flow":          {flow},
		"domain":        {"core/domain/d/manifest.json"},
		"intent":        {"core/intent/manifest.json"},
		"external":      {"periphery/externals/x/fake/x.mjs"},
		"satellite":     {"periphery/satellites/s/watch.mjs"},
		"configuration": {"README.md", "build/check.mjs", node + "/state.json"},
	}
	for kind, allowed := range cases {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			dir := assigned(t, `{"id":"bot","types":["`+kind+`"]}`)
			for _, name := range everything {
				content := "changed"
				switch {
				case name == flow:
					content = `{"schema_version":1,"id":"flow.f","kind":"flow","purpose":"f","version":"1.0.0"}`
				case strings.HasSuffix(name, "manifest.json"):
					data, _ := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
					content = strings.Replace(string(data), `"purpose":"`, `"purpose":"changed `, 1)
				case strings.HasSuffix(name, ".json"):
					content = "{}"
				}
				put(t, dir, name, content)
			}
			entry(t, dir, lockOf(t, dir))
			_, got := verify(t, dir)
			outside := reported(got, "outside_area")
			for _, name := range everything {
				if want := !slices.Contains(allowed, name); slices.Contains(outside, name) != want {
					t.Errorf("%s: outside=%v, expected %v", name, !want, want)
				}
			}
		})
	}
}

func TestAgentUnits(t *testing.T) {
	dir := assigned(t, `{"id":"bot","units":["domain.d"],"types":["engine","test"],"propose_only":["node"]}`)
	put(t, dir, node+"/engine/e/src/a", "inside the domain")
	put(t, dir, "core/domain/o/node/o/engine/z/manifest.json", `{"schema_version":1,"id":"engine.z","kind":"engine","purpose":"z"}`)
	put(t, dir, "core/domain/o/node/o/engine/z/src/a", "another domain")
	put(t, dir, node+"/manifest.json", strings.Replace(manifest("1.0.0"), `"p"`, `"changed"`, 1))
	// Claiming the id of an assigned unit does not bring a new folder into it.
	put(t, dir, "core/domain/o/node/fake/manifest.json", `{"schema_version":1,"id":"domain.d","kind":"node","purpose":"f","version":"1.0.0"}`)
	put(t, dir, "core/domain/o/node/fake/tests/a.txt", "x")
	entry(t, dir, lockOf(t, dir))
	_, got := verify(t, dir)
	if want := []string{
		"core/domain/o/node/fake/manifest.json", "core/domain/o/node/fake/tests/a.txt",
		"core/domain/o/node/o/engine/z/manifest.json", "core/domain/o/node/o/engine/z/src/a",
	}; !slices.Equal(reported(got, "outside_area"), want) {
		t.Errorf("outside: %v", reported(got, "outside_area"))
	}
	if want := []string{node + "/manifest.json"}; !slices.Equal(reported(got, "proposal_required"), want) {
		t.Errorf("proposals: %v", got)
	}
}

// An agent that may change the configuration still cannot change its own assignment.
func TestAgentCannotChangeItsAssignment(t *testing.T) {
	dir := assigned(t, `{"id":"bot","types":["configuration"]}`)
	data, _ := os.ReadFile(filepath.Join(dir, "blueprint.json"))
	put(t, dir, "blueprint.json", strings.Replace(string(data), `"name":"x"`, `"name":"y"`, 1))
	entry(t, dir, lockOf(t, dir))
	if _, got := verify(t, dir); len(reported(got, "outside_area")) != 0 {
		t.Error("another field of the configuration:", got)
	}
	put(t, dir, "blueprint.json", strings.Replace(string(data), `["configuration"]`, `["configuration","engine"]`, 1))
	if _, got := verify(t, dir); !slices.Equal(reported(got, "outside_area"), []string{"blueprint.json"}) {
		t.Error("its own assignment:", got)
	}
}
