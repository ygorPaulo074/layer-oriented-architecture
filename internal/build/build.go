// Package build verifies the instance in phases and applies the level chosen by
// the developer to each finding. Nothing is rejected on its own: the default is to record.
package build

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"arch-lod/internal/adapter"
	"arch-lod/internal/diag"
	"arch-lod/internal/gen"
	"arch-lod/internal/gov"
	"arch-lod/internal/lock"
	"arch-lod/internal/repo"
	"arch-lod/internal/semantic"
)

// Phases, in execution order.
const (
	State      = "state"
	Structural = "structural"
	Weight     = "weight"
	Executable = "executable"
	Mutation   = "mutation"
	Semantic   = "semantic"
)

// Status of a phase.
const (
	Passed   = "passed"
	Findings = "findings" // there are findings, none blocking
	Failed   = "failed"
	Skipped  = "skipped"
	Disabled = "disabled"
)

// Reaction levels (section 7.4).
const (
	Record = "record"
	Warn   = "warn"
	Block  = "block"
)

const defaultTimeout = 120 * time.Second

// Phase is the result of a phase.
type Phase struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// Test is the result of the tests of an engine.
type Test struct {
	Unit   string         `json:"unit"`
	Status string         `json:"status"`
	Reason string         `json:"reason,omitempty"`
	Cases  []adapter.Case `json:"cases"`
}

// Unit is the health of a unit (section 6.3).
type Unit struct {
	ID        string `json:"id"`
	Lifecycle string `json:"lifecycle"`
	Health    string `json:"health"` // unverified | verified | outdated | broken
}

// Report is the build report.
// Phase 6 (report) is the report command.
type Report struct {
	Passed      bool      `json:"passed"`
	Phases      []Phase   `json:"phases"`
	Diagnostics diag.List `json:"diagnostics"`
	Warnings    diag.List `json:"warnings"`
	Tests       []Test    `json:"tests"`
	Units       []Unit    `json:"units"`
}

var stateCodes = []string{"state_id_mismatch", "state_version_mismatch", "lock_outdated", "lock_unknown_unit"}

func phaseOf(d diag.Diagnostic) string {
	switch base := path.Base(d.Path); {
	case d.Code == "decision_missing" || strings.HasPrefix(d.Path, "governance/proposals/") || slices.Contains(stateCodes, d.Code) || base == "state.json" || base == "lock.json":
		return State
	case strings.HasPrefix(d.Code, "weight_"):
		return Weight
	}
	return Structural
}

// glob turns a pattern with * and ** into a regular expression.
func glob(pattern string) *regexp.Regexp {
	expr := regexp.QuoteMeta(pattern)
	expr = strings.NewReplacer(`\*\*/`, `(.*/)?`, `\*\*`, `.*`, `\*`, `[^/]*`, `\?`, `[^/]`).Replace(expr)
	return regexp.MustCompile("^" + expr + "$")
}

// levelOf applies the blueprint rules; the last one that matches wins.
func levelOf(levels repo.Levels, d diag.Diagnostic) string {
	level := levels.Default
	if level == "" {
		level = Record
	}
	// The developer declared the extreme limit precisely to block.
	if d.Code == "weight_extreme" {
		level = Block
	}
	for _, rule := range levels.Areas {
		if rule.Check != "" && rule.Check != d.Code && rule.Check != d.Phase {
			continue
		}
		if rule.Area != "" && !glob(rule.Area).MatchString(d.Path) {
			continue
		}
		level = rule.Level
	}
	return level
}

// unreadable means there is nothing to verify, whatever the level.
func unreadable(d diag.Diagnostic) bool {
	return d.Path == "blueprint.json" &&
		slices.Contains([]string{"blueprint_missing", "json_invalid", "file_unreadable"}, d.Code)
}

type builder struct {
	config repo.Config
	report Report
}

// add classifies the findings of a phase and tells whether any blocks.
func (b *builder) add(phase string, found diag.List) (status string) {
	status = Passed
	for _, d := range found {
		d.Phase = phase
		d.Level = levelOf(b.config.Levels, d)
		if unreadable(d) {
			d.Level = Block
		}
		switch {
		case d.Level == Block:
			status, b.report.Passed = Failed, false
		case status == Passed:
			status = Findings
		}
		b.report.Diagnostics = append(b.report.Diagnostics, d)
	}
	return status
}

// Run verifies the instance in dir. It writes nothing and never calls an AI: the
// semantic phase only reuses verdicts already recorded.
func Run(dir string) Report { return RunSemantic(dir, nil) }

