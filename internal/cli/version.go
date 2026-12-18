package cli

import (
	"fmt"

	"arch-lod/internal/lock"
	"arch-lod/internal/messages"
)

func (c command) lockFailed(err error) int {
	fmt.Fprintln(c.errOut, messages.Format("lock_failed", err))
	return ExitInvalid
}

func (c command) changes(list []lock.Change) {
	for _, x := range list {
		c.say("lock_change", x.Unit, x.Locked, x.Current, x.Suggestion)
	}
}

func runClassify(c command) int {
	found := lock.Classify(c.dir)
	c.emit(found, func() {
		c.changes(found)
		if len(found) == 0 {
			c.say("lock_none")
		}
	})
	return ExitOK
}

func runLock(c command) int {
	found, err := lock.Generate(c.dir)
	if err != nil {
		return c.lockFailed(err)
	}
	c.emit(found, func() {
		c.changes(found)
		c.say("lock_written")
	})
	return ExitOK
}

func runRevise(c command) int {
	var editorial *lock.Editorial
	if c.editorial {
		editorial = &lock.Editorial{Reason: c.values["--reason"], ApprovedBy: c.values["--by"]}
	}
	rev, err := lock.Revise(c.dir, c.rule, editorial)
	if err != nil {
		return c.lockFailed(err)
	}
	c.emit(map[string]any{"rule": c.rule, "rev": rev}, func() { c.say("rule_revised", c.rule, rev) })
	return ExitOK
}
