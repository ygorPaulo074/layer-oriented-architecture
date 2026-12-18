package cli_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"arch-lod/internal/cli"
)

type caseFile struct {
	Args     []string `json:"args"`
	ExitCode int      `json:"exit_code"`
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

// execute roda o caso no próprio processo ou, com ARCH_LOD_BIN, num binário externo.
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
	code := cli.Run(args, &stdout, &stderr)
	return stdout.Bytes(), code
}

func TestConformance(t *testing.T) {
	root, err := filepath.Abs("../../conformance/cases")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("nenhum caso de conformidade")
	}
	for _, e := range entries {
		t.Run(e.Name(), func(t *testing.T) {
			dir := filepath.Join(root, e.Name())
			var c caseFile
			readJSON(t, filepath.Join(dir, "case.json"), &c)
			var want map[string]any
			readJSON(t, filepath.Join(dir, "expected.json"), &want)

			out, code := execute(t, filepath.Join(dir, "repo"), c.Args)
			var got map[string]any
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatalf("saída não é JSON: %v\n%s", err, out)
			}
			// Mensagens são livres; só o que está em expected.json é comparado.
			for _, d := range got["diagnostics"].([]any) {
				delete(d.(map[string]any), "message")
			}
			for _, key := range slices.Sorted(maps.Keys(want)) {
				if !reflect.DeepEqual(got[key], want[key]) {
					g, _ := json.MarshalIndent(got[key], "", " ")
					w, _ := json.MarshalIndent(want[key], "", " ")
					t.Errorf("%q\nobtido: %s\nesperado: %s", key, g, w)
				}
			}
			if code != c.ExitCode {
				t.Errorf("saída %d, esperada %d", code, c.ExitCode)
			}

			again, _ := execute(t, ".", c.Args)
			if os.Getenv("ARCH_LOD_BIN") == "" && !bytes.Equal(out, again) {
				t.Error("saída não determinística")
			}
		})
	}
}
