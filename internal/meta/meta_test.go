package meta

import "testing"

func TestDetailsUsesLinkerValues(t *testing.T) {
	oldVersion, oldCommit, oldDate := version, commit, date
	version, commit, date = "v1.2.3", "abc123", "2026-12-18T10:00:00Z"
	t.Cleanup(func() { version, commit, date = oldVersion, oldCommit, oldDate })

	got := Details()
	if got.Version != version || got.Commit != commit || got.Date != date {
		t.Fatalf("Details() = %+v", got)
	}
}

func TestDetailsHasFallbacks(t *testing.T) {
	oldVersion, oldCommit, oldDate := version, commit, date
	version, commit, date = "", "", ""
	t.Cleanup(func() { version, commit, date = oldVersion, oldCommit, oldDate })

	got := Details()
	if got.Version == "" || got.Commit == "" || got.Date == "" {
		t.Fatalf("Details() returned empty build metadata: %+v", got)
	}
}
