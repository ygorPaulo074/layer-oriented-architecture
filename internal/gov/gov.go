// Package gov handles governance: new rules, proposals, decisions, approval,
// changelog and diary. History only grows.
package gov

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

const (
	proposalDir  = "governance/proposals"
	decisionFile = "governance/decisions/decisions.jsonl"
)

// File is a file the proposal wants to write.
type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Proposal is a change requested by an agent.
type Proposal struct {
	SchemaVersion int    `json:"schema_version"`
	ID            string `json:"id"`
	Status        string `json:"status"` // open | approved | rejected
	Author        string `json:"author"`
	Target        string `json:"target,omitempty"`
	Summary       string `json:"summary"`
	Reason        string `json:"reason"`
	Files         []File `json:"files,omitempty"`
}

// Decision is one line of the decision history.
type Decision struct {
	SchemaVersion int    `json:"schema_version"`
	ID            string `json:"id"`
	Proposal      string `json:"proposal,omitempty"`
	Target        string `json:"target,omitempty"`
	Decision      string `json:"outcome"` // approved | rejected | reverted | baseline
	Reason        string `json:"reason"`
	DecidedBy     string `json:"decided_by"`
	Communicated  string `json:"communicated_to_dev"`
	Corrects      string `json:"corrects,omitempty"`
	Timestamp     string `json:"ts"`
}

// encode validates the value against the schema before writing it.
func encode(kind string, v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	value, err := schema.Parse(data)
	if err == nil {
		err = schema.Validate(kind, value)
	}
	return data, err
}

// appendFile appends at the end, never rewriting what exists.
func appendFile(dir, name string, data []byte) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

// replaceFile writes inside the project; os.Root prevents leaving it through links.
func replaceFile(dir, name string, data []byte) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	return root.WriteFile(name, data, 0o644)
}

func indented(v any) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	return append(data, '\n'), err
}

// Decisions reads the history, in the order it was written.
func Decisions(fsys fs.FS) []Decision {
	out := []Decision{}
	data, err := fs.ReadFile(fsys, decisionFile)
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(data), "\n") {
		var d Decision
		if json.Unmarshal([]byte(line), &d) == nil && d.ID != "" {
			out = append(out, d)
		}
	}
	return out
}

func record(dir string, d Decision) (Decision, error) {
	d.SchemaVersion = 1
	d.ID = fmt.Sprintf("dec.%04d", len(Decisions(os.DirFS(dir)))+1)
	d.Timestamp = time.Now().UTC().Format("2006-01-02T15:04:05Z")
	line, err := encode("decision", d)
	if err != nil {
		return d, err
	}
	return d, appendFile(dir, decisionFile, append(line, '\n'))
}

func proposals(fsys fs.FS) []Proposal {
	var out []Proposal
	files, _ := fs.Glob(fsys, proposalDir+"/*.json")
	for _, name := range files {
		var p Proposal
		if data, err := fs.ReadFile(fsys, name); err == nil && json.Unmarshal(schema.Clean(data), &p) == nil {
			out = append(out, p)
		}
	}
	return out
}

// Open lists the pending proposals: the master AI calls it when starting a cycle.
func Open(dir string) []Proposal {
	out := []Proposal{}
	for _, p := range proposals(os.DirFS(dir)) {
		if p.Status == "open" {
			out = append(out, p)
		}
	}
	return out
}

var safeName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// allowed refuses paths outside the project and those that hold history.
func allowed(dir, name string) error {
	if !filepath.IsLocal(name) || path.Clean(name) != name || strings.ContainsAny(name, `\:`) {
		return fmt.Errorf("invalid path in the proposal: %q", name)
	}
	protected := []string{".git", "trail", "governance/decisions", "governance/proposals"}
	for _, d := range repo.Load(os.DirFS(dir)).Config.Trail.Destinations {
		if d.Path != "" {
			protected = append(protected, path.Clean(d.Path))
		}
	}
	lower := strings.ToLower(name)
	for _, p := range protected {
		p = strings.ToLower(p)
		if lower == p || strings.HasPrefix(lower, p+"/") {
			return fmt.Errorf("proposals do not write to history: %q", name)
		}
	}
	return nil
}

