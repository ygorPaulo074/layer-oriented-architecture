package gen

import (
	"fmt"
	"slices"
)

// Surface is what a unit shows to its neighbors: the contract without internals.
type Surface struct {
	Unit      string       `json:"unit"`
	Kind      string       `json:"kind"`
	Version   string       `json:"version,omitempty"`
	Lifecycle string       `json:"lifecycle"`
	Purpose   string       `json:"purpose"`
	Rules     []PublicRule `json:"rules"`
	States    []string     `json:"states,omitempty"`
	Initial   string       `json:"initial,omitempty"`
	Events    []string     `json:"events,omitempty"`
	Members   []string     `json:"members,omitempty"`
}

// PublicRule leaves out what only the unit itself needs.
type PublicRule struct {
	ID          string `json:"id"`
	Rev         int    `json:"revision"`
	Criticality string `json:"criticality"`
	Text        string `json:"text"`
}

// ErrUnknownUnit means no manifest declares the id.
var ErrUnknownUnit = fmt.Errorf("unknown unit")

// PublicSurface derives the view of one unit, the same SPECS.md shows of a neighbor.
func PublicSurface(dir, id string) (Surface, error) {
	result, _, err := load(dir)
	if err != nil {
		return Surface{}, err
	}
	for _, u := range result.Units {
		if u.ID != id {
			continue
		}
		s := Surface{Unit: u.ID, Kind: u.Kind, Version: u.Version, Lifecycle: u.Lifecycle,
			Purpose: u.Purpose, Rules: []PublicRule{}, Members: slices.Clone(u.Members)}
		for _, r := range u.Rules {
			if r.Visibility == "public" {
				s.Rules = append(s.Rules, PublicRule{ID: r.ID, Rev: max(r.Rev, 1), Criticality: r.Criticality, Text: r.Text})
			}
		}
		if c := u.Catalog; c != nil {
			s.States, s.Initial, s.Events = c.States, c.Initial, c.Events
		}
		return s, nil
	}
	return Surface{}, fmt.Errorf("%w: %q", ErrUnknownUnit, id)
}
