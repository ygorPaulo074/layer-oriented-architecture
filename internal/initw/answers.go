// Package initw é o assistente de inicialização. Toda pergunta tem um padrão.
package initw

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"arch-lod/internal/messages"
)

// Answers são as respostas do assistente.
type Answers struct {
	Name         string
	Subjects     []string
	Environments []string
	TrailPath    string
	AgentID      string
	AgentAreas   []string
	RuleSyntax   string // modelo legível, com <id> e <rev>
	Example      bool
	Semantic     string // método de conexão; vazio = sem IA
	// SemanticVariable é o nome da variável no método "env".
	SemanticVariable string
}

// Defaults devolve os padrões da seção 15.4 para a pasta dada.
func Defaults(dir string) Answers {
	name := "project"
	if abs, err := filepath.Abs(dir); err == nil {
		if base := filepath.Base(abs); base != "." && base != string(filepath.Separator) {
			name = base
		}
	}
	return Answers{
		Name:         name,
		Subjects:     []string{"backend"},
		Environments: []string{"staging", "production"},
		TrailPath:    "trail/",
		AgentID:      "agent-engine",
		AgentAreas:   []string{"core/**/engine/**", "core/**/tests/manual/**"},
		RuleSyntax:   "@rule <id>@<rev>",
		Example:      true,
	}
}

func split(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" && !slices.Contains(out, part) {
			out = append(out, part)
		}
	}
	return out
}

// ruleRegexp converte o modelo legível na expressão gravada no blueprint.
func ruleRegexp(syntax string) (string, bool) {
	if strings.Count(syntax, "<id>") != 1 || strings.Count(syntax, "<rev>") != 1 {
		return "", false
	}
	words := strings.Fields(syntax)
	for i, w := range words {
		w = regexp.QuoteMeta(w)
		w = strings.Replace(w, "<id>", `(?<id>[\w.-]+)`, 1)
		words[i] = strings.Replace(w, "<rev>", `(?<rev>\d+)`, 1)
	}
	return strings.Join(words, `\s+`), true
}

// Ask pergunta ao dev. Enter, ou o fim da entrada, aceita o padrão; uma
// resposta inválida repete a pergunta.
func Ask(in io.Reader, out io.Writer, a Answers) Answers {
	lines := bufio.NewScanner(in)
	question := func(key, current string, accept func(string) bool) {
		for {
			fmt.Fprintf(out, "%s [%s]: ", messages.Format(key), current)
			if !lines.Scan() {
				fmt.Fprintln(out)
				return
			}
			answer := strings.TrimSpace(lines.Text())
			if answer == "" || accept(answer) {
				return
			}
			fmt.Fprintln(out, messages.Format("init_invalid"))
		}
	}
	list := func(target *[]string) func(string) bool {
		return func(s string) bool {
			items := split(s)
			if len(items) > 0 {
				*target = items
			}
			return len(items) > 0
		}
	}

	question("ask_name", a.Name, func(s string) bool { a.Name = s; return true })
	question("ask_subjects", strings.Join(a.Subjects, ", "), list(&a.Subjects))
	question("ask_environments", strings.Join(a.Environments, ", "), list(&a.Environments))
	question("ask_trail", a.TrailPath, func(s string) bool {
		if !filepath.IsLocal(s) {
			return false
		}
		a.TrailPath = strings.TrimSuffix(filepath.ToSlash(filepath.Clean(s)), "/") + "/"
		return true
	})
	question("ask_agent", a.AgentID, func(s string) bool { a.AgentID = s; return true })
	question("ask_areas", strings.Join(a.AgentAreas, ", "), list(&a.AgentAreas))
	question("ask_tags", a.RuleSyntax, func(s string) bool {
		if _, valid := ruleRegexp(s); !valid {
			return false
		}
		a.RuleSyntax = s
		return true
	})
	example := messages.Format("yes")
	if !a.Example {
		example = messages.Format("no")
	}
	question("ask_example", example, func(s string) bool {
		switch strings.ToLower(s) {
		case "s", "sim", "y", "yes":
			a.Example = true
		case "n", "não", "nao", "no":
			a.Example = false
		default:
			return false
		}
		return true
	})

	ai := false
	question("ask_semantic", messages.Format("no"), func(s string) bool {
		switch strings.ToLower(s) {
		case "s", "sim", "y", "yes":
			ai = true
		case "n", "não", "nao", "no":
		default:
			return false
		}
		return true
	})
	if !ai {
		return a
	}
	// Com um cliente detectado, ele vem marcado; sem, a chave em variável.
	methods := []string{"client", "env", "keychain", "local"}
	a.Semantic = "client"
	if _, err := exec.LookPath("claude"); err != nil {
		methods, a.Semantic = methods[1:], "env"
	}
	question("ask_connection", a.Semantic, func(s string) bool {
		if !slices.Contains(methods, s) {
			return false
		}
		a.Semantic = s
		return true
	})
	if a.Semantic == "env" {
		a.SemanticVariable = "ARCH_LOD_AI_KEY"
		question("ask_variable", a.SemanticVariable, func(s string) bool {
			if !variableName.MatchString(s) {
				return false
			}
			a.SemanticVariable = s
			return true
		})
	}
	return a
}

var variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
