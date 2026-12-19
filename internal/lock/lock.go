package lock

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/chain"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// Classifications, from smallest to largest.
const (
	Patch = "patch"
	Minor = "minor"
	Major = "major"
)

var rank = map[string]int{"": 0, Patch: 1, Minor: 2, Major: 3}

// revisionOf starts at 1 and rises when the picture of the contract changes.
func revisionOf(previous file, unit string, surface Surface) int {
	old, locked := previous.Units[unit]
	switch {
	case !locked:
		return 1
	case hash(old.Surface) == hash(surface):
		return old.Revision
	}
	return old.Revision + 1
}

// Entry is one unit in lock.json.
type Entry struct {
	Version         string  `json:"version,omitempty"`
	PreviousVersion string  `json:"previous_version,omitempty"`
	Suggestion      string  `json:"suggestion,omitempty"` // the developer decides the version
	Revision        int     `json:"revision"`
	Surface         Surface `json:"surface"`
}

type file struct {
	SchemaVersion int              `json:"schema_version"`
	ToolVersion   string           `json:"tool_version"`
	Units         map[string]Entry `json:"units"`
	// Checkpoints are the head hashes of the trail files (section 12.1).
	Checkpoints map[string]string `json:"checkpoints,omitempty"`
}

// Checkpoints reads them from the lock; an unreadable lock has its own finding.
func Checkpoints(fsys fs.FS) map[string]string {
	locked, _ := readLock(fsys)
	return locked.Checkpoints
}

// Change is what changed in a unit since the last integration.
type Change struct {
	Unit       string `json:"unit"`
	Locked     string `json:"locked_version"`
	Current    string `json:"version"`
	Suggestion string `json:"suggestion"`
}

// readLock returns the lock; without a file, returns empty and no error.
func readLock(fsys fs.FS) (file, error) {
	f := file{Units: map[string]Entry{}}
	data, err := fs.ReadFile(fsys, "lock.json")
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	value, err := schema.Parse(data)
	if err == nil {
		err = schema.Validate("lock", value)
	}
	if err == nil {
		err = json.Unmarshal(schema.Clean(data), &f)
	}
	if err != nil {
		return f, fmt.Errorf("unreadable lock.json: %w", err)
	}
	return f, nil
}

// classify suggests the level of the change between the old picture and the current one.
func classify(old, now Surface, approved map[[2]string]bool, tolerated bool) string {
	level := ""
	raise := func(l string) {
		if rank[l] > rank[level] {
			level = l
		}
	}
	if old.Other != now.Other {
		raise(Patch)
	}
	for id, before := range old.Rules {
		after, found := now.Rules[id]
		changed := !found || after.Hash != before.Hash || after.Rev != before.Rev || after.Visibility != before.Visibility
		textChanged := found && after.TextHash != before.TextHash
		if textChanged && !approved[[2]string{id, after.TextHash}] {
			changed = true
		}
		switch {
		case changed && before.Visibility == "public":
			raise(Major)
		case found && after.Visibility == "public" && before.Visibility != "public":
			raise(Minor)
		case changed || textChanged:
			raise(Patch)
		}
	}
	for id, after := range now.Rules {
		if _, found := old.Rules[id]; !found {
			if after.Visibility == "public" {
				raise(Minor)
			} else {
				raise(Patch)
			}
		}
	}
	// The catalog is public surface. A new state, event or transition breaks whoever
	// handles every case, unless the consumer declares tolerance.
	added := Major
	if tolerated {
		added = Minor
	}
	lists := func(before, after []string) {
		for _, v := range before {
			if !slices.Contains(after, v) {
				raise(Major)
			}
		}
		for _, v := range after {
			if !slices.Contains(before, v) {
				raise(added)
			}
		}
	}
	lists(old.States, now.States)
	lists(old.Events, now.Events)
	entries := func(before, after map[string]string, onAdd string) {
		for id, v := range before {
			if after[id] != v {
				raise(Major)
			}
		}
		for id := range after {
			if _, found := before[id]; !found {
				raise(onAdd)
			}
		}
	}
	entries(old.Transitions, now.Transitions, added)
	entries(old.Limits, now.Limits, Minor)
	if old.Data != now.Data {
		raise(Major)
	}
	return level
}

// tolerates says whether every consumer accepts new states of the unit.
func tolerates(units []*repo.Unit, provider string) bool {
	consumers := 0
	for _, u := range units {
		if slices.Contains(u.Uses, provider) {
			consumers++
			if !slices.Contains(u.ToleratesNewStates, provider) {
				return false
			}
		}
	}
	return consumers > 0
}

// required is the smallest version that respects the suggestion.
func required(locked, suggestion string) [3]int {
	v := parse(locked)
	switch suggestion {
	case Major:
		return [3]int{v[0] + 1, 0, 0}
	case Minor:
		return [3]int{v[0], v[1] + 1, 0}
	}
	return v
}

func parse(version string) (v [3]int) {
	for i, part := range strings.SplitN(version, ".", 3) {
		v[i], _ = strconv.Atoi(part)
	}
	return v
}

