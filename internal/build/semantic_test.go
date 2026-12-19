package build

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/semantic"
)

func semanticProject(t *testing.T, extra obj) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	rule := func(id, criticality string) obj {
		return obj{"id": id, "text": "text " + id, "criticality": criticality, "visibility": "public", "reason": "reason", "events": []string{}, "executable": obj{"form": "property"}}
	}
	files := tree(obj{"adapter": []string{self}})
	files[node+"/manifest.json"] = manifest("node.n", "node", obj{"version": "1.0.0", "rules": []obj{rule("r.inv", "invariant"), rule("r.biz", "business_rule")}})
	files[node+"/engine/e/src/a"] = "@rule r.inv@1\n@rule r.biz@1\ncode\n"
	files[node+"/engine/e/tests/t"] = "@rule r.inv@1\ncheck\n"
	config := obj{"enabled": true, "adapter": []string{self}}
	for k, v := range extra {
		config[k] = v
	}
	return project(t, obj{"semantic": config, "build": obj{"disabled_phases": []string{"mutation"}}}, files)
}

// judge runs the phase with a recorder that keeps the verdicts.
func judge(t *testing.T, dir string) (Report, []semantic.Verdict) {
	t.Helper()
	var calls []semantic.Verdict
	r := RunSemantic(dir, func(v semantic.Verdict) error {
		calls = append(calls, v)
		return nil
	})
	return r, calls
}

func TestSemanticVerdicts(t *testing.T) {
	for verdict, want := range map[string]struct {
		phase    string
		findings []string
		warning  string
	}{
		"consistent":   {"passed", nil, ""},
		"inconsistent": {"findings", []string{"semantic_inconsistent:record"}, ""},
		"unclear":      {"passed", nil, "semantic_unclear"},
		"maybe":        {"skipped", nil, "semantic_skipped"},
	} {
		t.Setenv("FAKE_JUDGE", verdict)
		r, calls := judge(t, semanticProject(t, nil))
		warnings := []string{}
		for _, w := range r.Warnings {
			warnings = append(warnings, w.Code)
		}
		if !r.Passed || !slices.Equal(codes(r), want.findings) || !strings.Contains(phases(r), "semantic="+want.phase) {
			t.Errorf("%s: %v %s", verdict, codes(r), phases(r))
		}
		if !slices.Contains(warnings, "semantic_privacy") || (want.warning != "" && !slices.Contains(warnings, want.warning)) {
			t.Errorf("%s: warnings %v", verdict, warnings)
		}
		// By default only invariants; the adapter checks the request.
		if verdict != "maybe" && (len(calls) != 1 || calls[0].Rule != "r.inv" || calls[0].InputHash == "" || calls[0].Model != "fake") {
			t.Errorf("%s: %+v", verdict, calls)
		}
	}
}

func TestSemanticIsOptionalAndNeverCallsWithoutARecorder(t *testing.T) {
	t.Setenv("FAKE_JUDGE", "inconsistent")
	off := Run(semanticProject(t, obj{"enabled": false}))
	if strings.Contains(phases(off), "semantic") {
		t.Errorf("off: %s", phases(off))
	}
	r := Run(semanticProject(t, nil))
	if len(codes(r)) != 0 || !strings.Contains(phases(r), "semantic=skipped") {
		t.Errorf("without a recorder: %v %s", codes(r), phases(r))
	}
}

func TestSemanticScopeBudgetAndVariable(t *testing.T) {
	t.Setenv("FAKE_JUDGE", "consistent")
	for name, tc := range map[string]struct {
		extra obj
		calls int
	}{
		"two criticalities": {obj{"scope": obj{"criticality": []string{"invariant", "business_rule"}}}, 2},
		"excluded area":     {obj{"scope": obj{"exclude": []string{"core/domain/**"}}}, 0},
		"budget":            {obj{"scope": obj{"criticality": []string{"invariant", "business_rule"}}, "budget": obj{"per_run": 1}}, 1},
	} {
		_, calls := judge(t, semanticProject(t, tc.extra))
		if len(calls) != tc.calls {
			t.Errorf("%s: %d calls", name, len(calls))
		}
	}
	r, calls := judge(t, semanticProject(t, obj{"connection": obj{"method": "env", "variable": "ARCH_LOD_NO_KEY"}}))
	if r.Passed || len(calls) != 0 || !slices.Contains(codes(r), "semantic_variable_missing:block") {
		t.Errorf("missing variable: %v %v", codes(r), r.Passed)
	}
}

func TestSemanticNeverRepeatsTheKey(t *testing.T) {
	t.Setenv("FAKE_JUDGE", "leak")
	t.Setenv("ARCH_LOD_NO_KEY", "secret-123456")
	r, calls := judge(t, semanticProject(t, obj{"connection": obj{"method": "env", "variable": "ARCH_LOD_NO_KEY"}}))
	if len(calls) != 1 || strings.Contains(calls[0].Justification, "secret") {
		t.Errorf("key leaked: %+v", calls)
	}
	for _, d := range r.Diagnostics {
		if strings.Contains(d.Message, "secret") {
			t.Error("key leaked into a diagnostic")
		}
	}
}
