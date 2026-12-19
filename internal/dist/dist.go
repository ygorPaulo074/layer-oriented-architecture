// Package dist handles distribution: wrapper, local copy (vendor) and version
// change. Only the wrapper uses the network.
package dist

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
	"github.com/ygorPaulo074/layer-oriented-architecture/templates"
)

// wrapper lists the wrapper files and their permissions.
var wrapper = []struct {
	name string
	mode os.FileMode
}{{meta.CommandName, 0o755}, {meta.CommandName + ".cmd", 0o644}, {meta.CommandName + ".ps1", 0o644}}

// WrapperFiles returns the content of each wrapper file.
func WrapperFiles() (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, w := range wrapper {
		data, err := fs.ReadFile(templates.FS, "wrapper/"+w.name)
		if err != nil {
			return nil, err
		}
		out[w.name] = data
	}
	return out, nil
}

// WriteWrapper writes what is missing, without overwriting.
func WriteWrapper(dir string) error {
	content, err := WrapperFiles()
	if err != nil {
		return err
	}
	for _, w := range wrapper {
		f, err := os.OpenFile(filepath.Join(dir, w.name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, w.mode)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		_, err = f.Write(content[w.name])
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	return nil
}

// Vendor copies the running tool into the repository. It only serves the system
// and architecture of whoever runs it.
func Vendor(dir string) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return "", err
	}
	asset := fmt.Sprintf("%s-%s-%s", meta.CommandName, runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		asset += ".exe"
	}
	name := path.Join(".arch-lod/bin", meta.CurrentVersion(), asset)
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	return name, os.WriteFile(full, data, 0o755)
}

var (
	semver = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	pinned = regexp.MustCompile(`("tool_version"\s*:\s*")(\d+\.\d+\.\d+)(")`)
)

// Change is the result of an upgrade.
type Change struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Agents whose areas were replaced by types, and those left as they were.
	Converted   []string `json:"converted,omitempty"`
	Unconverted []string `json:"unconverted,omitempty"`
}

// Upgrade pins another version in the blueprint (the newest published one the
// tool knows, by default).
// Past 0.1.0 it also replaces the default areas of agents by types.
func Upgrade(dir, to string) (Change, error) {
	if to == "" {
		to = meta.PublishedVersion
	}
	if !semver.MatchString(to) {
		return Change{}, fmt.Errorf("invalid version: %q", to)
	}
	file := filepath.Join(dir, "blueprint.json")
	data, err := os.ReadFile(file)
	if err != nil {
		return Change{}, err
	}
	match := pinned.FindSubmatchIndex(data)
	if match == nil {
		return Change{}, errors.New("blueprint.json without tool_version")
	}
	change := Change{From: string(data[match[4]:match[5]]), To: to}
	updated := append(append(append([]byte{}, data[:match[4]]...), to...), data[match[5]:]...)
	if compare(to, "0.1.0") > 0 {
		updated, change.Converted, change.Unconverted = convertAreas(updated)
	}
	if err := os.WriteFile(file, updated, 0o644); err != nil {
		return change, err
	}
	return change, WriteWrapper(dir)
}
