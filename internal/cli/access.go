package cli

import (
	"cmp"
	"fmt"
	"os"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/gen"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/pack"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

// runConsult returns a derived view and records that it was read.
func runConsult(c command) int {
	surface, err := gen.PublicSurface(c.dir, c.id)
	if err != nil {
		fmt.Fprintln(c.errOut, messages.Format("consult_failed", err))
		return ExitInvalid
	}
	// Failing to record does not hold back the answer: the developer is warned.
	_, err = c.write(repo.Load(os.DirFS(c.dir)).Config, logline.Record{
		Type: "agent", Source: meta.CommandName, Env: cmp.Or(c.values["--env"], "local"), Agent: c.agent(),
		Data: map[string]any{"kind": "consult", "unit": c.id, "view": "public_surface"},
	})
	if err != nil {
		fmt.Fprintln(c.errOut, messages.Format("log_failed", err))
	}
	c.emit(surface, func() {
		c.say("consult_unit", surface.Unit, surface.Version, surface.Lifecycle)
		c.say("consult_purpose", surface.Purpose)
		for _, r := range surface.Rules {
			c.say("consult_rule", r.ID, r.Rev, r.Criticality, r.Text)
		}
		if len(surface.States) > 0 {
			c.say("consult_states", strings.Join(surface.States, ", "), surface.Initial, strings.Join(surface.Events, ", "))
		}
		if len(surface.Members) > 0 {
			c.say("consult_members", strings.Join(surface.Members, ", "))
		}
	})
	return ExitOK
}

func runPackage(c command) int {
	report, err := pack.Build(c.dir)
	if err != nil {
		fmt.Fprintln(c.errOut, messages.Format("package_failed", err))
		return ExitInvalid
	}
	c.emit(report, func() {
		for _, t := range report.Tests {
			status := t.Status
			if t.Reason != "" {
				status += " (" + t.Reason + ")"
			}
			c.say("build_test", t.Unit, status)
		}
		for _, f := range report.Excluded {
			c.say("package_excluded", f)
		}
		for _, f := range report.Files {
			c.say("package_file", f)
		}
		if report.Passed {
			c.say("package_done", len(report.Files))
		} else {
			c.say("package_rejected")
		}
	})
	return exitFor(report.Passed)
}
