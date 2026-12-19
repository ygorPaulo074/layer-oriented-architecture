package main

import "testing"

const old = "# comment\n0.1.4  2026-12-20  -  -  -\n0.1.0  2026-12-18  windows-v0.1.0  linux-v0.1.0  darwin-v0.1.0\n"

func with(versions ...string) string {
	text := old
	for _, v := range versions {
		text = v + "  2026-12-21  -  -  -\n" + text
	}
	return text
}

func TestCheck(t *testing.T) {
	cases := []struct {
		name, from, to, after string
		ok                    bool
	}{
		{"an issue raises the third number", "issue-30-agents", "snapshot/1-structure", with("0.1.5"), true},
		{"an issue may go to main", "issue-30-agents", "main", with("0.1.5"), true},
		{"without a new version", "issue-30-agents", "snapshot/1-structure", old, false},
		{"a skipped number", "issue-30-agents", "snapshot/1-structure", with("0.1.6"), false},
		{"two versions in one issue", "issue-30-agents", "snapshot/1-structure", with("0.1.5", "0.1.6"), false},
		{"an issue does not choose a release", "issue-30-agents", "main", with("0.2.0"), false},
		{"an issue never goes to release", "issue-30-agents", "release", with("0.1.5"), false},
		{"unknown branch name", "my-change", "main", with("0.1.5"), false},
		{"history changed", "issue-30-agents", "main", "0.1.5 2026-12-21 - - -\n0.1.4 2026-12-20 - - -\n", false},
		{"a finished snapshot", "snapshot/1-structure", "main", with("0.1.5", "0.1.6"), true},
		{"main brought into a snapshot", "main", "snapshot/2-verification", with("0.1.5"), true},
		{"a snapshot goes to main first", "snapshot/1-structure", "release", with("0.1.5"), false},
		{"the next minor version", "version/0.2.0", "main", with("0.2.0"), true},
		{"the next major version", "version/1.0.0", "main", with("1.0.0"), true},
		{"the branch names another version", "version/0.3.0", "main", with("0.2.0"), false},
		{"a skipped minor version", "version/0.3.0", "main", with("0.3.0"), false},
		{"a release", "main", "release", with("0.1.5", "0.2.0"), true},
		{"nothing to release", "main", "release", old, false},
	}
	for _, c := range cases {
		if err := check(c.from, c.to, old, c.after); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}
