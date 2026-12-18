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

	"tag_orphan":                "linha %d: a regra %q não existe",
	"tag_rev_mismatch":          "linha %d: a tag de %q aponta a rev %d, mas a regra está na rev %d",
	"header_mismatch":           "linha %d: o cabeçalho cita %q, mas o arquivo é de %q",
	"boundary_violation":        "o núcleo não pode depender do satélite %q",
	"satellite_undeclared":      "satélite sem manifest.json: não auditável",
	"catalog_no_initial":        "catálogo sem estado inicial%.0s",
	"catalog_pair_undeclared":   "par estado × evento não declarado: %s",
	"catalog_state_unreachable": "estado inalcançável: %s",
	"catalog_dead_end":          "beco sem saída no estado %s",

	"cli_usage":        "uso: %[1]s init [pasta] [--yes] [--json]\n     %[1]s check|build|detect [pasta] [--json]\n     %[1]s trace [pasta] [--json | --oft]\n     %[1]s version",
	"nothing_approved": "nada aprovado ainda",

	"ask_name":         "Nome do projeto",
	"ask_subjects":     "Assuntos (separados por vírgula)",
	"ask_environments": "Ambientes (separados por vírgula)",
	"ask_trail":        "Pasta da trail",
	"ask_agent":        "Id do agente",
	"ask_areas":        "Áreas do agente (separadas por vírgula)",
	"ask_tags":         "Sintaxe das tags de regra (com <id> e <rev>)",
	"ask_example":      "Incluir o exemplo em TypeScript (s/n)",
	"yes":              "s",
	"no":               "n",
	"init_invalid":     "Resposta inválida, tente de novo.",
	"init_exists":      "Já existe blueprint.json: nada foi alterado.",
	"init_done":        "Projeto pronto: %d arquivo(s) criado(s). Git: %s.",
	"init_kept":        "Mantido como estava: %s",
	"init_detected":    "Detectado: linguagens %v, infraestrutura %v.",
	"init_next":        "Próximo passo: %s build",
	"init_failed":      "Não foi possível inicializar: %v",

	"build_passed": "Build aprovada.",
	"build_failed": "Build reprovada.",
	"build_phase":  "fase %s: %s",
	"build_warn":   "aviso: %s",

	"trace_tag":  "%s:%d %s@%d (ligação %s)",
	"trace_rule": "regra %s@%d: %s",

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
