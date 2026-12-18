// Package messages isola os textos mostrados ao usuário, para permitir outros idiomas.
package messages

import (
	"fmt"
	"strings"
)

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

	"state_version_mismatch":  "aprovada a versão %s, mas o manifesto está na %s",
	"lock_outdated":           "o lock registra %s na versão %s, mas o manifesto está na %s",
	"lock_unknown_unit":       "o lock cita %q, que não existe",
	"weight_rules_per_node":   "%d regras no node (limite %d): considere dividir",
	"weight_nodes_per_domain": "%d nodes no domínio (limite %d): considere dividir",
	"weight_fan_in":           "%d unidades dependem desta (limite %d)",
	"weight_fan_out":          "depende de %d unidades (limite %d): considere dividir",
	"weight_extreme":          "%d ultrapassa o limite extremo de %d",
	"test_failed":             "teste %q falhou: %s",
	"adapter_error":           "o adaptador falhou: %v",
	"adapter_missing":         "programa %q não encontrado",

	"event_untested":     "o evento %q não tem cenário de teste",
	"scenarios_outdated": "cenários gerados estão desatualizados",
	"gen_written":        "gravado: %s",
	"gen_kept":           "mantido (editado à mão): %s",
	"gen_done":           "%d arquivo(s) gravado(s).",
	"gen_failed":         "Não foi possível gerar: %v",

	"log_failed":     "Não foi possível registrar: %v",
	"log_done":       "registrado: %s",
	"log_skipped":    "destino ainda não implementado: %s",
	"log_summarized": "%d resumo(s) gravado(s).",

	"rule_rev_stale":            "o texto de %q mudou e a rev continua %d",
	"version_bump_insufficient": "a mudança sugere %s (%s), mas a versão é %s",
	"compat_expired":            "a janela de compatibilidade de %s venceu em %s",
	"lock_written":              "lock.json gravado.",
	"lock_change":               "%s: %s -> %s (sugestão: %s)",
	"lock_none":                 "nenhuma mudança desde a última integração.",
	"lock_failed":               "Não foi possível: %v",
	"rule_revised":              "%s está na rev %d",

	"decision_missing":        "proposta %s está %q sem linha em governance/decisions",
	"decision_uncommunicated": "decisão %s (%s) da IA mestre ainda não comunicada: %s",
	"decision_line":           "%s %s por %s [%s]: %s",
	"proposal_line":           "%s (%s): %s",
	"proposal_count":          "%d proposta(s) pendente(s).",
	"rule_created":            "regra criada: %s",

	"mutant_survived":  "a regra invariante %q sobreviveu à mutação %s: nenhum teste percebeu",
	"mutation_missing": "a regra invariante %q não foi submetida a nenhuma mutação",
	"report_written":   "relatório gravado em %s",

	"vendored": "ferramenta copiada para %s",
	"upgraded": "versão fixada: %s -> %s",

	"ui_listening":              "configuração em %s (Ctrl+C encerra)",
	"mcp_check":                 "Valida manifestos, grafo e referências.",
	"mcp_build":                 "Roda as fases da build e devolve o relatório.",
	"mcp_detect":                "Detecta linguagens e infraestrutura.",
	"mcp_trace":                 "Lista as tags de rastreio.",
	"mcp_specs":                 "Gera os SPECS.md.",
	"mcp_digest":                "Gera o DIGEST.md.",
	"mcp_test_generate":         "Gera os cenários de teste.",
	"mcp_report":                "Gera o relatório HTML de auditoria.",
	"mcp_classify":              "Sugere a classificação das mudanças em relação ao lock.",
	"mcp_rule_new":              "Cria regra. args: unidade --text t --criticality c --visibility v --reason m",
	"mcp_rule_revise":           "Sobe o rev de uma regra. args: id [--editorial --by q --reason m]",
	"mcp_proposal_new":          "Cria proposta. args: --data json",
	"mcp_proposal_list":         "Lista propostas pendentes (IA mestre: chame ao iniciar o ciclo).",
	"mcp_proposal_apply":        "Aprova e aplica. args: id --by quem --reason m",
	"mcp_proposal_reject":       "Rejeita. args: id --by quem --reason m",
	"mcp_decision_list":         "Lista as decisões.",
	"mcp_decision_ack":          "Marca ciência do dev. args: id",
	"mcp_decision_communicated": "Marca como comunicada ao dev. args: id",
	"mcp_log":                   "Grava registro na trail. args: --type t --source s --agent a --data json",
	"mcp_trail_summarize":       "Resume as janelas da trail.",
	"mcp_changelog_add":         "Entrada de changelog. args: --agent a --data json",
	"mcp_diary_add":             "Entrada de diário. args: --agent a --text t",
	"mcp_unknown":               "ferramenta desconhecida",
	"mcp_refused":               "argumentos recusados: falta o id, ou há uma opção não permitida",

	"semantic_privacy":          "a verificação semântica envia texto de regras, código e testes para a IA configurada",
	"semantic_inconsistent":     "a IA avalia que código ou testes contradizem a regra %q: %s",
	"semantic_unclear":          "a IA não conseguiu decidir sobre a regra %q: %s",
	"semantic_skipped":          "regra %q sem verificação semântica: %s",
	"semantic_variable_missing": "a variável de ambiente %q, pedida por semantic.connection, não está definida",

	"ask_semantic":   "Usar IA na verificação semântica? Envia código e testes à IA e pode custar",
	"ask_connection": "Como conectar (client, env, keychain, local)",
	"ask_variable":   "Nome da variável de ambiente com a chave",

	"cli_usage":        "uso: %[1]s init [pasta] [--yes] [--json]\n     %[1]s check|build|detect [pasta] [--json]\n     %[1]s trace [pasta] [--json | --oft]\n     %[1]s specs|digest [pasta] [--json]\n     %[1]s test generate [pasta] [--json]\n     %[1]s log [pasta] --type t --source s [--env e] [--agent a] [--class c] [--corrects id] [--data json]\n     %[1]s trail summarize [pasta] [--json]\n     %[1]s classify|lock [pasta] [--json]\n     %[1]s rule revise <id> [pasta] [--editorial --reason m --by quem]\n     %[1]s rule new <unidade> --text t --criticality c --visibility v --reason m\n     %[1]s proposal new --data json | proposal list | proposal apply|reject <id> --by quem --reason m\n     %[1]s decision list | decision ack|communicated <id> | decision revert <id> --by quem --reason m\n     %[1]s approve <unidade> --by quem --reason m\n     %[1]s changelog add --agent a --data json | diary add --agent a --text t\n     %[1]s report [pasta] [--out arquivo]\n     %[1]s vendor [pasta] | upgrade [pasta] [--to x.y.z]\n     %[1]s ui [pasta] [--port n] | mcp [pasta]\n     %[1]s version",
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

	"build_passed":   "Build aprovada.",
	"build_failed":   "Build reprovada.",
	"build_phase":    "fase %s: %s",
	"build_warn":     "aviso: %s",
	"build_finding":  "%s %s: %s [%s] %s",
	"build_test":     "testes de %s: %s",
	"build_recorded": "Build NÃO bloqueada, mas há %d problema(s) registrado(s) acima.",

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
	if !strings.Contains(text, "%") {
		return text
	}
	return fmt.Sprintf(text, args...)
}
