// Package pack assembles the production package (chapter 14). Only what the
// allowlist names goes into dist/, the engine tests run against that content,
// and nothing is ever deployed.
package pack

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/adapter"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/lock"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

const (
	output      = "dist"
	versionFile = "version.json"
	cache       = ".cache" // ignored by init
)

// Test is the result of one engine against the package.
type Test struct {
	Unit   string         `json:"unit"`
	Status string         `json:"status"`
	Reason string         `json:"reason,omitempty"`
	Cases  []adapter.Case `json:"cases"`
}

// Report says what was assembled.
type Report struct {
	Passed   bool     `json:"passed"`
	Files    []string `json:"files"`    // relative to dist/; empty when not published
	Excluded []string `json:"excluded"` // found in a shipped folder and left out
	Tests    []Test   `json:"tests"`
}

// blocking are the diagnostics that leave unknown what ships.
var blocking = []string{"blueprint_missing", "file_unreadable", "json_invalid", "schema_invalid",
	"manifest_missing", "manifest_misplaced", "id_duplicate"}

// Build assembles dist/. It is published only if no engine test fails.
func Build(dir string) (Report, error) {
	report := Report{Files: []string{}, Excluded: []string{}, Tests: []Test{}}
	result := repo.Load(os.DirFS(dir))
	var broken diag.List
	for _, d := range result.Diagnostics {
		if slices.Contains(blocking, d.Code) && d.Path != "lock.json" && path.Base(d.Path) != "state.json" {
			broken = append(broken, d)
		}
	}
	if len(broken) > 0 {
		return report, fmt.Errorf("%s: %s %s", broken[0].Path, broken[0].Code, broken[0].Message)
	}
	if err := replaceable(dir); err != nil {
		return report, err
	}

	content := map[string][]byte{}
	var engines []*repo.Unit
	versions := map[string]string{}
	for _, u := range result.Units {
		if !shipped(u) {
			continue
		}
		if u.Kind == "engine" {
			engines = append(engines, u)
		}
		versions[u.ID] = version(u, result.Units)
		if err := collect(dir, path.Join(u.Dir, "src"), content, &report.Excluded); err != nil {
			return report, err
		}
	}
	for _, folder := range result.Config.TrailFolders() {
		if err := collect(dir, path.Join(folder, "module"), content, &report.Excluded); err != nil {
			return report, err
		}
	}
	slices.Sort(report.Excluded)
	// The placeholder that keeps the empty folder in git is not worth mentioning.
	report.Excluded = slices.DeleteFunc(report.Excluded, func(f string) bool { return path.Base(f) == ".gitkeep" })

	v := map[string]any{"schema_version": 1, "generated_by": meta.CommandName, "units": versions}
	if len(result.Config.Profiles) > 0 {
		v["profiles"] = result.Config.Profiles
	}
	if h := lock.Hash(os.DirFS(dir)); h != lock.None {
		v["lock"] = h
	}
	encoded, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return report, err
	}

	timeout := 2 * time.Minute
	if s := result.Config.Build.TestTimeoutSeconds; s > 0 {
		timeout = time.Duration(s) * time.Second
	}
	if report.Tests, err = test(dir, result.Units, engines, content, timeout); err != nil {
		return report, err
	}
	report.Passed = !slices.ContainsFunc(report.Tests, func(t Test) bool { return t.Status == adapter.Failed })

	content[versionFile] = append(encoded, '\n')
	target := filepath.Join(dir, output)
	if err := os.RemoveAll(target); err != nil {
		return report, err
	}
	// An earlier package is removed even on failure, so it is not taken as current.
	if !report.Passed {
		return report, nil
	}
	for name, data := range content {
		if err := put(filepath.Join(target, filepath.FromSlash(name)), data); err != nil {
			return report, err
		}
		report.Files = append(report.Files, name)
	}
	slices.Sort(report.Files)
	return report, nil
}

// shipped: engines ship unless marked otherwise, satellites only when marked.
func shipped(u *repo.Unit) bool {
	switch u.Kind {
	case "engine":
		return u.Shipped == nil || *u.Shipped
	case "satellite":
		return u.Shipped != nil && *u.Shipped
	}
	return false
}

// version of an engine without one of its own is the version of its node.
func version(u *repo.Unit, units []*repo.Unit) string {
	if u.Version != "" {
		return u.Version
	}
	for _, n := range units {
		if n.Kind == "node" && strings.HasPrefix(u.Dir, n.Dir+"/") {
			return n.Version
		}
	}
	return ""
}

