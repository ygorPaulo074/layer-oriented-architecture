package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReport(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		full := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("blueprint.json", `{"schema_version":1,"name":"store","tool_version":"0.1.0","layers":[{"id":"intent","author": "human", "approval": "human"},{"id":"domain","author": "human", "approval": "human"},{"id":"node","author": "any", "approval": "proposal"},{"id":"engine","author": "ai", "approval": "none"}],"markers":{"rule":"@rule (?<id>[\\w.-]+)@(?<rev>\\d+)"}}`)
	write("core/domain/d/manifest.json", `{"schema_version":1,"id":"domain.d","kind":"domain","purpose":"<script>alert(1)</script>","members":[]}`)
	write("core/domain/d/node/n/manifest.json", `{"schema_version":1,"id":"node.n","kind":"node","purpose":"p","version":"1.0.0","uses":["node.ghost"]}`)
	write("periphery/externals/mail/manifest.json", `{"schema_version":1,"id":"external.mail","kind":"external","purpose":"p","verified_against_real":"never"}`)
	write("periphery/satellites/loose/x", "")
	write("governance/proposals/p1.json", `{"schema_version":1,"id":"p1","status":"open","author":"bot","summary":"replace everything","reason":"r"}`)
	write("trail/agents/bot/diary.md", "## 2026-12-18T10:00:00Z\n\ntried twice\n")

	first, err := HTML(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"<!doctype html>", "domain.d", "node.n", "reference_unknown", "external.mail", "never", "not auditable", "replace everything", "tried twice"} {
		if !strings.Contains(string(first), part) {
			t.Errorf("missing %q", part)
		}
	}
	if strings.Contains(string(first), "<script") {
		t.Error("project content was not escaped")
	}
	if strings.Contains(string(first), "http://") || strings.Contains(string(first), "https://") {
		t.Error("the report must be self-contained")
	}
	again, err := HTML(dir)
	if err != nil || string(again) != string(first) {
		t.Error("not deterministic")
	}
}
