package logline

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/repo"
)

func TestWindowComesFromTheWindowsList(t *testing.T) {
	var config repo.Config
	if err := json.Unmarshal([]byte(`{"windows":[{"id":"w","duration":"2m","interval":"10s"}]}`), &config); err != nil {
		t.Fatal(err)
	}
	if w := WindowOf(config); w.Size != 2*time.Minute || w.Step != 10*time.Second {
		t.Error(w)
	}
	if w := WindowOf(repo.Config{}); w.Size != 5*time.Minute || w.Step != 30*time.Second {
		t.Error(w)
	}
}
