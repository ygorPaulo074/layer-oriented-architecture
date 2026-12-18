package initw

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"arch-lod/internal/repo"
)

func TestSemanticQuestionDefaultsToNo(t *testing.T) {
	a := Ask(strings.NewReader(""), io.Discard, Defaults("x"))
	if a.Semantic != "" {
		t.Errorf("padrão %q", a.Semantic)
	}
	// Oito perguntas anteriores, "sim" para IA e o método escolhido.
	a = Ask(strings.NewReader(strings.Repeat("\n", 8)+"s\nenv\nMINHA_CHAVE\n"), io.Discard, Defaults("x"))
	if a.Semantic != "env" || a.SemanticVariable != "MINHA_CHAVE" {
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
			t.Errorf("%q: adaptador %v", method, err)
		}
	}
}
