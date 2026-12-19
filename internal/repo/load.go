// Package repo reads an instance (a folder with blueprint.json) and validates what it declares.
package repo

import (
	"cmp"
	"encoding/json"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/graph"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/trace"
)

type loader struct {
	fsys     fs.FS
	diags    diag.List
	warnings diag.List
	units    map[string]*Unit
	approved int
}

// Load reads the instance at the root of fsys. Nothing is written.
func Load(fsys fs.FS) Result {
	l := &loader{fsys: fsys, diags: diag.List{}, warnings: diag.List{}, units: map[string]*Unit{}}
	links := Trace{Tags: []trace.Tag{}, Rules: []RuleCoverage{}}
	var edges []graph.Edge
	var bp blueprint
	switch l.readJSON("blueprint.json", "blueprint", "", &bp) {
	case missing:
		l.diags.Add("blueprint_missing", "blueprint.json", "")
	default:
		l.discover("core")
		l.discover("periphery")
		l.defaultAdapter(bp.Adapter)
		l.checkBlueprint(bp)
		edges = l.checkUnits()
		links = l.checkTags(bp)
		l.checkSatellites()
		l.checkLock()
		l.readJSON("governance/rulebook/policies.json", "policies", "", nil)
	}
	l.diags.Sort()
	l.warnings.Sort()
	ids := make([]string, 0, len(l.units))
	units := make([]*Unit, 0, len(l.units))
	for id, u := range l.units {
		ids = append(ids, id)
		units = append(units, u)
	}
	slices.SortFunc(units, func(a, b *Unit) int { return strings.Compare(a.Dir, b.Dir) })
	return Result{Valid: len(l.diags) == 0, Diagnostics: l.diags, Graph: graph.New(ids, edges), Approved: l.approved,
		Warnings: l.warnings, Trace: links,
		Config: bp.Config, Units: units}
}

// defaultAdapter gives the adapter of the blueprint to the engines without one. It
// runs in the folder of the engine, so the files it names are made relative to it.
func (l *loader) defaultAdapter(command []string) {
	if len(command) == 0 {
		return
	}
	for _, u := range l.units {
		if u.Kind != "engine" || len(u.Adapter) > 0 {
			continue
		}
		up := strings.Repeat("../", strings.Count(u.Dir, "/")+1)
		for _, arg := range command {
			if name := path.Clean(arg); fs.ValidPath(name) {
				if info, err := fs.Stat(l.fsys, name); err == nil && !info.IsDir() {
					arg = up + name
				}
			}
			u.Adapter = append(u.Adapter, arg)
		}
	}
}

type readStatus int

const (
	ok      readStatus = iota // read (there may be a schema diagnostic)
	missing                   // file does not exist
	broken                    // unreadable or invalid JSON
)

func (l *loader) readJSON(file, schemaName, unit string, into any) readStatus {
	data, err := fs.ReadFile(l.fsys, file)
	if errors.Is(err, fs.ErrNotExist) {
		return missing
	}
	if err != nil {
		l.diags.Add("file_unreadable", file, unit, err)
		return broken
	}
	value, err := schema.Parse(data)
	if err != nil {
		l.diags.Add("json_invalid", file, unit, err)
		return broken
	}
	if unit == "" && schemaName == "manifest" {
		if m, isObject := value.(map[string]any); isObject {
			unit, _ = m["id"].(string)
		}
	}
	if err := schema.Validate(schemaName, value); err != nil {
		l.diags.Add("schema_invalid", file, unit, err)
	}
	if into != nil {
		// Type errors were already flagged by the schema; whatever fits is used.
		_ = json.Unmarshal(schema.Clean(data), into)
	}
	return ok
}

// location tells which unit type the folder represents and whether the manifest is mandatory.
func location(dir string) (kind string, required bool) {
	p := strings.Split(dir, "/")
	switch {
	case len(p) >= 2 && p[0] == "core" && p[1] == "intent":
		return "intent", false
	case len(p) == 3 && p[0] == "core" && p[1] == "domain":
		return "domain", true
	case len(p) == 5 && p[0] == "core" && p[1] == "domain" && (p[3] == "node" || p[3] == "flow"):
		return p[3], true
	case len(p) == 7 && p[0] == "core" && p[1] == "domain" && p[3] == "node" && p[5] == "engine":
		return "engine", true
	case len(p) == 3 && p[0] == "periphery" && p[1] == "externals":
		return "external", true
	case len(p) == 3 && p[0] == "periphery" && p[1] == "satellites":
		return "satellite", false
	}
	return "", false
}

// discover walks the tree in lexical order, which makes the result deterministic.
func (l *loader) discover(root string) {
	err := fs.WalkDir(l.fsys, root, func(dir string, d fs.DirEntry, err error) error {
		if err != nil {
			if dir == root && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			l.diags.Add("file_unreadable", dir, "", err)
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if name := d.Name(); name == "node_modules" || name == ".git" {
			return fs.SkipDir
		}
		if name := d.Name(); name == "src" || name == "tests" {
			// Code and tests of a unit contain no other units.
			if parent, _ := location(path.Dir(dir)); parent == "node" || parent == "flow" || parent == "engine" {
				return fs.SkipDir
			}
		}
		l.visit(dir)
		return nil
	})
	if err != nil {
		l.diags.Add("file_unreadable", root, "", err)
	}
}

func (l *loader) visit(dir string) {
	kind, required := location(dir)
	file := path.Join(dir, "manifest.json")
	unit := &Unit{Dir: dir}
	switch l.readJSON(file, "manifest", "", unit) {
	case missing:
		if required {
			l.diags.Add("manifest_missing", dir, "")
		}
		return
	case broken:
		return
	}
	if kind == "" || (unit.Kind != "" && unit.Kind != kind) {
		l.diags.Add("manifest_misplaced", file, "", unit.Kind)
		return
	}
	if unit.ID == "" {
		return
	}
	if !strings.HasPrefix(unit.ID, kind+".") {
		l.diags.Add("id_kind_mismatch", file, unit.ID, unit.ID, kind)
	}
	unit.Kind = kind
	if first, dup := l.units[unit.ID]; dup {
		l.diags.Add("id_duplicate", file, unit.ID, unit.ID, first.Dir)
		return
	}
	l.units[unit.ID] = unit

	var state struct {
		ID        string `json:"id"`
		Lifecycle string `json:"lifecycle"`
		Approved  struct {
			Version string `json:"version"`
		} `json:"approved"`
	}
	stateFile := path.Join(dir, "state.json")
	if l.readJSON(stateFile, "state", unit.ID, &state) == ok && state.ID != "" && state.ID != unit.ID {
		l.diags.Add("state_id_mismatch", stateFile, unit.ID, state.ID, unit.ID)
	}
	// Without state.json, the unit is a draft.
	unit.Lifecycle = cmp.Or(state.Lifecycle, "draft")
	if unit.Lifecycle != "approved" {
		return
	}
	l.approved++
	unit.ApprovedVersion = state.Approved.Version
	if unit.Version != "" && unit.ApprovedVersion != "" && unit.Version != unit.ApprovedVersion {
		l.diags.Add("state_version_mismatch", stateFile, unit.ID, unit.ApprovedVersion, unit.Version)
	}
}
