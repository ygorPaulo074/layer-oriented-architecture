package build

import (
	"testing"
	"testing/fstest"
)

const bp = `{"schema_version":1,"name":"x","tool_version":"0.1.0","layers":[{"id":"intent","governance":"human"},{"id":"domain","governance":"human"},{"id":"node","governance":"reinforced"},{"id":"engine","governance":"agents"}],"markers":{"rule":"(?<id>a)(?<rev>1)"}}`

func statuses(r Report) (s []string) {
	for _, p := range r.Phases {
		s = append(s, p.ID+"="+p.Status)
	}
	return s
}

func TestNothingApprovedIsOnlyAWarning(t *testing.T) {
	r := Run(fstest.MapFS{"blueprint.json": {Data: []byte(bp)}})
	if !r.Passed || len(r.Warnings) != 1 || r.Warnings[0].Code != "nothing_approved" {
		t.Fatalf("relatório %+v", r)
	}
	want := "[state=passed structural=passed weight=not_implemented executable=not_implemented]"
	if got := statuses(r); len(got) != 4 || "["+got[0]+" "+got[1]+" "+got[2]+" "+got[3]+"]" != want {
		t.Errorf("fases %v", got)
	}
}

func TestBrokenContractFails(t *testing.T) {
	r := Run(fstest.MapFS{"blueprint.json": {Data: []byte("{}")}})
	if r.Passed || len(r.Diagnostics) == 0 {
		t.Fatalf("relatório %+v", r)
	}
}
