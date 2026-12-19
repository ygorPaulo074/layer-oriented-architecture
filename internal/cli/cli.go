// Package cli is the command-line shell over the core.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/gen"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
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
		"mcp config":            {run: runMCPConfig, flags: []string{"--client"}},
		"consult":               {run: runConsult, id: true, flags: []string{"--env", "--agent"}},
		"package":               {run: runPackage},
		"vendor":                {run: runVendor},
		"upgrade":               {run: runUpgrade, flags: []string{"--to"}},
		"report":                {run: runReport, flags: []string{"--out"}},
		"init":                  {run: runInit, bools: []string{"--yes"}, creates: true},
		"check":                 {run: runCheck},
		"verify":                {run: runVerify, flags: []string{"--base", "--agent"}},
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
		"rule new":              {run: runRuleNew, id: true, flags: []string{"--text", "--criticality", "--visibility", "--reason", "--form", "--ref"}},
		"rule review":           {run: runReview, id: true, flags: []string{"--by", "--reason", "--env"}},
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
	if (args[0] == "version" || args[0] == "--version") && len(args) == 1 {
		fmt.Fprintln(stdout, meta.VersionLine())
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

func exitFor(ok bool) int {
	if ok {
		return ExitOK
	}
	return ExitInvalid
}
