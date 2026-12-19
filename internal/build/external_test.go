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
	config := obj{"acknowledged_externals": []string{"external.pay"}}
	if r := Run(project(t, config, files)); len(codes(r)) != 0 {
		t.Fatal(codes(r))
	}
}
