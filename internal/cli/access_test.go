package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/logline"
)

// fixture copies a conformance repository to a temporary folder.
func fixture(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "repo")
	if err := os.CopyFS(dir, os.DirFS("../../conformance/cases/"+name+"/repo")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func records(t *testing.T, dir string) []logline.Record {
	t.Helper()
	var found []logline.Record
	if _, err := logline.Read(filepath.Join(dir, "trail"), func(r logline.Record) { found = append(found, r) }); err != nil {
		t.Fatal(err)
	}
	return found
}

func TestConsultReturnsThePublicSurfaceAndLogsEachUse(t *testing.T) {
	dir := fixture(t, "consult")
	for range 2 {
		code, out := run(t, "consult", "node.stock", dir, "--agent", "bot", "--json")
		if code != 0 || !strings.Contains(out, "Stock never goes below zero.") {
			t.Fatalf("%d %s", code, out)
		}
		if strings.Contains(out, "warehouse code") {
			t.Errorf("an internal rule leaked: %s", out)
		}
	}
	found := records(t, dir)
	if len(found) != 2 {
		t.Fatalf("%d records", len(found))
	}
	r := found[0]
	if r.Type != "agent" || r.Agent != "bot" || r.Data["kind"] != "consult" || r.Data["unit"] != "node.stock" {
		t.Errorf("%+v", r)
	}
	if code, out := run(t, "consult", "node.stock", dir); code != 0 || !strings.Contains(out, "stock.floor@1") {
		t.Errorf("text output: %d %s", code, out)
	}
}

func TestConsultOfAnUnknownUnitFails(t *testing.T) {
	dir := fixture(t, "consult")
	if code, _ := run(t, "consult", "node.nothing", dir); code != 1 {
		t.Errorf("exit %d", code)
	}
	if code, _ := run(t, "consult", "node.stock", t.TempDir()); code != 1 {
		t.Errorf("without a blueprint: exit %d", code)
	}
	if found := records(t, dir); len(found) != 0 {
		t.Errorf("nothing was read: %+v", found)
	}
}

func TestPackageCommand(t *testing.T) {
	dir := fixture(t, "package")
	if code, out := run(t, "package", dir); code != 0 || !strings.Contains(out, "version.json") {
		t.Fatalf("%d %s", code, out)
	}
}
