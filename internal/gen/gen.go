// Package gen gera os artefatos derivados: SPECS.md, DIGEST.md e cenários de
// teste. Mesma entrada, mesma saída: nada de relógio, aleatoriedade ou rede.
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

	"arch-lod/internal/diag"
	"arch-lod/internal/repo"
)

// marker abre os documentos gerados; sem ele, o arquivo é do dev.
const marker = "<!-- arch-lod:generated"

// Report diz o que o gerador fez.
type Report struct {
	Written     []string  `json:"written"`
	Kept        []string  `json:"kept"` // existiam com edição manual e não foram tocados
	Diagnostics diag.List `json:"diagnostics"`
}

// ErrUnreadable indica que não há instância legível para gerar nada.
var ErrUnreadable = errors.New("blueprint.json ausente ou ilegível")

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

func hash(data []byte) string {
	return fmt.Sprintf("sha256:%x", sha256.Sum256(data))
}

// write grava um artefato. Um arquivo existente só é substituído se ours disser
// que foi gerado e não editado.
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

// oneLine reduz texto de fora a um trecho inofensivo dentro de `código`.
func oneLine(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "`", "'")), " ")
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200]) + "…"
	}
	return s
}

// canonical serializa com chaves em ordem, para o hash ignorar formatação.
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
