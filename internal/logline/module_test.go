package logline

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/chain"
)

// The module that ships to production and the command share one chain.
func TestRecordingModuleSharesTheChain(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found")
	}
	dir := t.TempDir()
	module, err := os.ReadFile("../../templates/module/trail.mjs")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "trail.mjs"), module, 0o644)
	os.WriteFile(filepath.Join(dir, "app.mjs"), []byte(`
import { open } from "./trail.mjs";
const config = { profiles: { staging: { trail_detail: "full", windows: "enabled" }, production: { trail_detail: "audit", windows: "on_demand" } },
  units: { "engine.a": "1.2.0" }, lock: "sha256:x" };
const [environment] = process.argv.slice(2);
const trail = open({ root: "trail", environment, unit: "engine.a", config });
const odd = { "10": 1, "9": 2, "é<&>": "\u2028\u0001\b\u007f😀\ud800", "\ue000": 1, "😀": 1e21, f: 0.1, n: -0, u: undefined, d: new Date(0), big: "x".repeat(70000) };
for (let i = 0; i < 5; i++) trail.record({ type: "execution", duration_ms: 4, rules: ["r@1"], data: odd, input: { card: "4111", nested: [{ a: 1 }] }, output: { error: "DUPLICATE" } });
trail.metric("charge", 3);
`), 0o644)
	run := func(env string) {
		cmd := exec.Command(node, "app.mjs", env)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%v: %s", err, out)
		}
	}
	w := Writer{Root: filepath.Join(dir, "trail")}
	done := make(chan bool)
	for range 3 { // several processes on one file
		go func() { run("staging"); done <- true }()
	}
	for range 5 {
		if _, err := w.Write(Record{Type: "execution", Env: "staging", Source: "engine.a"}); err != nil {
			t.Error(err)
		}
	}
	for range 3 {
		<-done
	}
	run("production")

	if _, breaks := chain.Verify(os.DirFS(dir), []string{"trail"}); len(breaks) != 0 {
		t.Fatal(breaks)
	}
	count := map[string]int{}
	var masked string
	invalid, err := Read(filepath.Join(dir, "trail"), func(r Record) {
		count[r.Env+" "+r.Type]++
		if r.Env == "production" {
			in, _ := r.Input.(map[string]any)
			out, _ := r.Output.(map[string]any)
			masked, _ = in["card"].(string)
			if out["error"] != "DUPLICATE" || r.Versions["engine"] != "1.2.0" {
				t.Errorf("%+v %+v", r.Output, r.Versions)
			}
		}
	})
	if err != nil || invalid != 0 || masked != "***" {
		t.Error(err, invalid, masked)
	}
	if count["staging execution"] != 20 || count["staging metric"] != 3 || count["production execution"] != 5 || count["production metric"] != 0 {
		t.Error(count)
	}
}
