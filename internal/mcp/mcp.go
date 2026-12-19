// Package mcp exposes the commands as MCP tools (one JSON-RPC message per line,
// on standard input and output). It has no rules of its own: it only calls the CLI.
package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
)

// Runner is the command line (cli.Run).
type Runner func(args []string, stdin io.Reader, stdout, stderr io.Writer) int

// tools are the commands offered. init, approve, lock, vendor, upgrade and ui
// stay with the developer and the integration.
var tools = []struct {
	name string
	id   bool // the first argument is the id, and comes before the folder
}{
	{"check", false}, {"build", false}, {"detect", false}, {"trace", false}, {"specs", false},
	{"digest", false}, {"test_generate", false}, {"report", false}, {"classify", false},
	{"rule_new", true}, {"rule_revise", true},
	{"proposal_new", false}, {"proposal_list", false}, {"proposal_apply", true}, {"proposal_reject", true},
	{"decision_list", false}, {"decision_ack", true}, {"decision_communicated", true},
	{"consult", true}, {"log", false}, {"trail_summarize", false}, {"changelog_add", false}, {"diary_add", false},
}

type message struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params struct {
		ProtocolVersion string `json:"protocolVersion"`
		Name            string `json:"name"`
		Arguments       struct {
			Args []string `json:"args"`
		} `json:"arguments"`
	} `json:"params"`
}

type object = map[string]any

func failure(code int, text string) object {
	return object{"error": object{"code": code, "message": text}}
}

func text(s string, isError bool) object {
	return object{"result": object{"content": []object{{"type": "text", "text": s}}, "isError": isError}}
}

func list() object {
	out := []object{}
	for _, t := range tools {
		out = append(out, object{"name": t.name, "description": messages.Format("mcp_" + t.name), "inputSchema": object{
			"type": "object", "properties": object{"args": object{"type": "array", "items": object{"type": "string"}}},
		}})
	}
	return object{"result": object{"tools": out}}
}

func call(m message, dir string, run Runner) object {
	i := slices.IndexFunc(tools, func(t struct {
		name string
		id   bool
	}) bool {
		return t.name == m.Params.Name
	})
	if i < 0 {
		return failure(-32602, messages.Format("mcp_unknown"))
	}
	args := m.Params.Arguments.Args
	// --out would write anywhere on disk.
	if slices.Contains(args, "--out") || (tools[i].id && len(args) == 0) {
		return text(messages.Format("mcp_refused"), true)
	}
	argv := strings.SplitN(tools[i].name, "_", 2)
	if tools[i].id {
		argv, args = append(argv, args[0]), args[1:]
	}
	argv = append(append(append(argv, dir), args...), "--json")
	var out, errOut bytes.Buffer
	code := run(argv, strings.NewReader(""), &out, &errOut)
	return text(strings.TrimSpace(out.String()+errOut.String()), code != 0)
}

// Serve answers until the end of input.
func Serve(in io.Reader, out io.Writer, dir string, run Runner) error {
	lines := bufio.NewScanner(in)
	lines.Buffer(nil, 4<<20)
	encoder := json.NewEncoder(out)
	for lines.Scan() {
		if len(bytes.TrimSpace(lines.Bytes())) == 0 {
			continue
		}
		var m message
		var reply object
		switch err := json.Unmarshal(lines.Bytes(), &m); {
		case err != nil:
			m.ID, reply = json.RawMessage("null"), failure(-32700, err.Error())
		case m.ID == nil:
			continue // notification
		case m.Method == "initialize":
			reply = object{"result": object{"protocolVersion": m.Params.ProtocolVersion,
				"capabilities": object{"tools": object{}}, "serverInfo": object{"name": meta.CommandName, "version": meta.CurrentVersion()}}}
		case m.Method == "ping":
			reply = object{"result": object{}}
		case m.Method == "tools/list":
			reply = list()
		case m.Method == "tools/call":
			reply = call(m, dir, run)
		default:
			reply = failure(-32601, m.Method)
		}
		reply["jsonrpc"], reply["id"] = "2.0", m.ID
		if err := encoder.Encode(reply); err != nil {
			return err
		}
	}
	return lines.Err()
}
