package repo

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// Reactions are the reaction levels chosen by the developer (section 7.4).
type Reactions struct {
	Default   string `json:"default"`
	Overrides []struct {
		Scope string `json:"scope"`
		Level string `json:"level"`
	} `json:"overrides"`
}

// Semantic configures AI verification (phase 5), off by default.
type Semantic struct {
	Enabled    bool     `json:"enabled"`
	Adapter    []string `json:"adapter"`
	Connection struct {
		Method   string `json:"method"`
		Client   string `json:"client"`
		Variable string `json:"variable"`
	} `json:"connection"`
	Scope struct {
		Criticality []string `json:"criticality"`
		Exclude     []string `json:"exclude"`
	} `json:"scope"`
	Budget struct {
		PerRun   *float64 `json:"per_run"`
		PerMonth *float64 `json:"per_month"`
		Currency string   `json:"currency"`
	} `json:"budget"`
}

// Agent is one agent of the blueprint and what it is assigned (section 11.2):
// types of work, optionally only in some units. Version 0.1.0 used path patterns
// in areas and propose_only, still accepted without types.
type Agent struct {
	ID          string   `json:"id"`
	Types       []string `json:"types"`
	Units       []string `json:"units"`
	Areas       []string `json:"areas"`
	ProposeOnly []string `json:"propose_only"`
}

// WorkTypes are the types of work an agent can be assigned (section 11.2).
var WorkTypes = []string{"intent", "domain", "flow", "node", "engine", "test", "external", "satellite", "configuration"}

// Config is the part of the blueprint the build uses.
type Config struct {
	// Adapter runs the tests of every engine without an adapter of its own.
	Adapter               []string `json:"adapter"`
	AcknowledgedExternals []string `json:"acknowledged_externals"`
	// Profiles only change runtime behavior (section 7.3); package ships them.
	Profiles map[string]any `json:"profiles"`
	Agents   []Agent        `json:"agents"`
	// Attempts is the ceiling of repeated failures (section 11.2); 0 = none.
	Attempts int `json:"attempts"`
	Trail    struct {
		Destinations []struct {
			Type          string `json:"type"`
			Path          string `json:"path"`
			Authoritative bool   `json:"authoritative"`
		} `json:"destinations"`
	} `json:"trail"`
	Windows []struct {
		Duration string `json:"duration"`
		Interval string `json:"interval"`
	} `json:"windows"`
	Reactions Reactions `json:"reactions"`
	Semantic  Semantic  `json:"semantic"`
	Limits    struct {
		RulesPerNode   int `json:"rules_per_node"`
		NodesPerDomain int `json:"nodes_per_domain"`
		FanIn          int `json:"fan_in"`
		FanOut         int `json:"fan_out"`
		// ExtremeFactor multiplies the limits above into the violation threshold.
		ExtremeFactor float64 `json:"extreme_factor"`
	} `json:"limits"`
	Build struct {
		FailFast           *bool    `json:"fail_fast"`
		DisabledPhases     []string `json:"disabled_phases"`
		TestTimeoutSeconds int      `json:"test_timeout_seconds"`
		Report             []string `json:"report"` // what the report phase generates, in order
		Output             string   `json:"output"` // folder for generated files; empty = default places
	} `json:"build"`
}

// OutputRoot is the folder that receives generated files, or "" for the default
// places. It must stay inside the instance and away from sources and history.
func (c Config) OutputRoot() (string, error) {
	if c.Build.Output == "" {
		return "", nil
	}
	root := path.Clean(c.Build.Output)
	first, _, _ := strings.Cut(root, "/")
	forbidden := []string{".", ".git", ".arch-lod", "core", "periphery", "governance", "trail"}
	if !fs.ValidPath(root) || strings.ContainsAny(root, `\:`) ||
		slices.ContainsFunc(forbidden, func(name string) bool { return strings.EqualFold(name, first) }) {
		return "", fmt.Errorf("build.output %q is not allowed", c.Build.Output)
	}
	return root, nil
}

type blueprint struct {
	Config
	Markers     map[string]string `json:"markers"`
	Deployables []struct {
		ID        string   `json:"id"`
		Engines   []string `json:"engines"`
		DependsOn []string `json:"depends_on"`
	} `json:"deployables"`
}

// TrailFolders are the folder destinations inside the project; without any
// destination the trail goes to "trail".
func (c Config) TrailFolders() (folders []string) {
	for _, d := range c.Trail.Destinations {
		if p := path.Clean(d.Path); d.Type == "folder" && d.Path != "" && fs.ValidPath(p) {
			folders = append(folders, p)
		}
	}
	if len(c.Trail.Destinations) == 0 {
		folders = []string{"trail"}
	}
	return folders
}

// Authoritative tells whether the folder holds the authoritative copy.
func (c Config) Authoritative(folder string) bool {
	for _, d := range c.Trail.Destinations {
		if d.Authoritative && path.Clean(d.Path) == folder {
			return true
		}
	}
	return false
}