// RunSemantic is Run that may call the AI; record stores each verdict at once,
// so that no cost goes unrecorded.
func RunSemantic(dir string, record semantic.Recorder) Report {
	result := repo.Load(os.DirFS(dir))
	b := &builder{config: result.Config, report: Report{
		Passed: true, Diagnostics: diag.List{}, Warnings: result.Warnings, Tests: []Test{}, Units: []Unit{},
	}}
	failFast := b.config.Build.FailFast == nil || *b.config.Build.FailFast

	byPhase := map[string]diag.List{}
	for _, d := range result.Diagnostics {
		p := phaseOf(d)
		byPhase[p] = append(byPhase[p], d)
	}
	byPhase[Weight] = weigh(result)
	// The compatibility window is the only place that reads the clock, and it only warns.
	for _, d := range lock.Check(os.DirFS(dir), result.Units, time.Now()) {
		if d.Code == "compat_expired" {
			b.report.Warnings = append(b.report.Warnings, d)
		} else {
			byPhase[State] = append(byPhase[State], d)
		}
	}
	byPhase[Structural] = append(byPhase[Structural], gen.Check(os.DirFS(dir), result.Units)...)

	byPhase[State] = append(byPhase[State], gov.Check(os.DirFS(dir))...)
	// Decisions of the master AI not yet seen by the developer head the warnings.
	unseen := diag.List{}
	for _, d := range gov.Pending(os.DirFS(dir)) {
		unseen.Add("decision_uncommunicated", "", "", d.ID, d.Decision, d.Reason)
	}
	b.report.Warnings = append(unseen, b.report.Warnings...)

	ids := []string{State, Structural, Weight, Executable, Mutation}
	if b.config.Semantic.Enabled {
		ids = append(ids, Semantic)
	}
	for _, id := range ids {
		var status string
		switch {
		case slices.Contains(b.config.Build.DisabledPhases, id) && !slices.ContainsFunc(byPhase[id], unreadable):
			status = Disabled
		// State and structure were read together: hiding one of them would not help.
		case failFast && !b.report.Passed && (id == Weight || id == Executable || id == Mutation || id == Semantic):
			status = Skipped
		case id == Executable:
			status = b.execute(dir, result)
		case id == Mutation:
			status = b.mutate(dir, result)
		case id == Semantic:
			status = b.semantic(dir, result, record)
		default:
			status = b.add(id, byPhase[id])
		}
		b.report.Phases = append(b.report.Phases, Phase{id, status})
	}

	if result.Approved == 0 {
		b.report.Warnings.Add("nothing_approved", "", "")
	}
	b.report.Units = health(result, b.report)
	b.report.Diagnostics.Sort()
	return b.report
}

func (b *builder) timeout() time.Duration {
	if s := b.config.Build.TestTimeoutSeconds; s > 0 {
		return time.Duration(s) * time.Second
	}
	return defaultTimeout
}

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
	var found diag.List
	ran := false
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
		return slices.ContainsFunc(b.config.Semantic.Scope.Exclude, func(p string) bool { return glob(p).MatchString(file) })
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

// weigh suggests splitting units that are too large, according to the declared limits.
func weigh(result repo.Result) diag.List {
	limits := result.Config.Limits
	var found diag.List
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
			if m.limit > 0 && m.value > m.limit {
				found.Add(m.code, file, u.ID, m.value, m.limit)
			}
			if limits.Extreme > 0 && m.value > limits.Extreme {
				found.Add("weight_extreme", file, u.ID, m.value, limits.Extreme)
			}
		}
	}
	return found
}

func health(result repo.Result, report Report) []Unit {
	broken, outdated, verified := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, d := range report.Diagnostics {
		switch {
		case d.Phase == Weight:
		case d.Code == "tag_rev_mismatch" || d.Code == "state_version_mismatch" || d.Code == "lock_outdated" || d.Code == "scenarios_outdated" ||
			d.Code == "rule_rev_stale" || d.Code == "version_bump_insufficient":
			outdated[d.Unit] = true
		default:
			broken[d.Unit] = true
		}
	}
	for _, t := range report.Tests {
		verified[t.Unit] = t.Status == Passed && !slices.ContainsFunc(t.Cases, func(c adapter.Case) bool { return c.Status != adapter.Passed })
	}
	// A node is verified when it has engines and all of them are verified.
	engines := map[string][]string{}
	for _, e := range result.Graph.Edges {
		if e.Type == "contains" && strings.HasPrefix(e.To, "engine.") {
			engines[e.From] = append(engines[e.From], e.To)
		}
	}
	for node, list := range engines {
		verified[node] = !slices.ContainsFunc(list, func(id string) bool { return !verified[id] })
	}
	units := []Unit{}
	for _, u := range result.Units {
		state := "unverified"
		switch {
		case broken[u.ID]:
			state = "broken"
		case outdated[u.ID]:
			state = "outdated"
		case verified[u.ID]:
			state = "verified"
		}
		units = append(units, Unit{u.ID, u.Lifecycle, state})
	}
	slices.SortFunc(units, func(a, b Unit) int { return strings.Compare(a.ID, b.ID) })
	return units
}
