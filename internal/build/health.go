package build

import (
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/adapter"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

func health(result repo.Result, report Report, notices diag.List) []Unit {
	broken, outdated, verified := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, d := range report.Diagnostics {
		switch {
		case d.Phase == Weight:
		case d.Code == "tag_rev_mismatch" || d.Code == "state_version_mismatch" || d.Code == "lock_outdated" || d.Code == "scenarios_outdated" ||
			d.Code == "rule_rev_stale" || d.Code == "version_bump_insufficient":
			outdated[d.Unit] = true
		default:
			broken[d.Unit] = true
		}
	}
	for _, t := range report.Tests {
		verified[t.Unit] = t.Status == Passed && !slices.ContainsFunc(t.Cases, func(c adapter.Case) bool { return c.Status != adapter.Passed })
	}
	// A node is verified when it has engines and all of them are verified.
	engines := map[string][]string{}
	for _, e := range result.Graph.Edges {
		if e.Type == "contains" && strings.HasPrefix(e.To, "engine.") {
			engines[e.From] = append(engines[e.From], e.To)
		}
	}
	for node, list := range engines {
		verified[node] = !slices.ContainsFunc(list, func(id string) bool { return !verified[id] })
	}
	// A unit with a rule nothing checks cannot be called verified.
	for _, d := range notices {
		verified[d.Unit] = false
	}
	units := []Unit{}
	for _, u := range result.Units {
		state := "unverified"
		switch {
		case broken[u.ID]:
			state = "broken"
		case outdated[u.ID]:
			state = "outdated"
		case verified[u.ID]:
			state = "verified"
		}
		units = append(units, Unit{u.ID, u.Lifecycle, state})
	}
	slices.SortFunc(units, func(a, b Unit) int { return strings.Compare(a.ID, b.ID) })
	return units
}
