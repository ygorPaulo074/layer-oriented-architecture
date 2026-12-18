// Package cli é a casca de linha de comando sobre o núcleo.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"arch-lod/internal/build"
	"arch-lod/internal/detect"
	"arch-lod/internal/diag"
	"arch-lod/internal/gen"
	"arch-lod/internal/initw"
	"arch-lod/internal/messages"
	"arch-lod/internal/meta"
	"arch-lod/internal/repo"
	"arch-lod/internal/trace"
)

// Códigos de saída.
const (
	ExitOK      = 0
	ExitInvalid = 1
	ExitUsage   = 2
)

type command struct {
	dir         string
	json, yes   bool
	oft         bool
	values      map[string]string
	rule        string
	editorial   bool
	in          io.Reader
	out, errOut io.Writer
}

// Run executa um comando e devolve o código de saída.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	usage := func() int {
		fmt.Fprintln(stderr, messages.Format("cli_usage", meta.CommandName))
		return ExitUsage
	}
	if len(args) == 0 {
		return usage()
	}
	name := args[0]
	if name == "version" && len(args) == 1 {
		fmt.Fprintln(stdout, messages.Format("cli_version", meta.CommandName, meta.Version))
		return ExitOK
	}
	if name == "test" {
		if len(args) < 2 || args[1] != "generate" {
			return usage()
		}
		args = args[1:]
	}
	if name == "trail" {
		if len(args) < 2 || args[1] != "summarize" {
			return usage()
		}
		args = args[1:]
	}
	rule := ""
	if name == "rule" {
		if len(args) < 3 || args[1] != "revise" || strings.HasPrefix(args[2], "-") {
			return usage()
		}
		rule, args = args[2], args[2:]
	}
	run, found := map[string]func(command) int{
		"classify": runClassify, "lock": runLock, "rule": runRevise,
		"log": runLog, "trail": runSummarize,
		"specs": runGen(gen.Specs), "digest": runGen(gen.Digest), "test": runGen(gen.Scenarios),
		"init": runInit, "check": runCheck, "build": runBuild, "detect": runDetect, "trace": runTrace,
	}[name]
	if !found {
		return usage()
	}

	c := command{in: stdin, out: stdout, errOut: stderr, values: map[string]string{}, rule: rule}
	accepted := map[string][]string{
		"log":   {"--type", "--source", "--env", "--agent", "--class", "--corrects", "--data"},
		"build": {"--env", "--agent"},
		"rule":  {"--reason", "--by"},
	}[name]
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case slices.Contains(accepted, a):
			if i+1 == len(args) {
				return usage()
			}
			i++
			c.values[a] = args[i]
		case a == "--oft" && name == "trace":
			c.oft = true
		case a == "--editorial" && name == "rule":
			c.editorial = true
		case a == "--json":
			c.json = true
		case a == "--yes" && name == "init":
			c.yes = true
		case c.dir == "" && a != "" && a[0] != '-':
			c.dir = a
		default:
			return usage()
		}
	}
	if c.json && c.oft {
		return usage()
	}
	if c.dir == "" {
		c.dir = "."
	}
	// Só o init pode criar a pasta.
	info, err := os.Stat(c.dir)
	if (err == nil && !info.IsDir()) || (err != nil && name != "init") {
		return usage()
	}
	return run(c)
}

// emit escreve o resultado em JSON ou chama a versão em texto.
func (c command) emit(value any, text func()) {
	if !c.json {
		text()
		return
	}
	enc := json.NewEncoder(c.out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		fmt.Fprintln(c.errOut, err)
	}
}

func (c command) say(key string, args ...any) {
	fmt.Fprintln(c.out, messages.Format(key, args...))
}

func (c command) diagnostics(list diag.List) {
	for _, d := range list {
		fmt.Fprintf(c.out, "%s: %s [%s] %s\n", d.Path, d.Code, d.Unit, d.Message)
	}
}

func (c command) warnings(list diag.List) {
	for _, w := range list {
		text := w.Message
		if w.Path != "" {
			text = w.Path + ": " + text
		}
		c.say("build_warn", text)
	}
}

