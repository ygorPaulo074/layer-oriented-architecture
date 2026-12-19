// Package semantic is phase 5: it asks an AI, through an adapter, whether code and
// tests satisfy the meaning of each rule. The tool contains no AI.
package semantic

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/adapter"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

// Kind identifies the verdicts in the trail.
const Kind = "semantic_verdict"

const fileLimit = 64 << 10

// Verdict is the verdict of one rule, as stored in the trail.
type Verdict struct {
	Rule          string  `json:"rule"`
	Unit          string  `json:"unit"`
	Verdict       string  `json:"verdict"`
	Justification string  `json:"justification"`
	Model         string  `json:"model"`
	InputHash     string  `json:"input_hash"`
	Cost          float64 `json:"cost"` // zero when the adapter does not report it
	Size          int     `json:"size"` // bytes sent
}

// Recorder stores a verdict. Without it, no AI is called.
type Recorder func(Verdict) error

// Outcome separates what goes through reaction levels from mere warnings.
type Outcome struct {
	Findings, Blocking, Warnings diag.List
	Checked                      int // rules with a verdict, new or reused
}

// history reads the verdicts already paid for: they are the cache and count in the month.
func history(dir string, config repo.Config, now time.Time) (map[string]Verdict, float64) {
	seen, month := map[string]Verdict{}, 0.0
	writers, _, err := logline.Writers(dir, config)
	if err != nil || len(writers) == 0 {
		return seen, 0
	}
	logline.Read(writers[0].Root, func(r logline.Record) {
		if r.Data["kind"] != Kind {
			return
		}
		data, _ := json.Marshal(r.Data)
		var v Verdict
		if json.Unmarshal(data, &v) != nil {
			return
		}
		seen[v.Rule+" "+v.InputHash] = v
		if strings.HasPrefix(fmt.Sprint(r.Timestamp), now.UTC().Format("2006-01")) {
			month += price(v.Cost)
		}
	})
	return seen, month
}

// price is what the call takes from the budget; without a reported cost, it counts 1.
func price(cost float64) float64 {
	if cost > 0 {
		return cost
	}
	return 1
}

// inputs gathers the files tagged with the rule, inside the node.
func inputs(fsys fs.FS, result repo.Result, node *repo.Unit, rule string, excluded func(string) bool) (code, tests []adapter.Source) {
	seen := map[string]bool{}
	for _, t := range result.Trace.Tags {
		inside, found := strings.CutPrefix(t.File, node.Dir+"/engine/")
		if !found || t.Rule != rule || seen[t.File] || excluded(t.File) {
			continue
		}
		seen[t.File] = true
		data, err := fs.ReadFile(fsys, t.File)
		if err != nil {
			continue
		}
		source := adapter.Source{Path: t.File, Content: string(data[:min(len(data), fileLimit)])}
		if _, file, _ := strings.Cut(inside, "/"); strings.HasPrefix(file, "src/") {
			code = append(code, source)
		} else {
			tests = append(tests, source)
		}
	}
	order := func(a, b adapter.Source) int { return strings.Compare(a.Path, b.Path) }
	slices.SortFunc(code, order)
	slices.SortFunc(tests, order)
	return code, tests
}

// Run verifies the rules in scope. excluded says whether a path was left out.
func Run(dir string, result repo.Result, timeout time.Duration, excluded func(string) bool, record Recorder) Outcome {
	var out Outcome
	config := result.Config.Semantic
	method := config.Connection.Method
	if method == "" {
		method = "client"
	}
	secret := ""
	if method == "env" {
		if secret = os.Getenv(config.Connection.Variable); secret == "" {
			out.Blocking.Add("semantic_variable_missing", "blueprint.json", "", config.Connection.Variable)
			return out
		}
	}
	if method != "local" {
		out.Warnings.Add("semantic_privacy", "", "")
	}
	// The key is never printed or stored, even if the adapter returns it.
	clean := func(s string) string {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "***")
		}
		return s
	}
	criticality := config.Scope.Criticality
	if len(criticality) == 0 {
		criticality = []string{"invariant"}
	}
	fsys := os.DirFS(dir)
	now := time.Now()
	cache, month := history(dir, result.Config, now)
	run := 0.0
	over := func(limit *float64, spent float64) bool { return limit != nil && spent >= *limit }

	for _, u := range result.Units {
		file := path.Join(u.Dir, "manifest.json")
		if u.Kind != "node" || excluded(file) {
			continue
		}
		for _, r := range u.Rules {
			if !slices.Contains(criticality, r.Criticality) {
				continue
			}
			skip := func(reason string) { out.Warnings.Add("semantic_skipped", file, u.ID, r.ID, clean(reason)) }
			code, tests := inputs(fsys, result, u, r.ID, excluded)
			if len(code) == 0 {
				skip("no linked code")
				continue
			}
			judge := adapter.Judge{Rule: r.ID, Text: r.Text, Reason: r.Reason, Code: code, Tests: tests}
			data, _ := json.Marshal(judge)
			hash := fmt.Sprintf("%x", sha256.Sum256(data))
			verdict, reused := cache[r.ID+" "+hash]
			if !reused {
				switch {
				case record == nil:
					skip("no verdict yet; run build")
					continue
				case len(config.Adapter) == 0:
					skip("no adapter in semantic.adapter")
					continue
				case over(config.Budget.PerRun, run) || over(config.Budget.PerMonth, month):
					skip("budget")
					continue
				}
				response, err := adapter.Call(dir, config.Adapter, adapter.Request{Action: "judge", Unit: u.ID, Judge: &judge,
					Method: method, Client: config.Connection.Client, Variable: config.Connection.Variable}, timeout)
				if err != nil {
					skip(err.Error())
					continue
				}
				if !slices.Contains([]string{"consistent", "inconsistent", "unclear"}, response.Verdict) {
					skip(response.Skipped + " " + response.Verdict)
					continue
				}
				verdict = Verdict{Rule: r.ID, Unit: u.ID, Verdict: response.Verdict, Justification: clean(response.Justification),
					Model: clean(response.Model), InputHash: hash, Size: len(data)}
				if response.Cost != nil {
					verdict.Cost = *response.Cost
				}
				run += price(verdict.Cost)
				month += price(verdict.Cost)
				if err := record(verdict); err != nil {
					out.Warnings.Add("semantic_skipped", file, u.ID, r.ID, clean(err.Error()))
				}
			}
			out.Checked++
			switch verdict.Verdict {
			case "inconsistent":
				out.Findings.Add("semantic_inconsistent", file, u.ID, r.ID, verdict.Justification)
			case "unclear":
				out.Warnings.Add("semantic_unclear", file, u.ID, r.ID, verdict.Justification)
			}
		}
	}
	return out
}
