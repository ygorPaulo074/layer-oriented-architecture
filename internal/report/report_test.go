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
	write("blueprint.json", `{"schema_version":1,"name":"loja","tool_version":"0.1.0","layers":[{"id":"intent","governance":"human"},{"id":"domain","governance":"human"},{"id":"node","governance":"reinforced"},{"id":"engine","governance":"agents"}],"markers":{"rule":"@rule (?<id>[\\w.-]+)@(?<rev>\\d+)"}}`)
	write("core/domain/d/manifest.json", `{"schema_version":1,"id":"domain.d","kind":"domain","purpose":"<script>alert(1)</script>","members":[]}`)
	write("core/domain/d/node/n/manifest.json", `{"schema_version":1,"id":"node.n","kind":"node","purpose":"p","version":"1.0.0","uses":["node.ghost"]}`)
	write("periphery/externals/mail/manifest.json", `{"schema_version":1,"id":"external.mail","kind":"external","purpose":"p","verified_against_real":"never"}`)
	write("periphery/satellites/loose/x", "")
	write("governance/proposals/p1.json", `{"schema_version":1,"id":"p1","status":"open","author":"bot","summary":"trocar tudo","reason":"r"}`)
	write("trail/agents/bot/diary.md", "## 2026-12-18T10:00:00Z\n\ntentei duas vezes\n")

	first, err := HTML(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"<!doctype html>", "domain.d", "node.n", "reference_unknown", "external.mail", "never", "não auditável", "trocar tudo", "tentei duas vezes"} {
		if !strings.Contains(string(first), part) {
			t.Errorf("sem %q", part)
		}
	}
	if strings.Contains(string(first), "<script") {
		t.Error("conteúdo do projeto não foi escapado")
	}
	if strings.Contains(string(first), "http://") || strings.Contains(string(first), "https://") {
		t.Error("o relatório precisa ser autocontido")
	}
	again, err := HTML(dir)
	if err != nil || string(again) != string(first) {
		t.Error("não é determinístico")
	}
}
