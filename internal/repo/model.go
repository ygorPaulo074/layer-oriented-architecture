package repo

import (
	"encoding/json"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/catalog"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/graph"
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
	Shipped             *bool    `json:"shipped"` // nil = the default of the kind (chapter 14)

	Dir             string `json:"-"`
	Lifecycle       string `json:"-"`
	ApprovedVersion string `json:"-"`
}

// Rule is the part of a rule used by the checks.
type Rule struct {
	ID          string      `json:"id"`
	Rev         int         `json:"revision"`
	Text        string      `json:"text"`
	Events      []string    `json:"events"`
	Criticality string      `json:"criticality"`
	Visibility  string      `json:"visibility"`
	Reason      string      `json:"reason"`
	Executable  Executables `json:"executable"`
}

// Executable is one way of checking a rule (section 6.1).
type Executable struct {
	Form string `json:"form"`
	Ref  string `json:"ref,omitempty"`
}

// Executables accepts one form or a list; a rule passes only if all pass.
type Executables []Executable

func (e *Executables) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '[' {
		return json.Unmarshal(data, (*[]Executable)(e))
	}
	var one Executable
	if err := json.Unmarshal(data, &one); err != nil {
		return err
	}
	*e = Executables{one}
	return nil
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
