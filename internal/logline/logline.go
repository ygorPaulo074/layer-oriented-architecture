// Package logline writes the trail: append only, one JSON line per record, and
// the system stamps id, time and identity.
package logline

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/chain"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// Record classes (chapter 12).
const (
	Audit       = "audit"
	Performance = "performance"
)

// Schema is the version of the record format (Appendix B).
const Schema = "trail/1.0"

// Record is one trail record.
type Record struct {
	Schema    string            `json:"schema"`
	Class     string            `json:"class"`
	Type      string            `json:"type"`
	ID        string            `json:"id"`
	Trace     string            `json:"trace,omitempty"`
	Timestamp string            `json:"ts"`
	Duration  *int              `json:"duration_ms,omitempty"`
	Env       string            `json:"environment"`
	Source    string            `json:"unit"`
	Rules     []string          `json:"rules,omitempty"`
	Events    []string          `json:"events,omitempty"`
	Versions  map[string]string `json:"versions,omitempty"`
	Input     any               `json:"input,omitempty"`
	Output    any               `json:"output,omitempty"`
	Agent     string            `json:"agent,omitempty"`
	Identity  string            `json:"identity"` // declared | undeclared | unknown
	Corrects  string            `json:"corrects,omitempty"`
	Data      map[string]any    `json:"data"`
}

// Writer writes into a trail folder.
type Writer struct {
	Root   string
	Agents []string         // agents declared in the blueprint
	Now    func() time.Time // nil = system clock
}

// Names become folders: no separators and no "..".
var safeName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func (w Writer) now() time.Time {
	if w.Now != nil {
		return w.Now().UTC()
	}
	return time.Now().UTC()
}

// Stamp completes the record with what only the system defines.
func (w Writer) Stamp(r Record) (Record, error) {
	now := w.now()
	r.Schema = Schema
	if r.ID == "" {
		random := make([]byte, 8)
		rand.Read(random)
		r.ID = fmt.Sprintf("%x-%x", now.UnixNano(), random)
	}
	r.Timestamp = now.Format(time.RFC3339Nano)
	if r.Class == "" {
		r.Class = Audit
		if r.Type == "metric" {
			r.Class = Performance
		}
	}
	// The identity is the one given; here we only say whether the developer knows it.
	switch {
	case r.Agent == "":
		r.Identity = "unknown"
	case slices.Contains(w.Agents, r.Agent):
		r.Identity = "declared"
	default:
		r.Identity = "undeclared"
	}
	if r.Data == nil {
		r.Data = map[string]any{}
	}
	if !safeName.MatchString(r.Env) || !safeName.MatchString(r.Source) || r.Env == "agents" {
		return r, fmt.Errorf("env and source must be simple names: %q, %q", r.Env, r.Source)
	}
	return r, nil
}

// Write stamps, validates and appends the record.
func (w Writer) Write(r Record) (Record, error) {
	r, err := w.Stamp(r)
	if err != nil {
		return r, err
	}
	return r, w.Append(r)
}

// Append appends an already stamped record.
func (w Writer) Append(r Record) error {
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	value, err := schema.Parse(line)
	if err == nil {
		err = schema.Validate("trail-record", value)
	}
	if err != nil {
		return err
	}
	// Ephemeral records go to their own file, so they can expire without touching audit ones.
	name := r.Type + ".jsonl"
	if r.Class == Performance {
		name = r.Type + ".performance.jsonl"
	}
	return chain.Append(filepath.Join(w.Root, r.Env, r.Source, r.Timestamp[:10], name), r)
}
