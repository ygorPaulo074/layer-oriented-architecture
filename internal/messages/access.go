package messages

// Messages of consult, package and mcp config.
func init() {
	for code, text := range map[string]string{
		"consult_failed":  "Could not consult: %v",
		"consult_unit":    "%s %s (%s)",
		"consult_purpose": "purpose: %s",
		"consult_rule":    "rule %s@%d (%s): %s",
		"consult_states":  "states: %s (initial: %s); events: %s",
		"consult_members": "members: %s",
		"mcp_consult":     "Public surface of a unit, such as a neighbor; the use is recorded. args: unit [--agent a]",

		"package_failed":   "Could not package: %v",
		"package_excluded": "left out: %s",
		"package_file":     "dist/%s",
		"package_done":     "Package assembled in dist/ with %d file(s). Nothing was deployed.",
		"package_rejected": "Tests failed against the package: dist/ was not published.",
	} {
		en[code] = text
	}
	en["cli_usage"] += "\n     %[1]s consult <unit> [dir] [--agent a] [--json]\n     %[1]s package [dir] [--json]"
}
