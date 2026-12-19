package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/gov"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
)

// orchestratorVariable means the task was recorded by an orchestrator.
const orchestratorVariable = "ARCH_LOD_ORCHESTRATOR"

func (c command) govFailed(err error) int {
	fmt.Fprintln(c.errOut, messages.Format("lock_failed", err))
	return ExitInvalid
}

// input returns the option value; "-" comes from standard input.
func (c command) input(flag string) (string, error) {
	if c.values[flag] != "-" {
		return c.values[flag], nil
	}
	data, err := io.ReadAll(io.LimitReader(c.in, 1<<20))
	return string(data), err
}

func (c command) decided(d gov.Decision, err error) int {
	if err != nil {
		return c.govFailed(err)
	}
	c.emit(d, func() { c.say("decision_line", d.ID, d.Decision, d.DecidedBy, d.Communicated, d.Reason) })
	return ExitOK
}

func runRuleNew(c command) int {
	id, err := gov.NewRule(c.dir, c.id, gov.RuleSpec{Text: c.values["--text"], Criticality: c.values["--criticality"],
		Visibility: c.values["--visibility"], Reason: c.values["--reason"],
		Form: c.values["--form"], Ref: c.values["--ref"]})
	if err != nil {
		return c.govFailed(err)
	}
	c.emit(map[string]any{"rule": id}, func() { c.say("rule_created", id) })
	return ExitOK
}

func runProposalNew(c command) int {
	raw, err := c.input("--data")
	if err != nil {
		return c.govFailed(err)
	}
	var p gov.Proposal
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return c.govFailed(err)
	}
	if p, err = gov.Propose(c.dir, p); err != nil {
		return c.govFailed(err)
	}
	c.emit(p, func() { c.say("proposal_line", p.ID, p.Author, p.Summary) })
	return ExitOK
}

func runProposalList(c command) int {
	open := gov.Open(c.dir)
	c.emit(open, func() {
		for _, p := range open {
			// The text came from an agent: it is data, on a single line.
			c.say("proposal_line", p.ID, p.Author, strings.Join(strings.Fields(p.Summary), " "))
		}
		c.say("proposal_count", len(open))
	})
	return ExitOK
}

func runDecide(verdict string) func(command) int {
	return func(c command) int {
		return c.decided(gov.Decide(c.dir, c.id, verdict, c.values["--by"], c.values["--reason"]))
	}
}

func runDecisionList(c command) int {
	all := gov.Decisions(os.DirFS(c.dir))
	c.emit(all, func() {
		for _, d := range all {
			c.say("decision_line", d.ID, d.Decision, d.DecidedBy, d.Communicated, d.Reason)
		}
	})
	return ExitOK
}

func runAcknowledge(state string) func(command) int {
	return func(c command) int { return c.decided(gov.Acknowledge(c.dir, c.id, state)) }
}

func runRevert(c command) int {
	return c.decided(gov.Revert(c.dir, c.id, c.values["--by"], c.values["--reason"]))
}

func runApprove(c command) int {
	return c.decided(gov.Approve(c.dir, c.id, c.values["--by"], c.values["--reason"]))
}

func runChangelog(c command) int {
	raw, err := c.input("--data")
	if err != nil {
		return c.govFailed(err)
	}
	var e gov.Entry
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		return c.govFailed(err)
	}
	e.Agent, e.TaskOrigin = c.agent(), "self_declared"
	if os.Getenv(orchestratorVariable) != "" {
		e.TaskOrigin = "orchestrator"
	}
	if e, err = gov.Changelog(c.dir, e); err != nil {
		return c.govFailed(err)
	}
	c.emit(e, func() { c.say("log_done", e.ID) })
	return ExitOK
}

func runDiary(c command) int {
	text, err := c.input("--text")
	if err == nil {
		err = gov.Diary(c.dir, c.agent(), text)
	}
	if err != nil {
		return c.govFailed(err)
	}
	c.say("log_done", "diary.md")
	return ExitOK
}
