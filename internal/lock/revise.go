package lock

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"

	"arch-lod/internal/repo"
)

// span localiza o valor de uma chave (ou item de lista) sem reescrever o resto.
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

// bumpRev soma 1 ao "rev" da regra, mudando só esses bytes do manifesto.
func bumpRev(data []byte, id string, rev int) ([]byte, error) {
	top, err := members(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if err != nil {
		return nil, err
	}
	offset := len(data) - len(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	rules, found := find(top, "rules")
	if !found {
		return nil, errors.New("manifesto sem regras")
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
		if r, has := find(fields, "rev"); has {
			return bytes.Join([][]byte{data[:at+r.start], []byte(next), data[at+r.end:]}, nil), nil
		}
		end := at + idSpan.end
		return bytes.Join([][]byte{data[:end], []byte(`, "rev": ` + next), data[end:]}, nil), nil
	}
	return nil, fmt.Errorf("regra %q não encontrada no manifesto", id)
}

// Revise marca uma nova revisão da regra e devolve a rev em vigor. Com
// editorial, a rev não sobe e a correção fica registrada com quem aprovou.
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
					return rev, errors.New("correção editorial exige motivo e quem aprovou")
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
	return 0, fmt.Errorf("regra %q não existe", id)
}
