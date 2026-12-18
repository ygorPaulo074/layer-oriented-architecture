package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// instance creates the example project with the given "build" section.
func instance(t *testing.T, section string) string {
	t.Helper()
	t.Setenv("ARCH_LOD_RELEASES_URL", "off")
	dir := filepath.Join(t.TempDir(), "p")
	if code := Run([]string{"init", dir, "--yes"}, strings.NewReader(""), io.Discard, io.Discard); code != 0 {
		t.Fatal("init", code)
	}
	path := filepath.Join(dir, "blueprint.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(data), "{", `{"build": `+section+`,`, 1)
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func run(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var out strings.Builder
	return Run(args, strings.NewReader(""), &out, io.Discard), out.String()
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
	return err == nil
}

const specPath = "core/domain/demo/node/hit-counter/SPECS.md"

func TestBuildGeneratesTheRequestedFilesInTheOutputRoot(t *testing.T) {
	// Tests are skipped: this is about generation only.
	dir := instance(t, `{"disabled_phases":["executable","mutation"],"report":["specs","digest","html"],"output":"generated"}`)
	code, out := run(t, "build", dir)
	if code != 0 || !strings.Contains(out, "phase report: passed") {
		t.Fatal(code, out)
	}
	for _, name := range []string{"generated/specs/" + specPath, "generated/DIGEST.md", "generated/report.html", "generated/.gitignore"} {
		if !exists(dir, name) {
			t.Error("missing", name)
		}
	}
	for _, name := range []string{specPath, "trail/DIGEST.md", "dist/report.html"} {
		if exists(dir, name) {
			t.Error("unexpected", name)
		}
	}
	page, _ := os.ReadFile(filepath.Join(dir, "generated", "report.html"))
	if !strings.Contains(string(page), "# DIGEST") {
		t.Error("the report does not include the digest of the output root")
	}
}

func TestOnlyTheRequestedFilesAndStandaloneCommandsFollowTheRoot(t *testing.T) {
	dir := instance(t, `{"disabled_phases":["executable","mutation"],"report":["digest"],"output":"out/docs"}`)
	run(t, "build", dir)
	if !exists(dir, "out/docs/DIGEST.md") || exists(dir, "out/docs/specs") || exists(dir, "out/docs/report.html") {
		t.Error("only the digest was requested")
	}
	run(t, "specs", dir)
	run(t, "report", dir)
	if !exists(dir, "out/docs/specs/"+specPath) || !exists(dir, "out/docs/report.html") {
		t.Error("standalone commands ignore the output root")
	}
}

func TestWithoutTheOptionNothingIsGenerated(t *testing.T) {
	dir := instance(t, `{"disabled_phases":["executable","mutation"]}`)
	_, out := run(t, "build", dir)
	if strings.Contains(out, "phase report") || exists(dir, specPath) || exists(dir, "dist/report.html") {
		t.Error(out)
	}
}

// The report phase never blocks, and never writes over sources or history.
func TestAnUnsafeOutputRootIsRefusedWithoutBlocking(t *testing.T) {
	for _, output := range []string{"core/x", "trail", "governance", "../out", ".", ".git/x"} {
		dir := instance(t, `{"disabled_phases":["executable","mutation"],"report":["specs"],"output":"`+output+`"}`)
		code, out := run(t, "build", dir)
		if code != 0 || !strings.Contains(out, "phase report: findings") {
			t.Error(output, code, out)
		}
		if found, _ := filepath.Glob(filepath.Join(dir, filepath.FromSlash(output), "specs")); len(found) != 0 {
			t.Error(output, "was written")
		}
	}
}
