package build

import (
	"os"
	"slices"
	"strings"
	"testing"

	"arch-lod/internal/semantic"
)

func semanticProject(t *testing.T, extra obj) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	rule := func(id, criticality string) obj {
		return obj{"id": id, "text": "texto " + id, "criticality": criticality, "visibility": "public", "reason": "motivo", "events": []string{}, "verification": []string{"property"}}
	}
	files := tree(obj{"adapter": []string{self}})
	files[node+"/manifest.json"] = manifest("node.n", "node", obj{"version": "1.0.0", "rules": []obj{rule("r.inv", "invariant"), rule("r.biz", "business_rule")}})
	files[node+"/engine/e/src/a"] = "@rule r.inv@1\n@rule r.biz@1\ncodigo\n"
	files[node+"/engine/e/tests/t"] = "@rule r.inv@1\nteste\n"
	config := obj{"enabled": true, "adapter": []string{self}}
	for k, v := range extra {
		config[k] = v
	}
	return project(t, obj{"semantic": config, "build": obj{"disabled_phases": []string{"mutation"}}}, files)
}

// judge roda a fase com um gravador que guarda os vereditos na trail de teste.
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
		"talvez":       {"skipped", nil, "semantic_skipped"},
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
			t.Errorf("%s: avisos %v", verdict, warnings)
		}
		// Por padrão só invariantes; o adaptador confere o pedido.
		if verdict != "talvez" && (len(calls) != 1 || calls[0].Rule != "r.inv" || calls[0].InputHash == "" || calls[0].Model != "falso") {
			t.Errorf("%s: %+v", verdict, calls)
		}
	}
}

func TestSemanticIsOptionalAndNeverCallsWithoutARecorder(t *testing.T) {
	t.Setenv("FAKE_JUDGE", "inconsistent")
	off := Run(semanticProject(t, obj{"enabled": false}))
	if strings.Contains(phases(off), "semantic") {
		t.Errorf("desligada: %s", phases(off))
	}
	r := Run(semanticProject(t, nil))
	if len(codes(r)) != 0 || !strings.Contains(phases(r), "semantic=skipped") {
		t.Errorf("sem gravador: %v %s", codes(r), phases(r))
	}
}

func TestSemanticScopeBudgetAndVariable(t *testing.T) {
	t.Setenv("FAKE_JUDGE", "consistent")
	for name, tc := range map[string]struct {
		extra obj
		calls int
	}{
		"duas criticidades": {obj{"scope": obj{"criticality": []string{"invariant", "business_rule"}}}, 2},
		"área excluída":     {obj{"scope": obj{"exclude": []string{"core/domain/**"}}}, 0},
		"orçamento":         {obj{"scope": obj{"criticality": []string{"invariant", "business_rule"}}, "budget": obj{"per_run": 1}}, 1},
	} {
		_, calls := judge(t, semanticProject(t, tc.extra))
		if len(calls) != tc.calls {
			t.Errorf("%s: %d chamadas", name, len(calls))
		}
	}
	r, calls := judge(t, semanticProject(t, obj{"connection": obj{"method": "env", "variable": "ARCH_LOD_SEM_CHAVE"}}))
	if r.Passed || len(calls) != 0 || !slices.Contains(codes(r), "semantic_variable_missing:block") {
		t.Errorf("variável ausente: %v %v", codes(r), r.Passed)
	}
}

func TestSemanticNeverRepeatsTheKey(t *testing.T) {
	t.Setenv("FAKE_JUDGE", "leak")
	t.Setenv("ARCH_LOD_SEM_CHAVE", "segredo-123456")
	r, calls := judge(t, semanticProject(t, obj{"connection": obj{"method": "env", "variable": "ARCH_LOD_SEM_CHAVE"}}))
	if len(calls) != 1 || strings.Contains(calls[0].Justification, "segredo") {
		t.Errorf("chave vazou: %+v", calls)
	}
	for _, d := range r.Diagnostics {
		if strings.Contains(d.Message, "segredo") {
			t.Error("chave vazou no diagnóstico")
		}
	}
}
