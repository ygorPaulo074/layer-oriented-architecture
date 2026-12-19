package cli

import (
	"cmp"
	"errors"
	"fmt"
	"os"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

// runReview records in the trail that a person reviewed a rule (section 6.1).
func runReview(c command) int {
	if c.values["--by"] == "" {
		return c.govFailed(errors.New("--by is mandatory: who reviewed"))
	}
	if agent := os.Getenv(agentVariable); agent != "" {
		return c.govFailed(fmt.Errorf("a human review cannot be recorded as agent %q", agent))
	}
	result := repo.Load(os.DirFS(c.dir))
	for _, u := range result.Units {
		for _, r := range u.Rules {
			if r.ID != c.id {
				continue
			}
			record, err := c.write(result.Config, logline.Record{
				Type: "event", Source: meta.CommandName, Env: cmp.Or(c.values["--env"], "local"),
				Rules: []string{logline.RuleRef(r.ID, r.Rev)},
				Data:  map[string]any{"kind": logline.ReviewKind, "by": c.values["--by"], "reason": c.values["--reason"]},
			})
			if err != nil {
				return c.fail(err)
			}
			c.emit(record, func() { c.say("log_done", record.ID) })
			return ExitOK
		}
	}
	return c.govFailed(fmt.Errorf("rule %q does not exist", c.id))
}
