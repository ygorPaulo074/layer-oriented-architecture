package trace

import (
	"encoding/xml"
	"io"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

var markers = Markers{
	Rule:   regexp.MustCompile(`@rule\s+(?<id>[\w.-]+)@(?<rev>\d+)`),
	Header: regexp.MustCompile(`@engine\s+(?<id>[\w.-]+)`),
}

func TestScan(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	fsys := fstest.MapFS{
		"core/n/engine/e/manifest.json":   file("@rule r.a@9"),
		"core/n/engine/e/src/a.ts":        file("// @engine engine.e\r\n// @rule r.a@1 @rule r.b@2\n"),
		"core/n/engine/e/src/bin.dat":     file("@rule r.a@1\x00"),
		"core/n/engine/e/node_modules/x":  file("@rule r.a@1"),
		"periphery/externals/x/fake.py":   file("# @rule r.a@1"),
		"periphery/satellites/s/watch.go": file("// @rule r.a@1"),
		"docs/x.md":                       file("@rule r.a@1"),
	}
	tags, headers, err := Scan(fsys, markers)
	if err != nil {
		t.Fatal(err)
	}
	wantTags := []Tag{
		{Rule: "r.a", Rev: 1, File: "core/n/engine/e/src/a.ts", Line: 2},
		{Rule: "r.b", Rev: 2, File: "core/n/engine/e/src/a.ts", Line: 2},
		{Rule: "r.a", Rev: 1, File: "periphery/externals/x/fake.py", Line: 1},
	}
	if !reflect.DeepEqual(tags, wantTags) {
		t.Errorf("tags %+v", tags)
	}
	if want := []Header{{ID: "engine.e", File: "core/n/engine/e/src/a.ts", Line: 1}}; !reflect.DeepEqual(headers, want) {
		t.Errorf("cabeçalhos %+v", headers)
	}
}

func TestSpecObjects(t *testing.T) {
	var out strings.Builder
	err := WriteSpecObjects(&out,
		[]Rule{{ID: "r.a-b", Rev: 2, Text: "x < y & z", Unit: "node.n"}},
		[]Tag{{Rule: "r.a-b", Rev: 2, File: "core/a.ts", Line: 3}})
	if err != nil {
		t.Fatal(err)
	}
	d := xml.NewDecoder(strings.NewReader(out.String()))
	for {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("XML inválido: %v\n%s", err, out.String())
		}
	}
	for _, part := range []string{`<specobjects doctype="rule">`, `<specobjects doctype="impl">`, "<linksto>rule:r.a-b</linksto>", "<dstversion>2</dstversion>", "x &lt; y &amp; z"} {
		if !strings.Contains(out.String(), part) {
			t.Errorf("faltou %s em\n%s", part, out.String())
		}
	}
}
