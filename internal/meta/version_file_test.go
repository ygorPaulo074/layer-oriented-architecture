package meta

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// VERSION at the root lists every version and its releases, newest first; the
// first one is what the release tag must match. A version that was not published
// has "-" in place of its releases.
func TestVersionFileListsEveryRelease(t *testing.T) {
	data, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	changelog, err := os.ReadFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	current, published := "", ""
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 5 {
			t.Fatalf("expected version, date and three releases: %q", line)
		}
		version := fields[0]
		if current == "" {
			current = version
		}
		if listed[version] {
			t.Errorf("%s is listed twice", version)
		}
		listed[version] = true
		if !strings.Contains(string(changelog), "## "+version+" ("+fields[1]+")") {
			t.Errorf("CHANGELOG.md has no entry for %s of %s", version, fields[1])
		}
		if fields[2] == "-" && fields[3] == "-" && fields[4] == "-" {
			continue
		}
		if published == "" {
			published = version
		}
		for i, system := range []string{"windows", "linux", "darwin"} {
			if fields[i+2] != system+"-v"+version {
				t.Errorf("%s: %q is not the release of %s", version, fields[i+2], system)
			}
		}
	}
	if published != PublishedVersion {
		t.Errorf("the newest published version is %q, the tool has %q", published, PublishedVersion)
	}
	if current != ToolVersion {
		t.Errorf("VERSION starts with %q, the tool is %q", current, ToolVersion)
	}
	for _, m := range regexp.MustCompile(`(?m)^## (\d+\.\d+\.\d+)`).FindAllStringSubmatch(string(changelog), -1) {
		if !listed[m[1]] {
			t.Errorf("VERSION does not list %s, which is in CHANGELOG.md", m[1])
		}
	}
}
