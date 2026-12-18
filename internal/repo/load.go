// Package repo reads an instance (a folder with blueprint.json) and validates what it declares.
package repo

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"arch-lod/internal/catalog"
	"arch-lod/internal/diag"
	"arch-lod/internal/graph"
	"arch-lod/internal/schema"
	"arch-lod/internal/trace"
)

// Unit is a unit declared by a manifest.
type Unit struct {
	ID      string           `json:"id"`
	Kind    string           `json:"kind"`
	Uses    []string         `json:"uses"`
	Members []string         `json:"members"`
	Rules   []Rule           `json:"rules"`
	Purpose string           `json:"purpose"`
	Catalog *catalog.Catalog `json:"catalog"`
	Version string           `json:"version"`
	Adapter []string         `json:"adapter"`
	Compat  []struct {
		Version string `json:"version"`
		Until   string `json:"until"`
	} `json:"compat"`
	ToleratesNewStates  []string `json:"tolerates_new_states"`
	VerifiedAgainstReal string   `json:"verified_against_real"`

	Dir             string `json:"-"`
	Lifecycle       string `json:"-"`
	ApprovedVersion string `json:"-"`
}

// Rule is the part of a rule used by the checks.
type Rule struct {
	ID           string   `json:"id"`
	Rev          int      `json:"rev"`
	Text         string   `json:"text"`
	Events       []string `json:"events"`
	Criticality  string   `json:"criticality"`
	Visibility   string   `json:"visibility"`
	Reason       string   `json:"reason"`
	Verification []string `json:"verification"`
}

// Levels are the reaction levels chosen by the developer.
type Levels struct {
	Default string `json:"default"`
	Areas   []struct {
		Area  string `json:"area"`
		Check string `json:"check"`
		Level string `json:"level"`
	} `json:"areas"`
}

// Semantic configures AI verification (phase 5), off by default.
type Semantic struct {
	Enabled    bool     `json:"enabled"`
	Adapter    []string `json:"adapter"`
	Connection struct {
		Method   string `json:"method"`
		Client   string `json:"client"`
		Variable string `json:"variable"`
	} `json:"connection"`
	Scope struct {
		Criticality []string `json:"criticality"`
		Exclude     []string `json:"exclude"`
	} `json:"scope"`
	Budget struct {
		PerRun   *float64 `json:"per_run"`
		PerMonth *float64 `json:"per_month"`
		Currency string   `json:"currency"`
	} `json:"budget"`
}

// Config is the part of the blueprint the build uses.
type Config struct {
	Agents []struct {
		ID string `json:"id"`
	} `json:"agents"`
	Trail struct {
		Destinations []struct {
			Type string `json:"type"`
			Path string `json:"path"`
		} `json:"destinations"`
		WindowSeconds         int `json:"window_seconds"`
		WindowIntervalSeconds int `json:"window_interval_seconds"`
	} `json:"trail"`
	Levels   Levels   `json:"levels"`
	Semantic Semantic `json:"semantic"`
	Limits   struct {
		RulesPerNode   int `json:"rules_per_node"`
		NodesPerDomain int `json:"nodes_per_domain"`
		FanIn          int `json:"fan_in"`
		FanOut         int `json:"fan_out"`
		Extreme        int `json:"extreme"`
	} `json:"limits"`
	Build struct {
		FailFast           *bool    `json:"fail_fast"`
		DisabledPhases     []string `json:"disabled_phases"`
		TestTimeoutSeconds int      `json:"test_timeout_seconds"`
		Report             []string `json:"report"` // what the report phase generates, in order
		Output             string   `json:"output"` // folder for generated files; empty = default places
	} `json:"build"`
}

// OutputRoot is the folder that receives generated files, or "" for the default
// places. It must stay inside the instance and away from sources and history.
func (c Config) OutputRoot() (string, error) {
	if c.Build.Output == "" {
		return "", nil
	}
	root := path.Clean(c.Build.Output)
	first, _, _ := strings.Cut(root, "/")
	forbidden := []string{".", ".git", ".arch-lod", "core", "periphery", "governance", "trail"}
	if !fs.ValidPath(root) || strings.ContainsAny(root, `\:`) ||
		slices.ContainsFunc(forbidden, func(name string) bool { return strings.EqualFold(name, first) }) {
		return "", fmt.Errorf("build.output %q is not allowed", c.Build.Output)
	}
	return root, nil
}

type blueprint struct {
	Config
	Markers     map[string]string `json:"markers"`
	Deployables []struct {
		ID        string   `json:"id"`
		Engines   []string `json:"engines"`
		DependsOn []string `json:"depends_on"`
	} `json:"deployables"`
}

// Result is the result of reading.
type Result struct {
	Valid       bool        `json:"valid"`
	Diagnostics diag.List   `json:"diagnostics"`
	Warnings    diag.List   `json:"warnings"`
	Graph       graph.Graph `json:"graph"`
	Approved    int         `json:"-"` // units with lifecycle "approved"
	Trace       Trace       `json:"-"`
	Config      Config      `json:"-"`
	Units       []*Unit     `json:"-"` // in folder order
}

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

// checkLock compares the lock with the manifests. Revision by hash lives in package lock.
func (l *loader) checkLock() {
	var lock struct {
		Units map[string]struct {
			Version string `json:"version"`
		} `json:"units"`
	}
	const file = "lock.json"
	if l.readJSON(file, "lock", "", &lock) != ok {
		return
	}
	for id, locked := range lock.Units {
		switch u := l.units[id]; {
		case u == nil:
			l.diags.Add("lock_unknown_unit", file, "", id)
		case locked.Version != "" && u.Version != "" && locked.Version != u.Version:
			l.diags.Add("lock_outdated", file, id, id, locked.Version, u.Version)
		}
	}
}

