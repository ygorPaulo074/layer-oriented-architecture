// Package build verifies the instance in phases and applies the level chosen by
// the developer to each finding. Nothing is rejected on its own: the default is to record.
package build

import (
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/adapter"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/gen"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/gov"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/lock"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/semantic"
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

type builder struct {
	config repo.Config
	report Report
}

// add classifies the findings of a phase and tells whether any blocks.
func (b *builder) add(phase string, found diag.List) (status string) {
	status = Passed
	for _, d := range found {
		d.Phase = phase
		d.Level = LevelOf(b.config.Reactions, d)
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
	var suggestions diag.List
	byPhase[Weight], suggestions = weigh(result)
	if !slices.Contains(b.config.Build.DisabledPhases, Weight) {
		b.report.Warnings = append(b.report.Warnings, suggestions...)
	}
	// The compatibility window is the only place that reads the clock, and it only warns.
	for _, d := range lock.Check(os.DirFS(dir), result.Units, time.Now()) {
		if d.Code == "compat_expired" {
			b.report.Warnings = append(b.report.Warnings, d)
		} else {
			byPhase[State] = append(byPhase[State], d)
		}
	}
	byPhase[Structural] = append(byPhase[Structural], gen.Check(os.DirFS(dir), result.Units)...)
	byPhase[Structural] = append(byPhase[Structural], unacknowledged(b.config.AcknowledgedExternals, result.Units)...)

	byPhase[State] = append(byPhase[State], gov.Check(os.DirFS(dir))...)
	broken, unavailable := integrity(os.DirFS(dir), b.config)
	byPhase[State] = append(byPhase[State], broken...)
	b.report.Warnings = append(b.report.Warnings, unavailable...)
	// Decisions of the master AI not yet seen by the developer head the warnings.
	unseen := diag.List{}
	for _, d := range gov.Pending(os.DirFS(dir)) {
		unseen.Add("decision_uncommunicated", "", "", d.ID, d.Decision, d.Reason)
	}
	b.report.Warnings = append(unseen, b.report.Warnings...)

	reviewed := map[string]bool{}
	for _, folder := range b.config.TrailFolders() {
		logline.Reviewed(filepath.Join(dir, filepath.FromSlash(folder)), reviewed)
	}
	notices := ruleStatus(os.DirFS(dir), result, reviewed)
	b.report.Warnings = append(b.report.Warnings, notices...)
	b.report.Warnings = append(b.report.Warnings, unlinked(result)...)

	ids := []string{State, Structural, Weight, Executable, Mutation}
	if b.config.Semantic.Enabled {
		ids = append(ids, Semantic)
	}
	for _, id := range ids {
		var status string
		switch {
		case slices.Contains(b.config.Build.DisabledPhases, id) && !slices.ContainsFunc(byPhase[id], mandatory):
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
	b.report.Units = health(result, b.report, notices)
	b.report.Diagnostics.Sort()
	return b.report
}

func (b *builder) timeout() time.Duration {
	if s := b.config.Build.TestTimeoutSeconds; s > 0 {
		return time.Duration(s) * time.Second
	}
	return defaultTimeout
}