// Propose records an open proposal.
func Propose(dir string, p Proposal) (Proposal, error) {
	for _, f := range p.Files {
		if err := allowed(dir, f.Path); err != nil {
			return p, err
		}
	}
	n := 1
	for ; ; n++ {
		_, err := os.Stat(filepath.Join(dir, proposalDir, fmt.Sprintf("prop.%04d.json", n)))
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return p, err
		}
	}
	p.SchemaVersion, p.ID, p.Status = 1, fmt.Sprintf("prop.%04d", n), "open"
	if _, err := encode("proposal", p); err != nil {
		return p, err
	}
	data, err := indented(p)
	if err != nil {
		return p, err
	}
	return p, replaceFile(dir, path.Join(proposalDir, p.ID+".json"), data)
}

// Decide approves or rejects. The decision line is written first: without it
// nothing is applied.
func Decide(dir, id, verdict, by, reason string) (Decision, error) {
	var d Decision
	all := proposals(os.DirFS(dir))
	i := slices.IndexFunc(all, func(p Proposal) bool { return p.ID == id })
	if i < 0 || !safeName.MatchString(id) {
		return d, fmt.Errorf("proposal %q does not exist", id)
	}
	p := all[i]
	if p.Status != "open" {
		return d, fmt.Errorf("proposal %s is already %q", id, p.Status)
	}
	if by == "" || reason == "" {
		return d, errors.New("a decision requires who decided and the reason")
	}
	// The file may have been edited after it was created.
	for _, f := range p.Files {
		if err := allowed(dir, f.Path); err != nil {
			return d, err
		}
	}
	d, err := record(dir, Decision{Proposal: id, Target: p.Target, Decision: verdict, Reason: reason, DecidedBy: by, Communicated: "pending"})
	if err != nil {
		return d, err
	}
	if verdict == "approved" {
		for _, f := range p.Files {
			if err := replaceFile(dir, f.Path, []byte(f.Content)); err != nil {
				return d, err
			}
		}
	}
	p.Status = verdict
	data, err := indented(p)
	if err != nil {
		return d, err
	}
	return d, replaceFile(dir, path.Join(proposalDir, id+".json"), data)
}

func find(dir, id string) (Decision, error) {
	for _, d := range Decisions(os.DirFS(dir)) {
		if d.ID == id {
			return d, nil
		}
	}
	return Decision{}, fmt.Errorf("decision %q does not exist", id)
}

// Acknowledge marks the decision as communicated or acknowledged, with a new line.
func Acknowledge(dir, id, state string) (Decision, error) {
	d, err := find(dir, id)
	if err != nil {
		return d, err
	}
	d.Corrects, d.Communicated = id, state
	return record(dir, d)
}

// Revert records the reversal as a new decision. It does not undo files.
func Revert(dir, id, by, reason string) (Decision, error) {
	d, err := find(dir, id)
	if err != nil {
		return d, err
	}
	if by == "" || reason == "" {
		return d, errors.New("a reversal requires who decided and the reason")
	}
	d.Corrects, d.Decision, d.DecidedBy, d.Reason, d.Communicated = id, "reverted", by, reason, "pending"
	return record(dir, d)
}

// Pending returns the decisions of the master AI the developer has not seen.
func Pending(fsys fs.FS) []Decision {
	all := Decisions(fsys)
	out := []Decision{}
	for _, d := range all {
		// "Acknowledged" lines repeat the decision they correct; they are not new decisions.
		if d.DecidedBy != "master-ai" || (d.Corrects != "" && d.Decision != "reverted") {
			continue
		}
		state := d.Communicated
		for _, later := range all {
			if later.Corrects == d.ID && later.Decision == d.Decision {
				state = later.Communicated
			}
		}
		if state == "pending" {
			out = append(out, d)
		}
	}
	return out
}

// Uncommunicated is Pending over the instance in dir.
func Uncommunicated(dir string) []Decision { return Pending(os.DirFS(dir)) }

// Check flags a decided proposal without a decision line.
func Check(fsys fs.FS) diag.List {
	var found diag.List
	decisions := Decisions(fsys)
	files, _ := fs.Glob(fsys, proposalDir+"/*.json")
	for _, name := range files {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			found.Add("file_unreadable", name, "", err)
			continue
		}
		value, err := schema.Parse(data)
		if err != nil {
			found.Add("json_invalid", name, "", err)
			continue
		}
		if err := schema.Validate("proposal", value); err != nil {
			found.Add("schema_invalid", name, "", err)
			continue
		}
		var p Proposal
		if json.Unmarshal(schema.Clean(data), &p) != nil || p.Status == "open" {
			continue
		}
		if !slices.ContainsFunc(decisions, func(d Decision) bool { return d.Proposal == p.ID && d.Decision == p.Status }) {
			found.Add("decision_missing", name, "", p.ID, p.Status)
		}
	}
	return found
}