func runTrace(c command) int {
	result := repo.Load(os.DirFS(c.dir))
	links := result.Trace
	if c.oft {
		// A saída é só o XML; os problemas vão para a saída de erro.
		for _, d := range result.Diagnostics {
			fmt.Fprintf(c.errOut, "%s: %s %s\n", d.Path, d.Code, d.Message)
		}
		if err := trace.WriteSpecObjects(c.out, links.Exported, links.Tags); err != nil {
			fmt.Fprintln(c.errOut, err)
			return ExitInvalid
		}
		return exitFor(result.Valid)
	}
	output := struct {
		Diagnostics diag.List `json:"diagnostics"`
		repo.Trace
	}{result.Diagnostics, links}
	c.emit(output, func() {
		for _, t := range links.Tags {
			c.say("trace_tag", t.File, t.Line, t.Rule, t.Rev, t.Strength)
		}
		for _, r := range links.Rules {
			c.say("trace_rule", r.ID, r.Rev, r.Coverage)
		}
		c.diagnostics(result.Diagnostics)
	})
	return exitFor(result.Valid)
}

func runGen(generate func(string) (gen.Report, error)) func(command) int {
	return func(c command) int {
		report, err := generate(c.dir)
		if err != nil {
			c.diagnostics(report.Diagnostics)
			fmt.Fprintln(c.errOut, messages.Format("gen_failed", err))
			return ExitInvalid
		}
		c.emit(report, func() {
			for _, f := range report.Written {
				c.say("gen_written", f)
			}
			for _, f := range report.Kept {
				c.say("gen_kept", f)
			}
			c.diagnostics(report.Diagnostics)
			c.say("gen_done", len(report.Written))
		})
		return ExitOK
	}
}

func exitFor(ok bool) int {
	if ok {
		return ExitOK
	}
	return ExitInvalid
}

func runCheck(c command) int {
	result := repo.Load(os.DirFS(c.dir))
	c.emit(result, func() {
		c.diagnostics(result.Diagnostics)
		c.warnings(result.Warnings)
		if result.Valid {
			c.say("cli_valid", len(result.Graph.Units), len(result.Graph.Edges))
		} else {
			c.say("cli_invalid", len(result.Diagnostics))
		}
	})
	return exitFor(result.Valid)
}

func runBuild(c command) int {
	report := build.Run(c.dir)
	c.recordBuild(report)
	c.emit(report, func() {
		for _, p := range report.Phases {
			c.say("build_phase", p.ID, p.Status)
		}
		recorded := 0
		for _, d := range report.Diagnostics {
			c.say("build_finding", d.Level, d.Path, d.Code, d.Unit, strings.Join(strings.Fields(d.Message), " "))
			if d.Level != build.Block {
				recorded++
			}
		}
		for _, t := range report.Tests {
			status := t.Status
			if t.Reason != "" {
				status += " (" + t.Reason + ")"
			}
			c.say("build_test", t.Unit, status)
		}
		c.warnings(report.Warnings)
		switch {
		case !report.Passed:
			c.say("build_failed")
		case recorded > 0:
			c.say("build_recorded", recorded)
		default:
			c.say("build_passed")
		}
	})
	return exitFor(report.Passed)
}

func runDetect(c command) int {
	found := detect.Run(os.DirFS(c.dir))
	c.emit(found, func() { c.say("init_detected", found.Languages, found.IaC) })
	return ExitOK
}

func runInit(c command) int {
	answers := initw.Defaults(c.dir)
	_, err := os.Lstat(filepath.Join(c.dir, "blueprint.json"))
	if exists := err == nil; !c.yes && !exists {
		prompts := c.out
		if c.json {
			prompts = c.errOut
		}
		answers = initw.Ask(c.in, prompts, answers)
	}
	report, err := initw.Apply(c.dir, answers)
	if err != nil {
		fmt.Fprintln(c.errOut, messages.Format("init_failed", err))
		return ExitInvalid
	}
	c.emit(report, func() {
		if report.AlreadyInitialized {
			c.say("init_exists")
			return
		}
		c.say("init_done", len(report.Created), report.Git)
		for _, f := range report.Kept {
			c.say("init_kept", f)
		}
		c.say("init_detected", report.Detected.Languages, report.Detected.IaC)
		c.say("init_next", meta.CommandName)
	})
	return ExitOK
}
