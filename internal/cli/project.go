package cli

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"

	"arch-lod/internal/dist"
	"arch-lod/internal/initw"
	"arch-lod/internal/messages"
	"arch-lod/internal/meta"
)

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
