package gov

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

const node = "core/domain/d/node/pay/manifest.json"

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "blueprint.json", `{"schema_version":1,"name":"x","tool_version":"0.1.0","layers":[{"id":"intent","author": "human", "approval": "human"},{"id":"domain","author": "human", "approval": "human"},{"id":"node","author": "any", "approval": "proposal"},{"id":"engine","author": "ai", "approval": "none"}],"markers":{"rule":"@rule (?<id>[\\w.-]+)@(?<rev>\\d+)"},"agents":[{"id":"bot","areas":["core/**"]}]}`)
	write(t, dir, "core/domain/d/manifest.json", `{"schema_version":1,"id":"domain.d","kind":"domain","purpose":"d","members":["node.pay"]}`)
	write(t, dir, node, `{"schema_version":1,"id":"node.pay","kind":"node","purpose":"p","version":"1.0.0"}`+"\n")
	return dir
}

func TestNewRuleAllocatesIds(t *testing.T) {
	dir := project(t)
	spec := RuleSpec{Text: "A \"text\".", Criticality: "invariant", Visibility: "public", Reason: "r"}
	for _, want := range []string{"r.pay.1", "r.pay.2"} {
		id, err := NewRule(dir, "node.pay", spec)
		if err != nil || id != want {
			t.Fatalf("%q %v", id, err)
		}
	}
	if result := repo.Load(os.DirFS(dir)); !result.Valid {
		t.Fatalf("%v\n%s", result.Diagnostics, read(t, dir, node))
	}
	if _, err := NewRule(dir, "node.pay", RuleSpec{Text: "x"}); err == nil {
		t.Error("accepted a rule without a reason")
	}
	if _, err := NewRule(dir, "node.none", spec); err == nil {
		t.Error("accepted a missing unit")
	}
}

func open(t *testing.T, dir string, files ...File) string {
	t.Helper()
	p, err := Propose(dir, Proposal{Author: "bot", Summary: "change", Reason: "because", Files: files})
	if err != nil || p.Status != "open" {
		t.Fatal(p, err)
	}
	return p.ID
}

func TestApplyRecordsDecision(t *testing.T) {
	dir := project(t)
	id := open(t, dir, File{Path: "core/domain/d/note.txt", Content: "hi\n"})
	if len(Open(dir)) != 1 {
		t.Fatal("proposal not listed")
	}
	if _, err := Decide(dir, id, "approved", "", "ok"); err == nil {
		t.Fatal("decision without an author")
	}
	d, err := Decide(dir, id, "approved", "master-ai", "makes sense")
	if err != nil || d.Communicated != "pending" {
		t.Fatal(d, err)
	}
	if read(t, dir, "core/domain/d/note.txt") != "hi\n" || len(Open(dir)) != 0 {
		t.Error("did not apply")
	}
	if _, err := Decide(dir, id, "rejected", "dev", "late"); err == nil {
		t.Error("decided twice")
	}
	if got := Uncommunicated(dir); len(got) != 1 || got[0].ID != d.ID {
		t.Fatalf("%+v", got)
	}
	before := read(t, dir, "governance/decisions/decisions.jsonl")
	if _, err := Acknowledge(dir, d.ID, "acknowledged"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(read(t, dir, "governance/decisions/decisions.jsonl"), before) || len(Uncommunicated(dir)) != 0 {
		t.Error("history rewritten or still pending")
	}
	r, err := Revert(dir, d.ID, "dev", "that was not it")
	if err != nil || r.Corrects != d.ID || r.Decision != "reverted" {
		t.Fatal(r, err)
	}
}

func TestRejectChangesNothingAndUnsafePathsFail(t *testing.T) {
	dir := project(t)
	id := open(t, dir, File{Path: "core/a.txt", Content: "x"})
	if _, err := Decide(dir, id, "rejected", "dev", "no"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "core/a.txt")); err == nil {
		t.Error("a rejected proposal was applied")
	}
	for _, path := range []string{"../outside", "trail/x", "governance/decisions/decisions.jsonl", ".git/config", "Trail/x", "governance/./decisions/x"} {
		if _, err := Propose(dir, Proposal{Author: "bot", Summary: "s", Reason: "r", Files: []File{{Path: path}}}); err == nil {
			t.Errorf("accepted path %q", path)
		}
	}
}

func TestDecisionMissing(t *testing.T) {
	dir := project(t)
	write(t, dir, "governance/proposals/prop.0001.json", `{"schema_version":1,"id":"prop.0001","status":"approved","author":"bot","summary":"s","reason":"r"}`)
	found := Check(os.DirFS(dir))
	if len(found) != 1 || found[0].Code != "decision_missing" {
		t.Fatalf("%v", found)
	}
}

func TestApproveWritesStateAndDecision(t *testing.T) {
	dir := project(t)
	d, err := Approve(dir, "node.pay", "dev", "ready")
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Lifecycle string `json:"lifecycle"`
		Approved  struct {
			Version, Decision string
			Revision          int
		}
	}
	if err := json.Unmarshal([]byte(read(t, dir, "core/domain/d/node/pay/state.json")), &s); err != nil {
		t.Fatal(err)
	}
	if s.Lifecycle != "approved" || s.Approved.Version != "1.0.0" || s.Approved.Decision != d.ID || s.Approved.Revision < 1 {
		t.Errorf("%+v", s)
	}
	if result := repo.Load(os.DirFS(dir)); !result.Valid || result.Approved != 1 {
		t.Errorf("%v", result.Diagnostics)
	}
}

func TestChangelogAndDiaryOnlyAppend(t *testing.T) {
	dir := project(t)
	e, err := Changelog(dir, Entry{Agent: "bot", Changes: []string{"a"}})
	if err != nil || e.TaskOrigin != "self_declared" || e.LockHashEnd == "" {
		t.Fatal(e, err)
	}
	if err := Diary(dir, "bot", "first"); err != nil {
		t.Fatal(err)
	}
	log := read(t, dir, "trail/agents/bot/changelog.jsonl")
	diary := read(t, dir, "trail/agents/bot/diary.md")
	if _, err := Changelog(dir, Entry{Agent: "bot", Changes: []string{"b"}}); err != nil {
		t.Fatal(err)
	}
	if err := Diary(dir, "bot", "second"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "trail/agents/bot/changelog.jsonl"); !strings.HasPrefix(got, log) || strings.Count(got, "\n") != 2 {
		t.Error("changelog rewritten")
	}
	if got := read(t, dir, "trail/agents/bot/diary.md"); !strings.HasPrefix(got, diary) || !slices.Contains(strings.Split(got, "\n"), "second") {
		t.Error("diary rewritten")
	}
	if _, err := Changelog(dir, Entry{Agent: "../x"}); err == nil {
		t.Error("agent with an unsafe name")
	}
}
