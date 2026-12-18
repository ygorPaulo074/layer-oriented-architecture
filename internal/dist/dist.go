// Package dist cuida da distribuição: wrapper, cópia local (vendor) e troca de
// versão. Só o wrapper usa a rede.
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

	"arch-lod/internal/meta"
	"arch-lod/templates"
)

// wrapper lista os arquivos do wrapper e suas permissões.
var wrapper = []struct {
	name string
	mode os.FileMode
}{{meta.CommandName, 0o755}, {meta.CommandName + ".cmd", 0o644}, {meta.CommandName + ".ps1", 0o644}}

// WrapperFiles devolve o conteúdo de cada arquivo do wrapper.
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

// WriteWrapper grava o que faltar, sem sobrescrever.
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

// Vendor copia a ferramenta em execução para dentro do repositório. Vale só
// para o sistema e a arquitetura de quem executa.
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
	name := path.Join(".arch-lod/bin", meta.Version, asset)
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

// Change é o resultado de um upgrade.
type Change struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Upgrade fixa outra versão no blueprint (a da ferramenta em uso, por padrão).
// Ainda não há migrações: todos os arquivos estão no schema_version 1.
func Upgrade(dir, to string) (Change, error) {
	if to == "" {
		to = meta.Version
	}
	if !semver.MatchString(to) {
		return Change{}, fmt.Errorf("versão inválida: %q", to)
	}
	file := filepath.Join(dir, "blueprint.json")
	data, err := os.ReadFile(file)
	if err != nil {
		return Change{}, err
	}
	match := pinned.FindSubmatchIndex(data)
	if match == nil {
		return Change{}, errors.New("blueprint.json sem tool_version")
	}
	change := Change{From: string(data[match[4]:match[5]]), To: to}
	updated := append(append(append([]byte{}, data[:match[4]]...), to...), data[match[5]:]...)
	if err := os.WriteFile(file, updated, 0o644); err != nil {
		return change, err
	}
	return change, WriteWrapper(dir)
}
