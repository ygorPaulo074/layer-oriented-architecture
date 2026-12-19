package build

import (
	"slices"
	"testing"
)

// Section 13.1: using a never-verified external needs the developer's acknowledgment.
func TestUnverifiedExternalNeedsAcknowledgment(t *testing.T) {
	files := tree(nil)
	files["periphery/externals/pay/manifest.json"] = manifest("external.pay", "external", obj{"verified_against_real": "never"})
	files["core/domain/d/node/m/manifest.json"] = manifest("node.m", "node", obj{"version": "1.0.0", "uses": []string{"external.pay"}})
	if r := Run(project(t, nil, files)); !slices.Contains(codes(r), "external_unacknowledged:record") {
		t.Fatal(codes(r))
	}
	files["governance/decisions/decisions.jsonl"] = `{"schema_version":1,"id":"d1","target":"external.pay","decision":"baseline","reason":"ok","decided_by":"dev","communicated_to_dev":"communicated"}` + "\n"
	if r := Run(project(t, nil, files)); slices.Contains(codes(r), "external_unacknowledged:record") {
		t.Fatal(codes(r))
	}
}
