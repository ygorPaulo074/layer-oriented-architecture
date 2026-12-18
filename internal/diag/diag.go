// Package diag define os diagnósticos produzidos pela leitura do repositório.
package diag

import (
	"cmp"
	"slices"

	"arch-lod/internal/messages"
)

// Diagnostic é um problema encontrado. Code, Path e Unit são estáveis e fazem
// parte da conformidade; Message é apenas para leitura humana.
type Diagnostic struct {
	Code    string `json:"code"`
	Path    string `json:"path,omitempty"`
	Unit    string `json:"unit,omitempty"`
	Message string `json:"message"`
	Phase   string `json:"phase,omitempty"` // só na build
	Level   string `json:"level,omitempty"` // só na build
}

// List acumula diagnósticos.
type List []Diagnostic

// Add registra um diagnóstico com a mensagem do código informado.
func (l *List) Add(code, path, unit string, args ...any) {
	*l = append(*l, Diagnostic{Code: code, Path: path, Unit: unit, Message: messages.Format(code, args...)})
}

// Sort ordena de forma determinística.
func (l List) Sort() {
	slices.SortStableFunc(l, func(a, b Diagnostic) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Code, b.Code),
			cmp.Compare(a.Unit, b.Unit), cmp.Compare(a.Message, b.Message))
	})
}
