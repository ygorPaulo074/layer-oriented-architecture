package dist

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestPublishedVersionsNewestFirst(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			http.Error(w, "limit", http.StatusForbidden)
			return
		}
		w.Write([]byte(strings.ReplaceAll(`[{"tag_name":"OS-v0.2.0"},{"tag_name":"OS-v0.10.1"},{"tag_name":"OS-v1.0.0","draft":true},
			{"tag_name":"OS-v0.11.0","prerelease":true},{"tag_name":"nightly"},{"tag_name":"v3.0.0"},{"tag_name":"plan9-v4.0.0"},{"tag_name":"OS-v0.9.0"}]`, "OS", runtime.GOOS)))
	}))
	defer server.Close()
	got, err := Published(server.URL)
	if err != nil || !slices.Equal(got, []string{"0.10.1", "0.9.0", "0.2.0"}) {
		t.Errorf("%v %v", got, err)
	}
	for _, url := range []string{server.URL + "/bad", "http://127.0.0.1:1", "off"} {
		if got, err := Published(url); err == nil || len(got) != 0 {
			t.Errorf("%s: %v %v", url, got, err)
		}
	}
}
