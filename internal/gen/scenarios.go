package gen

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// Scenario is a neutral scenario; the driver of each engine runs it.
type Scenario struct {
	ID     string         `json:"id"`
	Kind   string         `json:"kind"` // transition | limit | data
	Covers []string       `json:"covers"`
	Setup  []string       `json:"setup,omitempty"` // events up to the initial state of the scenario
	Given  string         `json:"given,omitempty"`
	Event  string         `json:"event,omitempty"`
	Input  string         `json:"input,omitempty"`
	Field  string         `json:"field,omitempty"`
	Value  any            `json:"value,omitempty"`
	Expect map[string]any `json:"expect"`
}

type scenarioFile struct {
	Origin      string     `json:"origin"`
	Node        string     `json:"node"`
	SourceHash  string     `json:"source_hash"`
	ContentHash string     `json:"content_hash"`
	Scenarios   []Scenario `json:"scenarios"`
}

const scenarioDir = "tests/scenarios"

// dataSchema reads data/schema.json of the unit; nil if absent or invalid.
func dataSchema(fsys fs.FS, u *repo.Unit) any {
	data, err := fs.ReadFile(fsys, path.Join(u.Dir, "data/schema.json"))
	if err != nil {
		return nil
	}
	var v any
	if json.Unmarshal(schema.Clean(data), &v) != nil {
		return nil
	}
	return v
}

func hasSource(fsys fs.FS, u *repo.Unit) bool {
	return u.Kind == "node" && (u.Catalog != nil || dataSchema(fsys, u) != nil)
}

func sourceHash(fsys fs.FS, u *repo.Unit) (string, error) {
	data, err := canonical(map[string]any{"catalog": u.Catalog, "data": dataSchema(fsys, u)})
	return hash(data), err
}

func contentHash(scenarios any) (string, error) {
	data, err := canonical(scenarios)
	return hash(data), err
}

