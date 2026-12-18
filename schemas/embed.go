// Package schemas embute os JSON Schemas da especificação no binário.
package schemas

import "embed"

//go:embed *.schema.json
var FS embed.FS
