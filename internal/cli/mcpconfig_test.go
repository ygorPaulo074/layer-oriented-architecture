package cli

import (
	"strings"
	"testing"
)

// Section 13.4: print the configuration of a client and change nothing.
func TestMCPConfigOnlyPrints(t *testing.T) {
	dir := t.TempDir()
	code, out := run(t, "mcp", "config", dir, "--client", "claude-code")
	if code != 0 || !strings.Contains(out, "mcpServers") || !strings.Contains(out, ".mcp.json") || exists(dir, ".mcp.json") {
		t.Error(code, out)
	}
	if _, all := run(t, "mcp", "config", "--client", "all"); !strings.Contains(all, "config.toml") || !strings.Contains(all, ".vscode/mcp.json") {
		t.Error(all)
	}
	for _, args := range [][]string{{"mcp", "config"}, {"mcp", "config", "--client", "other"}} {
		if code, _ := run(t, args...); code != ExitUsage {
			t.Error(args, code)
		}
	}
}

// Sections 11.2, 13.3 and Appendix A.
func TestAppendixFieldsAreAccepted(t *testing.T) {
	dir := instance(t, `{"disabled_phases":["executable","mutation"]}`)
	edit := func(old, new string) {
		data := read(t, dir, "blueprint.json")
		if !strings.Contains(data, old) {
			t.Fatal("missing", old, data)
		}
		write(t, dir, "blueprint.json", strings.Replace(data, old, new, 1))
	}
	edit(`"areas": [`, `"propose_only": ["core/**"], "areas": [`)
	for _, field := range []string{`"arch_version": "0.1.0"`, `"tooling"`, `"proposals"`, `"report_to_dev"`} {
		if !strings.Contains(read(t, dir, "blueprint.json"), field) {
			t.Error("init does not write", field)
		}
	}
	if code, out := run(t, "check", dir); code != 0 {
		t.Error(out)
	}
}
