package mcp

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
)

// ClientConfig is what a developer adds to one AI client. It is only printed.
type ClientConfig struct {
	Client  string `json:"client"`
	File    string `json:"file"` // where that client reads it
	Format  string `json:"format"`
	Content string `json:"content"`
}

// The known clients and their formats belong to the CLI (section 13.4).
var clients = []struct {
	id, file, format, key string
	global                bool // not tied to a project: needs the project path
	typed                 bool // each server declares its transport
}{
	{id: "claude-code", file: ".mcp.json", format: "json", key: "mcpServers"},
	{id: "claude-desktop", file: "claude_desktop_config.json", format: "json", key: "mcpServers", global: true},
	{id: "codex", file: "~/.codex/config.toml", format: "toml", global: true},
	{id: "cursor", file: ".cursor/mcp.json", format: "json", key: "mcpServers"},
	{id: "gemini-cli", file: ".gemini/settings.json", format: "json", key: "mcpServers"},
	{id: "vscode", file: ".vscode/mcp.json", format: "json", key: "servers", typed: true},
	{id: "windsurf", file: "~/.codeium/windsurf/mcp_config.json", format: "json", key: "mcpServers", global: true},
}

// Clients lists the known client names.
func Clients() []string {
	var ids []string
	for _, c := range clients {
		ids = append(ids, c.id)
	}
	return ids
}

func encode(v any, indent string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	_ = enc.Encode(v) // strings and maps of strings
	return strings.TrimSuffix(buf.String(), "\n")
}

// Config returns the configuration of one client, or of every one with "all".
// project is the folder chosen by the developer and absolute is its full path;
// with "." a client that starts servers in the project needs no path.
func Config(client, project, absolute string) []ClientConfig {
	out := []ClientConfig{}
	for _, c := range clients {
		if client != "all" && client != c.id {
			continue
		}
		args := []string{"mcp"}
		if c.global || project != "." {
			args = append(args, absolute)
		}
		var content string
		if c.format == "toml" {
			// A JSON string or array of strings is also valid TOML.
			content = "[mcp_servers." + meta.CommandName + "]\ncommand = " + encode(meta.CommandName, "") + "\nargs = " + encode(args, "")
		} else {
			server := object{"command": meta.CommandName, "args": args}
			if c.typed {
				server["type"] = "stdio"
			}
			content = encode(object{c.key: object{meta.CommandName: server}}, "  ")
		}
		out = append(out, ClientConfig{Client: c.id, File: c.file, Format: c.format, Content: content})
	}
	slices.SortFunc(out, func(a, b ClientConfig) int { return strings.Compare(a.Client, b.Client) })
	return out
}
