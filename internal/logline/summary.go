package logline

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// Window is the sliding performance window.
type Window struct {
	Size, Step time.Duration
}

// Read walks the valid records of the trail; invalid counts the bad lines.
func Read(root string, visit func(Record)) (invalid int, err error) {
	fsys := os.DirFS(root)
	err = fs.WalkDir(fsys, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			if file == "." && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		// Changelog and diary of the agents have another format.
		if d.IsDir() && file == "agents" {
			return fs.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(file, ".jsonl") || !d.Type().IsRegular() {
			return nil
		}
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return err
		}
		for _, line := range strings.Split(string(data), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			value, err := schema.Parse([]byte(line))
			if err == nil {
				err = schema.Validate("trail-record", value)
			}
			var r Record
			if err != nil || json.Unmarshal([]byte(line), &r) != nil {
				invalid++
				continue
			}
			visit(r)
		}
		return nil
	})
	return invalid, err
}

type group struct {
	env, source, name string
	start             int64
}

// percentile uses the nearest-rank method.
func percentile(sorted []float64, p float64) float64 {
	return sorted[max(int(math.Ceil(p*float64(len(sorted))))-1, 0)]
}

// Summarize writes, as audit, p50/p95 of the windows already closed and not yet
// summarized. Performance records are not deleted.
func (w Writer) Summarize(window Window) ([]Record, error) {
	if window.Size <= 0 || window.Step <= 0 {
		return nil, errors.New("window and interval must be positive")
	}
	now := w.now()
	samples := map[group][]float64{}
	done := map[string]bool{}
	_, err := Read(w.Root, func(r Record) {
		if r.Type != "metric" {
			return
		}
		if r.Class == Audit {
			done[r.ID] = true
			return
		}
		name, _ := r.Data["name"].(string)
		ms, isNumber := r.Data["ms"].(float64)
		at, err := time.Parse(time.RFC3339Nano, r.Timestamp)
		if name == "" || !isNumber || err != nil {
			return
		}
		// All windows aligned to the interval that contain the instant.
		instant, step := at.UnixNano(), window.Step.Nanoseconds()
		for start := instant - instant%step; start > instant-window.Size.Nanoseconds(); start -= step {
			if start+window.Size.Nanoseconds() <= now.UnixNano() {
				g := group{r.Env, r.Source, name, start}
				samples[g] = append(samples[g], ms)
			}
		}
	})
	if err != nil {
		return nil, err
	}
	keys := slices.SortedFunc(maps.Keys(samples), func(a, b group) int {
		return cmp.Or(cmp.Compare(a.env, b.env), cmp.Compare(a.source, b.source),
			cmp.Compare(a.name, b.name), cmp.Compare(a.start, b.start))
	})
	written := []Record{}
	for _, g := range keys {
		key := fmt.Sprintf("%s|%s|%s|%d|%d", g.env, g.source, g.name, g.start, window.Size)
		id := fmt.Sprintf("summary-%x", sha256.Sum256([]byte(key)))[:40]
		if done[id] {
			continue
		}
		values := samples[g]
		slices.Sort(values)
		record, err := w.Write(Record{ID: id, Type: "metric", Class: Audit, Env: g.env, Source: g.source, Data: map[string]any{
			"name": g.name, "count": len(values), "p50": percentile(values, .50), "p95": percentile(values, .95),
			"window_start": time.Unix(0, g.start).UTC().Format(time.RFC3339), "window_seconds": int(window.Size.Seconds()),
		}})
		if err != nil {
			return written, err
		}
		written = append(written, record)
	}
	return written, nil
}
