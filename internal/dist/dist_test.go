package dist

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/meta"
)

const blueprint = "{\n  \"schema_version\": 1,\n  \"tool_version\": \"0.0.9\",\n  \"name\": \"x\"\n}\n"

func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "blueprint.json"), []byte(blueprint), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestUpgradeChangesOnlyTheVersion(t *testing.T) {
	dir := project(t)
	r, err := Upgrade(dir, "")
	if err != nil || r.From != "0.0.9" || r.To != meta.PublishedVersion {
		t.Fatalf("%+v %v", r, err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "blueprint.json"))
	if string(got) != strings.Replace(blueprint, "0.0.9", meta.PublishedVersion, 1) {
		t.Errorf("%s", got)
	}
	// Older projects get the wrapper.
	for _, name := range []string{"arch-lod", "arch-lod.cmd", "arch-lod.ps1"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("missing %s", name)
		}
	}
	for _, bad := range []string{"1.2", "1.2.3;rm", "../1.2.3"} {
		if _, err := Upgrade(dir, bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestVendorCopiesTheRunningTool(t *testing.T) {
	dir := project(t)
	name, err := Vendor(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(name, ".arch-lod/bin/"+meta.CurrentVersion()+"/") {
		t.Errorf("path %q", name)
	}
	self, _ := os.Executable()
	a, _ := os.ReadFile(self)
	b, _ := os.ReadFile(filepath.Join(dir, name))
	if sha256.Sum256(a) != sha256.Sum256(b) {
		t.Error("the copy differs")
	}
}

// release publishes a real binary locally, as a release would.
func release(t *testing.T, corrupt bool) string {
	t.Helper()
	asset := "arch-lod-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		asset += ".exe"
	}
	binary := filepath.Join(t.TempDir(), asset)
	if out, err := exec.Command("go", "build", "-o", binary, "github.com/ygorPaulo074/layer-oriented-architecture/cmd/arch-lod").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	sum := fmt.Sprintf("%x  %s\n", sha256.Sum256(data), asset)
	if corrupt {
		sum = strings.Repeat("0", 64) + "  " + asset + "\n"
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/" + runtime.GOOS + "-v0.0.9/" + asset:
			w.Write(data)
		case "/" + runtime.GOOS + "-v0.0.9/SHA256SUMS":
			w.Write([]byte(sum))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func releaseArchive(t *testing.T, corrupt bool) string {
	t.Helper()
	asset := "arch-lod_" + strings.TrimPrefix("v0.0.9", "v") + "_" + runtime.GOOS + "_" + runtime.GOARCH
	binaryName := "arch-lod"
	if runtime.GOOS == "windows" {
		asset += ".zip"
		binaryName += ".exe"
	} else {
		asset += ".tar.gz"
	}
	binary := filepath.Join(t.TempDir(), binaryName)
	if out, err := exec.Command("go", "build", "-o", binary, "github.com/ygorPaulo074/layer-oriented-architecture/cmd/arch-lod").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(t.TempDir(), asset)
	archiveFile, err := os.Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		writer := zip.NewWriter(archiveFile)
		file, err := writer.Create(binaryName)
		if err == nil {
			_, err = file.Write(data)
		}
		if err := errors.Join(err, writer.Close(), archiveFile.Close()); err != nil {
			t.Fatal(err)
		}
	} else {
		compressed := gzip.NewWriter(archiveFile)
		writer := tar.NewWriter(compressed)
		err = writer.WriteHeader(&tar.Header{Name: binaryName, Mode: 0o755, Size: int64(len(data))})
		if err == nil {
			_, err = writer.Write(data)
		}
		if err := errors.Join(err, writer.Close(), compressed.Close(), archiveFile.Close()); err != nil {
			t.Fatal(err)
		}
	}
	archive, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	sum := fmt.Sprintf("%x  %s\n", sha256.Sum256(archive), asset)
	if corrupt {
		sum = strings.Repeat("0", 64) + "  " + asset + "\n"
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/" + runtime.GOOS + "-v0.0.9/" + asset:
			_, _ = w.Write(archive)
		case "/" + runtime.GOOS + "-v0.0.9/checksums.txt":
			_, _ = io.WriteString(w, sum)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func wrappers(dir string) map[string][]string {
	out := map[string][]string{}
	if sh, err := exec.LookPath("sh"); err == nil {
		out["sh"] = []string{sh, filepath.ToSlash(filepath.Join(dir, "arch-lod")), "version"}
	}
	if runtime.GOOS == "windows" {
		out["cmd"] = []string{"cmd", "/c", filepath.Join(dir, "arch-lod.cmd"), "version"}
	}
	return out
}

func TestWrapperDownloadsVerifiesAndCaches(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and downloads")
	}
	for _, corrupt := range []bool{false, true} {
		base := release(t, corrupt)
		dir := project(t)
		if err := WriteWrapper(dir); err != nil {
			t.Fatal(err)
		}
		for name, command := range wrappers(dir) {
			home := t.TempDir()
			run := func(url string) (string, error) {
				cmd := exec.Command(command[0], command[1:]...)
				cmd.Env = append(os.Environ(), "ARCH_LOD_HOME="+home, "ARCH_LOD_DOWNLOAD_BASE="+url)
				out, err := cmd.CombinedOutput()
				return string(out), err
			}
			out, err := run(base)
			if corrupt {
				if err == nil || !strings.Contains(out, "checksum") {
					t.Errorf("%s accepted a wrong checksum: %v %s", name, err, out)
				}
				continue
			}
			if err != nil || !strings.Contains(out, "arch-lod ") || !strings.Contains(out, "commit ") {
				t.Fatalf("%s: %v %s", name, err, out)
			}
			// The second time there is no network: it comes from the cache.
			if out, err := run("http://127.0.0.1:1"); err != nil {
				t.Errorf("%s without cache: %v %s", name, err, out)
			}
		}
	}
}

func TestWrapperDownloadsGoReleaserArchives(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and downloads")
	}
	for _, corrupt := range []bool{false, true} {
		base := releaseArchive(t, corrupt)
		dir := project(t)
		if err := WriteWrapper(dir); err != nil {
			t.Fatal(err)
		}
		for name, command := range wrappers(dir) {
			home := t.TempDir()
			cmd := exec.Command(command[0], command[1:]...)
			cmd.Env = append(os.Environ(), "ARCH_LOD_HOME="+home, "ARCH_LOD_DOWNLOAD_BASE="+base)
			out, err := cmd.CombinedOutput()
			if corrupt {
				if err == nil || !strings.Contains(string(out), "checksum") {
					t.Errorf("%s accepted a wrong archive checksum: %v %s", name, err, out)
				}
				continue
			}
			if err != nil || !strings.Contains(string(out), "arch-lod ") || !strings.Contains(string(out), "commit ") {
				t.Fatalf("%s: %v %s", name, err, out)
			}
		}
	}
}
