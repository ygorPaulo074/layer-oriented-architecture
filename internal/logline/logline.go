// Package logline grava a trail: só acréscimo, uma linha JSON por registro, e
// quem carimba identificador, horário e identidade é o sistema.
package logline

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"arch-lod/internal/schema"
)

// Classes de registro (seção 10).
const (
	Audit       = "audit"
	Performance = "performance"
)

// Record é um registro da trail.
type Record struct {
	SchemaVersion int            `json:"schema_version"`
	ID            string         `json:"id"`
	Timestamp     string         `json:"timestamp"`
	Type          string         `json:"type"`
	Class         string         `json:"class"`
	Env           string         `json:"env"`
	Source        string         `json:"source"`
	Agent         string         `json:"agent,omitempty"`
	Identity      string         `json:"identity"` // declared | undeclared | unknown
	Corrects      string         `json:"corrects,omitempty"`
	Data          map[string]any `json:"data"`
}

// Writer grava numa pasta de trail.
type Writer struct {
	Root   string
	Agents []string         // agentes declarados no blueprint
	Now    func() time.Time // nil = relógio do sistema
}

// Nomes viram pastas: nada de separadores nem de "..".
var safeName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func (w Writer) now() time.Time {
	if w.Now != nil {
		return w.Now().UTC()
	}
	return time.Now().UTC()
}

// Stamp completa o registro com o que só o sistema define.
func (w Writer) Stamp(r Record) (Record, error) {
	now := w.now()
	r.SchemaVersion = 1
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
	// A identidade é a que foi informada; aqui só se diz se o dev a conhece.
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
		return r, fmt.Errorf("env e source precisam ser nomes simples: %q, %q", r.Env, r.Source)
	}
	return r, nil
}

// Write carimba, valida e acrescenta o registro.
func (w Writer) Write(r Record) (Record, error) {
	r, err := w.Stamp(r)
	if err != nil {
		return r, err
	}
	return r, w.Append(r)
}

// Append acrescenta um registro já carimbado.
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
	// Os efêmeros ficam em arquivo próprio, para poderem expirar sem tocar os de auditoria.
	name := r.Type + ".jsonl"
	if r.Class == Performance {
		name = r.Type + ".performance.jsonl"
	}
	dir := filepath.Join(w.Root, r.Env, r.Source, r.Timestamp[:10])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	// Uma única escrita por registro, para linhas não se misturarem.
	_, err = f.Write(append(line, '\n'))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
