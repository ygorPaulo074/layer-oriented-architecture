package gov

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/lock"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// RuleSpec are the fields the developer provides; the id belongs to the tool.
type RuleSpec struct {
	Text, Criticality, Visibility, Reason string
	Form, Ref                             string // optional executable form
}

func unit(dir, id string) (*repo.Unit, error) {
	for _, u := range repo.Load(os.DirFS(dir)).Units {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, fmt.Errorf("unit %q does not exist", id)
}

// NewRule appends a rule with an id that was never used.
func NewRule(dir, unitID string, spec RuleSpec) (string, error) {
	u, err := unit(dir, unitID)
	if err != nil {
		return "", err
	}
	if u.Kind == "domain" || u.Kind == "intent" {
		return "", fmt.Errorf("a unit of type %q has no rules", u.Kind)
	}
	if spec.Text == "" || spec.Reason == "" || spec.Criticality == "" || spec.Visibility == "" {
		return "", errors.New("a rule requires text, criticality, visibility and reason")
	}
	used := lock.RuleIDs(os.DirFS(dir))
	for _, other := range repo.Load(os.DirFS(dir)).Units {
		for _, r := range other.Rules {
			used[r.ID] = true
		}
	}
	short := unitID[strings.Index(unitID, ".")+1:]
	id := ""
	for n := 1; id == "" || used[id]; n++ {
		id = fmt.Sprintf("r.%s.%d", short, n)
	}
	fields := map[string]any{"id": id, "revision": 1, "text": spec.Text, "criticality": spec.Criticality,
		"visibility": spec.Visibility, "reason": spec.Reason, "events": []string{}}
	if spec.Form != "" {
		fields["executable"] = repo.Executable{Form: spec.Form, Ref: spec.Ref}
	}
	encoded, err := json.Marshal(fields)
	if err != nil {
		return "", err
	}
	name := path.Join(u.Dir, "manifest.json")
	data, err := fs.ReadFile(os.DirFS(dir), name)
	if err != nil {
		return "", err
	}
	updated, err := lock.InsertRule(data, encoded)
	if err != nil {
		return "", err
	}
	// Only write if the manifest stays valid with the new rule.
	value, err := schema.Parse(updated)
	if err == nil {
		err = schema.Validate("manifest", value)
	}
	if err != nil {
		return "", err
	}
	return id, replaceFile(dir, name, updated)
}

// Approve records the approved baseline. It is the only path that changes state.json.
func Approve(dir, unitID, by, reason string) (Decision, error) {
	var d Decision
	u, err := unit(dir, unitID)
	if err != nil {
		return d, err
	}
	if by == "" || reason == "" {
		return d, errors.New("an approval requires who approved and the reason")
	}
	revision, err := lock.Revision(dir, unitID)
	if err != nil {
		return d, err
	}
	d, err = record(dir, Decision{Target: unitID, Decision: "baseline", Reason: reason, DecidedBy: by, Communicated: "pending"})
	if err != nil {
		return d, err
	}
	version := u.Version
	if version == "" {
		version = "0.0.0"
	}
	data, err := indented(map[string]any{"schema_version": 1, "id": unitID, "lifecycle": "approved",
		"approved": map[string]any{"version": version, "revision": revision, "decision": d.ID}})
	if err != nil {
		return d, err
	}
	return d, replaceFile(dir, path.Join(u.Dir, "state.json"), data)
}

// Entry is one changelog entry of an agent.
type Entry struct {
	SchemaVersion int      `json:"schema_version"`
	ID            string   `json:"id"`
	Agent         string   `json:"agent"`
	Changes       []string `json:"changes"`
	RulesCovered  []string `json:"rules_covered"`
	LockHashStart string   `json:"lock_hash_start"`
	LockHashEnd   string   `json:"lock_hash_end"`
	NotDone       []string `json:"not_done"`
	NotVerified   []string `json:"not_verified"`
	TaskOrigin    string   `json:"task_origin"`
	Corrects      string   `json:"corrects,omitempty"`
}

func agentFile(agent, name string) (string, error) {
	if !safeName.MatchString(agent) {
		return "", fmt.Errorf("invalid agent name: %q", agent)
	}
	return path.Join("trail/agents", agent, name), nil
}

// LockHash identifies the lock in force.
func LockHash(dir string) string {
	data, err := fs.ReadFile(os.DirFS(dir), "lock.json")
	if err != nil {
		return "no-lock"
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(data))
}

// Changelog appends an entry. The id and the final lock hash come from the system.
func Changelog(dir string, e Entry) (Entry, error) {
	name, err := agentFile(e.Agent, "changelog.jsonl")
	if err != nil {
		return e, err
	}
	old, err := fs.ReadFile(os.DirFS(dir), name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return e, err
	}
	e.SchemaVersion, e.ID = 1, fmt.Sprintf("c%d", strings.Count(string(old), "\n")+1)
	e.LockHashEnd = LockHash(dir)
	if e.LockHashStart == "" {
		e.LockHashStart = "not-provided"
	}
	if e.TaskOrigin == "" {
		e.TaskOrigin = "self_declared"
	}
	for _, list := range []*[]string{&e.Changes, &e.RulesCovered, &e.NotDone, &e.NotVerified} {
		if *list == nil {
			*list = []string{}
		}
	}
	line, err := encode("changelog-entry", e)
	if err != nil {
		return e, err
	}
	return e, appendFile(dir, name, append(line, '\n'))
}

// Diary appends free text to the diary of the agent.
func Diary(dir, agent, text string) error {
	name, err := agentFile(agent, "diary.md")
	if err != nil {
		return err
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("empty diary")
	}
	return appendFile(dir, name, []byte("## "+time.Now().UTC().Format(time.RFC3339)+"\n\n"+text+"\n\n"))
}
