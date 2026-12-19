package conform

import (
	"encoding/json"
	"path"
	"reflect"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

// place is what a file is in the project: its type of work (section 11.2) and the
// units that contain it.
type place struct {
	kind  string
	units []string
}

// generated files belong to no type that can be assigned: agents do not write them.
const generated = "generated"

// locator finds the place of a file. Units come from the base version. A new unit
// only counts if its folder and its id are new, so claiming the id of an assigned
// unit gives nothing.
func locator(before, after []*repo.Unit) func(name string) place {
	byDir, ids := map[string]*repo.Unit{}, map[string]bool{}
	for _, u := range before {
		byDir[u.Dir], ids[u.ID] = u, true
	}
	for _, u := range after {
		if byDir[u.Dir] == nil && !ids[u.ID] {
			byDir[u.Dir] = u
		}
	}
	return func(name string) place {
		p := place{kind: "configuration"}
		var closest *repo.Unit
		for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
			if u := byDir[dir]; u != nil {
				if closest == nil {
					closest = u
				}
				p.units = append(p.units, u.ID)
			}
		}
		switch {
		case strings.HasPrefix(name, "periphery/externals/"):
			p.kind = "external"
		case strings.HasPrefix(name, "periphery/satellites/"):
			p.kind = "satellite"
		case closest == nil || path.Base(name) == "state.json":
			// The approved baseline changes only through the approval command.
		default:
			inside := strings.TrimPrefix(name, closest.Dir+"/")
			switch {
			case inside == "tests/scenarios/generated.json":
				p.kind = generated
			case strings.HasPrefix(inside, "tests/"):
				p.kind = "test"
			default:
				p.kind = closest.Kind
			}
		}
		return p
	}
}

// assignment tells what the agent may change and what it may only propose. Agents
// of version 0.1.0 use path patterns instead of types.
func assignment(a repo.Agent, locate func(string) place) (allowed, proposeOnly func(name string) bool) {
	if a.Types == nil {
		return func(name string) bool { return covered(a.Areas, name) },
			func(name string) bool { return covered(a.ProposeOnly, name) }
	}
	within := func(types []string) func(string) bool {
		return func(name string) bool {
			p := locate(name)
			return slices.Contains(types, p.kind) &&
				(len(a.Units) == 0 || slices.ContainsFunc(p.units, func(id string) bool { return slices.Contains(a.Units, id) }))
		}
	}
	direct, proposeOnly := within(a.Types), within(a.ProposeOnly)
	return func(name string) bool { return direct(name) || proposeOnly(name) }, proposeOnly
}

// reassigned tells whether the entries of the agent differ between two blueprints.
func reassigned(before, after, agent string) bool {
	entries := func(content string) (own []map[string]any) {
		var b struct {
			Agents []map[string]any `json:"agents"`
		}
		_ = json.Unmarshal(schema.Clean([]byte(content)), &b)
		for _, a := range b.Agents {
			if a["id"] == agent {
				own = append(own, a)
			}
		}
		return own
	}
	return !reflect.DeepEqual(entries(before), entries(after))
}
