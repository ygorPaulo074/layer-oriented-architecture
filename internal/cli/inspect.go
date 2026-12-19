package cli

import (
	"fmt"
	"os"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/detect"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/trace"
)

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

func runDetect(c command) int {
	found := detect.Run(os.DirFS(c.dir))
	c.emit(found, func() { c.say("init_detected", found.Languages, found.IaC) })
	return ExitOK
}
