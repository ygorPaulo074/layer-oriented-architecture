package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func inDirectory(t *testing.T, dir string) {
	t.Helper()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previous); err != nil {
			t.Error(err)
		}
	})
}

func TestInitWithoutDirectoryUsesCurrentFolderName(t *testing.T) {
	dir := t.TempDir()
	inDirectory(t, dir)
	t.Setenv("ARCH_LOD_RELEASES_URL", "off")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"init", "--yes"}, strings.NewReader(""), &stdout, &stderr); code != ExitOK {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, "blueprint.json"))
	if err != nil {
		t.Fatal(err)
	}
	var blueprint struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &blueprint); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Base(dir); blueprint.Name != want {
		t.Fatalf("project name = %q, want %q", blueprint.Name, want)
	}
}

func TestInitWithoutDirectoryConfirmsNonEmptyCurrentFolder(t *testing.T) {
	dir := t.TempDir()
	inDirectory(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"init"}, strings.NewReader("n\n"), &stdout, &stderr); code != ExitOK {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "blueprint.json")); !os.IsNotExist(err) {
		t.Fatalf("blueprint.json should not exist after confirmation was declined; stat error = %v", err)
	}
	if !strings.Contains(stdout.String(), "contains files") || !strings.Contains(stdout.String(), "cancelled") {
		t.Fatalf("confirmation output = %q", stdout.String())
	}
}

func TestInitWithoutDirectoryContinuesAfterConfirmation(t *testing.T) {
	dir := t.TempDir()
	inDirectory(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ARCH_LOD_RELEASES_URL", "off")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"init"}, strings.NewReader("yes\n"), &stdout, &stderr); code != ExitOK {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "blueprint.json")); err != nil {
		t.Fatalf("blueprint.json was not created: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "keep.txt")); err != nil || string(got) != "keep" {
		t.Fatalf("existing file changed: %q, %v", got, err)
	}
}

func TestInitDeclineWithJSONReportsCancellation(t *testing.T) {
	dir := t.TempDir()
	inDirectory(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"init", "--json"}, strings.NewReader("n\n"), &stdout, &stderr); code != ExitOK {
		t.Fatalf("exit = %d, stderr = %q", code, stderr.String())
	}
	var result struct {
		Cancelled bool `json:"cancelled"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil || !result.Cancelled {
		t.Fatalf("JSON result = %q, err = %v", stdout.String(), err)
	}
	if _, err := os.Stat(filepath.Join(dir, "blueprint.json")); !os.IsNotExist(err) {
		t.Fatalf("blueprint.json should not exist; stat error = %v", err)
	}
}
