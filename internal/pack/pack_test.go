package pack

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestMain doubles as the engine adapter: the test binary is run again in the
// engine folder of the package.
func TestMain(m *testing.M) {
	if mode := os.Getenv("PACK_ADAPTER"); mode != "" {
		exists := func(name string) bool { _, err := os.Stat(name); return err == nil }
		status := "passed"
		switch {
		case !exists("src/main.txt") || !exists("tests/check.txt"):
			status = "failed"
		case mode == "clean" && (exists("src/.env") || exists("../b/src/main.txt")):
			status = "failed" // the sources leaked into the tested package
		case mode == "needs-excluded" && !exists("src/.env"):
			status = "failed"
		}
		fmt.Printf(`{"protocol":1,"tests":[{"id":"t","status":%q}]}`, status)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

const (
	node    = "core/domain/d/node/n"
	engineA = node + "/engine/a"
	engineB = node + "/engine/b"
)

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

func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	adapter, _ := json.Marshal([]string{self})
	write(t, dir, "blueprint.json", `{"schema_version":1,"name":"x","tool_version":"0.1.0","layers":[{"id":"intent","author":"human","approval":"human"},{"id":"domain","author":"human","approval":"human"},{"id":"node","author":"any","approval":"proposal"},{"id":"engine","author":"ai","approval":"none"}],"markers":{"rule":"@rule (?<id>[\\w.-]+)@(?<rev>\\d+)"}}`)
	write(t, dir, "lock.json", `{"schema_version":1,"tool_version":"0.1.0","units":{}}`)
	write(t, dir, "core/domain/d/manifest.json", `{"schema_version":1,"id":"domain.d","kind":"domain","purpose":"d","members":["node.n"]}`)
	write(t, dir, node+"/manifest.json", `{"schema_version":1,"id":"node.n","kind":"node","purpose":"n","version":"1.2.0"}`)
	write(t, dir, engineA+"/manifest.json", `{"schema_version":1,"id":"engine.a","kind":"engine","purpose":"a","language":"x","adapter":`+string(adapter)+`}`)
	write(t, dir, engineA+"/src/main.txt", "code")
	write(t, dir, engineA+"/src/sub/more.txt", "more")
	write(t, dir, engineA+"/src/.env", "SECRET=1")
	write(t, dir, engineA+"/src/SPECS.md", "generated")
	write(t, dir, engineA+"/tests/check.txt", "test")
	write(t, dir, engineB+"/manifest.json", `{"schema_version":1,"id":"engine.b","kind":"engine","purpose":"b","language":"x","shipped":false,"adapter":["no-such-program"]}`)
	write(t, dir, engineB+"/src/main.txt", "in memory")
	write(t, dir, "periphery/satellites/on/manifest.json", `{"schema_version":1,"id":"satellite.on","kind":"satellite","purpose":"s","shipped":true}`)
	write(t, dir, "periphery/satellites/on/src/s.txt", "s")
	write(t, dir, "periphery/satellites/off/manifest.json", `{"schema_version":1,"id":"satellite.off","kind":"satellite","purpose":"s"}`)
	write(t, dir, "periphery/satellites/off/src/s.txt", "s")
	write(t, dir, "trail/module/record.txt", "module")
	write(t, dir, "trail/module/.gitkeep", "")
	return dir
}

func files(t *testing.T, root string) []string {
	t.Helper()
	found := []string{}
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			found = append(found, name)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestPackageShipsOnlyTheAllowlist(t *testing.T) {
	t.Setenv("PACK_ADAPTER", "clean")
	dir := project(t)
	want := []string{
		engineA + "/src/main.txt",
		engineA + "/src/sub/more.txt",
		"periphery/satellites/on/src/s.txt",
		"trail/module/record.txt",
		"version.json",
	}
	var first []byte
	for range 2 { // the second run replaces its own dist/
		report, err := Build(dir)
		if err != nil || !report.Passed {
			t.Fatalf("%+v %v", report, err)
		}
		if got := files(t, filepath.Join(dir, "dist")); !slices.Equal(got, want) {
			t.Fatalf("dist: %q", got)
		}
		if !slices.Equal(report.Files, want) {
			t.Errorf("report: %q", report.Files)
		}
		if !slices.Equal(report.Excluded, []string{engineA + "/src/.env", engineA + "/src/SPECS.md"}) {
			t.Errorf("excluded: %q", report.Excluded)
		}
		if len(report.Tests) != 1 || report.Tests[0].Unit != "engine.a" || report.Tests[0].Status != "passed" {
			t.Errorf("tests: %+v", report.Tests)
		}
		data, err := os.ReadFile(filepath.Join(dir, "dist", "version.json"))
		if err != nil {
			t.Fatal(err)
		}
		if first != nil && string(first) != string(data) {
			t.Error("version.json is not deterministic")
		}
		first = data
	}
	var v struct {
		GeneratedBy string            `json:"generated_by"`
		Lock        string            `json:"lock"`
		Units       map[string]string `json:"units"`
	}
	if err := json.Unmarshal(first, &v); err != nil {
		t.Fatal(err)
	}
	if v.GeneratedBy != "arch-lod" || !strings.HasPrefix(v.Lock, "sha256:") || v.Units["engine.a"] != "1.2.0" || len(v.Units) != 2 {
		t.Errorf("%s", first)
	}
	if _, err := os.Stat(filepath.Join(dir, ".cache")); !os.IsNotExist(err) {
		t.Error("the test copy was left behind")
	}
}

func TestAPackageThatFailsItsTestsIsNotPublished(t *testing.T) {
	dir := project(t)
	t.Setenv("PACK_ADAPTER", "clean")
	if r, err := Build(dir); err != nil || !r.Passed {
		t.Fatalf("%+v %v", r, err)
	}
	// Passes on the sources, fails on the package.
	t.Setenv("PACK_ADAPTER", "needs-excluded")
	report, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	if report.Passed || report.Tests[0].Status != "failed" || len(report.Files) != 0 {
		t.Fatalf("%+v", report)
	}
	if _, err := os.Stat(filepath.Join(dir, "dist")); !os.IsNotExist(err) {
		t.Error("an earlier package must not be left as if it were current")
	}
}

func TestAForeignDistIsNeverTouched(t *testing.T) {
	t.Setenv("PACK_ADAPTER", "clean")
	dir := project(t)
	write(t, dir, "dist/mine.js", "keep")
	if _, err := Build(dir); err == nil {
		t.Fatal("expected a refusal")
	}
	if got := files(t, filepath.Join(dir, "dist")); !slices.Equal(got, []string{"mine.js"}) {
		t.Errorf("dist: %q", got)
	}
}

func TestAnUnreadableManifestStopsThePackage(t *testing.T) {
	dir := project(t)
	write(t, dir, engineB+"/manifest.json", `{`)
	if _, err := Build(dir); err == nil {
		t.Fatal("what ships cannot be decided with a broken manifest")
	}
}
