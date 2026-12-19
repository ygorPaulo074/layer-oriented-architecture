package cli

import (
	"fmt"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/conform"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
)

func runVerify(c command) int {
	base, agent := c.values["--base"], c.agent()
	if base == "" || agent == "" {
		fmt.Fprintln(c.errOut, messages.Format("verify_usage"))
		return ExitUsage
	}
	report, err := conform.Verify(c.dir, base, agent)
	if err != nil {
		return c.govFailed(err)
	}
	c.emit(report, func() {
		for _, d := range append(report.Diagnostics, report.Warnings...) {
			fmt.Fprintf(c.out, "%s %s: %s %s %s\n", d.Level, d.Path, d.Code, d.Unit, d.Message)
		}
		for _, condition := range report.Conditions {
			c.say("verify_condition", condition)
		}
		c.say("verify_done", len(report.Diagnostics), report.Passed)
	})
	if !report.Passed {
		return ExitInvalid
	}
	return ExitOK
}
