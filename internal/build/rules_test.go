package build

import (
	"slices"
	"testing"
)

// Section 6.1: a rule with no form, or with a missing ref, is unverified.
func TestRuleWithoutExecutableFormIsUnverified(t *testing.T) {
	rule := func(id string, executable any) obj {
		r := obj{"id": id, "text": "x", "criticality": "preference", "visibility": "public", "reason": "r", "events": []string{}}
		if executable != nil {
			r["executable"] = executable
		}
		return r
	}
	files := tree(nil)
	files["core/domain/d/node/m/manifest.json"] = manifest("node.m", "node", obj{"version": "1.0.0", "rules": []obj{
		rule("r.none", nil),
		rule("r.missing", obj{"form": "property", "ref": "tests/manual/absent.ts"}),
		rule("r.noref", obj{"form": "scenarios"}),
		rule("r.review", obj{"form": "human_review"}),
		rule("r.both", []obj{{"form": "property", "ref": "tests/p.ts"}, {"form": "scenarios", "ref": "engine/ts/tests/s.json"}}),
	}})
	files["core/domain/d/node/m/engine/ts/manifest.json"] = manifest("engine.m.ts", "engine", obj{"language": "typescript"})
	files["core/domain/d/node/m/tests/p.ts"] = "x"
	files["core/domain/d/node/m/engine/ts/tests/s.json"] = "{}"
	r := Run(project(t, nil, files))
	var got []string
	for _, w := range r.Warnings {
		if w.Code == "rule_unverified" || w.Code == "rule_pending_review" {
			got = append(got, w.Code+" "+w.Message[:len("r.xxxx")])
		}
	}
	for _, want := range []string{"rule_unverified r.none", "rule_unverified r.miss", "rule_unverified r.nore", "rule_pending_review r.revi"} {
		if !slices.Contains(got, want) {
			t.Error("missing", want, got)
		}
	}
	if len(got) != 4 || len(codes(r)) != 0 {
		t.Error(got, codes(r))
	}
}
