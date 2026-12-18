// Package cli é a casca de linha de comando sobre o núcleo.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"arch-lod/internal/messages"
	"arch-lod/internal/meta"
	"arch-lod/internal/repo"
)

// Códigos de saída.
const (
	ExitOK      = 0
	ExitInvalid = 1
	ExitUsage   = 2
)

// Run executa um comando e devolve o código de saída.
func Run(args []string, stdout, stderr io.Writer) int {
	usage := func() int {
		fmt.Fprintln(stderr, messages.Format("cli_usage", meta.CommandName))
		return ExitUsage
	}
	if len(args) == 1 && args[0] == "version" {
		fmt.Fprintln(stdout, messages.Format("cli_version", meta.CommandName, meta.Version))
		return ExitOK
	}
	if len(args) == 0 || args[0] != "check" {
		return usage()
	}

	dir, asJSON := "", false
	for _, a := range args[1:] {
		switch {
		case a == "--json":
			asJSON = true
		case dir == "" && a != "" && a[0] != '-':
			dir = a
		default:
			return usage()
		}
	}
	if dir == "" {
		dir = "."
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return usage()
	}

	result := repo.Load(os.DirFS(dir))
	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(result); err != nil {
			fmt.Fprintln(stderr, err)
			return ExitUsage
		}
	} else {
		for _, d := range result.Diagnostics {
			fmt.Fprintf(stdout, "%s: %s [%s] %s\n", d.Path, d.Code, d.Unit, d.Message)
		}
		if result.Valid {
			fmt.Fprintln(stdout, messages.Format("cli_valid", len(result.Graph.Units), len(result.Graph.Edges)))
		} else {
			fmt.Fprintln(stdout, messages.Format("cli_invalid", len(result.Diagnostics)))
		}
	}
	if result.Valid {
		return ExitOK
	}
	return ExitInvalid
}
