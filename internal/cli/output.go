package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/build"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/gen"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/report"
)

// generate is the report phase: it produces what build.report asks for, in
// order. It never blocks; what fails becomes a warning.
func (c command) generate(run *build.Report) {
	config := repo.Load(os.DirFS(c.dir)).Config
	if len(config.Build.Report) == 0 {
		return
	}
	status := "passed"
	warn := func(code, name string, args ...any) {
		run.Warnings.Add(code, name, "", args...)
		status = "findings"
	}
	// Nothing is generated with a refused output root.
	if _, err := config.OutputRoot(); err != nil {
		warn("report_failed", "blueprint.json", "report", err)
	} else {
		for _, item := range config.Build.Report {
			var made gen.Report
			var err error
			switch item {
			case "summarize":
				quiet := c
				quiet.out, quiet.errOut = io.Discard, io.Discard
				if runSummarize(quiet) != ExitOK {
					err = errors.New("trail summarize failed")
				}
			case "specs":
				made, err = gen.Specs(c.dir)
			case "digest":
				made, err = gen.Digest(c.dir)
			case "html":
				err = c.writePage(*run)
			}
			if err != nil {
				warn("report_failed", "", item, err)
			}
			for _, name := range made.Kept {
				warn("report_kept", name)
			}
		}
	}
	run.Phases = append(run.Phases, build.Phase{ID: "report", Status: status})
}

// reportFile is where the HTML report goes by default.
func (c command) reportFile() (string, error) {
	root, err := repo.Load(os.DirFS(c.dir)).Config.OutputRoot()
	return filepath.Join(c.dir, filepath.FromSlash(path.Join(cmp.Or(root, "dist"), "report.html"))), err
}

func (c command) writePage(run build.Report) error {
	name, err := c.reportFile()
	if err != nil {
		return err
	}
	page, err := report.Page(c.dir, run)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, page, 0o644)
}

func runGen(generate func(string) (gen.Report, error)) func(command) int {
	return func(c command) int {
		report, err := generate(c.dir)
		if err != nil {
			c.diagnostics(report.Diagnostics)
			fmt.Fprintln(c.errOut, messages.Format("gen_failed", err))
			return ExitInvalid
		}
		c.emit(report, func() {
			for _, f := range report.Written {
				c.say("gen_written", f)
			}
			for _, f := range report.Kept {
				c.say("gen_kept", f)
			}
			c.diagnostics(report.Diagnostics)
			c.say("gen_done", len(report.Written))
		})
		return ExitOK
	}
}

// runReport writes the report. It never blocks: it exits 0 if the file was written.
func runReport(c command) int {
	page, err := report.HTML(c.dir)
	name := c.values["--out"]
	if name == "" && err == nil {
		name, err = c.reportFile()
	}
	if err == nil {
		err = os.MkdirAll(filepath.Dir(name), 0o755)
	}
	if err == nil {
		err = os.WriteFile(name, page, 0o644)
	}
	if err != nil {
		return c.govFailed(err)
	}
	c.emit(map[string]any{"report": filepath.ToSlash(name)}, func() { c.say("report_written", name) })
	return ExitOK
}
