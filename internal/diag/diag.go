// Package diag defines the diagnostics produced when reading the repository.
package diag

import (
	"cmp"
	"slices"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
)

// Diagnostic is a problem found. Code, Path and Unit are stable and part of
// conformance; Message is only for people.
type Diagnostic struct {
	Code    string `json:"code"`
	Path    string `json:"path,omitempty"`
	Unit    string `json:"unit,omitempty"`
	Message string `json:"message"`
	Phase   string `json:"phase,omitempty"` // build only
	Level   string `json:"level,omitempty"` // build only
}

// List accumulates diagnostics.
type List []Diagnostic

// Add records a diagnostic with the message of the given code.
func (l *List) Add(code, path, unit string, args ...any) {
	*l = append(*l, Diagnostic{Code: code, Path: path, Unit: unit, Message: messages.Format(code, args...)})
}

// Sort orders deterministically.
func (l List) Sort() {
	slices.SortStableFunc(l, func(a, b Diagnostic) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Code, b.Code),
			cmp.Compare(a.Unit, b.Unit), cmp.Compare(a.Message, b.Message))
	})
}
