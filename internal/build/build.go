// Package build verifica a instância em fases. Por enquanto só as fases de
// estado e estrutural existem (M1); peso e execução entram no M3.
package build

import (
	"io/fs"
	"path"

	"arch-lod/internal/diag"
	"arch-lod/internal/messages"
	"arch-lod/internal/repo"
)

// Situação de uma fase.
const (
	Passed         = "passed"
	Failed         = "failed"
	NotImplemented = "not_implemented"
)

// Phase é o resultado de uma fase.
type Phase struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// Warning é um aviso que não reprova a build.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Report é o relatório da build.
type Report struct {
	Passed      bool      `json:"passed"`
	Phases      []Phase   `json:"phases"`
	Diagnostics diag.List `json:"diagnostics"`
	Warnings    []Warning `json:"warnings"`
}

// Run verifica a instância na raiz de fsys. Não grava nada nem usa rede.
func Run(fsys fs.FS) Report {
	result := repo.Load(fsys)
	state, structural := Passed, Passed
	for _, d := range result.Diagnostics {
		if base := path.Base(d.Path); base == "state.json" || base == "lock.json" {
			state = Failed
		} else {
			structural = Failed
		}
	}
	report := Report{
		Passed:      result.Valid,
		Diagnostics: result.Diagnostics,
		Warnings:    []Warning{},
		Phases: []Phase{
			{"state", state}, {"structural", structural},
			{"weight", NotImplemented}, {"executable", NotImplemented},
		},
	}
	if result.Approved == 0 {
		report.Warnings = append(report.Warnings, Warning{"nothing_approved", messages.Format("nothing_approved")})
	}
	return report
}
