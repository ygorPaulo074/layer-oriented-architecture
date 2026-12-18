package detect

import (
	"reflect"
	"testing"
	"testing/fstest"
)

func TestDetect(t *testing.T) {
	f := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	got := Run(fstest.MapFS{
		"a/package.json":             f("{}"),
		"b/go.mod":                   f(""),
		"c/App.csproj":               f(""),
		"infra/main.tf":              f(""),
		"deploy/Chart.yaml":          f(""),
		"docker-compose.yml":         f(""),
		"ops/playbook.yml":           f(""),
		"node_modules/x/Cargo.toml":  f(""),
		"node_modules/x/Pulumi.yaml": f(""),
	})
	want := Result{
		Languages: []string{".NET", "Go", "TypeScript"},
		IaC:       []string{"Ansible", "Docker", "Kubernetes/Helm", "Terraform"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("obtido %+v", got)
	}
}

func TestDetectEmpty(t *testing.T) {
	got := Run(fstest.MapFS{})
	if len(got.Languages)+len(got.IaC) != 0 {
		t.Errorf("obtido %+v", got)
	}
}
