// Package messages isolates user-facing text, so other languages can be added.
package messages

import (
	"fmt"
	"strings"
)

var en = map[string]string{
	"blueprint_missing":      "blueprint.json not found",
	"file_unreadable":        "could not read: %v",
	"json_invalid":           "invalid JSON: %v",
	"schema_invalid":         "does not match the schema: %v",
	"marker_invalid":         "invalid marker %q: %v",
	"manifest_missing":       "unit without manifest.json",
	"manifest_misplaced":     "manifest is not where a unit of type %q belongs",
	"id_kind_mismatch":       "id %q does not start with the type %q",
	"id_duplicate":           "id %q already declared in %s",
	"rule_id_duplicate":      "rule %q already declared in %s",
	"reference_unknown":      "reference to %q, which does not exist",
	"reference_kind_invalid": "a reference to %q is not allowed here",
	"member_outside":         "member %q is outside this domain",
	"dependency_cycle":       "dependency cycle: %s",
	"state_id_mismatch":      "state.json declares %q, but the manifest is %q",

	"tag_orphan":                "line %d: rule %q does not exist",
	"tag_rev_mismatch":          "line %d: the tag of %q points to rev %d, but the rule is at rev %d",
	"header_mismatch":           "line %d: the header names %q, but the file belongs to %q",
	"boundary_violation":        "the core cannot depend on satellite %q",
	"satellite_undeclared":      "satellite without manifest.json: not auditable",
	"catalog_no_initial":        "catalog without an initial state%.0s",
	"catalog_pair_undeclared":   "state × event pair not declared: %s",
	"catalog_state_unreachable": "unreachable state: %s",
	"catalog_dead_end":          "dead end in state %s",

	"state_version_mismatch":    "version %s was approved, but the manifest is at %s",
	"lock_outdated":             "the lock records %s at version %s, but the manifest is at %s",
	"lock_unknown_unit":         "the lock names %q, which does not exist",
	"weight_rules_per_node":     "%d rules in the node, above the limit of %d times %g: split it",
	"weight_nodes_per_domain":   "%d nodes in the domain, above the limit of %d times %g: split it",
	"weight_fan_in":             "%d units depend on this one, above the limit of %d times %g",
	"weight_fan_out":            "depends on %d units, above the limit of %d times %g: split it",
	"trail_broken":              "the hash chain breaks at line %d (0 = a checkpointed record is gone)",
	"trail_missing":             "checkpointed file of the authoritative destination is absent",
	"trail_unavailable":         "checkpointed file is not in this checkout (unavailable)",
	"verify_usage":              "verify requires --base <git ref> and --agent <id> (or ARCH_LOD_AGENT)",
	"verify_condition":          "condition: %s",
	"verify_done":               "%d finding(s); accepted: %t",
	"agent_undeclared":          "agent %s is not declared in the blueprint of the base version",
	"outside_area":              "outside what is assigned to agent %s",
	"proposal_required":         "propose-only area changed without an approved proposal",
	"version_changed":           "agent changed the version from %s to %s",
	"test_weakened":             "%s",
	"trail_modified":            "the trail is written only by the recording command",
	"history_rewritten":         "a record was changed or removed; correct with a new entry",
	"changelog_missing":         "files changed without a new changelog entry",
	"lock_hash_stale":           "the task started on lock %s, not on the base lock",
	"attempt_ceiling":           "%d builds in a row with the same failure %s",
	"test_baseline_unavailable": "tests of the base version did not run: %s",
	"rule_unlinked":             "%s has no marker in the code",
	"ask_repository":            "Repository model (single, monorepo, multi)",
	"rule_unverified":           "%s is unverified: no executable form, or its ref does not exist",
	"rule_pending_review":       "%s is pending human review",
	"weight_suggestion":         "%s is %d, above the limit of %d: consider splitting or merging",
	"external_unacknowledged":   "depends on %s, never verified against the real service: acknowledge it in `acknowledged_externals` of blueprint.json",
	"test_failed":               "test %q failed: %s",
	"adapter_error":             "the adapter failed: %v",
	"adapter_missing":           "program %q not found",

	"event_untested":     "event %q has no test scenario",
	"scenarios_outdated": "generated scenarios are outdated",
	"gen_written":        "written: %s",
	"gen_kept":           "kept (edited by hand): %s",
	"gen_done":           "%d file(s) written.",
	"gen_failed":         "Could not generate: %v",

	"log_failed":     "Could not record: %v",
	"log_done":       "recorded: %s",
	"log_skipped":    "destination not implemented yet: %s",
	"log_summarized": "%d summary record(s) written.",

	"rule_rev_stale":            "the text of %q changed and the rev is still %d",
	"version_bump_insufficient": "the change suggests %s (%s), but the version is %s",
	"report_failed":             "the report phase could not generate %s: %v",
	"report_kept":               "kept: it was edited by hand",
	"compat_expired":            "the compatibility window of %s expired on %s",
	"lock_written":              "lock.json written.",
	"lock_change":               "%s: %s -> %s (suggestion: %s)",
	"lock_none":                 "no change since the last integration.",
	"lock_failed":               "Could not complete: %v",
	"rule_revised":              "%s is at rev %d",

	"decision_missing":        "proposal %s is %q without a line in governance/decisions",
	"decision_uncommunicated": "decision %s (%s) by the master AI not yet communicated: %s",
	"decision_line":           "%s %s by %s [%s]: %s",
	"proposal_line":           "%s (%s): %s",
	"proposal_count":          "%d pending proposal(s).",
	"rule_created":            "rule created: %s",

	"mutant_survived":  "invariant rule %q survived mutation %s: no test noticed",
	"mutation_missing": "invariant rule %q was not submitted to any mutation",
	"report_written":   "report written to %s",

	"vendored":          "tool copied to %s",
	"upgraded":          "pinned version: %s -> %s",
	"agent_converted":   "agent %s: areas replaced by types",
	"agent_unconverted": "agent %s: areas kept; replace them by types and units (ARCHITECTURE.md, section 11.2)",

	"ui_listening":              "configuration at %s (Ctrl+C to stop)",
	"mcp_check":                 "Validates manifests, graph and references.",
	"mcp_build":                 "Runs the build phases and returns the report.",
	"mcp_detect":                "Detects languages and infrastructure.",
	"mcp_trace":                 "Lists the trace tags.",
	"mcp_specs":                 "Generates the SPECS.md files.",
	"mcp_digest":                "Generates DIGEST.md.",
	"mcp_test_generate":         "Generates the test scenarios.",
	"mcp_report":                "Generates the HTML audit report.",
	"mcp_classify":              "Suggests the classification of changes against the lock.",
	"mcp_rule_new":              "Creates a rule. args: unit --text t --criticality c --visibility v --reason m [--form f --ref path]",
	"mcp_rule_revise":           "Raises the rev of a rule. args: id [--editorial --by q --reason m]",
	"mcp_proposal_new":          "Creates a proposal. args: --data json",
	"mcp_proposal_list":         "Lists pending proposals (master AI: call it when starting a cycle).",
	"mcp_proposal_apply":        "Approves and applies. args: id --by who --reason m",
	"mcp_proposal_reject":       "Rejects. args: id --by who --reason m",
	"mcp_decision_list":         "Lists the decisions.",
	"mcp_decision_ack":          "Records the developer's acknowledgment. args: id",
	"mcp_decision_communicated": "Marks as communicated to the developer. args: id",
	"mcp_log":                   "Writes a record to the trail. args: --type t --source s --agent a --data json",
	"mcp_trail_summarize":       "Summarizes the trail windows.",
	"mcp_changelog_add":         "Changelog entry. args: --agent a --data json",
	"mcp_diary_add":             "Diary entry. args: --agent a --text t",
	"mcp_unknown":               "unknown tool",
	"mcp_refused":               "arguments refused: the id is missing, or an option is not allowed",

	"semantic_privacy":          "semantic verification sends rule text, code and tests to the configured AI",
	"semantic_inconsistent":     "the AI finds that code or tests contradict rule %q: %s",
	"semantic_unclear":          "the AI could not decide about rule %q: %s",
	"semantic_skipped":          "rule %q without semantic verification: %s",
	"semantic_variable_missing": "environment variable %q, required by semantic.connection, is not set",

	"ask_semantic":   "Use AI for semantic verification? It sends code and tests to the AI and may cost money",
	"ask_connection": "How to connect (client, env, keychain, local)",
	"ask_variable":   "Name of the environment variable holding the key",

	"ask_version":      "Tool version (number or version)",
	"init_no_versions": "The list of published versions is unavailable; using %s.",

	"mcp_clients": "use --client with all or one of: %s",

	"cli_usage":        "usage: %[1]s init [dir] [--yes] [--json]\n     %[1]s check|build|detect [dir] [--json]\n     %[1]s trace [dir] [--json | --oft]\n     %[1]s specs|digest [dir] [--json]\n     %[1]s test generate [dir] [--json]\n     %[1]s log [dir] --type t --source s [--env e] [--agent a] [--class c] [--corrects id] [--data json]\n     %[1]s trail summarize [dir] [--json]\n     %[1]s classify|lock [dir] [--json]\n     %[1]s rule revise <id> [dir] [--editorial --reason m --by who]\n     %[1]s rule new <unit> --text t --criticality c --visibility v --reason m\n     %[1]s rule review <id> --by who [--reason m]\n     %[1]s verify [dir] --base ref --agent a [--json]\n     %[1]s proposal new --data json | proposal list | proposal apply|reject <id> --by who --reason m\n     %[1]s decision list | decision ack|communicated <id> | decision revert <id> --by who --reason m\n     %[1]s approve <unit> --by who --reason m\n     %[1]s changelog add --agent a --data json | diary add --agent a --text t\n     %[1]s report [dir] [--out file]\n     %[1]s vendor [dir] | upgrade [dir] [--to x.y.z]\n     %[1]s ui [dir] [--port n] | mcp [dir] | mcp config [dir] --client name|all\n     %[1]s version",
	"nothing_approved": "nothing approved yet",

	"ask_name":         "Project name",
	"ask_subjects":     "Subjects (comma separated)",
	"ask_environments": "Environments (comma separated)",
	"ask_trail":        "Trail folder",
	"ask_agent":        "Agent id",
	"ask_types":        "What the agent changes: intent, domain, flow, node, engine, test, external, satellite, configuration (comma separated)",
	"ask_tags":         "Rule tag syntax (with <id> and <rev>)",
	"ask_example":      "Include the TypeScript example (y/n)",
	"yes":              "y",
	"no":               "n",
	"init_invalid":     "Invalid answer, try again.",
	"init_exists":      "blueprint.json already exists: nothing was changed.",
	"init_nonempty":    "This folder contains files. Continue initializing? [y/N]: ",
	"init_cancelled":   "Initialization cancelled.",
	"init_done":        "Project ready: %d file(s) created. Git: %s.",
	"init_kept":        "Kept as it was: %s",
	"init_detected":    "Detected: languages %v, infrastructure %v.",
	"init_next":        "Next step: %s build",
	"init_failed":      "Could not initialize: %v",

	"build_passed":   "Build passed.",
	"build_failed":   "Build rejected.",
	"build_phase":    "phase %s: %s",
	"build_warn":     "warning: %s",
	"build_finding":  "%s %s: %s [%s] %s",
	"build_test":     "tests of %s: %s",
	"build_recorded": "Build NOT blocked, but %d problem(s) were recorded above.",

	"trace_tag":  "%s:%d %s@%d (%s link)",
	"trace_rule": "rule %s@%d: %s",

	"cli_version": "%s %s",
	"cli_valid":   "Valid repository: %d units, %d links.",
	"cli_invalid": "%d problem(s) found.",
}

// Format returns the text for a code, filled in.
func Format(code string, args ...any) string {
	text, ok := en[code]
	if !ok {
		return code
	}
	if !strings.Contains(text, "%") {
		return text
	}
	return fmt.Sprintf(text, args...)
}
