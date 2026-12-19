package logline

import "fmt"

// ReviewKind marks the record of a human review.
const ReviewKind = "rule_review"

// RuleRef cites a rule and its revision; without one, the revision is 1.
func RuleRef(id string, revision int) string { return fmt.Sprintf("%s@%d", id, max(revision, 1)) }

// Reviewed returns the rule revisions a person reviewed.
func Reviewed(root string, into map[string]bool) {
	_, _ = Read(root, func(r Record) {
		if r.Data["kind"] == ReviewKind && r.Agent == "" {
			for _, rule := range r.Rules {
				into[rule] = true
			}
		}
	})
}
