// Command versioncheck checks the branch and the version of a pull request
// against docs/versioning.md.
//
//	versioncheck <head branch> <base branch> <VERSION of the base> <VERSION of the change>
package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

var issueBranch = regexp.MustCompile(`^issue-\d+-[\w.-]+$`)

// lines returns the versions of a VERSION file, newest first, with single spaces.
func lines(text string) (out []string) {
	for _, line := range strings.Split(text, "\n") {
		if line = strings.Join(strings.Fields(line), " "); line != "" && line[0] != '#' {
			out = append(out, line)
		}
	}
	return out
}

func newest(list []string) (v [3]int, err error) {
	if len(list) == 0 {
		return v, errors.New("VERSION lists no version")
	}
	if _, err := fmt.Sscanf(list[0], "%d.%d.%d ", &v[0], &v[1], &v[2]); err != nil {
		return v, fmt.Errorf("VERSION: invalid line %q", list[0])
	}
	return v, nil
}

func check(from, to, before, after string) error {
	old, now := lines(before), lines(after)
	was, err := newest(old)
	if err != nil {
		return err
	}
	is, err := newest(now)
	if err != nil {
		return err
	}
	added := len(now) - len(old)
	if added < 0 || !slices.Equal(now[added:], old) {
		return errors.New("VERSION: lines of earlier versions were changed; only add new ones at the top")
	}
	if added == 0 {
		return errors.New("VERSION has no new version")
	}
	text := fmt.Sprintf("%d.%d.%d", is[0], is[1], is[2])
	minor, major := [3]int{was[0], was[1] + 1, 0}, [3]int{was[0] + 1, 0, 0}
	snapshot := strings.HasPrefix(from, "snapshot/")
	switch {
	case to == "release":
		if from != "main" {
			return errors.New("release only receives main")
		}
	case from == "main" || snapshot:
		// The versions were checked one by one when the issues came in.
	case strings.HasPrefix(from, "version/"):
		if from != "version/"+text || added != 1 || is != minor && is != major {
			return fmt.Errorf("%s must add only its own version, the next minor or major one; found %s", from, text)
		}
	case issueBranch.MatchString(from):
		if want := [3]int{was[0], was[1], was[2] + 1}; added != 1 || is != want {
			return fmt.Errorf("an issue raises the third number by one: expected %d.%d.%d, found %s", want[0], want[1], want[2], text)
		}
	default:
		return fmt.Errorf("branch %q is not issue-<number>-<name>, snapshot/*, version/* or main", from)
	}
	return nil
}

func main() {
	err := errors.New("usage: versioncheck <head branch> <base branch> <VERSION of the base> <VERSION of the change>")
	if len(os.Args) == 5 {
		var before, after []byte
		if before, err = os.ReadFile(os.Args[3]); err == nil {
			if after, err = os.ReadFile(os.Args[4]); err == nil {
				err = check(os.Args[1], os.Args[2], string(before), string(after))
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err, "\nSee docs/versioning.md.")
		os.Exit(1)
	}
}
