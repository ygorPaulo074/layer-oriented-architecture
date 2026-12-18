package build

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"arch-lod/internal/diag"
	"arch-lod/internal/repo"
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

// glob turns a pattern with * and ** into a regular expression.
func glob(pattern string) *regexp.Regexp {
	expr := regexp.QuoteMeta(pattern)
	expr = strings.NewReplacer(`\*\*/`, `(.*/)?`, `\*\*`, `.*`, `\*`, `[^/]*`, `\?`, `[^/]`).Replace(expr)
	return regexp.MustCompile("^" + expr + "$")
}

// levelOf applies the blueprint rules; the last one that matches wins.
func levelOf(levels repo.Levels, d diag.Diagnostic) string {
	level := levels.Default
	if level == "" {
		level = Record
	}
	// The developer declared the extreme limit precisely to block.
	if d.Code == "weight_extreme" {
		level = Block
	}
	for _, rule := range levels.Areas {
		if rule.Check != "" && rule.Check != d.Code && rule.Check != d.Phase {
			continue
		}
		if rule.Area != "" && !glob(rule.Area).MatchString(d.Path) {
			continue
		}
		level = rule.Level
	}
	return level
}

// unreadable means there is nothing to verify, whatever the level.
func unreadable(d diag.Diagnostic) bool {
	return d.Path == "blueprint.json" &&
		slices.Contains([]string{"blueprint_missing", "json_invalid", "file_unreadable"}, d.Code)
}
