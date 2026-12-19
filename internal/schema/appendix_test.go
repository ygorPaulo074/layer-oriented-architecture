package schema

import (
	"os"
	"regexp"
	"testing"
)

// The blueprint of Appendix A must be accepted. It omits the two fields only the
// tool needs (schema_version and tool_version), so they are added here.
func TestAppendixABlueprintIsValid(t *testing.T) {
	doc, err := os.ReadFile("../../ARCHITECTURE.md")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile("(?s)# Appendix A\\..*?```json\r?\n\\{(.*?)\r?\n```").FindSubmatch(doc)
	if m == nil {
		t.Fatal("Appendix A not found")
	}
	value, err := Parse([]byte(`{"schema_version":1,"tool_version":"0.1.0",` + string(m[1])))
	if err != nil {
		t.Fatal(err)
	}
	if err := Validate("blueprint", value); err != nil {
		t.Fatal(err)
	}
}
