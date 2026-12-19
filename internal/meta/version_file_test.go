package meta

import (
	"os"
	"strings"
	"testing"
)

// VERSION at the root is what people read and what the release tag must match.
func TestVersionFileMatchesTheTool(t *testing.T) {
	data, err := os.ReadFile("../../VERSION")
	if err != nil || strings.TrimSpace(string(data)) != ToolVersion {
		t.Errorf("VERSION is %q, the tool is %q: %v", data, ToolVersion, err)
	}
}
