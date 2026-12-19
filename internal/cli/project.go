package cli

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/dist"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/initw"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
)

func runInit(c command) int {
	blueprint := filepath.Join(c.dir, "blueprint.json")
	_, statErr := os.Lstat(blueprint)
	if statErr != nil && !os.IsNotExist(statErr) {
		fmt.Fprintln(c.errOut, messages.Format("init_failed", statErr))
		return ExitInvalid
	}
	alreadyInitialized := statErr == nil
	if !alreadyInitialized && !c.bools["--yes"] {
		entries, err := os.ReadDir(c.dir)
		if err != nil && !os.IsNotExist(err) {
			fmt.Fprintln(c.errOut, messages.Format("init_failed", err))
			return ExitInvalid
		}
		if len(entries) > 0 && !confirmInit(c) {
			c.emit(map[string]bool{"cancelled": true}, func() { c.say("init_cancelled") })
			return ExitOK
		}
	}
	answers := initw.Defaults(c.dir)
	if !alreadyInitialized {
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

func confirmInit(c command) bool {
	prompt := c.out
	if c.json {
		prompt = c.errOut
	}
	fmt.Fprint(prompt, messages.Format("init_nonempty"))
	var answer string
	if _, err := fmt.Fscanln(c.in, &answer); err != nil {
		return false
	}
	return strings.EqualFold(answer, "y") || strings.EqualFold(answer, "yes")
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
	c.emit(change, func() {
		c.say("upgraded", change.From, change.To)
		for _, id := range change.Converted {
			c.say("agent_converted", id)
		}
		for _, id := range change.Unconverted {
			c.say("agent_unconverted", id)
		}
	})
	return ExitOK
}
