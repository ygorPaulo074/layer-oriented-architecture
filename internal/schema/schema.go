// Package schema reads JSON files and validates them against the embedded schemas.
package schema

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/schemas"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// baseURL identifies the schemas; nothing is fetched from the network.
const baseURL = "https://arch-lod.invalid/schemas/"

var compiled = compile()

func compile() map[string]*jsonschema.Schema {
	entries, err := schemas.FS.ReadDir(".")
	if err != nil {
		panic(err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	for _, e := range entries {
		data, err := schemas.FS.ReadFile(e.Name())
		if err != nil {
			panic(err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			panic(fmt.Sprintf("%s: %v", e.Name(), err))
		}
		if err := compiler.AddResource(baseURL+e.Name(), doc); err != nil {
			panic(err)
		}
	}
	out := map[string]*jsonschema.Schema{}
	for _, e := range entries {
		out[strings.TrimSuffix(e.Name(), ".schema.json")] = compiler.MustCompile(baseURL + e.Name())
	}
	return out
}

// Names returns the names of the available schemas, sorted.
func Names() []string {
	names := make([]string, 0, len(compiled))
	for n := range compiled {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// Clean removes the BOM that Windows editors often write.
func Clean(data []byte) []byte {
	return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
}

// Parse decodes the JSON keeping number precision.
func Parse(data []byte) (any, error) {
	return jsonschema.UnmarshalJSON(bytes.NewReader(Clean(data)))
}

// Validate checks an already decoded value against the named schema.
func Validate(name string, value any) error {
	s, ok := compiled[name]
	if !ok {
		return fmt.Errorf("unknown schema: %s", name)
	}
	return s.Validate(value)
}
