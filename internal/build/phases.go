package build

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/adapter"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/semantic"
)

// invariants returns the invariant rules of the engine's node, with the tags
// found in its code (src/), not in its tests.
func invariants(result repo.Result, engine *repo.Unit) []adapter.RuleRef {
	var refs []adapter.RuleRef
	for _, u := range result.Units {
		if u.Kind != "node" || !strings.HasPrefix(engine.Dir, u.Dir+"/") {
			continue
		}
		for _, r := range u.Rules {
			if r.Criticality != "invariant" {
				continue
			}
			ref := adapter.RuleRef{ID: r.ID, Locations: []adapter.Location{}}
			for _, t := range result.Trace.Tags {
				file, inside := strings.CutPrefix(t.File, engine.Dir+"/")
				if inside && t.Rule == r.ID && strings.HasPrefix(file, "src/") {
					ref.Locations = append(ref.Locations, adapter.Location{File: file, Line: t.Line})
				}
			}
			refs = append(refs, ref)
		}
	}
	return refs
}

// mutate checks that the tests notice when the code of an invariant changes.
// It only runs where the tests passed: otherwise the result would say nothing.
func (b *builder) mutate(dir string, result repo.Result) string {
	ran := false
	var found diag.List
	for _, u := range result.Units {
		passed := slices.ContainsFunc(b.report.Tests, func(t Test) bool { return t.Unit == u.ID && t.Status == Passed })
		if u.Kind != "engine" || !passed {
			continue
		}
		rules := invariants(result, u)
		if len(rules) == 0 {
			continue
		}
		ran = true
		file := path.Join(u.Dir, "manifest.json")
		request := adapter.Request{Action: "mutate", Unit: u.ID, Rules: rules}
		response, err := adapter.Call(filepath.Join(dir, filepath.FromSlash(u.Dir)), u.Adapter, request, b.timeout())
		if err != nil {
			found.Add("adapter_error", file, u.ID, err)
			continue
		}
		for _, rule := range rules {
			checked := false
			for _, m := range response.Mutants {
				if m.Rule != rule.ID {
					continue
				}
				switch m.Status {
				case "survived":
					checked = true
					found.Add("mutant_survived", file, u.ID, rule.ID, m.ID)
				case "killed":
					checked = true
				}
			}
			if !checked {
				found.Add("mutation_missing", file, u.ID, rule.ID)
			}
		}
	}
	status := b.add(Mutation, found)
	if status == Passed && !ran {
		return Skipped
	}
	return status
}

func (b *builder) semantic(dir string, result repo.Result, record semantic.Recorder) string {
	excluded := func(file string) bool {
		return slices.ContainsFunc(b.config.Semantic.Scope.Exclude, func(p string) bool { return repo.Glob(p).MatchString(file) })
	}
	out := semantic.Run(dir, result, b.timeout(), excluded, record)
	b.report.Warnings = append(b.report.Warnings, out.Warnings...)
	// Without the required variable the build fails, whatever the level.
	for _, d := range out.Blocking {
		d.Phase, d.Level = Semantic, Block
		b.report.Diagnostics = append(b.report.Diagnostics, d)
		b.report.Passed = false
	}
	if len(out.Blocking) > 0 {
		return Failed
	}
	status := b.add(Semantic, out.Findings)
	if status == Passed && out.Checked == 0 {
		return Skipped
	}
	return status
}

func (b *builder) execute(dir string, result repo.Result) string {
	timeout := b.timeout()
	var found diag.List
	ran := false
	for _, u := range result.Units {
		if u.Kind != "engine" {
			continue
		}
		test := Test{Unit: u.ID, Status: Skipped, Cases: []adapter.Case{}}
		file := path.Join(u.Dir, "manifest.json")
		if len(u.Adapter) == 0 {
			test.Reason = "engine without an adapter"
		} else if response, err := adapter.Run(filepath.Join(dir, filepath.FromSlash(u.Dir)), u.Adapter, u.ID, timeout); err != nil {
			test.Status, test.Reason = Failed, err.Error()
			found.Add("adapter_error", file, u.ID, err)
		} else {
			test.Reason = response.Skipped
			test.Cases = append(test.Cases, response.Tests...)
			for _, c := range test.Cases {
				switch c.Status {
				case adapter.Failed:
					test.Status = Failed
					found.Add("test_failed", file, u.ID, c.ID, c.Reason)
				case adapter.Passed:
					if test.Status != Failed {
						test.Status = Passed
					}
				}
			}
			if test.Status == Skipped && test.Reason == "" {
				test.Reason = skipReason(test.Cases)
			}
		}
		ran = ran || test.Status != Skipped
		b.report.Tests = append(b.report.Tests, test)
	}
	status := b.add(Executable, found)
	if status == Passed && !ran {
		return Skipped
	}
	return status
}

func skipReason(cases []adapter.Case) string {
	for _, c := range cases {
		if c.Reason != "" {
			return c.Reason
		}
	}
	return "no test executed"
}

// weigh returns the violations and, apart, the suggestions to split or merge.
func weigh(result repo.Result) (found, suggestions diag.List) {
	limits := result.Config.Limits
	rules, nodes, fanIn, fanOut := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	for _, e := range result.Graph.Edges {
		switch {
		case e.Type == "uses":
			fanOut[e.From]++
			fanIn[e.To]++
		case e.Type == "contains" && strings.HasPrefix(e.From, "domain.") && strings.HasPrefix(e.To, "node."):
			nodes[e.From]++
		}
	}
	for _, u := range result.Units {
		rules[u.ID] = len(u.Rules)
	}
	for _, u := range result.Units {
		file := path.Join(u.Dir, "manifest.json")
		for _, m := range []struct {
			code         string
			value, limit int
		}{
			{"weight_rules_per_node", rules[u.ID], limits.RulesPerNode},
			{"weight_nodes_per_domain", nodes[u.ID], limits.NodesPerDomain},
			{"weight_fan_in", fanIn[u.ID], limits.FanIn},
			{"weight_fan_out", fanOut[u.ID], limits.FanOut},
		} {
			if m.code == "weight_rules_per_node" && u.Kind != "node" {
				continue
			}
			switch {
			case m.limit <= 0 || m.value <= m.limit:
			case limits.ExtremeFactor > 0 && float64(m.value) > float64(m.limit)*limits.ExtremeFactor:
				found.Add(m.code, file, u.ID, m.value, m.limit, limits.ExtremeFactor)
			default:
				suggestions.Add("weight_suggestion", file, u.ID, strings.TrimPrefix(m.code, "weight_"), m.value, m.limit)
			}
		}
	}
	return found, suggestions
}
