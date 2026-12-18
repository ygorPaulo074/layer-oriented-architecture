package logline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var at = time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

func lines(t *testing.T, file string) []Record {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var out []Record
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var r Record
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		out = append(out, r)
	}
	return out
}

func TestAppendOnlyLayout(t *testing.T) {
	root := t.TempDir()
	w := Writer{Root: root, Now: func() time.Time { return at }}
	first, err := w.Write(Record{Type: "event", Env: "staging", Source: "api", Data: map[string]any{"n": 1}})
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "staging", "api", "2026-12-18", "event.jsonl")
	before, _ := os.ReadFile(file)
	if _, err := w.Write(Record{Type: "event", Env: "staging", Source: "api", Corrects: first.ID}); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(file)
	if !strings.HasPrefix(string(after), string(before)) {
		t.Fatal("an old record changed")
	}
	got := lines(t, file)
	if len(got) != 2 || got[0].ID == got[1].ID || got[1].Corrects != got[0].ID || got[0].Class != Audit || got[0].Identity != "unknown" {
		t.Fatalf("%+v", got)
	}
}

func TestPerformanceGoesToItsOwnFileAndIdentityIsStamped(t *testing.T) {
	root := t.TempDir()
	w := Writer{Root: root, Now: func() time.Time { return at }, Agents: []string{"bot"}}
	r, err := w.Write(Record{Type: "metric", Env: "local", Source: "api", Agent: "bot", Identity: "forjada"})
	if err != nil || r.Class != Performance || r.Identity != "declared" {
		t.Fatalf("%+v %v", r, err)
	}
	lines(t, filepath.Join(root, "local", "api", "2026-12-18", "metric.performance.jsonl"))
	if r, _ := w.Write(Record{Type: "agent", Env: "local", Source: "api", Agent: "estranho"}); r.Identity != "undeclared" {
		t.Errorf("identidade %q", r.Identity)
	}
}

func TestRejectsBadRecords(t *testing.T) {
	w := Writer{Root: t.TempDir(), Now: func() time.Time { return at }}
	for _, r := range []Record{
		{Type: "other", Env: "local", Source: "api"},
		{Type: "event", Env: "..", Source: "api"},
		{Type: "event", Env: "local", Source: "a/b"},
		{Type: "event", Env: "local"},
		{Type: "event", Env: "local", Source: "api", Class: "temp"},
	} {
		if _, err := w.Write(r); err == nil {
			t.Errorf("aceitou %+v", r)
		}
	}
}

func TestConcurrentWritesKeepWholeLines(t *testing.T) {
	root := t.TempDir()
	w := Writer{Root: root, Now: func() time.Time { return at }}
	var group sync.WaitGroup
	for range 50 {
		group.Go(func() {
			if _, err := w.Write(Record{Type: "event", Env: "local", Source: "api", Data: map[string]any{"x": strings.Repeat("a", 2000)}}); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	if n := len(lines(t, filepath.Join(root, "local", "api", "2026-12-18", "event.jsonl"))); n != 50 {
		t.Errorf("%d linhas", n)
	}
}

func TestSummarize(t *testing.T) {
	root := t.TempDir()
	now := at
	w := Writer{Root: root, Now: func() time.Time { return now }}
	for i := 1; i <= 20; i++ {
		now = at.Add(time.Duration(i) * time.Second)
		if _, err := w.Write(Record{Type: "metric", Env: "local", Source: "api", Data: map[string]any{"name": "GET /x", "ms": float64(i)}}); err != nil {
			t.Fatal(err)
		}
	}
	window := Window{Size: time.Minute, Step: time.Minute}
	// A window that is still open is not summarized.
	now = at.Add(30 * time.Second)
	if got, err := w.Summarize(window); err != nil || len(got) != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	now = at.Add(2 * time.Minute)
	got, err := w.Summarize(window)
	if err != nil || len(got) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	d := got[0].Data
	if got[0].Class != Audit || d["name"] != "GET /x" || d["count"] != 20 || d["p50"] != 10.0 || d["p95"] != 19.0 {
		t.Fatalf("%+v", got[0])
	}
	if again, err := w.Summarize(window); err != nil || len(again) != 0 {
		t.Errorf("summarized again: %+v %v", again, err)
	}
}
