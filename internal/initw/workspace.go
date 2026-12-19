package initw

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// register lists the instance in workspace.json at the root of the git
// repository (section 5.1).
func register(dir string) error {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-cdup").Output()
	if err != nil {
		return fmt.Errorf("a monorepo needs a git repository: %w", err)
	}
	up := strings.TrimSpace(string(out))
	root, err := filepath.Abs(filepath.Join(dir, filepath.FromSlash(up)))
	if err != nil {
		return err
	}
	full, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	instance, err := filepath.Rel(root, full)
	if err != nil {
		return err
	}
	name := filepath.Join(root, "workspace.json")
	workspace := struct {
		SchemaVersion int      `json:"schema_version"`
		Instances     []string `json:"instances"`
	}{SchemaVersion: 1}
	data, err := os.ReadFile(name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err == nil {
		value, err := schema.Parse(data)
		if err == nil {
			err = schema.Validate("workspace", value)
		}
		if err == nil {
			err = json.Unmarshal(schema.Clean(data), &workspace)
		}
		if err != nil {
			return fmt.Errorf("workspace.json: %w", err)
		}
	}
	if slices.Contains(workspace.Instances, filepath.ToSlash(instance)) {
		return nil
	}
	workspace.Instances = append(workspace.Instances, filepath.ToSlash(instance))
	slices.Sort(workspace.Instances)
	return os.WriteFile(name, encode(workspace), 0o644)
}
