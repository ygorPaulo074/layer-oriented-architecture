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

	"arch-lod/internal/cli"
)

type caseFile struct {
	Setup    [][]string `json:"setup"` // comandos que preparam a pasta
	Args     []string   `json:"args"`
	ExitCode int        `json:"exit_code"`
	Files    []string   `json:"files"`    // arquivos que precisam existir depois
	Volatile bool       `json:"volatile"` // a saída tem identificador e horário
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
	code := cli.Run(args, strings.NewReader(""), &stdout, &stderr)
	return stdout.Bytes(), code
}

// prepare copia o caso para uma pasta nova, para nunca alterar a suíte, e roda
// os comandos de preparação. "repo" é opcional.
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
			t.Fatalf("preparação %v saiu com %d\n%s", args, code, out)
		}
	}
	// "overlay" substitui arquivos depois da preparação: simula uma mudança.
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

			work := prepare(t, dir, c)
			out, code := execute(t, work, c.Args)
			var got map[string]any
			// Sem chaves esperadas, só importam a saída e os arquivos.
			if err := json.Unmarshal(out, &got); err != nil && len(want) > 0 {
				t.Fatalf("saída não é JSON: %v\n%s", err, out)
			}
			// Mensagens são livres; só o que está em expected.json é comparado.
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
					t.Errorf("%q\nobtido: %s\nesperado: %s", key, g, w)
				}
			}
			if code != c.ExitCode {
				t.Errorf("saída %d, esperada %d", code, c.ExitCode)
			}

			for _, f := range c.Files {
				if !exists(filepath.Join(work, f)) {
					t.Errorf("faltou o arquivo %s", f)
				}
			}

			// Determinismo: outra cópia nova dá a mesma saída e os mesmos arquivos.
			twin := prepare(t, dir, c)
			again, _ := execute(t, twin, c.Args)
			if !c.Volatile && os.Getenv("ARCH_LOD_BIN") == "" && !bytes.Equal(out, again) {
				t.Errorf("saída não determinística:\n%s\n%s", out, again)
			}
			for _, f := range c.Files {
				if f == ".gitignore" {
					continue
				}
				first, _ := os.ReadFile(filepath.Join(work, f))
				second, _ := os.ReadFile(filepath.Join(twin, f))
				if !bytes.Equal(first, second) {
					t.Errorf("arquivo não determinístico: %s", f)
				}
			}
		})
	}
}
