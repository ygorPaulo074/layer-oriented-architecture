// Package conform checks one change of an agent against the policies of
// chapter 11. Configuration and rulebook come from the base version, never from
// the change under review.
package conform

import (
	"archive/tar"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/adapter"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/build"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/lock"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// Report is the result of the verification.
type Report struct {
	Base        string    `json:"base"`
	Agent       string    `json:"agent"`
	Conditions  []string  `json:"conditions"`
	Diagnostics diag.List `json:"diagnostics"`
	Warnings    diag.List `json:"warnings"`
	Passed      bool      `json:"passed"`
}

type change struct{ status, path string }

type policy struct {
	ID          string `json:"id"`
	Enforcement string `json:"enforcement"`
	Level       string `json:"level"`
}

// policyOf names the policy behind each finding. Findings without one protect
// history and cannot be configured.
var policyOf = map[string]string{
	"lock_hash_stale": "read-specs", "outside_area": "respect-areas", "agent_undeclared": "respect-areas",
	"test_weakened": "keep-validators", "proposal_required": "propose-divergence",
	"version_changed": "no-versioning", "attempt_ceiling": "attempt-limit", "changelog_missing": "keep-changelog",
}

func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "core.quotepath=false"}, args...)...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(errOut.String()))
	}
	return out.Bytes(), nil
}

