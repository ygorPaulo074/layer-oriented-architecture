package build

import (
	"encoding/json"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type obj = map[string]any

// project creates a minimal instance; extra changes the blueprint.
func project(t *testing.T, extra obj, files map[string]any) string {
	t.Helper()
	dir := t.TempDir()
	layer := func(id, author, approval string) obj { return obj{"id": id, "author": author, "approval": approval} }
	bp := obj{"schema_version": 1, "name": "x", "tool_version": "0.1.0",
		"layers":  []obj{layer("intent", "human", "human"), layer("domain", "human", "human"), layer("node", "any", "proposal"), layer("engine", "ai", "none")},
		"markers": obj{"rule": `@rule (?<id>[\w.-]+)@(?<rev>\d+)`}}
	for k, v := range extra {
		bp[k] = v
	}
	all := map[string]any{"blueprint.json": bp}
	for k, v := range files {
		all[k] = v
	}
	for name, content := range all {
		data, isText := content.(string)
		if !isText {
			b, err := json.Marshal(content)
			if err != nil {
				t.Fatal(err)
			}
			data = string(b)
		}
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const node = "core/domain/d/node/n"

func manifest(id, kind string, extra obj) obj {
	m := obj{"schema_version": 1, "id": id, "kind": kind, "purpose": "p"}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func tree(engineExtra obj) map[string]any {
	engine := obj{"language": "x"}
	for k, v := range engineExtra {
		engine[k] = v
	}
	return map[string]any{
		"core/domain/d/manifest.json":    manifest("domain.d", "domain", obj{"members": []string{"node.n"}}),
		node + "/manifest.json":          manifest("node.n", "node", obj{"version": "1.0.0"}),
		node + "/engine/e/manifest.json": manifest("engine.e", "engine", engine),
	}
}

func phases(r Report) string {
	var s []string
	for _, p := range r.Phases {
		s = append(s, p.ID+"="+p.Status)
	}
	return strings.Join(s, " ")
}

func codes(r Report) (s []string) {
	for _, d := range r.Diagnostics {
		s = append(s, d.Code+":"+d.Level)
	}
	return s
}

func broken() map[string]any {
	files := tree(nil)
	files[node+"/engine/e/src/a"] = "@rule r.ghost@1"
	return files
}

func TestNothingApprovedIsOnlyAWarning(t *testing.T) {
	r := Run(project(t, nil, nil))
	if !r.Passed || len(r.Warnings) != 1 || r.Warnings[0].Code != "nothing_approved" {
		t.Fatalf("%+v", r)
	}
	if got := phases(r); got != "state=passed structural=passed weight=passed executable=skipped mutation=skipped" {
		t.Errorf("phases %s", got)
	}
}

func TestRecordIsTheDefaultAndNeverBlocks(t *testing.T) {
	r := Run(project(t, nil, broken()))
	if !r.Passed || !slices.Equal(codes(r), []string{"tag_orphan:record"}) {
		t.Fatalf("passed=%v %v", r.Passed, codes(r))
	}
	if !strings.Contains(phases(r), "structural=findings") {
		t.Errorf("phases %s", phases(r))
	}
}

func TestBlockStopsLaterPhases(t *testing.T) {
	levels := obj{"reactions": obj{"overrides": []obj{{"scope": "core/**", "level": "block"}}}}
	r := Run(project(t, levels, broken()))
	if r.Passed || phases(r) != "state=passed structural=failed weight=skipped executable=skipped mutation=skipped" {
		t.Fatalf("passed=%v %s", r.Passed, phases(r))
	}
	levels["build"] = obj{"fail_fast": false}
	if r := Run(project(t, levels, broken())); r.Passed || !strings.Contains(phases(r), "weight=passed") {
		t.Errorf("without fail-fast: %s", phases(r))
	}
}

// Section 7.4: the most specific area applies, whatever the order.
func TestMostSpecificScopeWins(t *testing.T) {
	levels := obj{"reactions": obj{"default": "block", "overrides": []obj{
		{"scope": "core/domain/*/node/**", "level": "record"},
		{"scope": "core/**", "level": "warn"},
	}}}
	r := Run(project(t, levels, broken()))
	if !r.Passed || !slices.Equal(codes(r), []string{"tag_orphan:record"}) {
		t.Fatalf("%v %v", r.Passed, codes(r))
	}
}

func TestBrokenBlueprintCannotPass(t *testing.T) {
	for _, dir := range []string{t.TempDir(), project(t, nil, map[string]any{"blueprint.json": "{"})} {
		if r := Run(dir); r.Passed {
			t.Errorf("passed without a readable blueprint: %+v", r)
		}
	}
}

func TestWeight(t *testing.T) {
	files := tree(nil)
	files["core/domain/d/node/m/manifest.json"] = manifest("node.m", "node", obj{"version": "1.0.0", "uses": []string{"node.n"}})
	files["core/domain/d/node/o/manifest.json"] = manifest("node.o", "node", obj{"version": "1.0.0", "uses": []string{"node.n", "node.m"}})

	r := Run(project(t, obj{"limits": obj{"fan_in": 1, "fan_out": 1}}, files))
	if !r.Passed || len(codes(r)) != 0 || len(r.Warnings) == 0 {
		t.Fatalf("a limit alone only suggests: %v %v", r.Passed, codes(r))
	}
}

// Section 7.2: above a limit only suggests; above limit x extreme_factor violates.
func TestExtremeFactor(t *testing.T) {
	files := tree(nil)
	files["core/domain/d/node/m/manifest.json"] = manifest("node.m", "node", obj{"version": "1.0.0", "uses": []string{"node.n"}})
	files["core/domain/d/node/o/manifest.json"] = manifest("node.o", "node", obj{"version": "1.0.0", "uses": []string{"node.n", "node.m"}})
	suggested := func(r Report) bool {
		return slices.ContainsFunc(r.Warnings, func(d diag.Diagnostic) bool { return d.Code == "weight_suggestion" })
	}

	// fan_in of node.n is 2: above 1, not above 1 x 2.
	r := Run(project(t, obj{"limits": obj{"fan_in": 1, "extreme_factor": 2}}, files))
	if len(codes(r)) != 0 || !suggested(r) {
		t.Fatalf("%v %v", codes(r), r.Warnings)
	}
	over := obj{"limits": obj{"fan_in": 1, "extreme_factor": 1.5}}
	if r = Run(project(t, over, files)); !r.Passed || !slices.Equal(codes(r), []string{"weight_fan_in:record"}) {
		t.Fatalf("%v %v", r.Passed, codes(r))
	}
	over["reactions"] = obj{"default": "block"}
	if r = Run(project(t, over, files)); r.Passed {
		t.Error("the violation must follow the reaction level")
	}
}

func TestMissingAdapterIsSkippedWithReason(t *testing.T) {
	for _, extra := range []obj{nil, {"adapter": []string{"arch-lod-missing-program"}}} {
		r := Run(project(t, nil, tree(extra)))
		if !r.Passed || len(r.Tests) != 1 || r.Tests[0].Status != "skipped" || r.Tests[0].Reason == "" {
			t.Errorf("%+v", r.Tests)
		}
	}
}

func TestDisabledPhase(t *testing.T) {
	r := Run(project(t, obj{"build": obj{"disabled_phases": []string{"executable"}}}, tree(obj{"adapter": []string{"x"}})))
	if !strings.Contains(phases(r), "executable=disabled") || len(r.Tests) != 0 {
		t.Errorf("%s %v", phases(r), r.Tests)
	}
}

func TestStateAndLock(t *testing.T) {
	files := tree(nil)
	files[node+"/state.json"] = obj{"schema_version": 1, "id": "node.n", "lifecycle": "approved",
		"approved": obj{"version": "0.9.0", "revision": 1, "decision": "d"}}
	files["lock.json"] = obj{"schema_version": 1, "tool_version": "0.1.0", "units": obj{
		"node.n": obj{"version": "0.9.0", "revision": 1}, "node.gone": obj{"revision": 1}}}
	r := Run(project(t, nil, files))
	want := []string{"state_version_mismatch:record", "lock_outdated:record", "lock_unknown_unit:record"}
	got := codes(r)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) || !strings.Contains(phases(r), "state=findings") {
		t.Fatalf("%v %s", got, phases(r))
	}
	for _, u := range r.Units {
		if u.ID == "node.n" && u.Health != "outdated" {
			t.Errorf("health %+v", u)
		}
	}
}
