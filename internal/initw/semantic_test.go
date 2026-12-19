package initw

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

func TestSemanticQuestionDefaultsToNo(t *testing.T) {
	a := Ask(strings.NewReader(""), io.Discard, Defaults("x"))
	if a.Semantic != "" {
		t.Errorf("default %q", a.Semantic)
	}
	// Eight previous questions, "yes" to AI and the chosen method.
	a = Ask(strings.NewReader(strings.Repeat("\n", 8)+"y\nenv\nMY_KEY\n"), io.Discard, Defaults("x"))
	if a.Semantic != "env" || a.SemanticVariable != "MY_KEY" {
		t.Errorf("%q %q", a.Semantic, a.SemanticVariable)
	}
}

func TestApplyWritesSemanticOnlyWhenChosen(t *testing.T) {
	for method, adapter := range map[string]bool{"": false, "client": true, "local": false} {
		dir := t.TempDir()
		a := Defaults(dir)
		a.Semantic = method
		if _, err := Apply(dir, a); err != nil {
			t.Fatal(err)
		}
		result := repo.Load(os.DirFS(dir))
		if !result.Valid || result.Config.Semantic.Enabled != (method != "") {
			t.Errorf("%q: %+v %v", method, result.Config.Semantic, result.Diagnostics)
		}
		_, err := os.Stat(filepath.Join(dir, "build", "semantic", "client.mjs"))
		if (err == nil) != adapter {
			t.Errorf("%q: adapter %v", method, err)
		}
	}
}