// export writes the project as it was in the base commit.
func export(dir, commit, to string) error {
	data, err := git(dir, "-c", "core.autocrlf=false", "archive", "--format=tar", commit)
	if err != nil {
		return err
	}
	r := tar.NewReader(bytes.NewReader(data))
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || !filepath.IsLocal(h.Name) {
			continue
		}
		full := filepath.Join(to, filepath.FromSlash(h.Name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		content, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		if err := os.WriteFile(full, content, h.FileInfo().Mode().Perm()); err != nil {
			return err
		}
	}
}

func changes(dir, commit string) ([]change, error) {
	tracked, err := git(dir, "diff", "--name-status", "--no-renames", "--relative", "-z", commit, "--", ".")
	if err != nil {
		return nil, err
	}
	untracked, err := git(dir, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	var out []change
	fields := strings.Split(strings.TrimRight(string(tracked), "\x00"), "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		out = append(out, change{fields[i], fields[i+1]})
	}
	for _, name := range strings.Split(strings.TrimRight(string(untracked), "\x00"), "\x00") {
		if name != "" {
			out = append(out, change{"A", name})
		}
	}
	// What the tool itself produces is not a change of the agent.
	return slices.DeleteFunc(out, func(c change) bool {
		return strings.HasPrefix(c.path, ".cache/") || strings.HasPrefix(c.path, "dist/")
	}), nil
}

func covered(patterns []string, name string) bool {
	return slices.ContainsFunc(patterns, func(p string) bool { return repo.Glob(p).MatchString(name) })
}

func text(fsys fs.FS, name string) string {
	data, _ := fs.ReadFile(fsys, name)
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func versionOf(content string) (version string, ok bool) {
	var m struct {
		Version string `json:"version"`
	}
	return m.Version, json.Unmarshal(schema.Clean([]byte(content)), &m) == nil
}

// approved maps each file of an approved proposal to the approved contents.
func approved(fsys fs.FS) map[string][]string {
	out := map[string][]string{}
	names, _ := fs.Glob(fsys, "governance/proposals/*.json")
	for _, name := range names {
		var p struct {
			Status string `json:"status"`
			Files  []struct{ Path, Content string }
		}
		if json.Unmarshal(schema.Clean([]byte(text(fsys, name))), &p) != nil || p.Status != "approved" {
			continue
		}
		for _, f := range p.Files {
			out[f.Path] = append(out[f.Path], strings.ReplaceAll(f.Content, "\r\n", "\n"))
		}
	}
	return out
}

// Verify compares the working copy of dir with the base commit.
func Verify(dir, base, agent string) (Report, error) {
	report := Report{Agent: agent, Diagnostics: diag.List{}, Warnings: diag.List{}, Passed: true, Conditions: []string{
		"the agent identity is the one given by the caller, not proven by the platform",
		"the result only holds if this runs where the agent has no control",
	}}
	sha, err := git(dir, "rev-parse", "--verify", "--end-of-options", base+"^{commit}")
	if err != nil {
		return report, err
	}
	report.Base = strings.TrimSpace(string(sha))
	temporary, err := os.MkdirTemp("", "arch-lod-base-*")
	if err != nil {
		return report, err
	}
	defer os.RemoveAll(temporary)
	if err := export(dir, report.Base, temporary); err != nil {
		return report, err
	}
	before, after := os.DirFS(temporary), os.DirFS(dir)
	original := repo.Load(before)
	config := original.Config
	var policies struct {
		Policies []policy `json:"policies"`
	}
	_ = json.Unmarshal(schema.Clean([]byte(text(before, "governance/rulebook/policies.json"))), &policies)
	list, err := changes(dir, report.Base)
	if err != nil {
		return report, err
	}

	var found diag.List
	var allowed, proposeOnly func(name string) bool
	i := slices.IndexFunc(config.Agents, func(a repo.Agent) bool { return a.ID == agent })
	if i < 0 {
		found.Add("agent_undeclared", "", "", agent)
	} else {
		allowed, proposeOnly = assignment(config.Agents[i], locator(original.Units, repo.Load(after).Units))
	}

	own := "trail/agents/" + agent + "/"
	changelog := own + "changelog.jsonl"
	accepted := approved(after)
	worked := false
	for _, c := range list {
		name := c.path
		trail := slices.ContainsFunc(append([]string{"trail"}, config.TrailFolders()...), func(folder string) bool {
			return strings.HasPrefix(name, folder+"/")
		})
		history := strings.HasPrefix(name, "governance/decisions/") || (strings.HasPrefix(name, own))
		if history && !strings.HasPrefix(text(after, name), text(before, name)) {
			found.Add("history_rewritten", name, "")
		}
		switch {
		case strings.HasPrefix(name, own) || path.Base(name) == ".gitkeep":
			continue
		case trail:
			found.Add("trail_modified", name, "")
			continue
		}
		worked = true
		// Proposing is always allowed; deciding is not.
		if c.status == "A" && strings.HasPrefix(name, "governance/proposals/") && strings.Contains(text(after, name), `"open"`) {
			continue
		}
		if c.status == "D" && strings.Contains("/"+name, "/tests/") {
			found.Add("test_weakened", name, "", "test file removed")
		}
		content := text(after, name)
		if slices.Contains(accepted[name], content) {
			continue // the developer or the approver already accepted exactly this
		}
		if i >= 0 {
			// Whatever its types, an agent does not change its own assignment.
			own := name == "blueprint.json" && reassigned(text(before, name), content, agent)
			if own || !allowed(name) {
				found.Add("outside_area", name, "", agent)
			}
			if proposeOnly(name) {
				found.Add("proposal_required", name, "")
			}
		}
		if path.Base(name) == "manifest.json" && c.status == "M" {
			old, ok1 := versionOf(text(before, name))
			now, ok2 := versionOf(content)
			if ok1 && ok2 && old != now {
				found.Add("version_changed", name, "", old, now)
			}
		}
	}

	if worked {
		added, _ := strings.CutPrefix(text(after, changelog), text(before, changelog))
		if strings.TrimSpace(added) == "" {
			found.Add("changelog_missing", changelog, "")
		}
		current := lock.Hash(before)
		for _, line := range strings.Split(added, "\n") {
			var e struct {
				Start string `json:"lock_hash_start"`
			}
			if json.Unmarshal([]byte(line), &e) == nil && current != lock.None && e.Start != current {
				found.Add("lock_hash_stale", changelog, "", e.Start)
			}
		}
		weakened, unavailable := tests(dir, temporary, list)
		found = append(found, weakened...)
		report.Warnings = append(report.Warnings, unavailable...)
	}
	if signature, n := repeated(dir, config, agent); config.Attempts > 0 && n >= config.Attempts {
		found.Add("attempt_ceiling", "", "", n, signature)
	}

	for _, d := range found {
		level := build.LevelOf(config.Reactions, d)
		id, configurable := policyOf[d.Code]
		if !configurable {
			level = build.Block
		} else if j := slices.IndexFunc(policies.Policies, func(p policy) bool { return p.ID == id }); j >= 0 {
			if p := policies.Policies[j]; p.Enforcement == "guidance" {
				continue
			} else {
				level = cmp.Or(p.Level, level)
			}
		}
		d.Level = level
		report.Diagnostics = append(report.Diagnostics, d)
		report.Passed = report.Passed && level != build.Block
	}
	report.Diagnostics.Sort()
	return report, nil
}

// tests runs the tests of both versions: a case that passed and is now gone or
// skipped is a weakened validator. A failing one is an ordinary build finding.
func tests(dir, temporary string, list []change) (weakened, unavailable diag.List) {
	// Installed dependencies are not in git: borrow them for the base version.
	var links []string
	_ = filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || d.Name() != "node_modules" {
			return nil
		}
		if rel, err := filepath.Rel(dir, name); err == nil {
			link := filepath.Join(temporary, rel)
			if os.Symlink(name, link) == nil {
				links = append(links, link)
			}
		}
		return fs.SkipDir
	})
	// Links are removed first, so cleaning up never reaches the real folders.
	defer func() {
		for _, link := range links {
			os.Remove(link)
		}
	}()
	base := build.Run(temporary)
	if len(base.Tests) == 0 {
		return nil, nil
	}
	passed := map[string]bool{}
	for _, t := range build.Run(dir).Tests {
		for _, c := range t.Cases {
			passed[t.Unit+" "+c.ID] = c.Status != adapter.Skipped
		}
	}
	for _, t := range base.Tests {
		if t.Status == build.Skipped {
			unavailable.Add("test_baseline_unavailable", "", t.Unit, t.Reason)
		}
		for _, c := range t.Cases {
			if c.Status == adapter.Passed && !passed[t.Unit+" "+c.ID] {
				weakened.Add("test_weakened", "", t.Unit, "case "+c.ID+" no longer runs")
			}
		}
	}
	return weakened, unavailable
}

// repeated counts how many of the last failed builds of the agent share a
// failure signature (section 11.2).
func repeated(dir string, config repo.Config, agent string) (signature string, count int) {
	var builds []logline.Record
	for _, folder := range config.TrailFolders() {
		_, _ = logline.Read(filepath.Join(dir, filepath.FromSlash(folder)), func(r logline.Record) {
			if r.Type == "build" && r.Agent == agent {
				builds = append(builds, r)
			}
		})
	}
	slices.SortFunc(builds, func(a, b logline.Record) int { return cmp.Compare(a.Timestamp, b.Timestamp) })
	var common map[string]int
	for i := len(builds) - 1; i >= 0; i-- {
		if passed, _ := builds[i].Data["passed"].(bool); passed {
			break
		}
		findings, _ := builds[i].Data["findings"].([]any)
		here := map[string]bool{}
		for _, f := range findings {
			m, _ := f.(map[string]any)
			s, _ := m["signature"].(string)
			here[s] = true
		}
		if common == nil {
			common = map[string]int{}
			for s := range here {
				common[s] = 0
			}
		}
		for s, n := range common {
			// Only unbroken runs count.
			if here[s] && n == len(builds)-1-i {
				common[s] = n + 1
			}
		}
	}
	for s, n := range common {
		if n > count || n == count && s < signature {
			signature, count = s, n
		}
	}
	return signature, count
}