func changes(fsys fs.FS, units []*repo.Unit, locked file) []Change {
	out := []Change{}
	approved := editorials(fsys)
	for _, u := range units {
		entry, found := locked.Units[u.ID]
		if !found || u.Version == "" || entry.Surface.Other == "" {
			continue // new unit, without a version or lock without a picture
		}
		if s := classify(entry.Surface, surfaceOf(fsys, u), approved, tolerates(units, u.ID)); s != "" {
			out = append(out, Change{u.ID, entry.Version, u.Version, s})
		}
	}
	slices.SortFunc(out, func(a, b Change) int { return strings.Compare(a.Unit, b.Unit) })
	return out
}

// Classify lists the changes since the last integration.
func Classify(dir string) []Change {
	fsys := os.DirFS(dir)
	locked, err := readLock(fsys)
	if err != nil {
		return []Change{}
	}
	return changes(fsys, repo.Load(fsys).Units, locked)
}

// Check verifies revisions, versions and compatibility windows.
func Check(fsys fs.FS, units []*repo.Unit, today time.Time) diag.List {
	var found diag.List
	for _, u := range units {
		for _, c := range u.Compat {
			if until, err := time.Parse(time.DateOnly, c.Until); err == nil && today.Truncate(24*time.Hour).After(until) {
				found.Add("compat_expired", path.Join(u.Dir, "manifest.json"), u.ID, c.Version, c.Until)
			}
		}
	}
	locked, err := readLock(fsys)
	if err != nil {
		return found // the unreadable lock is already flagged when reading
	}
	approved := editorials(fsys)
	for _, u := range units {
		entry := locked.Units[u.ID]
		now := surfaceOf(fsys, u)
		for _, id := range slices.Sorted(maps.Keys(entry.Surface.Rules)) {
			before := entry.Surface.Rules[id]
			after, exists := now.Rules[id]
			if exists && after.TextHash != before.TextHash && after.Rev <= before.Rev && !approved[[2]string{id, after.TextHash}] {
				found.Add("rule_rev_stale", path.Join(u.Dir, "manifest.json"), u.ID, id, after.Rev)
			}
		}
	}
	for _, c := range changes(fsys, units, locked) {
		want := required(c.Locked, c.Suggestion)
		got := parse(c.Current)
		if (c.Suggestion == Minor || c.Suggestion == Major) && slices.Compare(got[:], want[:]) < 0 {
			i := slices.IndexFunc(units, func(u *repo.Unit) bool { return u.ID == c.Unit })
			found.Add("version_bump_insufficient", path.Join(units[i].Dir, "manifest.json"), c.Unit,
				c.Suggestion, fmt.Sprintf("%d.%d.%d", want[0], want[1], want[2]), c.Current)
		}
	}
	return found
}

// CheckDir is Check over the instance in dir.
func CheckDir(dir string, today time.Time) diag.List {
	fsys := os.DirFS(dir)
	return Check(fsys, repo.Load(fsys).Units, today)
}

// Generate writes lock.json. It is the integration step; the build never does it.
func Generate(dir string) ([]Change, error) {
	fsys := os.DirFS(dir)
	result := repo.Load(fsys)
	// A coherent set requires every manifest to have been read.
	for _, d := range result.Diagnostics {
		switch d.Code {
		case "blueprint_missing", "json_invalid", "file_unreadable", "id_duplicate":
			return nil, fmt.Errorf("%s: %s", d.Path, d.Message)
		}
	}
	previous, err := readLock(fsys)
	if err != nil {
		return nil, err
	}
	found := changes(fsys, result.Units, previous)
	suggestions := map[string]Change{}
	for _, c := range found {
		suggestions[c.Unit] = c
	}
	next := file{SchemaVersion: 1, ToolVersion: meta.CurrentVersion(), Units: map[string]Entry{}}
	for _, u := range result.Units {
		surface := surfaceOf(fsys, u)
		entry := Entry{Version: u.Version, Surface: surface, Revision: revisionOf(previous, u.ID, surface)}
		old := previous.Units[u.ID]
		if c, changed := suggestions[u.ID]; changed {
			entry.Suggestion, entry.PreviousVersion = c.Suggestion, c.Locked
		} else if old.Revision == entry.Revision && old.Version == entry.Version {
			entry.Suggestion, entry.PreviousVersion = old.Suggestion, old.PreviousVersion
		}
		next.Units[u.ID] = entry
	}
	// A file missing from this checkout keeps its old checkpoint; a broken one
	// must not be sealed.
	heads, breaks := chain.Verify(fsys, result.Config.TrailFolders())
	lost, _ := chain.CheckCheckpoints(fsys, previous.Checkpoints)
	if breaks = append(breaks, lost...); len(breaks) > 0 {
		return nil, fmt.Errorf("%s: the trail chain is broken; lock.json was not written", breaks[0].File)
	}
	next.Checkpoints = maps.Clone(previous.Checkpoints)
	if next.Checkpoints == nil {
		next.Checkpoints = map[string]string{}
	}
	maps.Copy(next.Checkpoints, heads)
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return nil, err
	}
	temporary := filepath.Join(dir, "lock.json.tmp")
	if err := os.WriteFile(temporary, append(data, '\n'), 0o644); err != nil {
		return nil, err
	}
	return found, os.Rename(temporary, filepath.Join(dir, "lock.json"))
}
