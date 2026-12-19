package initw

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

// Section 7.3: profiles describe runtime behavior.
func TestInitWritesProfiles(t *testing.T) {
	dir := t.TempDir()
	a := Defaults(dir)
	a.Environments = []string{"qa", "production"}
	if _, err := Apply(dir, a); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Profiles map[string]struct {
			Detail     string   `json:"trail_detail"`
			Windows    string   `json:"windows"`
			Satellites []string `json:"satellites"`
		} `json:"profiles"`
		Environments any `json:"environments"`
	}
	data, _ := os.ReadFile(dir + "/blueprint.json")
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Environments != nil || got.Profiles["qa"].Detail != "full" || got.Profiles["production"].Detail != "audit" ||
		got.Profiles["production"].Windows != "on_demand" || got.Profiles["qa"].Satellites == nil {
		t.Errorf("%s", data)
	}
	if r := repo.Load(os.DirFS(dir)); !r.Valid {
		t.Error(r.Diagnostics)
	}
}
