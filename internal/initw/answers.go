// Package initw is the initialization wizard. Every question has a default.
package initw

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/messages"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

// Answers are the answers of the wizard.
type Answers struct {
	Name         string
	Subjects     []string
	Environments []string
	TrailPath    string
	AgentID      string
	AgentTypes   []string
	RuleSyntax   string // readable template, with <id> and <rev>
	Example      bool
	Semantic     string // connection method; empty = no AI
	// SemanticVariable is the name of the variable in the "env" method.
	SemanticVariable string
	Repository       string // single, monorepo or multi (section 5.1)
	ToolVersion      string
	Versions         []string // published versions, newest first; empty = list unavailable
}

// Defaults returns the defaults of section 16.4 for the given folder.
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
		AgentTypes:   []string{"engine", "test"},
		RuleSyntax:   "@rule <id>@<rev>",
		Example:      true,
		Repository:   "single",
		ToolVersion:  meta.PublishedVersion,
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

// ruleRegexp turns the readable template into the expression stored in the blueprint.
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

// Ask questions the developer. Enter, or the end of input, accepts the default;
// an invalid answer repeats the question.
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
	question("ask_types", strings.Join(a.AgentTypes, ", "), func(s string) bool {
		var types []string
		if !list(&types)(s) || slices.ContainsFunc(types, func(t string) bool { return !slices.Contains(repo.WorkTypes, t) }) {
			return false
		}
		a.AgentTypes = types
		return true
	})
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
		case "y", "yes":
			a.Example = true
		case "n", "no":
			a.Example = false
		default:
			return false
		}
		return true
	})

	ai := false
	question("ask_semantic", messages.Format("no"), func(s string) bool {
		switch strings.ToLower(s) {
		case "y", "yes":
			ai = true
		case "n", "no":
		default:
			return false
		}
		return true
	})
	askRepository := func() {
		question("ask_repository", a.Repository, func(s string) bool {
			if !slices.Contains([]string{"single", "monorepo", "multi"}, s) {
				return false
			}
			a.Repository = s
			return true
		})
	}
	// The latest published version comes first and preselected.
	askVersion := func() Answers {
		if len(a.Versions) == 0 {
			fmt.Fprintln(out, messages.Format("init_no_versions", a.ToolVersion))
			return a
		}
		a.ToolVersion = a.Versions[0]
		for i, v := range a.Versions {
			fmt.Fprintf(out, "  %d) %s\n", i+1, v)
		}
		question("ask_version", a.ToolVersion, func(s string) bool {
			if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= len(a.Versions) {
				s = a.Versions[n-1]
			}
			if !slices.Contains(a.Versions, s) {
				return false
			}
			a.ToolVersion = s
			return true
		})
		return a
	}
	if !ai {
		askRepository()
		return askVersion()
	}
	// With a detected client, it is preselected; without one, the key in a variable.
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
	askRepository()
	return askVersion()
}

var variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
