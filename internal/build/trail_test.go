package build

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/chain"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/diag"
	"github.com/ygorPaulo074/layer-oriented-architecture/internal/lock"
)

const trailFile = "trail/local/api/2026-12-18/event.jsonl"

// Section 12.1: integrity always blocks, whatever the reactions or phases say.
func TestBrokenTrailAlwaysBlocks(t *testing.T) {
	dir := project(t, obj{"reactions": obj{"default": "record"}, "build": obj{"disabled_phases": []string{"state"}}}, tree(nil))
	name := filepath.Join(dir, filepath.FromSlash(trailFile))
	if err := chain.Append(name, map[string]any{"n": 1}); err != nil {
		t.Fatal(err)
	}
	if r := Run(dir); !r.Passed {
		t.Fatal(r.Diagnostics)
	}
	os.WriteFile(name, []byte("{\"n\":2}\n"), 0o644)
	if r := Run(dir); r.Passed || !slices.Contains(codes(r), "trail_broken:block") {
		t.Fatal(r.Passed, codes(r))
	}
}

func TestMissingCheckpointedTrail(t *testing.T) {
	for _, authoritative := range []bool{false, true} {
		dir := project(t, obj{"trail": obj{"destinations": []obj{{"type": "folder", "path": "trail/", "authoritative": authoritative}}}}, tree(nil))
		name := filepath.Join(dir, filepath.FromSlash(trailFile))
		if err := chain.Append(name, map[string]any{"n": 1}); err != nil {
			t.Fatal(err)
		}
		if _, err := lock.Generate(dir); err != nil {
			t.Fatal(err)
		}
		os.Remove(name)
		// lock keeps the checkpoint of a file it cannot see.
		if _, err := lock.Generate(dir); err != nil {
			t.Fatal(err)
		}
		r := Run(dir)
		warned := slices.ContainsFunc(r.Warnings, func(d diag.Diagnostic) bool { return d.Code == "trail_unavailable" })
		if authoritative == r.Passed || authoritative == warned {
			t.Error(authoritative, codes(r), r.Warnings)
		}
	}
}

func TestLockRefusesABrokenTrail(t *testing.T) {
	dir := project(t, nil, tree(nil))
	name := filepath.Join(dir, filepath.FromSlash(trailFile))
	chain.Append(name, map[string]any{"n": 1})
	os.WriteFile(name, []byte("{}\n"), 0o644)
	if _, err := lock.Generate(dir); err == nil {
		t.Error("broken trail checkpointed")
	}
}
