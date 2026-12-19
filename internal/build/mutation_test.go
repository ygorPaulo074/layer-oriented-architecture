package build

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// The test binary plays the adapter and checks the request it receives.
func TestMain(m *testing.M) {
	if judged := os.Getenv("FAKE_JUDGE"); judged != "" {
		fakeJudge(judged)
	}
	verdict := os.Getenv("FAKE_MUTATION")
	if verdict == "" {
		os.Exit(m.Run())
	}
	var req struct {
		Action string
		Rules  []struct {
			ID        string
			Locations []struct {
				File string
				Line int
			}
		}
	}
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if json.Unmarshal([]byte(line), &req) != nil {
		os.Exit(3)
	}
	switch {
	case req.Action == "test":
		fmt.Print(`{"protocol":1,"tests":[{"id":"a","status":"passed"}]}`)
	case verdict == "unsupported":
		fmt.Print(`{"protocol":1,"skipped":"no mutation"}`)
	default:
		// Only the invariant rule, and only what is in src/.
		if len(req.Rules) != 1 || req.Rules[0].ID != "r.inv" || len(req.Rules[0].Locations) != 1 || req.Rules[0].Locations[0].File != "src/a" {
			os.Exit(4)
		}
		fmt.Printf(`{"protocol":1,"mutants":[{"rule":"r.inv","id":"m1","status":%q}]}`, verdict)
	}
	os.Exit(0)
}

func invariantProject(t *testing.T) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	files := tree(obj{"adapter": []string{self}})
	rule := func(id, criticality string) obj {
		return obj{"id": id, "text": "t", "criticality": criticality, "visibility": "public", "reason": "m", "events": []string{}, "executable": obj{"form": "property"}}
	}
	files[node+"/manifest.json"] = manifest("node.n", "node", obj{"version": "1.0.0", "rules": []obj{rule("r.inv", "invariant"), rule("r.biz", "business_rule")}})
	files[node+"/engine/e/src/a"] = "@rule r.inv@1\n@rule r.biz@1\n"
	files[node+"/engine/e/tests/t"] = "@rule r.inv@1\n"
	return project(t, nil, files)
}

func TestMutation(t *testing.T) {
	for verdict, want := range map[string]struct {
		phase string
		codes []string
	}{
		"killed":      {"passed", nil},
		"survived":    {"findings", []string{"mutant_survived:record"}},
		"skipped":     {"findings", []string{"mutation_missing:record"}},
		"unsupported": {"findings", []string{"mutation_missing:record"}},
	} {
		t.Setenv("FAKE_MUTATION", verdict)
		r := Run(invariantProject(t))
		if !r.Passed || !slices.Equal(codes(r), want.codes) || !strings.Contains(phases(r), "mutation="+want.phase) {
			t.Errorf("%s: %v %s", verdict, codes(r), phases(r))
		}
	}
}

// fakeJudge answers as an adapter; for other actions, makes the tests pass.
func fakeJudge(verdict string) {
	var req struct {
		Action string
		Judge  struct {
			Rule, Text, Reason string
			Code, Tests        []struct{ Path, Content string }
		}
	}
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if json.Unmarshal([]byte(line), &req) != nil {
		os.Exit(3)
	}
	if req.Action != "judge" {
		fmt.Print(`{"protocol":1,"tests":[{"id":"a","status":"passed"}]}`)
		os.Exit(0)
	}
	j := req.Judge
	if j.Text == "" || j.Reason != "reason" || len(j.Code) != 1 || !strings.Contains(j.Code[0].Content, "code") {
		os.Exit(4)
	}
	justification := "because"
	if verdict == "leak" {
		verdict, justification = "consistent", "the key is "+os.Getenv("ARCH_LOD_NO_KEY")
	}
	fmt.Printf(`{"protocol":1,"verdict":%q,"justification":%q,"model":"fake"}`, verdict, justification)
	os.Exit(0)
}
