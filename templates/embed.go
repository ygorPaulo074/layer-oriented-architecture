// Package templates embeds the files of the example project.
package templates

import "embed"

//go:embed all:example-ts wrapper semantic
var FS embed.FS
