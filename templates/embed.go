// Package templates embute os arquivos do projeto de exemplo.
package templates

import "embed"

//go:embed all:example-ts wrapper semantic
var FS embed.FS
