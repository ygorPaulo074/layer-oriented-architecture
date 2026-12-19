package gen

import (
	"fmt"
	"strings"
	"testing"
)

func record(id, day, kind, class, data string) string {
	return fmt.Sprintf(`{"schema":"trail/1.0","id":%q,"ts":"%sT10:00:00Z","type":%q,"class":%q,"environment":"local","unit":"api","data":%s}`+"\n",
		id, day, kind, class, data)
}

func changes(t *testing.T, lines ...string) string {
	t.Helper()
	dir := project(t)
	write(t, dir, "trail/local/api/all/records.jsonl", strings.Join(lines, ""))
	if _, err := Digest(dir); err != nil {
		t.Fatal(err)
	}
	_, after, found := strings.Cut(read(t, dir, "trail/DIGEST.md"), "## Changes since the previous period\n")
	if !found {
		t.Fatal("section missing")
	}
	return after
}

func TestChangesComeFromTheDaysInTheData(t *testing.T) {
	summary := func(id, day string, p95 int) string {
		return record(id, day, "metric", "audit", fmt.Sprintf(`{"name":"charge","p95":%d}`, p95))
	}
	got := changes(t,
		// An old period that must not count.
		record("0", "2025-01-01", "error", "audit", `{"message":"ancient"}`),
		record("1", "2026-03-01", "error", "audit", `{"message":"gone"}`),
		record("2", "2026-03-01", "error", "audit", `{"message":"stays"}`),
		record("3", "2026-03-01", "execution", "audit", `{}`),
		summary("4", "2026-03-01", 100),
		record("5", "2026-03-07", "error", "audit", `{"message":"stays"}`),
		record("6", "2026-03-07", "error", "audit", `{"message":"fresh"}`),
		record("7", "2026-03-07", "execution", "audit", `{}`),
		record("8", "2026-03-07", "execution", "audit", `{}`),
		summary("9", "2026-03-07", 250),
	)
	for _, line := range []string{
		"2026-03-07 compared with 2026-03-01",
		"- records: 4 → 5",
		"- execution: 1 → 2",
		"- new error: `fresh` (1)",
		"- error no longer seen: `gone`",
		"- p95 of `charge`: 100.0 ms → 250.0 ms",
	} {
		if !strings.Contains(got, line) {
			t.Errorf("missing %q in:\n%s", line, got)
		}
	}
	for _, line := range []string{"ancient", "`stays`", "- error: "} {
		if strings.Contains(got, line) {
			t.Errorf("unexpected %q in:\n%s", line, got)
		}
	}
}

func TestOnePeriodOrNoneHasNothingToCompare(t *testing.T) {
	if got := changes(t); !strings.Contains(got, "no records yet") {
		t.Error(got)
	}
	got := changes(t, record("1", "2026-03-01", "execution", "audit", `{}`))
	if !strings.Contains(got, "only one period (2026-03-01)") {
		t.Error(got)
	}
}
