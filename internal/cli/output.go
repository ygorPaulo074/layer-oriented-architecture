package cli

import (
	"cmp"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"

	"arch-lod/internal/build"
	"arch-lod/internal/gen"
	"arch-lod/internal/repo"
	"arch-lod/internal/report"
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
