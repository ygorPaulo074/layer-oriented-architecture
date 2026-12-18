package gen

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"arch-lod/internal/repo"
)

// Specs grava o SPECS.md de cada unidade: a porta de entrada de um agente.
func Specs(dir string) (Report, error) {
	result, report, err := load(dir)
	if err != nil {
		return report, err
	}
	lock := "sem lock.json"
	if data, err := fs.ReadFile(os.DirFS(dir), "lock.json"); err == nil {
		lock = hash(data)
	}
	units := map[string]*repo.Unit{}
	for _, u := range result.Units {
		units[u.ID] = u
	}
	parent := map[string]*repo.Unit{}
	for _, e := range result.Graph.Edges {
		if e.Type == "contains" {
			parent[e.To] = units[e.From]
		}
	}
	for _, u := range result.Units {
		body := spec(u, parent[u.ID], units, lock)
		if err := report.write(dir, path.Join(u.Dir, "SPECS.md"), document(body), generatedDocument); err != nil {
			return report, err
		}
	}
	return report, nil
}

func contract(b *strings.Builder, u *repo.Unit, publicOnly bool) {
	for _, r := range u.Rules {
		if publicOnly && r.Visibility != "public" {
			continue
		}
		fmt.Fprintf(b, "- **%s@%d** (%s, %s): %s\n", r.ID, max(r.Rev, 1), r.Criticality, r.Visibility, r.Text)
		if !publicOnly {
			fmt.Fprintf(b, "  - motivo: %s\n  - eventos: %s\n  - verificação: %s\n",
				r.Reason, strings.Join(r.Events, ", "), strings.Join(r.Verification, ", "))
		}
	}
	c := u.Catalog
	if c == nil {
		return
	}
	fmt.Fprintf(b, "\nEstados: %s (inicial: %s). Eventos: %s.\n", strings.Join(c.States, ", "), c.Initial, strings.Join(c.Events, ", "))
	if publicOnly {
		return
	}
	for _, t := range c.Transitions {
		to := "→ " + t.To
		if !t.Allowed {
			to = "proibida"
		}
		fmt.Fprintf(b, "- %s: %s + %s %s\n", t.ID, t.From, t.Event, to)
	}
	for _, l := range c.Limits {
		fmt.Fprintf(b, "- %s: %s → erro %s\n", l.ID, l.Input, l.Error)
	}
}

func spec(u, parent *repo.Unit, units map[string]*repo.Unit, lock string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n> Gerado por `specs`; não edite. Leia também `governance/rulebook/RULEBOOK.md`.\n\n", u.ID)
	fmt.Fprintf(&b, "- Tipo: %s\n- Propósito: %s\n- Ciclo de vida: %s\n- Lock: %s\n", u.Kind, u.Purpose, u.Lifecycle, lock)
	if u.Version != "" {
		fmt.Fprintf(&b, "- Versão: %s\n", u.Version)
	}
	if len(u.Rules) > 0 || u.Catalog != nil {
		b.WriteString("\n## Contrato\n\n")
		contract(&b, u, false)
	}

	// A engine implementa o contrato do node e depende do que ele depende.
	subject := u
	if u.Kind == "engine" && parent != nil {
		subject = parent
		fmt.Fprintf(&b, "\n## Node que implementa: %s\n\n%s\n\n", parent.ID, parent.Purpose)
		contract(&b, parent, false)
	}
	neighbours := slices.Concat(subject.Uses, subject.Members)
	slices.Sort(neighbours)
	if len(neighbours) > 0 {
		b.WriteString("\n## Vizinhos (superfície pública)\n")
		for _, id := range slices.Compact(neighbours) {
			if n := units[id]; n != nil {
				fmt.Fprintf(&b, "\n### %s %s\n\n%s\n\n", n.ID, n.Version, n.Purpose)
				contract(&b, n, true)
			}
		}
	}

	b.WriteString("\n## Pronto quando\n\n")
	if u.Kind == "node" || u.Kind == "engine" {
		for _, r := range subject.Rules {
			fmt.Fprintf(&b, "- o código que cumpre a regra está marcado com %s@%d\n", r.ID, max(r.Rev, 1))
		}
		if c := subject.Catalog; c != nil {
			b.WriteString("- todo id de transição e de limite tem cenário, e os testes passam\n")
		}
	}
	b.WriteString("- a `build` termina sem achados para esta unidade\n")
	return b.String()
}
