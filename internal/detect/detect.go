// Package detect descobre linguagens e ferramentas de infraestrutura por arquivos-marca.
package detect

import (
	"io/fs"
	"slices"
	"strings"
)

// Result lista o que foi encontrado, em ordem.
type Result struct {
	Languages []string `json:"languages"`
	IaC       []string `json:"iac"`
}

var languageFiles = map[string]string{
	"package.json": "TypeScript", "tsconfig.json": "TypeScript",
	"pyproject.toml": "Python", "requirements.txt": "Python",
	"go.mod": "Go", "Cargo.toml": "Rust",
	"pom.xml": "Java", "build.gradle": "Java",
}

var iacFiles = map[string]string{
	"Pulumi.yaml": "Pulumi", "Chart.yaml": "Kubernetes/Helm",
	"Dockerfile": "Docker", "ansible.cfg": "Ansible",
	"playbook.yml": "Ansible", "playbook.yaml": "Ansible",
}

// Run percorre a árvore. Pastas ilegíveis e de dependências são ignoradas.
// A detecção do tipo de banco não está implementada (não validada).
func Run(fsys fs.FS) Result {
	languages, iac := []string{}, []string{}
	_ = fs.WalkDir(fsys, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			switch name {
			case "node_modules", "vendor", "dist", ".git":
				return fs.SkipDir
			}
			return nil
		}
		if l, found := languageFiles[name]; found {
			languages = append(languages, l)
		}
		if strings.HasSuffix(name, ".csproj") {
			languages = append(languages, ".NET")
		}
		if tool, found := iacFiles[name]; found {
			iac = append(iac, tool)
		}
		if strings.HasSuffix(name, ".tf") {
			iac = append(iac, "Terraform")
		}
		if strings.HasPrefix(name, "docker-compose") {
			iac = append(iac, "Docker")
		}
		if isKubernetesManifest(fsys, file) {
			iac = append(iac, "Kubernetes/Helm")
		}
		return nil
	})
	unique := func(list []string) []string {
		slices.Sort(list)
		return slices.Compact(list)
	}
	return Result{Languages: unique(languages), IaC: unique(iac)}
}

// isKubernetesManifest só olha YAML em pastas com nome convencional.
func isKubernetesManifest(fsys fs.FS, file string) bool {
	if !strings.HasSuffix(file, ".yaml") && !strings.HasSuffix(file, ".yml") {
		return false
	}
	p := "/" + file
	if !strings.Contains(p, "/k8s/") && !strings.Contains(p, "/kubernetes/") {
		return false
	}
	data, err := fs.ReadFile(fsys, file)
	return err == nil && strings.Contains(string(data), "apiVersion:") && strings.Contains(string(data), "kind:")
}
