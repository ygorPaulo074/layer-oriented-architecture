// Package adapter executa adaptadores: processos externos que falam JSON por
// entrada e saída padrão. O núcleo não conhece nenhuma linguagem.
package adapter

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"arch-lod/internal/messages"
)

// Protocol é a versão do protocolo entre a ferramenta e o adaptador.
const Protocol = 1

// Situação de um teste.
const (
	Passed  = "passed"
	Failed  = "failed"
	Skipped = "skipped"
)

// Request é a linha JSON enviada ao adaptador. Ele roda na pasta da engine.
type Request struct {
	Protocol int       `json:"protocol"`
	Action   string    `json:"action"` // test | mutate | judge
	Unit     string    `json:"unit"`
	Rules    []RuleRef `json:"rules,omitempty"`
	Judge    *Judge    `json:"judge,omitempty"`
	Client   string    `json:"client,omitempty"`
	Method   string    `json:"method,omitempty"`
	Variable string    `json:"variable,omitempty"` // só o nome, nunca o valor
}

// Source é um arquivo enviado para julgamento.
type Source struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Judge é o que a IA recebe sobre uma regra.
type Judge struct {
	Rule   string   `json:"rule"`
	Text   string   `json:"text"`
	Reason string   `json:"reason"`
	Code   []Source `json:"code"`
	Tests  []Source `json:"tests"`
}

// Location é onde a tag de uma regra aparece, relativo à pasta da engine.
type Location struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// RuleRef é uma regra invariante a submeter à mutação.
type RuleRef struct {
	ID        string     `json:"id"`
	Locations []Location `json:"locations"`
}

// Mutant é o resultado de uma alteração no código: killed (um teste percebeu),
// survived (nenhum percebeu) ou skipped.
type Mutant struct {
	Rule   string `json:"rule"`
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// Case é o resultado de um teste.
type Case struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// Response é o que o adaptador devolve. Skipped diz por que nada foi executado.
type Response struct {
	Protocol int      `json:"protocol"`
	Skipped  string   `json:"skipped,omitempty"`
	Tests    []Case   `json:"tests"`
	Mutants  []Mutant `json:"mutants,omitempty"`

	// Resposta de "judge": consistent, inconsistent ou unclear.
	Verdict       string   `json:"verdict,omitempty"`
	Justification string   `json:"justification,omitempty"`
	Model         string   `json:"model,omitempty"`
	Cost          *float64 `json:"cost,omitempty"`
}

// Run pede os testes ao adaptador em dir.
func Run(dir string, command []string, unit string, timeout time.Duration) (Response, error) {
	return Call(dir, command, Request{Action: "test", Unit: unit}, timeout)
}

// Call executa o adaptador em dir. Programa ausente não é erro: vira Skipped.
func Call(dir string, command []string, req Request, timeout time.Duration) (Response, error) {
	program := command[0]
	if strings.ContainsAny(program, `/\`) && !filepath.IsAbs(program) {
		program = filepath.Join(dir, program)
	}
	found, err := exec.LookPath(program)
	if err != nil {
		return Response{Skipped: messages.Format("adapter_missing", command[0])}, nil
	}
	if found, err = filepath.Abs(found); err != nil {
		return Response{}, err
	}
	req.Protocol = Protocol
	request, err := json.Marshal(req)
	if err != nil {
		return Response{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, found, command[1:]...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(string(request) + "\n")
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = time.Second // processos filhos não podem prender a build
	err = cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Response{}, fmt.Errorf("tempo esgotado (%s)", timeout)
	}
	if err != nil {
		tail := strings.TrimSpace(stderr.String())
		if len(tail) > 500 {
			tail = tail[len(tail)-500:]
		}
		return Response{}, fmt.Errorf("%w: %s", err, tail)
	}

	var response Response
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		return Response{}, fmt.Errorf("resposta não é JSON: %w", err)
	}
	if response.Protocol != Protocol {
		return Response{}, fmt.Errorf("resposta com protocolo %d, esperado %d", response.Protocol, Protocol)
	}
	for _, c := range response.Tests {
		if !slices.Contains([]string{Passed, Failed, Skipped}, c.Status) {
			return Response{}, fmt.Errorf("resposta com situação desconhecida: %q", c.Status)
		}
	}
	slices.SortStableFunc(response.Tests, func(a, b Case) int { return cmp.Compare(a.ID, b.ID) })
	return response, nil
}
