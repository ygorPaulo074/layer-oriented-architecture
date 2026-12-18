// Package messages isola os textos mostrados ao usuário, para permitir outros idiomas.
package messages

import "fmt"

var pt = map[string]string{
	"blueprint_missing":      "blueprint.json não encontrado",
	"file_unreadable":        "não foi possível ler: %v",
	"json_invalid":           "JSON inválido: %v",
	"schema_invalid":         "não atende ao schema: %v",
	"marker_invalid":         "marcador %q inválido: %v",
	"manifest_missing":       "unidade sem manifest.json",
	"manifest_misplaced":     "manifesto em local que não corresponde a uma unidade do tipo %q",
	"id_kind_mismatch":       "o id %q não começa com o tipo %q",
	"id_duplicate":           "id %q já declarado em %s",
	"rule_id_duplicate":      "regra %q já declarada em %s",
	"reference_unknown":      "referência a %q, que não existe",
	"reference_kind_invalid": "referência a %q não é permitida aqui",
	"member_outside":         "o membro %q está fora deste domínio",
	"dependency_cycle":       "ciclo de dependências: %s",
	"state_id_mismatch":      "state.json declara %q, mas o manifesto é %q",

	"cli_usage":   "uso: %s check [pasta] [--json]",
	"cli_version": "%s %s",
	"cli_valid":   "Repositório válido: %d unidades, %d ligações.",
	"cli_invalid": "%d problema(s) encontrado(s).",
}

// Format devolve o texto do código já preenchido.
func Format(code string, args ...any) string {
	text, ok := pt[code]
	if !ok {
		return code
	}
	return fmt.Sprintf(text, args...)
}
