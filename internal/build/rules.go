package build

import (
	"io/fs"
	"path"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

// ruleStatus lists the rules nothing checks and those waiting for a person
// (section 6.1). They are notices, not violations.
func ruleStatus(fsys fs.FS, result repo.Result) (found diag.List) {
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
			case review:
				found.Add("rule_pending_review", file, u.ID, r.ID)
			}
		}
	}
	return found
}