func derive(fsys fs.FS, u *repo.Unit) []Scenario {
	out := []Scenario{}
	if c := u.Catalog; c != nil {
		// Shortest path to each state, using only allowed transitions.
		route := map[string][]string{c.Initial: {}}
		for queue := []string{c.Initial}; len(queue) > 0; queue = queue[1:] {
			for _, t := range c.Transitions {
				if _, seen := route[t.To]; t.From == queue[0] && t.Allowed && !seen && t.To != "" {
					route[t.To] = append(slices.Clone(route[t.From]), t.Event)
					queue = append(queue, t.To)
				}
			}
		}
		for _, t := range c.Transitions {
			after := t.To
			if !t.Allowed {
				after = t.From
			}
			out = append(out, Scenario{ID: "s." + t.ID, Kind: "transition", Covers: []string{t.ID},
				Setup: route[t.From], Given: t.From, Event: t.Event,
				Expect: map[string]any{"allowed": t.Allowed, "state": after}})
		}
		for _, l := range c.Limits {
			out = append(out, Scenario{ID: "s." + l.ID, Kind: "limit", Covers: []string{l.ID},
				Input: l.Input, Expect: map[string]any{"error": l.Error}})
		}
	}
	if root, ok := dataSchema(fsys, u).(map[string]any); ok {
		out = append(out, boundaries("", root)...)
		required := map[string]bool{}
		for _, name := range asList(root["required"]) {
			if s, ok := name.(string); ok {
				required[s] = true
			}
		}
		properties, _ := root["properties"].(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(properties)) {
			if child, ok := properties[name].(map[string]any); ok {
				out = append(out, boundaries(name, child)...)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(required)) {
			out = append(out, Scenario{ID: "s.data." + name + ".required", Kind: "data", Covers: []string{},
				Field: name, Expect: map[string]any{"valid": false}})
		}
	}
	return out
}

func asList(v any) []any {
	list, _ := v.([]any)
	return list
}

// boundaries derives values at the edges of a field.
func boundaries(field string, s map[string]any) []Scenario {
	prefix := "s.data."
	if field != "" {
		prefix += field + "."
	}
	var out []Scenario
	add := func(name string, value any, valid bool) {
		out = append(out, Scenario{ID: prefix + name, Kind: "data", Covers: []string{}, Field: field,
			Value: value, Expect: map[string]any{"valid": valid}})
	}
	if n, ok := s["minimum"].(float64); ok {
		add("minimum.ok", n, true)
		add("minimum.below", n-1, false)
	}
	if n, ok := s["maximum"].(float64); ok {
		add("maximum.ok", n, true)
		add("maximum.above", n+1, false)
	}
	text := func(n float64) string { return string(bytes.Repeat([]byte("a"), int(n))) }
	if n, ok := s["minLength"].(float64); ok && n > 0 && n <= 1000 {
		add("minLength.ok", text(n), true)
		add("minLength.short", text(n-1), false)
	}
	if n, ok := s["maxLength"].(float64); ok && n >= 0 && n <= 1000 {
		add("maxLength.ok", text(n), true)
		add("maxLength.long", text(n+1), false)
	}
	for i, v := range asList(s["enum"]) {
		add("enum."+strconv.Itoa(i), v, true)
	}
	return out
}

// Scenarios writes tests/scenarios/generated.json for each node that has a source.
func Scenarios(dir string) (Report, error) {
	result, report, err := load(dir)
	if err != nil {
		return report, err
	}
	fsys := os.DirFS(dir)
	for _, u := range result.Units {
		if !hasSource(fsys, u) {
			continue
		}
		file := scenarioFile{Origin: "generated", Node: u.ID, Scenarios: derive(fsys, u)}
		if file.SourceHash, err = sourceHash(fsys, u); err != nil {
			return report, err
		}
		if file.ContentHash, err = contentHash(file.Scenarios); err != nil {
			return report, err
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(file); err != nil {
			return report, err
		}
		name := path.Join(u.Dir, scenarioDir, "generated.json")
		if err := report.write(dir, name, buf.Bytes(), untouched); err != nil {
			return report, err
		}
	}
	return report, nil
}

// untouched says whether the scenario file is still what was generated.
func untouched(old []byte) bool {
	var f struct {
		Origin      string `json:"origin"`
		ContentHash string `json:"content_hash"`
		Scenarios   any    `json:"scenarios"`
	}
	if json.Unmarshal(schema.Clean(old), &f) != nil || f.Origin != "generated" {
		return false
	}
	got, err := contentHash(f.Scenarios)
	return err == nil && got == f.ContentHash
}

// Check verifies that every event id has a scenario and the generated file is current.
func Check(fsys fs.FS, units []*repo.Unit) diag.List {
	var found diag.List
	for _, u := range units {
		if u.Kind != "node" && u.Kind != "flow" && u.Kind != "external" {
			continue
		}
		covered := map[string]bool{}
		files, _ := fs.ReadDir(fsys, path.Join(u.Dir, scenarioDir))
		for _, entry := range files {
			name := path.Join(u.Dir, scenarioDir, entry.Name())
			if entry.IsDir() || path.Ext(name) != ".json" {
				continue
			}
			data, err := fs.ReadFile(fsys, name)
			var f scenarioFile
			if err == nil {
				err = json.Unmarshal(schema.Clean(data), &f)
			}
			if err != nil {
				found.Add("json_invalid", name, u.ID, err)
				continue
			}
			for _, s := range f.Scenarios {
				for _, id := range s.Covers {
					covered[id] = true
				}
			}
			if f.Origin == "generated" {
				if current, err := sourceHash(fsys, u); err == nil && current != f.SourceHash {
					found.Add("scenarios_outdated", name, u.ID)
				}
			}
		}
		if c := u.Catalog; c != nil {
			var ids []string
			for _, t := range c.Transitions {
				ids = append(ids, t.ID)
			}
			for _, l := range c.Limits {
				ids = append(ids, l.ID)
			}
			for _, id := range ids {
				if !covered[id] {
					found.Add("event_untested", path.Join(u.Dir, "manifest.json"), u.ID, id)
				}
			}
		}
	}
	return found
}
