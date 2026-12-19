package mcp

import (
	"encoding/json"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestServe(t *testing.T) {
	var calls [][]string
	run := func(args []string, in io.Reader, out, errOut io.Writer) int {
		if data, _ := io.ReadAll(in); len(data) != 0 {
			t.Error("the command cannot read the protocol channel")
		}
		calls = append(calls, args)
		io.WriteString(out, `{"passed":false}`)
		return 1
	}
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"build","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"proposal_apply","arguments":{"args":["prop.0001","--by","a","--reason","b"]}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"report","arguments":{"args":["--out","/x"]}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"approve","arguments":{"args":["node.n"]}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"nothing"}`,
		`garbage`,
	}, "\n") + "\n"
	var out strings.Builder
	if err := Serve(strings.NewReader(input), &out, "project", run); err != nil {
		t.Fatal(err)
	}
	var replies []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		replies = append(replies, m)
	}
	// A notification has no response.
	if len(replies) != 8 {
		t.Fatalf("%d replies: %s", len(replies), out.String())
	}
	text := out.String()
	for _, part := range []string{`"protocolVersion":"2025-06-18"`, `"name":"build"`, `"name":"proposal_list"`, `"isError":true`, `-32601`, `-32700`} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %s", part)
		}
	}
	if strings.Contains(text, `"name":"approve"`) {
		t.Error("approve is not offered to agents")
	}
	want := [][]string{
		{"build", "project", "--json"},
		{"proposal", "apply", "prop.0001", "project", "--by", "a", "--reason", "b", "--json"},
	}
	if !slices.EqualFunc(calls, want, slices.Equal) {
		t.Errorf("%q", calls)
	}
}
