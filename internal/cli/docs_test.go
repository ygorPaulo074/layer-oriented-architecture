package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
)

const root = "../../"

func document(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(root + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestEveryCommandAndOptionIsDocumented(t *testing.T) {
	text := document(t, "docs/cli.md")
	for name, spec := range table() {
		if !strings.Contains(text, "`"+name+"`") {
			t.Errorf("docs/cli.md does not describe %q", name)
		}
		for _, flag := range append(spec.flags, spec.bools...) {
			if !strings.Contains(text, flag) {
				t.Errorf("docs/cli.md does not mention %s of %q", flag, name)
			}
		}
	}
}

func TestEveryBlueprintFieldIsDocumented(t *testing.T) {
	var schema struct {
		Properties map[string]any `json:"properties"`
	}
	if err := json.Unmarshal([]byte(document(t, "schemas/blueprint.schema.json")), &schema); err != nil {
		t.Fatal(err)
	}
	text := document(t, "docs/configuration.md")
	for name := range schema.Properties {
		if name != "$schema" && !strings.Contains(text, "| `"+name+"` |") {
			t.Errorf("docs/configuration.md does not describe %q", name)
		}
	}
}

func TestDocumentsNameTheFilesOfThePublishedVersion(t *testing.T) {
	for _, name := range []string{"README.md", "docs/releases.md"} {
		for _, system := range []string{"windows_amd64.zip", "windows_arm64.zip", "linux_amd64.tar.gz", "linux_arm64.tar.gz", "darwin_amd64.tar.gz", "darwin_arm64.tar.gz"} {
			if file := "arch-lod_" + meta.PublishedVersion + "_" + system; !strings.Contains(document(t, name), file) {
				t.Errorf("%s does not list %s", name, file)
			}
		}
	}
}

func TestLinksToProjectFilesExist(t *testing.T) {
	files, _ := filepath.Glob(root + "docs/*.md")
	files = append(files, root+"README.md", root+"conformance/README.md")
	link := regexp.MustCompile(`\]\(([^)#:]+)(?:#[^)]*)?\)`)
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range link.FindAllStringSubmatch(string(data), -1) {
			if _, err := os.Stat(filepath.Join(filepath.Dir(file), m[1])); err != nil {
				t.Errorf("%s: broken link %s", file, m[1])
			}
		}
	}
	for _, m := range regexp.MustCompile(`/blob/main/([^"#]+)`).FindAllStringSubmatch(document(t, "site/index.html"), -1) {
		if _, err := os.Stat(root + m[1]); err != nil {
			t.Errorf("site: broken link %s", m[1])
		}
	}
}
