package repo

import (
	"strings"
	"testing"
	"testing/fstest"
)

// Section 4.1: each layer says who writes in it and how a change is approved.
func TestLayersDeclareAuthorAndApproval(t *testing.T) {
	blueprint := func(node string) fstest.MapFS {
		return fstest.MapFS{"blueprint.json": {Data: []byte(`{"schema_version":1,"name":"x","tool_version":"0.1.0",
			"layers":[{"id":"intent","author":"human","approval":"human"},{"id":"domain","author":"human","approval":"human"},
			{"id":"node",` + node + `},{"id":"engine","author":"ai","approval":"none"}],
			"markers":{"rule":"@rule (?<id>[\\w.-]+)@(?<rev>\\d+)"}}`)}}
	}
	if r := Load(blueprint(`"author":"any","approval":"proposal"`)); !r.Valid {
		t.Error(r.Diagnostics)
	}
	for _, wrong := range []string{`"governance":"reinforced"`, `"author":"any"`, `"approval":"proposal"`,
		`"author":"robot","approval":"proposal"`, `"author":"any","approval":"maybe"`} {
		r := Load(blueprint(wrong))
		if r.Valid || !strings.HasPrefix(r.Diagnostics[0].Code, "schema") {
			t.Error(wrong, r.Diagnostics)
		}
	}
}
