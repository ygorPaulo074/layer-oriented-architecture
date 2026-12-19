// Package gen generates the derived artifacts: SPECS.md, DIGEST.md and test
// scenarios. Same input, same output: no clock, randomness or network.
package gen

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

// marker opens generated documents; without it, the file belongs to the developer.
const marker = "<!-- arch-lod:generated"

// Report says what the generator did.
type Report struct {
	Written     []string  `json:"written"`
	Kept        []string  `json:"kept"` // existed with manual edits and were not touched
	Diagnostics diag.List `json:"diagnostics"`
}

// ErrUnreadable means there is no readable instance to generate anything from.
var ErrUnreadable = errors.New("blueprint.json missing or unreadable")

func load(dir string) (repo.Result, Report, error) {
	result := repo.Load(os.DirFS(dir))
	report := Report{Written: []string{}, Kept: []string{}, Diagnostics: result.Diagnostics}
	for _, d := range result.Diagnostics {
		if d.Path == "blueprint.json" && (d.Code == "blueprint_missing" || d.Code == "json_invalid" || d.Code == "file_unreadable") {
			return result, report, ErrUnreadable
		}
	}
	return result, report, nil
}

// prepareOutput creates the output root, ignored by git, when there is one.
// A folder that already exists keeps its own rules.
func prepareOutput(dir, root string) error {
	if root == "" {
		return nil
	}
	full := filepath.Join(dir, filepath.FromSlash(root))
	if _, err := os.Stat(full); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(full, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(full, ".gitignore"), []byte("# Generated files are not versioned.\n*\n"), 0o644)
}

func hash(data []byte) string {
	return fmt.Sprintf("sha256:%x", sha256.Sum256(data))
}

// write stores an artifact. An existing file is only replaced if ours says it
// was generated and not edited.
func (r *Report) write(dir, name string, content []byte, ours func([]byte) bool) error {
	full := filepath.Join(dir, filepath.FromSlash(name))
	old, err := os.ReadFile(full)
	switch {
	case err == nil && bytes.Equal(old, content):
		return nil
	case err == nil && !ours(old):
		r.Kept = append(r.Kept, name)
		return nil
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(full, content, 0o644); err != nil {
		return err
	}
	r.Written = append(r.Written, name)
	return nil
}

func generatedDocument(old []byte) bool {
	return bytes.HasPrefix(old, []byte(marker))
}

func document(body string) []byte {
	return []byte(marker + " " + hash([]byte(body)) + " -->\n" + body)
}

// oneLine reduces outside text to a harmless excerpt inside `code`.
func oneLine(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "`", "'")), " ")
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200]) + "…"
	}
	return s
}

// canonical serializes with sorted keys, so the hash ignores formatting.
func canonical(v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := json.Unmarshal(data, &generic); err != nil {
		return nil, err
	}
	return json.Marshal(generic)
}
