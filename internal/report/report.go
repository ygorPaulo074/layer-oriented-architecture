// Package report builds the audit report: a static, self-contained and
// deterministic HTML page. It never blocks.
package report

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/build"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/gov"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/lock"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

type node struct {
	ID, Kind, Purpose, Version, Health, Lifecycle string
	Findings                                      []diag.Diagnostic
	Children                                      []*node
}

type document struct{ Name, Text string }

type periphery struct{ Name, Detail string }

type page struct {
	Build      build.Report
	Tree       []*node
	Failed     []string // path through the layers to each failed contract
	General    []diag.Diagnostic
	Externals  []periphery
	Satellites []periphery
	Proposals  []gov.Proposal
	Decisions  []gov.Decision
	Digest     string
	Trail      []string
	Agents     []document
}

var view = template.Must(template.New("report").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Audit</title>
<style>
body{font-family:system-ui,sans-serif;max-width:60rem;margin:2rem auto;padding:0 1rem;line-height:1.4}
ul{list-style:none;padding-left:1.2rem;border-left:1px solid #ccc}
pre{white-space:pre-wrap;background:#f4f4f4;padding:.6rem}
.broken,.block,.failed{color:#a00}.outdated,.warn,.findings{color:#850}.verified,.passed{color:#060}
small{color:#666}
</style></head><body>
<h1>Audit</h1>
<p>Build: <strong class="{{if .Build.Passed}}passed{{else}}failed{{end}}">{{if .Build.Passed}}not blocked{{else}}blocked{{end}}</strong>,
{{len .Build.Diagnostics}} finding(s).</p>
<p>{{range .Build.Phases}}<span class="{{.Status}}">{{.ID}}: {{.Status}}</span> · {{end}}</p>
{{range .Build.Warnings}}<p class="warn">{{.Path}} {{.Message}}</p>{{end}}
<h2>Layers</h2>{{template "tree" .Tree}}
<h2>Failed contracts</h2>{{range .Failed}}<p class="broken">{{.}}</p>{{else}}<p>none</p>{{end}}
{{if .General}}<h2>Findings outside units</h2>{{range .General}}<p class="{{.Level}}">{{.Path}}: {{.Code}}: {{.Message}}</p>{{end}}{{end}}
<h2>Externals</h2>{{range .Externals}}<p>{{.Name}}: verified against the real one: {{.Detail}}</p>{{else}}<p>none</p>{{end}}
<h2>Satellites</h2>{{range .Satellites}}<p>{{.Name}}: {{.Detail}}</p>{{else}}<p>none</p>{{end}}
<h2>Trail integrity</h2>{{range .Trail}}<p>{{.}}</p>{{else}}<p>none</p>{{end}}
<h2>Pending proposals</h2>{{range .Proposals}}<p>{{.ID}} ({{.Author}}): {{.Summary}} <small>{{.Reason}}</small></p>{{else}}<p>none</p>{{end}}
<h2>Decisions</h2>{{range .Decisions}}<p>{{.ID}} {{.Decision}} {{.Proposal}} {{.Target}} by {{.DecidedBy}} [{{.Communicated}}]: {{.Reason}}</p>{{else}}<p>none</p>{{end}}
<h2>DIGEST</h2>{{if .Digest}}<pre>{{.Digest}}</pre>{{else}}<p>not generated</p>{{end}}
<h2>Changelog and diary</h2>{{range .Agents}}<h3>{{.Name}}</h3><pre>{{.Text}}</pre>{{else}}<p>none</p>{{end}}
</body></html>
{{define "tree"}}<ul>{{range .}}<li><span class="{{.Health}}"><strong>{{.ID}}</strong> {{.Version}} · {{.Health}}</span> <small>{{.Lifecycle}}</small><br>{{.Purpose}}
{{range .Findings}}<br><span class="{{.Level}}">{{.Level}}: {{.Code}}: {{.Message}}</span>{{end}}
{{if .Children}}{{template "tree" .Children}}{{end}}</li>{{end}}</ul>{{end}}`))

// HTML builds the report of the instance in dir.
func HTML(dir string) ([]byte, error) {
	return Page(dir, build.Run(dir))
}

// Page builds the report from a build already run.
func Page(dir string, run build.Report) ([]byte, error) {
	fsys := os.DirFS(dir)
	result := repo.Load(fsys)
	p := page{Build: run, Proposals: gov.Open(dir), Decisions: gov.Decisions(fsys)}

	health := map[string]build.Unit{}
	for _, u := range p.Build.Units {
		health[u.ID] = u
	}
	nodes := map[string]*node{}
	for _, u := range result.Units {
		nodes[u.ID] = &node{ID: u.ID, Kind: u.Kind, Purpose: u.Purpose, Version: u.Version,
			Health: health[u.ID].Health, Lifecycle: health[u.ID].Lifecycle}
		if u.Kind == "external" {
			p.Externals = append(p.Externals, periphery{u.ID, u.VerifiedAgainstReal})
		}
	}
	for _, d := range p.Build.Diagnostics {
		if n := nodes[d.Unit]; n != nil {
			n.Findings = append(n.Findings, d)
		} else {
			p.General = append(p.General, d)
		}
	}
	parent := map[string]string{}
	for _, e := range result.Graph.Edges {
		if e.Type == "contains" {
			parent[e.To] = e.From
			nodes[e.From].Children = append(nodes[e.From].Children, nodes[e.To])
		}
	}
	// The descent starts at the intent and follows to the domains.
	for _, kind := range []string{"intent", "domain", "node", "flow", "external", "satellite"} {
		for _, u := range result.Units {
			if u.Kind == kind && parent[u.ID] == "" {
				p.Tree = append(p.Tree, nodes[u.ID])
			}
		}
	}
	for _, u := range result.Units {
		if health[u.ID].Health == "broken" {
			chain := []string{u.ID}
			for at := parent[u.ID]; at != ""; at = parent[at] {
				chain = append([]string{at}, chain...)
			}
			p.Failed = append(p.Failed, strings.Join(chain, " › "))
		}
	}

	entries, _ := fs.ReadDir(fsys, "periphery/satellites")
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		detail := "declared"
		if _, err := fs.Stat(fsys, path.Join("periphery/satellites", e.Name(), "manifest.json")); err != nil {
			detail = "not auditable: no manifest.json"
		}
		p.Satellites = append(p.Satellites, periphery{e.Name(), detail})
	}
	// Section 12.1: state what protects each destination.
	for _, folder := range result.Config.TrailFolders() {
		p.Trail = append(p.Trail, "folder "+folder+"/: tampering is detected and rejected, not prevented")
	}
	for _, d := range result.Config.Trail.Destinations {
		if d.Type != "folder" {
			p.Trail = append(p.Trail, d.Type+": not implemented; nothing is recorded or verified there")
		}
	}
	p.Trail = append(p.Trail, fmt.Sprintf("checkpoints in lock.json: %d", len(lock.Checkpoints(fsys))))
	trail := "trail"
	for _, d := range result.Config.Trail.Destinations {
		if d.Type == "folder" && d.Path != "" && fs.ValidPath(path.Clean(d.Path)) {
			trail = path.Clean(d.Path)
			break
		}
	}
	if root, err := result.Config.OutputRoot(); err == nil && root != "" {
		trail = root
	}
	if data, err := fs.ReadFile(fsys, path.Join(trail, "DIGEST.md")); err == nil {
		p.Digest = string(data)
	}
	for _, pattern := range []string{"trail/agents/*/changelog.jsonl", "trail/agents/*/diary.md"} {
		files, _ := fs.Glob(fsys, pattern)
		for _, name := range files {
			data, err := fs.ReadFile(fsys, name)
			if err != nil {
				return nil, err
			}
			p.Agents = append(p.Agents, document{strings.TrimPrefix(name, "trail/agents/"), string(data)})
		}
	}

	var out bytes.Buffer
	err := view.Execute(&out, p)
	return out.Bytes(), err
}