func (l *loader) checkBlueprint(bp blueprint) {
	const file = "blueprint.json"
	groups := map[string][]string{"rule": {"id", "rev"}, "file_header": {"id"}, "infra": nil}
	for _, name := range []string{"rule", "infra", "file_header"} {
		expr, declared := bp.Markers[name]
		if !declared || expr == "" {
			continue
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			l.diags.Add("marker_invalid", file, "", name, err)
			continue
		}
		for _, g := range groups[name] {
			if re.SubexpIndex(g) < 0 {
				l.diags.Add("marker_invalid", file, "", name, "missing named group "+g)
				break
			}
		}
	}

	agents := map[string]bool{}
	for _, a := range bp.Agents {
		if agents[a.ID] {
			l.diags.Add("id_duplicate", file, "", a.ID, file)
		}
		agents[a.ID] = true
	}

	deployables := map[string][]string{}
	for _, d := range bp.Deployables {
		if _, dup := deployables[d.ID]; dup {
			l.diags.Add("id_duplicate", file, "", d.ID, file)
		}
		deployables[d.ID] = d.DependsOn
		for _, id := range d.Engines {
			switch u := l.units[id]; {
			case u == nil:
				l.diags.Add("reference_unknown", file, "", id)
			case u.Kind != "engine":
				l.diags.Add("reference_kind_invalid", file, "", id)
			}
		}
	}
	for _, d := range bp.Deployables {
		for _, dep := range d.DependsOn {
			if _, found := deployables[dep]; !found {
				l.diags.Add("reference_unknown", file, "", dep)
			}
		}
	}
	for _, cycle := range graph.Cycles(deployables) {
		l.diags.Add("dependency_cycle", file, "", strings.Join(cycle, ", "))
	}
}

// checkUnits verifies the references between units and returns the graph edges.
func (l *loader) checkUnits() []graph.Edge {
	var edges []graph.Edge
	uses := map[string][]string{}
	rules := map[string]string{}
	byDir := map[string]string{}
	ids := make([]string, 0, len(l.units))
	for id, u := range l.units {
		ids = append(ids, id)
		byDir[u.Dir] = id
	}
	slices.SortFunc(ids, func(a, b string) int { return strings.Compare(l.units[a].Dir, l.units[b].Dir) })

	for _, id := range ids {
		u := l.units[id]
		file := path.Join(u.Dir, "manifest.json")

		// Containment comes from the path: the closest ancestor that is a unit.
		for dir := path.Dir(u.Dir); dir != "."; dir = path.Dir(dir) {
			if parent, found := byDir[dir]; found {
				edges = append(edges, graph.Edge{From: parent, To: id, Type: graph.Contains})
				break
			}
		}

		for _, target := range u.Uses {
			switch t := l.units[target]; {
			case t == nil:
				l.diags.Add("reference_unknown", file, id, target)
			case t.Kind == "satellite" && u.Kind != "satellite":
				l.diags.Add("boundary_violation", file, id, target)
			case t.Kind != "node" && t.Kind != "flow" && t.Kind != "external":
				l.diags.Add("reference_kind_invalid", file, id, target)
			default:
				uses[id] = append(uses[id], target)
				edges = append(edges, graph.Edge{From: id, To: target, Type: graph.Uses})
			}
		}

		for _, member := range u.Members {
			switch m := l.units[member]; {
			case m == nil:
				l.diags.Add("reference_unknown", file, id, member)
			case m.Kind != "node" && !(m.Kind == "flow" && u.Kind == "domain"):
				l.diags.Add("reference_kind_invalid", file, id, member)
			case u.Kind == "domain" && !strings.HasPrefix(m.Dir, u.Dir+"/"):
				l.diags.Add("member_outside", file, id, member)
			default:
				edges = append(edges, graph.Edge{From: id, To: member, Type: graph.Member})
			}
		}

		events := l.checkCatalog(u, file)
		for _, r := range u.Rules {
			if first, dup := rules[r.ID]; dup {
				l.diags.Add("rule_id_duplicate", file, id, r.ID, first)
			} else {
				rules[r.ID] = file
			}
			for _, e := range r.Events {
				if !events[e] {
					l.diags.Add("reference_unknown", file, id, e)
				}
			}
		}
	}

	for _, cycle := range graph.Cycles(uses) {
		first := cycle[0]
		l.diags.Add("dependency_cycle", path.Join(l.units[first].Dir, "manifest.json"), first, strings.Join(cycle, ", "))
	}
	return edges
}

// checkCatalog verifies the catalog references and runs the algorithmic checks.
func (l *loader) checkCatalog(u *Unit, file string) map[string]bool {
	ids := map[string]bool{}
	c := u.Catalog
	if c == nil {
		return ids
	}
	known := func(list []string, value string) {
		if value != "" && !slices.Contains(list, value) {
			l.diags.Add("reference_unknown", file, u.ID, value)
		}
	}
	declare := func(id string) {
		if ids[id] {
			l.diags.Add("id_duplicate", file, u.ID, id, file)
		}
		ids[id] = true
	}
	known(c.States, c.Initial)
	for _, s := range c.Final {
		known(c.States, s)
	}
	for _, t := range c.Transitions {
		declare(t.ID)
		known(c.States, t.From)
		known(c.States, t.To)
		known(c.Events, t.Event)
	}
	for _, limit := range c.Limits {
		declare(limit.ID)
	}
	for _, f := range catalog.Check(*c) {
		l.diags.Add(f.Code, file, u.ID, f.Subject)
	}
	return ids
}
