package repo

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// Levels are the reaction levels chosen by the developer.
type Levels struct {
	Default string `json:"default"`
	Areas   []struct {
		Area  string `json:"area"`
		Check string `json:"check"`
		Level string `json:"level"`
	} `json:"areas"`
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

// Config is the part of the blueprint the build uses.
type Config struct {
	Agents []struct {
		ID string `json:"id"`
	} `json:"agents"`
	Trail struct {
		Destinations []struct {
			Type string `json:"type"`
			Path string `json:"path"`
		} `json:"destinations"`
		WindowSeconds         int `json:"window_seconds"`
		WindowIntervalSeconds int `json:"window_interval_seconds"`
	} `json:"trail"`
	Levels   Levels   `json:"levels"`
	Semantic Semantic `json:"semantic"`
	Limits   struct {
		RulesPerNode   int `json:"rules_per_node"`
		NodesPerDomain int `json:"nodes_per_domain"`
		FanIn          int `json:"fan_in"`
		FanOut         int `json:"fan_out"`
		Extreme        int `json:"extreme"`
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
