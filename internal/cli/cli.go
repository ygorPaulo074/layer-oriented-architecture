// Package cli é a casca de linha de comando sobre o núcleo.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"arch-lod/internal/build"
	"arch-lod/internal/detect"
	"arch-lod/internal/diag"
	"arch-lod/internal/initw"
	"arch-lod/internal/messages"
	"arch-lod/internal/meta"
	"arch-lod/internal/repo"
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
	run, found := map[string]func(command) int{
		"init": runInit, "check": runCheck, "build": runBuild, "detect": runDetect,
	}[name]
	if !found {
		return usage()
	}

	c := command{in: stdin, out: stdout, errOut: stderr}
	for _, a := range args[1:] {
		switch {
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
		if result.Valid {
			c.say("cli_valid", len(result.Graph.Units), len(result.Graph.Edges))
		} else {
			c.say("cli_invalid", len(result.Diagnostics))
		}
	})
	return exitFor(result.Valid)
}

func runBuild(c command) int {
	report := build.Run(os.DirFS(c.dir))
	c.emit(report, func() {
		for _, p := range report.Phases {
			c.say("build_phase", p.ID, p.Status)
		}
		c.diagnostics(report.Diagnostics)
		for _, w := range report.Warnings {
			c.say("build_warn", w.Message)
		}
		if report.Passed {
			c.say("build_passed")
		} else {
			c.say("build_failed")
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
