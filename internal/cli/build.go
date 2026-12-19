package cli

import (
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/build"
)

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
