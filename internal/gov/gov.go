// Package gov cuida da governança: regras novas, propostas, decisões,
// aprovação, changelog e diário. Histórico só cresce.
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

	"arch-lod/internal/diag"
	"arch-lod/internal/repo"
	"arch-lod/internal/schema"
)

const (
	proposalDir  = "governance/proposals"
	decisionFile = "governance/decisions/decisions.jsonl"
)

// File é um arquivo que a proposta quer gravar.
type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Proposal é uma mudança pedida por um agente.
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

// Decision é uma linha do histórico de decisões.
type Decision struct {
	SchemaVersion int    `json:"schema_version"`
	ID            string `json:"id"`
	Proposal      string `json:"proposal,omitempty"`
	Target        string `json:"target,omitempty"`
	Decision      string `json:"decision"` // approved | rejected | reverted | baseline
	Reason        string `json:"reason"`
	DecidedBy     string `json:"decided_by"`
	Communicated  string `json:"communicated_to_dev"`
	Corrects      string `json:"corrects,omitempty"`
}

// encode valida o valor contra o schema antes de gravá-lo.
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

// appendFile acrescenta ao final, sem nunca reescrever o que existe.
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

// replaceFile grava dentro do projeto; os.Root impede sair dele por atalhos.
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

// Decisions lê o histórico, na ordem em que foi escrito.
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
	d.ID = fmt.Sprintf("d%d", len(Decisions(os.DirFS(dir)))+1)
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

// Open lista as propostas pendentes: a IA mestre a chama ao iniciar o ciclo.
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

// allowed recusa caminhos fora do projeto e os que guardam histórico.
func allowed(dir, name string) error {
	if !filepath.IsLocal(name) || path.Clean(name) != name || strings.ContainsAny(name, `\:`) {
		return fmt.Errorf("caminho inválido na proposta: %q", name)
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
			return fmt.Errorf("propostas não escrevem no histórico: %q", name)
		}
	}
	return nil
}

// Propose registra uma proposta aberta.
func Propose(dir string, p Proposal) (Proposal, error) {
	for _, f := range p.Files {
		if err := allowed(dir, f.Path); err != nil {
			return p, err
		}
	}
	n := 1
	for ; ; n++ {
		_, err := os.Stat(filepath.Join(dir, proposalDir, fmt.Sprintf("p%d.json", n)))
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return p, err
		}
	}
	p.SchemaVersion, p.ID, p.Status = 1, fmt.Sprintf("p%d", n), "open"
	if _, err := encode("proposal", p); err != nil {
		return p, err
	}
	data, err := indented(p)
	if err != nil {
		return p, err
	}
	return p, replaceFile(dir, path.Join(proposalDir, p.ID+".json"), data)
}

// Decide aprova ou rejeita. A linha de decisão é gravada primeiro: sem ela
// nada é aplicado.
func Decide(dir, id, verdict, by, reason string) (Decision, error) {
	var d Decision
	all := proposals(os.DirFS(dir))
	i := slices.IndexFunc(all, func(p Proposal) bool { return p.ID == id })
	if i < 0 || !safeName.MatchString(id) {
		return d, fmt.Errorf("proposta %q não existe", id)
	}
	p := all[i]
	if p.Status != "open" {
		return d, fmt.Errorf("proposta %s já está %q", id, p.Status)
	}
	if by == "" || reason == "" {
		return d, errors.New("decisão exige quem decidiu e o motivo")
	}
	// O arquivo pode ter sido editado depois de criado.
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
	return Decision{}, fmt.Errorf("decisão %q não existe", id)
}

// Acknowledge marca a decisão como comunicada ou ciente, com uma linha nova.
func Acknowledge(dir, id, state string) (Decision, error) {
	d, err := find(dir, id)
	if err != nil {
		return d, err
	}
	d.Corrects, d.Communicated = id, state
	return record(dir, d)
}

// Revert registra a reversão como decisão nova. Não desfaz arquivos.
func Revert(dir, id, by, reason string) (Decision, error) {
	d, err := find(dir, id)
	if err != nil {
		return d, err
	}
	if by == "" || reason == "" {
		return d, errors.New("reversão exige quem decidiu e o motivo")
	}
	d.Corrects, d.Decision, d.DecidedBy, d.Reason, d.Communicated = id, "reverted", by, reason, "pending"
	return record(dir, d)
}

// Pending devolve as decisões da IA mestre que o dev ainda não viu.
func Pending(fsys fs.FS) []Decision {
	all := Decisions(fsys)
	out := []Decision{}
	for _, d := range all {
		// Linhas de "ciente" repetem a decisão que corrigem; não são decisões novas.
		if d.DecidedBy != "master_ai" || (d.Corrects != "" && d.Decision != "reverted") {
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

// Uncommunicated é Pending sobre a instância em dir.
func Uncommunicated(dir string) []Decision { return Pending(os.DirFS(dir)) }

// Check acusa proposta decidida sem linha de decisão.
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
