package cli

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/build"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/semantic"
)

// agentVariable lets an orchestrator state the identity without passing an option.
const agentVariable = "ARCH_LOD_AGENT"

func (c command) agent() string {
	return cmp.Or(c.values["--agent"], os.Getenv(agentVariable))
}

// write stores the same record in every destination.
func (c command) write(config repo.Config, record logline.Record) (logline.Record, error) {
	writers, skipped, err := logline.Writers(c.dir, config)
	for _, kind := range skipped {
		fmt.Fprintln(c.errOut, messages.Format("log_skipped", kind))
	}
	if err != nil {
		return record, err
	}
	if record, err = writers[0].Stamp(record); err != nil {
		return record, err
	}
	for _, w := range writers {
		if err := w.Append(record); err != nil {
			return record, err
		}
	}
	return record, nil
}

func (c command) fail(err error) int {
	fmt.Fprintln(c.errOut, messages.Format("log_failed", err))
	return ExitInvalid
}

func runLog(c command) int {
	raw := c.values["--data"]
	if raw == "-" {
		data, err := io.ReadAll(io.LimitReader(c.in, 1<<20))
		if err != nil {
			return c.fail(err)
		}
		raw = string(data)
	}
	var data map[string]any
	if strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			return c.fail(err)
		}
	}
	result := repo.Load(os.DirFS(c.dir))
	if _, err := os.Stat(c.dir + "/blueprint.json"); err != nil {
		return c.fail(err)
	}
	record, err := c.write(result.Config, logline.Record{
		Type: c.values["--type"], Class: c.values["--class"], Source: c.values["--source"],
		Env: cmp.Or(c.values["--env"], "local"), Agent: c.agent(), Corrects: c.values["--corrects"], Data: data,
	})
	if err != nil {
		return c.fail(err)
	}
	c.emit(record, func() { c.say("log_done", record.ID) })
	return ExitOK
}

func runSummarize(c command) int {
	result := repo.Load(os.DirFS(c.dir))
	writers, _, err := logline.Writers(c.dir, result.Config)
	if err != nil {
		return c.fail(err)
	}
	written := []logline.Record{}
	for _, w := range writers {
		records, err := w.Summarize(logline.WindowOf(result.Config))
		if err != nil {
			return c.fail(err)
		}
		written = append(written, records...)
	}
	c.emit(written, func() { c.say("log_summarized", len(written)) })
	return ExitOK
}

// recordBuild writes the build to the trail. Failing to write does not change the result.
func (c command) recordBuild(report build.Report) {
	if _, err := os.Stat(c.dir + "/blueprint.json"); err != nil {
		return
	}
	failures := []map[string]any{}
	for _, d := range report.Diagnostics {
		// Failure signature: the same failure repeated flags a possible loop.
		signature := sha256.Sum256([]byte(d.Phase + "|" + d.Code + "|" + d.Unit + "|" + d.Message))
		failures = append(failures, map[string]any{
			"signature": fmt.Sprintf("%x", signature[:8]), "phase": d.Phase, "code": d.Code, "unit": d.Unit, "level": d.Level,
		})
	}
	_, err := c.write(repo.Load(os.DirFS(c.dir)).Config, logline.Record{
		Type: "build", Source: meta.CommandName, Env: cmp.Or(c.values["--env"], "local"), Agent: c.agent(),
		Data: map[string]any{"passed": report.Passed, "phases": report.Phases, "findings": failures},
	})
	if err != nil {
		fmt.Fprintln(c.errOut, messages.Format("log_failed", err))
	}
}

// recordVerdict stores the verdict, with model, input hash and justification.
func (c command) recordVerdict(v semantic.Verdict) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	data := map[string]any{"kind": semantic.Kind}
	if err := json.Unmarshal(raw, &data); err != nil {
		return err
	}
	_, err = c.write(repo.Load(os.DirFS(c.dir)).Config, logline.Record{
		Type: "event", Source: meta.CommandName, Env: cmp.Or(c.values["--env"], "local"), Agent: c.agent(), Data: data,
	})
	return err
}
