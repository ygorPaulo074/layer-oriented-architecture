package cli_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/cli"
)

type caseFile struct {
	Setup    [][]string `json:"setup"` // commands that prepare the folder
	Args     []string   `json:"args"`
	ExitCode int        `json:"exit_code"`
	Files    []string   `json:"files"`    // files that must exist afterwards
	Absent   []string   `json:"absent"`   // files that must not exist afterwards
	Volatile bool       `json:"volatile"` // the output has an id and a time
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func readJSON(t *testing.T, file string, into any) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
}

// execute runs the case in process or, with ARCH_LOD_BIN, in an external binary.
func execute(t *testing.T, repo string, args []string) ([]byte, int) {
	t.Helper()
	if bin := os.Getenv("ARCH_LOD_BIN"); bin != "" {
		cmd := exec.Command(bin, args...)
		cmd.Dir = repo
		out, err := cmd.Output()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return out, exit.ExitCode()
		}
		if err != nil {
			t.Fatal(err)
		}
		return out, 0
	}
	t.Chdir(repo)
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, strings.NewReader(""), &stdout, &stderr)
	return stdout.Bytes(), code
}

// prepare copies the case to a new folder, never changing the suite, and runs
// the setup commands. "repo" is optional.
func prepare(t *testing.T, dir string, c caseFile) string {
	t.Helper()
	work := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	if source := filepath.Join(dir, "repo"); exists(source) {
		if err := os.CopyFS(work, os.DirFS(source)); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range c.Setup {
		if out, code := execute(t, work, args); code != 0 {
			t.Fatalf("setup %v exited with %d\n%s", args, code, out)
		}
	}
	// "overlay" replaces files after setup: it simulates a change.
	if overlay := filepath.Join(dir, "overlay"); exists(overlay) {
		err := filepath.WalkDir(overlay, func(file string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			relative, err := filepath.Rel(overlay, file)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(work, relative), data, 0o644)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return work
}

func TestConformance(t *testing.T) {
	// The suite never uses the network.
	t.Setenv("ARCH_LOD_RELEASES_URL", "off")
	root, err := filepath.Abs("../../conformance/cases")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no conformance case")
	}
	for _, e := range entries {
		t.Run(e.Name(), func(t *testing.T) {
			dir := filepath.Join(root, e.Name())
			var c caseFile
			readJSON(t, filepath.Join(dir, "case.json"), &c)
			var want map[string]any
			readJSON(t, filepath.Join(dir, "expected.json"), &want)

			work := prepare(t, dir, c)
			out, code := execute(t, work, c.Args)
			var got map[string]any
			// With no expected keys, only the exit code and files matter.
			if err := json.Unmarshal(out, &got); err != nil && len(want) > 0 {
				t.Fatalf("the output is not JSON: %v\n%s", err, out)
			}
			// Messages are free; only what is in expected.json is compared.
			for _, list := range []string{"diagnostics", "warnings"} {
				items, _ := got[list].([]any)
				for _, item := range items {
					delete(item.(map[string]any), "message")
				}
			}
			for _, key := range slices.Sorted(maps.Keys(want)) {
				if !reflect.DeepEqual(got[key], want[key]) {
					g, _ := json.MarshalIndent(got[key], "", " ")
					w, _ := json.MarshalIndent(want[key], "", " ")
					t.Errorf("%q\ngot: %s\nwant: %s", key, g, w)
				}
			}
			if code != c.ExitCode {
				t.Errorf("exit %d, want %d", code, c.ExitCode)
			}

			for _, f := range c.Files {
				if !exists(filepath.Join(work, f)) {
					t.Errorf("missing file %s", f)
				}
			}

			for _, f := range c.Absent {
				if exists(filepath.Join(work, f)) {
					t.Errorf("file should not exist: %s", f)
				}
			}

			// Determinism: another fresh copy gives the same output and the same files.
			twin := prepare(t, dir, c)
			again, _ := execute(t, twin, c.Args)
			if !c.Volatile && os.Getenv("ARCH_LOD_BIN") == "" && !bytes.Equal(out, again) {
				t.Errorf("output is not deterministic:\n%s\n%s", out, again)
			}
			for _, f := range c.Files {
				if f == ".gitignore" {
					continue
				}
				first, _ := os.ReadFile(filepath.Join(work, f))
				second, _ := os.ReadFile(filepath.Join(twin, f))
				if !bytes.Equal(first, second) {
					t.Errorf("file is not deterministic: %s", f)
				}
			}
		})
	}
}