// replaceable refuses to touch a dist/ that this command did not write.
func replaceable(dir string) error {
	target := filepath.Join(dir, output)
	info, err := os.Lstat(target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.IsDir() {
		entries, err := os.ReadDir(target)
		if err != nil || len(entries) == 0 {
			return err
		}
		var v struct {
			GeneratedBy string `json:"generated_by"`
		}
		data, err := os.ReadFile(filepath.Join(target, versionFile))
		if err == nil && json.Unmarshal(data, &v) == nil && v.GeneratedBy == meta.CommandName {
			return nil
		}
	}
	return fmt.Errorf("%s/ was not written by `package`: move it away first", output)
}

// collect reads the regular files of a shipped folder. Hidden files (secrets),
// installed dependencies, generated documents and links stay out.
func collect(dir, root string, content map[string][]byte, excluded *[]string) error {
	fsys := os.DirFS(dir)
	// A linked folder could bring anything from outside the project.
	if info, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(root))); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	} else if !info.IsDir() {
		*excluded = append(*excluded, root)
		return nil
	}
	return fs.WalkDir(fsys, root, func(name string, d fs.DirEntry, err error) error {
		if err != nil || name == root {
			return err
		}
		base := d.Name()
		out := strings.HasPrefix(base, ".") || base == "node_modules" || base == "__pycache__" ||
			base == "SPECS.md" || base == "DIGEST.md" || (!d.IsDir() && !d.Type().IsRegular())
		if out {
			*excluded = append(*excluded, name)
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		content[name], err = fs.ReadFile(fsys, name)
		return err
	})
}

func put(full string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o644)
}

// test runs the engine tests on a copy of the instance in which every source
// folder holds only what the package holds.
func test(dir string, units, engines []*repo.Unit, content map[string][]byte, timeout time.Duration) ([]Test, error) {
	tests := []Test{}
	run := slices.ContainsFunc(engines, func(u *repo.Unit) bool { return len(u.Adapter) > 0 })
	mirror := ""
	if run {
		parent := filepath.Join(dir, cache)
		_, statErr := os.Stat(parent)
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return tests, err
		}
		if errors.Is(statErr, fs.ErrNotExist) {
			defer os.Remove(parent) // only succeeds if empty
		}
		var err error
		if mirror, err = os.MkdirTemp(parent, "package-*"); err != nil {
			return tests, err
		}
		defer os.RemoveAll(mirror)
		var sources []string
		for _, u := range units {
			if u.Kind == "engine" || u.Kind == "satellite" {
				sources = append(sources, path.Join(u.Dir, "src"))
			}
		}
		if err := copyTree(dir, mirror, sources); err != nil {
			return tests, err
		}
		for name, data := range content {
			if err := put(filepath.Join(mirror, filepath.FromSlash(name)), data); err != nil {
				return tests, err
			}
		}
	}
	for _, u := range engines {
		t := Test{Unit: u.ID, Status: adapter.Skipped, Cases: []adapter.Case{}}
		if len(u.Adapter) == 0 {
			t.Reason = "engine without an adapter"
		} else if response, err := adapter.Run(filepath.Join(mirror, filepath.FromSlash(u.Dir)), u.Adapter, u.ID, timeout); err != nil {
			t.Status, t.Reason = adapter.Failed, err.Error()
		} else {
			t.Reason = response.Skipped
			t.Cases = append(t.Cases, response.Tests...)
			for _, c := range t.Cases {
				switch {
				case c.Status == adapter.Failed:
					t.Status = adapter.Failed
				case c.Status == adapter.Passed && t.Status != adapter.Failed:
					t.Status = adapter.Passed
				default:
					t.Reason = cmp.Or(t.Reason, c.Reason)
				}
			}
			if t.Status == adapter.Skipped {
				t.Reason = cmp.Or(t.Reason, "no test executed")
			}
		}
		tests = append(tests, t)
	}
	return tests, nil
}

// copyTree copies the instance without history, outputs and the folders to skip.
func copyTree(from, to string, skip []string) error {
	return fs.WalkDir(os.DirFS(from), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		if name == ".git" || name == cache || name == output || name == "trail" || slices.Contains(skip, name) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		source, target := filepath.Join(from, filepath.FromSlash(name)), filepath.Join(to, filepath.FromSlash(name))
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case d.Type()&fs.ModeSymlink != 0:
			// Installed dependencies use links. Without them a test fails and says why.
			if link, err := os.Readlink(source); err == nil {
				_ = os.Symlink(link, target)
			}
			return nil
		case !d.Type().IsRegular():
			return nil
		}
		return copyFile(source, target)
	})
}

func copyFile(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}
