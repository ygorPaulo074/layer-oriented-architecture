// Package trace liga regras ao código por tags, sem conhecer a linguagem.
package trace

import (
	"bytes"
	"errors"
	"io/fs"
	"regexp"
	"strconv"
	"strings"
)

// Weak é a força de uma ligação sem evidência de cobertura. Sem adaptador de
// linguagem (ainda não existe), toda ligação é fraca: a tag pode estar morta.
const Weak = "weak"

// Markers são as expressões do blueprint já compiladas. Header pode ser nil.
type Markers struct {
	Rule   *regexp.Regexp
	Header *regexp.Regexp
}

// Tag é uma marca de regra encontrada num arquivo.
type Tag struct {
	Rule     string `json:"rule"`
	Rev      int    `json:"rev"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Unit     string `json:"unit,omitempty"`
	Strength string `json:"strength,omitempty"`
}

// Header é a marca de cabeçalho que diz de qual engine é o arquivo.
type Header struct {
	ID   string
	File string
	Line int
}

// Onde há código: o núcleo e os fakes dos externos. Satélites não implementam regras.
var roots = []string{"core", "periphery/externals"}

// Scan percorre o código em ordem lexical.
func Scan(fsys fs.FS, m Markers) ([]Tag, []Header, error) {
	var tags []Tag
	var headers []Header
	for _, root := range roots {
		err := fs.WalkDir(fsys, root, func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				if file == root && errors.Is(err, fs.ErrNotExist) {
					return nil
				}
				return err
			}
			if d.IsDir() {
				switch d.Name() {
				case "node_modules", ".git", "dist":
					return fs.SkipDir
				}
				return nil
			}
			switch d.Name() {
			case "manifest.json", "state.json", "SPECS.md":
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			data, err := fs.ReadFile(fsys, file)
			if err != nil {
				return err
			}
			if bytes.IndexByte(data, 0) >= 0 { // binário
				return nil
			}
			for i, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSuffix(line, "\r")
				for _, match := range m.Rule.FindAllStringSubmatch(line, -1) {
					rev, err := strconv.Atoi(match[m.Rule.SubexpIndex("rev")])
					if err != nil {
						rev = 0 // nunca coincide com uma regra, então é relatada
					}
					tags = append(tags, Tag{Rule: match[m.Rule.SubexpIndex("id")], Rev: rev, File: file, Line: i + 1})
				}
				if m.Header == nil {
					continue
				}
				for _, match := range m.Header.FindAllStringSubmatch(line, -1) {
					headers = append(headers, Header{ID: match[m.Header.SubexpIndex("id")], File: file, Line: i + 1})
				}
			}
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
	}
	return tags, headers, nil
}
