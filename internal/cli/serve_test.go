package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBlueprintSaveIsRecorded(t *testing.T) {
	dir := t.TempDir()
	var errOut strings.Builder
	c := command{dir: dir, values: map[string]string{}, out: io.Discard, errOut: &errOut}
	c.recordConfig([]byte("a"), []byte("b"))
	files, _ := filepath.Glob(filepath.Join(dir, "trail", "local", "*", "*", "*.jsonl"))
	if len(files) != 1 || errOut.Len() > 0 {
		t.Fatalf("%v %s", files, errOut.String())
	}
	if data, _ := os.ReadFile(files[0]); !strings.Contains(string(data), `"blueprint.json"`) {
		t.Errorf("%s", data)
	}
}
