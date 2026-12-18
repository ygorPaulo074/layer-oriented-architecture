// Package schema lê arquivos JSON e os valida contra os schemas embutidos.
package schema

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"arch-lod/schemas"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// baseURL identifica os schemas; nada é buscado na rede.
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

// Names devolve os nomes dos schemas disponíveis, em ordem.
func Names() []string {
	names := make([]string, 0, len(compiled))
	for n := range compiled {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// Clean remove a marca BOM que editores no Windows costumam gravar.
func Clean(data []byte) []byte {
	return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
}

// Parse interpreta o JSON preservando a precisão dos números.
func Parse(data []byte) (any, error) {
	return jsonschema.UnmarshalJSON(bytes.NewReader(Clean(data)))
}

// Validate confere um valor já interpretado contra o schema de nome dado.
func Validate(name string, value any) error {
	s, ok := compiled[name]
	if !ok {
		return fmt.Errorf("schema desconhecido: %s", name)
	}
	return s.Validate(value)
}
