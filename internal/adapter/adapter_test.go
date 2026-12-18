package adapter

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// O próprio binário de teste faz o papel de adaptador, sem depender de linguagem.
func TestMain(m *testing.M) {
	mode := os.Getenv("FAKE_ADAPTER")
	if mode == "" {
		os.Exit(m.Run())
	}
	var req Request
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if json.Unmarshal([]byte(line), &req) != nil || req.Protocol != 1 || req.Action != "test" || req.Unit != "engine.e" {
		os.Exit(3)
	}
	switch mode {
	case "ok":
		fmt.Print(`{"protocol":1,"tests":[{"id":"b","status":"skipped","reason":"sem banco"},{"id":"a","status":"passed"}]}`)
	case "garbage":
		fmt.Print("oi")
	case "crash":
		fmt.Fprint(os.Stderr, "explodiu")
		os.Exit(1)
	case "bad-status":
		fmt.Print(`{"protocol":1,"tests":[{"id":"a","status":"maybe"}]}`)
	case "skip-all":
		fmt.Print(`{"protocol":1,"skipped":"versão antiga","tests":[]}`)
	case "hang":
		time.Sleep(time.Minute)
	}
	os.Exit(0)
}

func run(t *testing.T, mode string) (Response, error) {
	t.Helper()
	t.Setenv("FAKE_ADAPTER", mode)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return Run(t.TempDir(), []string{self}, "engine.e", 2*time.Second)
}

func TestRun(t *testing.T) {
	got, err := run(t, "ok")
	if err != nil || len(got.Tests) != 2 || got.Tests[0].ID != "a" || got.Tests[1].Reason != "sem banco" {
		t.Fatalf("%+v %v", got, err)
	}
	if got, err := run(t, "skip-all"); err != nil || got.Skipped != "versão antiga" {
		t.Fatalf("%+v %v", got, err)
	}
	for mode, part := range map[string]string{"garbage": "resposta", "crash": "explodiu", "bad-status": "maybe", "hang": "tempo"} {
		if _, err := run(t, mode); err == nil || !strings.Contains(err.Error(), part) {
			t.Errorf("%s: %v", mode, err)
		}
	}
}

func TestMissingProgramIsNotAFailure(t *testing.T) {
	got, err := Run(t.TempDir(), []string{"arch-lod-programa-inexistente"}, "engine.e", time.Second)
	if err != nil || !strings.Contains(got.Skipped, "arch-lod-programa-inexistente") {
		t.Fatalf("%+v %v", got, err)
	}
}
