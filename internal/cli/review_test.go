package cli

import (
	"strings"
	"testing"
)

// Section 6.1: a human_review rule is shown as reviewed once a person records it.
func TestHumanReviewIsRecordedByAPerson(t *testing.T) {
	dir := fixture(t, "human-review")
	pending := func() bool {
		_, out := run(t, "build", dir, "--json")
		return strings.Contains(out, "rule_pending_review")
	}
	if !pending() {
		t.Fatal("expected a pending review")
	}
	if code, _ := run(t, "rule", "review", "r.look", dir); code == 0 {
		t.Error("a review without --by was accepted")
	}
	if code, _ := run(t, "rule", "review", "r.ghost", dir, "--by", "dev"); code == 0 {
		t.Error("an unknown rule was reviewed")
	}
	t.Setenv("ARCH_LOD_AGENT", "bot")
	if code, _ := run(t, "rule", "review", "r.look", dir, "--by", "dev"); code == 0 {
		t.Error("an agent recorded a human review")
	}
	t.Setenv("ARCH_LOD_AGENT", "")
	if !pending() {
		t.Error("a refused review changed the result")
	}
	if code, out := run(t, "rule", "review", "r.look", dir, "--by", "dev", "--reason", "looked at it"); code != 0 {
		t.Fatal(out)
	}
	if pending() {
		t.Error("still pending after the review")
	}
}
