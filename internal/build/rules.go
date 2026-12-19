package build

import (
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/trace"
)

// ruleStatus lists the rules nothing checks and those waiting for a person
// (section 6.1). They are notices, not violations.
func ruleStatus(fsys fs.FS, result repo.Result, reviewed map[string]bool) (found diag.List) {
	// A ref is relative to the unit or to one of the units it contains.
	bases := map[string][]string{}
	dirs := map[string]string{}
	for _, u := range result.Units {
		dirs[u.ID] = u.Dir
		bases[u.ID] = []string{u.Dir}
	}
	for _, e := range result.Graph.Edges {
		if e.Type == "contains" {
			bases[e.From] = append(bases[e.From], dirs[e.To])
		}
	}
	exists := func(unit, ref string) bool {
		for _, base := range bases[unit] {
			name := path.Join(base, ref)
			if _, err := fs.Stat(fsys, name); ref != "" && err == nil {
				return true
			}
		}
		return false
	}
	for _, u := range result.Units {
		file := path.Join(u.Dir, "manifest.json")
		for _, r := range u.Rules {
			verified, review := len(r.Executable) > 0, false
			for _, e := range r.Executable {
				if e.Form == "human_review" {
					review = true
				} else if !exists(u.ID, e.Ref) {
					verified = false
				}
			}
			switch {
			case !verified:
				found.Add("rule_unverified", file, u.ID, r.ID)
			case review && !reviewed[logline.RuleRef(r.ID, r.Rev)]:
				found.Add("rule_pending_review", file, u.ID, r.ID)
			}
		}
	}
	return found
}

// unlinked warns about rules without markers in a node that already has code.
// Rules that only a person checks need none.
func unlinked(result repo.Result) (found diag.List) {
	tagged, implemented, dirs := map[string]bool{}, map[string]bool{}, map[string]string{}
	for _, r := range result.Trace.Rules {
		tagged[r.ID] = r.Coverage != trace.Unlinked
	}
	for _, u := range result.Units {
		dirs[u.ID] = u.Dir
	}
	for _, e := range result.Graph.Edges {
		if e.Type == "contains" && strings.HasPrefix(e.To, "engine.") {
			implemented[e.From] = true
		}
	}
	for _, u := range result.Units {
		for _, r := range u.Rules {
			onlyPeople := len(r.Executable) > 0 && !slices.ContainsFunc(r.Executable, func(e repo.Executable) bool { return e.Form != "human_review" })
			if implemented[u.ID] && !tagged[r.ID] && !onlyPeople {
				found.Add("rule_unlinked", path.Join(dirs[u.ID], "manifest.json"), u.ID, r.ID)
			}
		}
	}
	return found
}
