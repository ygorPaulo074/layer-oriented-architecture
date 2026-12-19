package repo

import (
	"cmp"
	"io/fs"
	"path"
	"regexp"
	"slices"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/trace"
)

// RuleCoverage says whether a rule has any link to code.
type RuleCoverage struct {
	ID       string `json:"id"`
	Rev      int    `json:"rev"`
	Unit     string `json:"unit"`
	Coverage string `json:"coverage"` // weak | none
}

// Trace is the link between rules and code.
type Trace struct {
	Tags     []trace.Tag    `json:"tags"`
	Rules    []RuleCoverage `json:"rules"`
	Exported []trace.Rule   `json:"-"`
}

// unitOf returns the closest unit that contains the file.
func unitOf(byDir map[string]string, file string) string {
	for dir := path.Dir(file); dir != "."; dir = path.Dir(dir) {
		if id, found := byDir[dir]; found {
			return id
		}
	}
	return ""
}

func (l *loader) checkTags(bp blueprint) Trace {
	out := Trace{Tags: []trace.Tag{}, Rules: []RuleCoverage{}}
	byDir := map[string]string{}
	rules := map[string]trace.Rule{}
	for id, u := range l.units {
		byDir[u.Dir] = id
		for _, r := range u.Rules {
			// A rule without "revision" is at the first one.
			rules[r.ID] = trace.Rule{ID: r.ID, Rev: max(r.Rev, 1), Text: r.Text, Unit: id}
		}
	}
	for _, r := range rules {
		out.Exported = append(out.Exported, r)
	}
	slices.SortFunc(out.Exported, func(a, b trace.Rule) int { return cmp.Compare(a.ID, b.ID) })

	// Invalid markers were already flagged in the blueprint: without them there is no scan.
	var markers trace.Markers
	compile := func(name string, groups ...string) *regexp.Regexp {
		re, err := regexp.Compile(bp.Markers[name])
		if err != nil || bp.Markers[name] == "" {
			return nil
		}
		for _, g := range groups {
			if re.SubexpIndex(g) < 0 {
				return nil
			}
		}
		return re
	}
	markers.Rule, markers.Header = compile("rule", "id", "rev"), compile("file_header", "id")
	var tags []trace.Tag
	var headers []trace.Header
	if markers.Rule != nil {
		var err error
		tags, headers, err = trace.Scan(l.fsys, markers)
		if err != nil {
			l.diags.Add("file_unreadable", "core", "", err)
		}
	}

	linked := map[string]bool{}
	for _, t := range tags {
		t.Unit, t.Strength = unitOf(byDir, t.File), trace.Weak
		rule, found := rules[t.Rule]
		switch {
		case !found:
			l.diags.Add("tag_orphan", t.File, t.Unit, t.Line, t.Rule)
		case t.Rev != rule.Rev:
			l.diags.Add("tag_rev_mismatch", t.File, t.Unit, t.Line, t.Rule, t.Rev, rule.Rev)
		default:
			linked[t.Rule] = true
		}
		out.Tags = append(out.Tags, t)
	}
	for _, h := range headers {
		if unit := unitOf(byDir, h.File); h.ID != unit {
			l.diags.Add("header_mismatch", h.File, unit, h.Line, h.ID, unit)
		}
	}
	for _, r := range out.Exported {
		coverage := trace.Unlinked
		if linked[r.ID] {
			coverage = trace.Weak
		}
		out.Rules = append(out.Rules, RuleCoverage{r.ID, r.Rev, r.Unit, coverage})
	}
	return out
}

// checkSatellites flags those found by convention and not declared.
func (l *loader) checkSatellites() {
	const root = "periphery/satellites"
	entries, err := fs.ReadDir(l.fsys, root)
	if err != nil {
		return // no satellites
	}
	for _, e := range entries {
		dir := path.Join(root, e.Name())
		if !e.IsDir() {
			continue
		}
		if _, err := fs.Stat(l.fsys, path.Join(dir, "manifest.json")); err != nil {
			l.warnings.Add("satellite_undeclared", dir, "")
		}
	}
}
