// Package lock handles versioning: rule revision, bump suggestion and
// generation of lock.json, which only happens at integration.
package lock

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// Rule is what the lock keeps about a rule.
type Rule struct {
	Rev        int    `json:"revision"`
	TextHash   string `json:"text_hash"`
	Hash       string `json:"hash"` // everything but text and rev
	Visibility string `json:"visibility"`
}

// Surface is the picture of a unit at the last integration.
type Surface struct {
	Rules       map[string]Rule   `json:"rules,omitempty"`
	States      []string          `json:"states,omitempty"`
	Events      []string          `json:"events,omitempty"`
	Transitions map[string]string `json:"transitions,omitempty"`
	Limits      map[string]string `json:"limits,omitempty"`
	Data        string            `json:"data,omitempty"`
	Other       string            `json:"other"` // purpose and dependencies
}

func hash(v any) string {
	data, err := json.Marshal(v) // maps come out with sorted keys
	if err != nil {
		panic(err) // only receives serializable types
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(data))
}

func surfaceOf(fsys fs.FS, u *repo.Unit) Surface {
	s := Surface{Other: hash([]any{u.Purpose, u.Uses, u.Members}), Rules: map[string]Rule{},
		Transitions: map[string]string{}, Limits: map[string]string{}}
	for _, r := range u.Rules {
		s.Rules[r.ID] = Rule{Rev: max(r.Rev, 1), TextHash: hash(r.Text), Visibility: r.Visibility,
			Hash: hash([]any{r.Criticality, r.Events, r.Verification})}
	}
	if c := u.Catalog; c != nil {
		s.States, s.Events = c.States, c.Events
		for _, t := range c.Transitions {
			s.Transitions[t.ID] = fmt.Sprintf("%s|%s|%s|%t", t.From, t.Event, t.To, t.Allowed)
		}
		for _, l := range c.Limits {
			s.Limits[l.ID] = l.Input + "|" + l.Error
		}
	}
	if data, err := fs.ReadFile(fsys, path.Join(u.Dir, "data/schema.json")); err == nil {
		var v any
		if json.Unmarshal(schema.Clean(data), &v) == nil {
			s.Data = hash(v)
		} else {
			s.Data = hash(string(data))
		}
	}
	return s
}

// Editorial records a text correction that does not change the meaning of the rule.
type Editorial struct {
	SchemaVersion int    `json:"schema_version"`
	Rule          string `json:"rule"`
	Rev           int    `json:"rev"`
	TextHash      string `json:"text_hash"`
	Reason        string `json:"reason"`
	ApprovedBy    string `json:"approved_by"`
}

const editorialFile = "governance/decisions/editorial.jsonl"

// editorials returns the approved corrections, by rule and text hash.
func editorials(fsys fs.FS) map[[2]string]bool {
	out := map[[2]string]bool{}
	data, err := fs.ReadFile(fsys, editorialFile)
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(data), "\n") {
		value, err := schema.Parse([]byte(line))
		if err != nil || schema.Validate("editorial", value) != nil {
			continue
		}
		var e Editorial
		if json.Unmarshal([]byte(line), &e) == nil {
			out[[2]string{e.Rule, e.TextHash}] = true
		}
	}
	return out
}

func appendEditorial(dir string, e Editorial) error {
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	full := filepath.Join(dir, filepath.FromSlash(editorialFile))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(full, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	return errors.Join(err, f.Close())
}
