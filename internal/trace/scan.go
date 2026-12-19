// Package trace links rules to code through tags, without knowing the language.
package trace

import (
	"bytes"
	"errors"
	"io/fs"
	"regexp"
	"strconv"
	"strings"
)

// Weak is the strength of a link without coverage evidence. Without a language
// adapter (none exists yet), every link is weak: the tag may be dead.
const Weak = "weak"

// Unlinked is the coverage of a rule without any marker (policy 3 of section 11.1).
const Unlinked = "unlinked"

// Markers are the compiled blueprint expressions. Header may be nil.
type Markers struct {
	Rule   *regexp.Regexp
	Header *regexp.Regexp
}

// Tag is a rule marker found in a file.
type Tag struct {
	Rule     string `json:"rule"`
	Rev      int    `json:"rev"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Unit     string `json:"unit,omitempty"`
	Strength string `json:"strength,omitempty"`
}

// Header is the header marker that says which engine the file belongs to.
type Header struct {
	ID   string
	File string
	Line int
}

// Where code lives: the core and the fakes of externals. Satellites implement no rules.
var roots = []string{"core", "periphery/externals"}

// Scan walks the code in lexical order.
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
			if bytes.IndexByte(data, 0) >= 0 { // binary
				return nil
			}
			for i, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSuffix(line, "\r")
				for _, match := range m.Rule.FindAllStringSubmatch(line, -1) {
					rev, err := strconv.Atoi(match[m.Rule.SubexpIndex("rev")])
					if err != nil {
						rev = 0 // never matches a rule, so it gets reported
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
