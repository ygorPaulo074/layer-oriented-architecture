package chain

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
)

const file = "trail/local/api/2026-12-18/event.jsonl"

func records(t *testing.T) (dir string, lines []string) {
	t.Helper()
	dir = t.TempDir()
	for _, n := range []int{1, 2, 3} {
		if err := Append(dir+"/"+file, map[string]any{"n": n}); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(dir + "/" + file)
	return dir, strings.SplitAfter(strings.TrimSpace(string(data))+"\n", "\n")[:3]
}

// Section 12.1: editing, deleting or reordering a record breaks the chain.
func TestChangesBreakTheChain(t *testing.T) {
	dir, l := records(t)
	heads, breaks := Verify(os.DirFS(dir), []string{"trail"})
	if len(breaks) != 0 || heads[file] == "" {
		t.Fatal(heads, breaks)
	}
	for name, content := range map[string]string{
		"edited":    l[0] + strings.Replace(l[1], `"n":2`, `"n":9`, 1) + l[2],
		"deleted":   l[0] + l[2],
		"first cut": l[1] + l[2],
		"reordered": l[1] + l[0] + l[2],
		"garbage":   l[0] + l[1] + l[2] + "not json\n",
	} {
		os.WriteFile(dir+"/"+file, []byte(content), 0o644)
		if _, breaks := Verify(os.DirFS(dir), []string{"trail"}); len(breaks) != 1 || breaks[0].File != file {
			t.Error(name, breaks)
		}
	}
}

func TestCheckpoints(t *testing.T) {
	dir, l := records(t)
	heads, _ := Verify(os.DirFS(dir), []string{"trail"})
	check := func() ([]Break, []string) {
		return CheckCheckpoints(os.DirFS(dir), heads)
	}
	if breaks, missing := check(); len(breaks)+len(missing) != 0 {
		t.Fatal(breaks, missing)
	}
	// Records after the checkpoint are fine; losing the checkpointed one is not.
	Append(dir+"/"+file, map[string]any{"n": 4})
	if breaks, _ := check(); len(breaks) != 0 {
		t.Error(breaks)
	}
	os.WriteFile(dir+"/"+file, []byte(l[0]+l[1]), 0o644)
	if breaks, _ := check(); len(breaks) != 1 {
		t.Error(breaks)
	}
	os.Remove(dir + "/" + file)
	if _, missing := check(); len(missing) != 1 {
		t.Error(missing)
	}
}

func TestConcurrentAppendsKeepOneChain(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	for range 30 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Append(dir+"/"+file, map[string]any{"big": json.Number("12345678901234567890")}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if _, breaks := Verify(os.DirFS(dir), []string{"trail"}); len(breaks) != 0 {
		t.Error(breaks)
	}
}
