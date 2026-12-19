// Package adapter runs adapters: external processes that exchange JSON over
// standard input and output. The core knows no language.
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

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
)

// Protocol is the version of the protocol between the tool and the adapter.
const Protocol = 1

// Status of a test.
const (
	Passed  = "passed"
	Failed  = "failed"
	Skipped = "skipped"
)

// Request is the JSON line sent to the adapter, which runs in the engine folder.
type Request struct {
	Protocol int       `json:"protocol"`
	Action   string    `json:"action"` // test | mutate | judge
	Unit     string    `json:"unit"`
	Rules    []RuleRef `json:"rules,omitempty"`
	Judge    *Judge    `json:"judge,omitempty"`
	Client   string    `json:"client,omitempty"`
	Method   string    `json:"method,omitempty"`
	Variable string    `json:"variable,omitempty"` // only the name, never the value
}

// Source is a file sent to be judged.
type Source struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Judge is what the AI receives about one rule.
type Judge struct {
	Rule   string   `json:"rule"`
	Text   string   `json:"text"`
	Reason string   `json:"reason"`
	Code   []Source `json:"code"`
	Tests  []Source `json:"tests"`
}

// Location is where the tag of a rule appears, relative to the engine folder.
type Location struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// RuleRef is an invariant rule to submit to mutation.
type RuleRef struct {
	ID        string     `json:"id"`
	Locations []Location `json:"locations"`
}

// Mutant is the result of one code change: killed (a test noticed),
// survived (none noticed) or skipped.
type Mutant struct {
	Rule   string `json:"rule"`
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// Case is the result of one test.
type Case struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// Response is what the adapter returns. Skipped says why nothing ran.
type Response struct {
	Protocol int      `json:"protocol"`
	Skipped  string   `json:"skipped,omitempty"`
	Tests    []Case   `json:"tests"`
	Mutants  []Mutant `json:"mutants,omitempty"`

	// Answer to "judge": consistent, inconsistent or unclear.
	Verdict       string   `json:"verdict,omitempty"`
	Justification string   `json:"justification,omitempty"`
	Model         string   `json:"model,omitempty"`
	Cost          *float64 `json:"cost,omitempty"`
}

// Run asks the adapter in dir for the tests.
func Run(dir string, command []string, unit string, timeout time.Duration) (Response, error) {
	return Call(dir, command, Request{Action: "test", Unit: unit}, timeout)
}

// Call runs the adapter in dir. A missing program is not an error: it becomes Skipped.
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
	cmd.WaitDelay = time.Second // child processes cannot hold the build
	err = cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Response{}, fmt.Errorf("timed out (%s)", timeout)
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
		return Response{}, fmt.Errorf("the response is not JSON: %w", err)
	}
	if response.Protocol != Protocol {
		return Response{}, fmt.Errorf("response with protocol %d, expected %d", response.Protocol, Protocol)
	}
	for _, c := range response.Tests {
		if !slices.Contains([]string{Passed, Failed, Skipped}, c.Status) {
			return Response{}, fmt.Errorf("response with unknown status: %q", c.Status)
		}
	}
	slices.SortStableFunc(response.Tests, func(a, b Case) int { return cmp.Compare(a.ID, b.ID) })
	return response, nil
}
