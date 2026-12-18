package initw

import (
	"os"
	"strings"
	"testing"
)

// Section 12.1: trail data is not committed; agent notes and the module are.
func TestTrailDataIsIgnored(t *testing.T) {
	dir := t.TempDir()
	a := Defaults(dir)
	a.TrailPath = "logs/"
	if _, err := Apply(dir, a); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(dir + "/.gitignore")
	for _, line := range []string{"logs/*", "!logs/agents/", "!logs/module/"} {
		if !strings.Contains(string(data), line+"\n") {
			t.Errorf("missing %q in %s", line, data)
		}
	}
}
