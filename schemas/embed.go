// Package schemas embeds the JSON Schemas of the specification in the binary.
package schemas

import "embed"

//go:embed *.schema.json
var FS embed.FS
