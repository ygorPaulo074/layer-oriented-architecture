package schema

import (
	"slices"
	"strings"
	"testing"
)

func TestAllSchemasCompile(t *testing.T) {
	want := []string{"blueprint", "changelog-entry", "decision", "editorial", "lock", "manifest", "policies", "proposal", "state", "trail-record", "workspace"}
	if got := Names(); !slices.Equal(got, want) {
		t.Fatalf("schemas: %v", got)
	}
}

func TestSchemas(t *testing.T) {
	cases := []struct {
		schema, doc string
		valid       bool
	}{
		{"state", `{"schema_version":1,"id":"node.a","lifecycle":"draft"}`, true},
		{"state", `{"schema_version":1,"id":"node.a","lifecycle":"approved"}`, false},
		{"lock", `{"schema_version":1,"tool_version":"0.1.0","units":{"node.a":{"revision":1}}}`, true},
		{"lock", `{"schema_version":1,"tool_version":"0.1.0","units":{"a":{"revision":1}}}`, false},
		{"policies", `{"schema_version":1,"policies":[{"id":"p","text":"t","enforcement":"guidance"}]}`, true},
		{"policies", `{"schema_version":1,"policies":[{"id":"p","text":"t","enforcement":"guidance","level":"deny"}]}`, false},
		{"trail-record", `{"schema":"trail/1.0","id":"1","ts":"2026-12-18T10:00:00Z","type":"build","class":"audit","environment":"staging","unit":"arch-lod","data":{}}`, true},
		{"trail-record", `{"schema":"trail/1.0","id":"1","ts":"ontem","type":"build","class":"audit","environment":"staging","unit":"arch-lod","data":{}}`, false},
		{"proposal", `{"schema_version":1,"id":"1","status":"open","author":"a","summary":"s","reason":"r"}`, true},
		{"proposal", `{"schema_version":1,"id":"1","status":"done","author":"a","summary":"s","reason":"r"}`, false},
		{"decision", `{"schema_version":1,"id":"1","proposal":"2","outcome":"approved","reason":"r","decided_by":"dev","communicated_to_dev":"pending"}`, true},
		{"decision", `{"schema_version":1,"id":"1","proposal":"2","outcome":"approved","reason":"r","decided_by":"dev"}`, false},
		{"changelog-entry", `{"schema_version":1,"id":"1","agent":"a","changes":[],"rules_covered":[],"lock_hash_start":"x","lock_hash_end":"y","not_done":[],"not_verified":[],"task_origin":"self_declared"}`, true},
		{"changelog-entry", `{"schema_version":1,"id":"1","agent":"a"}`, false},
		{"blueprint", agents(`{"id":"a","areas":["core/**"],"propose_only":["core/x"]}`), true},
		{"blueprint", agents(`{"id":"a","types":["engine","test"],"units":["node.n"],"propose_only":["node"]}`), true},
		{"blueprint", agents(`{"id":"a","types":[],"propose_only":["node"]}`), true},
		{"blueprint", agents(`{"id":"a"}`), false},
		{"blueprint", agents(`{"id":"a","types":["core/**"]}`), false},
		{"blueprint", agents(`{"id":"a","types":["engine"],"propose_only":["core/x"]}`), false},
		{"blueprint", agents(`{"id":"a","types":["engine"],"areas":["core/**"]}`), false},
		{"blueprint", agents(`{"id":"a","areas":["core/**"],"units":["node.n"]}`), false},
		// The language of an engine is accepted, not required.
		{"manifest", `{"schema_version":1,"id":"engine.a","kind":"engine","purpose":"p"}`, true},
		{"manifest", `{"schema_version":1,"id":"engine.a","kind":"engine","purpose":"p","language":"go"}`, true},
	}
	for _, c := range cases {
		v, err := Parse([]byte(c.doc))
		if err != nil {
			t.Fatal(err)
		}
		if err := Validate(c.schema, v); (err == nil) != c.valid {
			t.Errorf("%s %s: valid=%v, error=%v", c.schema, c.doc, c.valid, err)
		}
	}
}

// The message cannot depend on the machine or the working folder.
func TestErrorHasNoLocalPath(t *testing.T) {
	v, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if msg := Validate("state", v).Error(); strings.Contains(msg, "file:") {
		t.Errorf("message with a local path: %s", msg)
	}
}

func agents(agent string) string {
	return `{"schema_version":1,"name":"x","tool_version":"0.1.0","layers":[{"id":"intent","author":"human","approval":"human"},{"id":"domain","author":"human","approval":"human"},{"id":"node","author":"any","approval":"proposal"},{"id":"engine","author":"ai","approval":"none"}],"markers":{"rule":"@rule (?<id>a)@(?<rev>1)"},"agents":[` + agent + `]}`
}
