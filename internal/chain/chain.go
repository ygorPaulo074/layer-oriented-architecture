// Package chain makes trail files tamper evident (section 12.1): every record
// carries the hash of the previous one and its own.
package chain

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Break is the first record of a file that does not match the chain.
type Break struct {
	File string
	Line int // 0 = the checkpointed record is gone
}

func decode(line []byte) (map[string]any, error) {
	d := json.NewDecoder(bytes.NewReader(line))
	d.UseNumber() // keep large numbers exactly as written
	var record map[string]any
	err := d.Decode(&record)
	return record, err
}

// sum hashes the record without its own hash; map keys are encoded sorted.
func sum(record map[string]any) (string, error) {
	rest := maps.Clone(record)
	delete(rest, "hash")
	data, err := json.Marshal(rest)
	return fmt.Sprintf("%x", sha256.Sum256(data)), err
}

func lines(data []byte) (out [][]byte) {
	for _, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			out = append(out, line)
		}
	}
	return out
}

// lock serializes appends, so two writers never chain on the same record.
func lock(name string) (func(), error) {
	guard := name + ".lock"
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		f, err := os.OpenFile(guard, os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			f.Close()
			return func() { os.Remove(guard) }, nil
		}
		// A writer that died leaves the guard behind.
		if info, statErr := os.Stat(guard); statErr == nil && time.Since(info.ModTime()) > time.Minute {
			os.Remove(guard)
		}
		if time.Now().After(deadline) {
			return nil, err
		}
	}
}

// Append adds the record to the file, chained to the last one.
func Append(name string, record any) error {
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	next, err := decode(data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	unlock, err := lock(name)
	if err != nil {
		return err
	}
	defer unlock()
	old, err := os.ReadFile(name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	previous := ""
	if all := lines(old); len(all) > 0 {
		if last, err := decode(all[len(all)-1]); err == nil {
			previous, _ = last["hash"].(string)
		}
	}
	next["prev"] = previous
	if next["hash"], err = sum(next); err != nil {
		return err
	}
	line, err := json.Marshal(next)
	if err != nil {
		return err
	}
	// A half written line stays visible as a break instead of swallowing this one.
	if len(old) > 0 && old[len(old)-1] != '\n' {
		line = append([]byte("\n"), line...)
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	return errors.Join(err, f.Close())
}

// walk returns the hashes of a file in order and the first line that breaks.
func walk(data []byte) (hashes []string, broken int) {
	previous := ""
	for i, line := range lines(data) {
		record, err := decode(line)
		if err != nil {
			return hashes, i + 1
		}
		want, err := sum(record)
		if err != nil || record["hash"] != want || record["prev"] != previous {
			return hashes, i + 1
		}
		previous = want
		hashes = append(hashes, want)
	}
	return hashes, 0
}

// Verify checks every data file under the trail folders, laid out as
// <env>/<unit>/<date>/<type>.jsonl. Heads are only those of audit files:
// performance files are allowed to expire.
func Verify(fsys fs.FS, roots []string) (heads map[string]string, breaks []Break) {
	heads = map[string]string{}
	for _, root := range roots {
		files, _ := fs.Glob(fsys, path.Join(root, "*/*/*/*.jsonl"))
		for _, name := range files {
			env, _, _ := strings.Cut(strings.TrimPrefix(name, path.Clean(root)+"/"), "/")
			if env == "agents" || env == "module" {
				continue
			}
			data, err := fs.ReadFile(fsys, name)
			if err != nil {
				breaks = append(breaks, Break{name, 1})
				continue
			}
			hashes, broken := walk(data)
			if broken > 0 {
				breaks = append(breaks, Break{name, broken})
			} else if len(hashes) > 0 && !strings.HasSuffix(name, ".performance.jsonl") {
				heads[name] = hashes[len(hashes)-1]
			}
		}
	}
	return heads, breaks
}

// CheckCheckpoints tells which checkpointed records are gone and which files
// are not in this checkout.
func CheckCheckpoints(fsys fs.FS, checkpoints map[string]string) (breaks []Break, missing []string) {
	for _, name := range slices.Sorted(maps.Keys(checkpoints)) {
		data, err := fs.ReadFile(fsys, name)
		if errors.Is(err, fs.ErrNotExist) {
			missing = append(missing, name)
			continue
		}
		hashes, broken := walk(data)
		// A broken chain is already reported by Verify.
		if err != nil || broken == 0 && !slices.Contains(hashes, checkpoints[name]) {
			breaks = append(breaks, Break{File: name})
		}
	}
	return breaks, missing
}
