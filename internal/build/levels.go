package build

import (
	"path"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

var stateCodes = []string{"state_id_mismatch", "state_version_mismatch", "lock_outdated", "lock_unknown_unit"}

func phaseOf(d diag.Diagnostic) string {
	switch base := path.Base(d.Path); {
	case d.Code == "decision_missing" || strings.HasPrefix(d.Path, "governance/proposals/") || slices.Contains(stateCodes, d.Code) || base == "state.json" || base == "lock.json":
		return State
	case strings.HasPrefix(d.Code, "weight_"):
		return Weight
	}
	return Structural
}

// mandatory findings are reported even when their phase is disabled.
func mandatory(d diag.Diagnostic) bool {
	return unreadable(d) || slices.Contains(trailCodes, d.Code)
}

// LevelOf returns the level of the most specific scope that covers the finding.
func LevelOf(reactions repo.Reactions, d diag.Diagnostic) string {
	// Trail integrity is the only protection that is not configurable.
	if slices.Contains(trailCodes, d.Code) {
		return Block
	}
	level, specific := reactions.Default, -1
	if level == "" {
		level = Record
	}
	for _, rule := range reactions.Overrides {
		// Specificity is the number of literal characters of the scope.
		literal := len(rule.Scope) - strings.Count(rule.Scope, "*") - strings.Count(rule.Scope, "?")
		if literal >= specific && repo.Glob(rule.Scope).MatchString(d.Path) {
			level, specific = rule.Level, literal
		}
	}
	return level
}

// unreadable means there is nothing to verify, whatever the level.
func unreadable(d diag.Diagnostic) bool {
	return d.Path == "blueprint.json" &&
		slices.Contains([]string{"blueprint_missing", "json_invalid", "file_unreadable"}, d.Code)
}
