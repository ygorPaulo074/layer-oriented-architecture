package repo

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/catalog"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/graph"
)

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
		for _, id := range a.Units {
			if l.units[id] == nil {
				l.diags.Add("reference_unknown", file, "", id)
			}
		}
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
