package gov

import (
	"regexp"
	"strings"
	"testing"
)

// Appendix B: decision records.
func TestDecisionRecordFollowsTheAppendix(t *testing.T) {
	dir := project(t)
	p, err := Propose(dir, Proposal{Author: "bot", Summary: "s", Reason: "r"})
	if err != nil || p.ID != "prop.0001" {
		t.Fatal(p.ID, err)
	}
	d, err := Decide(dir, p.ID, "rejected", "master-ai", "no")
	if err != nil {
		t.Fatal(err)
	}
	line := read(t, dir, "governance/decisions/decisions.jsonl")
	for _, want := range []string{`"id":"dec.0001"`, `"proposal":"prop.0001"`, `"outcome":"rejected"`, `"decided_by":"master-ai"`, `"communicated_to_dev":"pending"`} {
		if !strings.Contains(line, want) {
			t.Error("missing", want, line)
		}
	}
	if !regexp.MustCompile(`"ts":"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ"`).MatchString(line) || len(Uncommunicated(dir)) != 1 || d.ID != "dec.0001" {
		t.Error(line)
	}
}
