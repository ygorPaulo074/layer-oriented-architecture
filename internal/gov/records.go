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

	"arch-lod/internal/lock"
	"arch-lod/internal/repo"
	"arch-lod/internal/schema"
)

// RuleSpec são os campos que o dev informa; o id é da ferramenta.
type RuleSpec struct {
	Text, Criticality, Visibility, Reason string
}

func unit(dir, id string) (*repo.Unit, error) {
	for _, u := range repo.Load(os.DirFS(dir)).Units {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, fmt.Errorf("unidade %q não existe", id)
}

// NewRule acrescenta uma regra com um id que nunca foi usado.
func NewRule(dir, unitID string, spec RuleSpec) (string, error) {
	u, err := unit(dir, unitID)
	if err != nil {
		return "", err
	}
	if u.Kind == "domain" || u.Kind == "intent" {
		return "", fmt.Errorf("uma unidade do tipo %q não tem regras", u.Kind)
	}
	if spec.Text == "" || spec.Reason == "" || spec.Criticality == "" || spec.Visibility == "" {
		return "", errors.New("regra exige texto, criticidade, visibilidade e motivo")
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
	encoded, err := json.Marshal(map[string]any{"id": id, "rev": 1, "text": spec.Text, "criticality": spec.Criticality,
		"visibility": spec.Visibility, "reason": spec.Reason, "events": []string{}, "verification": []string{"scenarios"}})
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
	// Só grava se o manifesto continuar válido com a regra nova.
	value, err := schema.Parse(updated)
	if err == nil {
		err = schema.Validate("manifest", value)
	}
	if err != nil {
		return "", err
	}
	return id, replaceFile(dir, name, updated)
}

// Approve grava a baseline aprovada. É o único caminho que muda o state.json.
func Approve(dir, unitID, by, reason string) (Decision, error) {
	var d Decision
	u, err := unit(dir, unitID)
	if err != nil {
		return d, err
	}
	if by == "" || reason == "" {
		return d, errors.New("aprovação exige quem aprovou e o motivo")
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

// Entry é uma entrada do changelog de um agente.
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
		return "", fmt.Errorf("nome de agente inválido: %q", agent)
	}
	return path.Join("trail/agents", agent, name), nil
}

// LockHash identifica o lock em vigor.
func LockHash(dir string) string {
	data, err := fs.ReadFile(os.DirFS(dir), "lock.json")
	if err != nil {
		return "sem-lock"
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(data))
}

// Changelog acrescenta uma entrada. Id e hash final do lock são do sistema.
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
		e.LockHashStart = "nao-informado"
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

// Diary acrescenta texto livre ao diário do agente.
func Diary(dir, agent, text string) error {
	name, err := agentFile(agent, "diary.md")
	if err != nil {
		return err
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("diário vazio")
	}
	return appendFile(dir, name, []byte("## "+time.Now().UTC().Format(time.RFC3339)+"\n\n"+text+"\n\n"))
}
