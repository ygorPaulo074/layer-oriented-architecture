// Package meta holds the command name and build information.
package meta

import (
	"fmt"
	"regexp"
	"runtime/debug"
	"strings"
)

const (
	// CommandName is the only place where the command name is defined.
	CommandName = "arch-lod"
	// ArchVersion is the version of the specification the tool follows.
	ArchVersion = "0.1.0"
	// ToolVersion is used by builds without release information; keep it equal to
	// the VERSION file.
	ToolVersion = "0.1.1"
	// PublishedVersion is the newest version with releases. Projects only pin
	// published versions, because their wrapper downloads them.
	PublishedVersion = "0.1.0"
)

// These values are set by the release build with -ldflags. Empty values are
// filled from Go's build information for local builds and go install.
var version, commit, date string
var semanticVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type BuildDetails struct {
	Version string
	Commit  string
	Date    string
}

func Details() BuildDetails {
	details := BuildDetails{Version: version, Commit: commit, Date: date}
	info, ok := debug.ReadBuildInfo()
	if ok {
		if details.Version == "" {
			details.Version = info.Main.Version
			if details.Version == "" || details.Version == "(devel)" {
				details.Version = "devel"
			}
		}
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				if details.Commit == "" {
					details.Commit = setting.Value
				}
			case "vcs.time":
				if details.Date == "" {
					details.Date = setting.Value
				}
			}
		}
	}
	if details.Version == "" {
		details.Version = "unknown"
	}
	if details.Commit == "" {
		details.Commit = "unknown"
	}
	if details.Date == "" {
		details.Date = "unknown"
	}
	return details
}

func CurrentVersion() string {
	version := strings.TrimPrefix(Details().Version, "v")
	if !semanticVersion.MatchString(version) {
		return ToolVersion
	}
	return version
}

func VersionLine() string {
	d := Details()
	return fmt.Sprintf("%s %s (commit %s, built %s)", CommandName, d.Version, d.Commit, d.Date)
}
