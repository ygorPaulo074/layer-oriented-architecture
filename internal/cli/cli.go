// Package cli is the command-line shell over the core.
package cli

import (
	"cmp"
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
	"arch-lod/internal/dist"
	"arch-lod/internal/gen"
	"arch-lod/internal/initw"
	"arch-lod/internal/messages"
	"arch-lod/internal/meta"
	"arch-lod/internal/repo"
	"arch-lod/internal/report"
	"arch-lod/internal/trace"
)

// Exit codes.
const (
	ExitOK      = 0
	ExitInvalid = 1
	ExitUsage   = 2
)

type command struct {
	dir         string
	id          string // mandatory argument: rule, proposal, decision or unit
	values      map[string]string
	bools       map[string]bool
	json        bool
	in          io.Reader
	out, errOut io.Writer
}

// entry describes an accepted command.
type entry struct {
	run     func(command) int
	id      bool
	flags   []string // with a value
	bools   []string // without a value
	creates bool     // may create the folder
}

func table() map[string]entry {
	decide := []string{"--by", "--reason"}
	return map[string]entry{
		"ui":                    {run: runUI, flags: []string{"--port"}},
		"mcp":                   {run: runMCP},
		"vendor":                {run: runVendor},
		"upgrade":               {run: runUpgrade, flags: []string{"--to"}},
		"report":                {run: runReport, flags: []string{"--out"}},
		"init":                  {run: runInit, bools: []string{"--yes"}, creates: true},
		"check":                 {run: runCheck},
		"build":                 {run: runBuild, flags: []string{"--env", "--agent"}},
		"detect":                {run: runDetect},
		"trace":                 {run: runTrace, bools: []string{"--oft"}},
		"specs":                 {run: runGen(gen.Specs)},
		"digest":                {run: runGen(gen.Digest)},
		"test generate":         {run: runGen(gen.Scenarios)},
		"log":                   {run: runLog, flags: []string{"--type", "--source", "--env", "--agent", "--class", "--corrects", "--data"}},
		"trail summarize":       {run: runSummarize},
		"classify":              {run: runClassify},
		"lock":                  {run: runLock},
		"rule new":              {run: runRuleNew, id: true, flags: []string{"--text", "--criticality", "--visibility", "--reason"}},
		"rule revise":           {run: runRevise, id: true, flags: decide, bools: []string{"--editorial"}},
		"proposal new":          {run: runProposalNew, flags: []string{"--data"}},
		"proposal list":         {run: runProposalList},
		"proposal apply":        {run: runDecide("approved"), id: true, flags: decide},
		"proposal reject":       {run: runDecide("rejected"), id: true, flags: decide},
		"decision list":         {run: runDecisionList},
		"decision ack":          {run: runAcknowledge("acknowledged"), id: true},
		"decision communicated": {run: runAcknowledge("communicated"), id: true},
		"decision revert":       {run: runRevert, id: true, flags: decide},
		"approve":               {run: runApprove, id: true, flags: decide},
		"changelog add":         {run: runChangelog, flags: []string{"--agent", "--data"}},
		"diary add":             {run: runDiary, flags: []string{"--agent", "--text"}},
	}
}

// Run executes a command and returns the exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	usage := func() int {
		fmt.Fprintln(stderr, messages.Format("cli_usage", meta.CommandName))
		return ExitUsage
	}
	if len(args) == 0 {
		return usage()
	}
	if args[0] == "version" && len(args) == 1 {
		fmt.Fprintln(stdout, messages.Format("cli_version", meta.CommandName, meta.Version))
		return ExitOK
	}
	commands := table()
	name, rest := args[0], args[1:]
	spec, found := commands[name]
	if len(rest) > 0 {
		if two, ok := commands[name+" "+rest[0]]; ok {
			spec, found, rest = two, true, rest[1:]
		}
	}
	if !found {
		return usage()
	}
	c := command{in: stdin, out: stdout, errOut: stderr, values: map[string]string{}, bools: map[string]bool{}}
	if spec.id {
		if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
			return usage()
		}
		c.id, rest = rest[0], rest[1:]
	}
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch {
		case slices.Contains(spec.flags, a):
			if i+1 == len(rest) {
				return usage()
			}
			i++
			c.values[a] = rest[i]
		case slices.Contains(spec.bools, a):
			c.bools[a] = true
		case a == "--json":
			c.json = true
		case c.dir == "" && a != "" && a[0] != '-':
			c.dir = a
		default:
			return usage()
		}
	}
	if c.json && c.bools["--oft"] {
		return usage()
	}
	if c.dir == "" {
		c.dir = "."
	}
	info, err := os.Stat(c.dir)
	if (err == nil && !info.IsDir()) || (err != nil && !spec.creates) {
		return usage()
	}
	return spec.run(c)
}

// emit writes the result as JSON or calls the text version.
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
	if c.bools["--oft"] {
		// The output is only the XML; problems go to standard error.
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
	report := build.RunSemantic(c.dir, c.recordVerdict)
	c.recordBuild(report)
	c.generate(&report)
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
	if exists := err == nil; !exists {
		answers.Versions, _ = dist.Published(cmp.Or(os.Getenv("ARCH_LOD_RELEASES_URL"), dist.ReleasesURL))
		switch {
		case !c.bools["--yes"]:
			prompts := c.out
			if c.json {
				prompts = c.errOut
			}
			answers = initw.Ask(c.in, prompts, answers)
		case len(answers.Versions) > 0:
			answers.ToolVersion = answers.Versions[0]
		default:
			fmt.Fprintln(c.errOut, messages.Format("init_no_versions", answers.ToolVersion))
		}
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

// runReport writes the report. It never blocks: it exits 0 if the file was written.
func runReport(c command) int {
	page, err := report.HTML(c.dir)
	name := c.values["--out"]
	if name == "" && err == nil {
		name, err = c.reportFile()
	}
	if err == nil {
		err = os.MkdirAll(filepath.Dir(name), 0o755)
	}
	if err == nil {
		err = os.WriteFile(name, page, 0o644)
	}
	if err != nil {
		return c.govFailed(err)
	}
	c.emit(map[string]any{"report": filepath.ToSlash(name)}, func() { c.say("report_written", name) })
	return ExitOK
}

func runVendor(c command) int {
	name, err := dist.Vendor(c.dir)
	if err != nil {
		return c.govFailed(err)
	}
	c.emit(map[string]any{"file": name}, func() { c.say("vendored", name) })
	return ExitOK
}

func runUpgrade(c command) int {
	change, err := dist.Upgrade(c.dir, c.values["--to"])
	if err != nil {
		return c.govFailed(err)
	}
	c.emit(change, func() { c.say("upgraded", change.From, change.To) })
	return ExitOK
}
