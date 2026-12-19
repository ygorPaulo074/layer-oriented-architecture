package lock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

// span locates the value of a key (or list item) without rewriting the rest.
type span struct {
	key        string
	start, end int
}

func members(data []byte) ([]span, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	open, err := dec.Token()
	if err != nil {
		return nil, err
	}
	var out []span
	for dec.More() {
		s := span{}
		if open == json.Delim('{') {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			s.key, _ = key.(string)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		s.end = int(dec.InputOffset())
		s.start = s.end - len(raw)
		out = append(out, s)
	}
	return out, nil
}

func find(list []span, key string) (span, bool) {
	for _, s := range list {
		if s.key == key {
			return s, true
		}
	}
	return span{}, false
}

// bumpRev adds 1 to the "revision" of the rule, changing only those bytes of the manifest.
func bumpRev(data []byte, id string, rev int) ([]byte, error) {
	top, err := members(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if err != nil {
		return nil, err
	}
	offset := len(data) - len(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	rules, found := find(top, "rules")
	if !found {
		return nil, errors.New("manifest without rules")
	}
	base := offset + rules.start
	items, err := members(data[base : offset+rules.end])
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		at := base + item.start
		fields, err := members(data[at : base+item.end])
		if err != nil {
			return nil, err
		}
		idSpan, found := find(fields, "id")
		if !found || string(data[at+idSpan.start:at+idSpan.end]) != strconv.Quote(id) {
			continue
		}
		next := strconv.Itoa(rev + 1)
		if r, has := find(fields, "revision"); has {
			return bytes.Join([][]byte{data[:at+r.start], []byte(next), data[at+r.end:]}, nil), nil
		}
		end := at + idSpan.end
		return bytes.Join([][]byte{data[:end], []byte(`, "revision": ` + next), data[end:]}, nil), nil
	}
	return nil, fmt.Errorf("rule %q not found in the manifest", id)
}

// Revise marks a new revision of the rule and returns the rev in force. With
// editorial, the rev does not rise and the correction is recorded with its approver.
func Revise(dir, id string, editorial *Editorial) (int, error) {
	result := repo.Load(os.DirFS(dir))
	for _, u := range result.Units {
		for _, r := range u.Rules {
			if r.ID != id {
				continue
			}
			rev := max(r.Rev, 1)
			if editorial != nil {
				if editorial.Reason == "" || editorial.ApprovedBy == "" {
					return rev, errors.New("an editorial correction requires a reason and who approved it")
				}
				record := *editorial
				record.SchemaVersion, record.Rule, record.Rev, record.TextHash = 1, id, rev, hash(r.Text)
				return rev, appendEditorial(dir, record)
			}
			name := filepath.Join(dir, filepath.FromSlash(path.Join(u.Dir, "manifest.json")))
			data, err := os.ReadFile(name)
			if err != nil {
				return rev, err
			}
			updated, err := bumpRev(data, id, rev)
			if err != nil {
				return rev, err
			}
			return rev + 1, os.WriteFile(name, updated, 0o644)
		}
	}
	return 0, fmt.Errorf("rule %q does not exist", id)
}

// InsertRule appends the rule to the manifest without rewriting the rest.
func InsertRule(data, rule []byte) ([]byte, error) {
	body := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	offset := len(data) - len(body)
	top, err := members(body)
	if err != nil {
		return nil, err
	}
	if len(top) == 0 {
		return nil, errors.New("the manifest is not an object")
	}
	join := func(at int, text string) []byte {
		return bytes.Join([][]byte{data[:at], []byte(text), data[at:]}, nil)
	}
	if rules, found := find(top, "rules"); found {
		inner := body[rules.start+1 : rules.end-1]
		at := offset + rules.start + 1 + len(bytes.TrimRight(inner, " \t\r\n"))
		separator := "\n    "
		if len(bytes.TrimSpace(inner)) > 0 {
			separator = ",\n    "
		}
		return join(at, separator+string(rule)), nil
	}
	return join(offset+top[len(top)-1].end, ",\n  \"rules\": [\n    "+string(rule)+"\n  ]"), nil
}

// RuleIDs returns the ids already seen by the lock, which cannot be reused.
func RuleIDs(fsys fs.FS) map[string]bool {
	ids := map[string]bool{}
	locked, err := readLock(fsys)
	if err != nil {
		return ids
	}
	for _, entry := range locked.Units {
		for id := range entry.Surface.Rules {
			ids[id] = true
		}
	}
	return ids
}

// Revision is the number of the current contract of a unit.
func Revision(dir, unit string) (int, error) {
	fsys := os.DirFS(dir)
	previous, err := readLock(fsys)
	if err != nil {
		return 0, err
	}
	for _, u := range repo.Load(fsys).Units {
		if u.ID == unit {
			return revisionOf(previous, unit, surfaceOf(fsys, u)), nil
		}
	}
	return 0, fmt.Errorf("unit %q does not exist", unit)
}
