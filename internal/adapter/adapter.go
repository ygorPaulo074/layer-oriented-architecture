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
	Protocol int    `json:"protocol"`
	Action   string `json:"action"`
	Unit     string `json:"unit"`
}

// Case é o resultado de um teste.
type Case struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// Response é o que o adaptador devolve. Skipped diz por que nada foi executado.
type Response struct {
	Protocol int    `json:"protocol"`
	Skipped  string `json:"skipped,omitempty"`
	Tests    []Case `json:"tests"`
}

// Run executa o adaptador em dir. Programa ausente não é erro: vira Skipped.
func Run(dir string, command []string, unit string, timeout time.Duration) (Response, error) {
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
	request, err := json.Marshal(Request{Protocol, "test", unit})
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
