// Package templates embeds the files of the example project.
package templates

import "embed"

//go:embed all:example-ts wrapper semantic module
var FS embed.FS
