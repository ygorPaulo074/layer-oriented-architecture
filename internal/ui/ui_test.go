package ui

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const valid = `{"schema_version":1,"name":"loja","tool_version":"0.1.0","layers":[{"id":"intent","governance":"human"},{"id":"domain","governance":"human"},{"id":"node","governance":"reinforced"},{"id":"engine","governance":"agents"}],"markers":{"rule":"@rule (?<id>[\\w.-]+)@(?<rev>\\d+)"}}`

func TestSaveOnlyValidBlueprintFromTheOwnPage(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "blueprint.json")
	if err := os.WriteFile(file, []byte(valid), 0o644); err != nil {
		t.Fatal(err)
	}
	saved := 0
	handler := Handler(dir, "segredo", func(before, after []byte) { saved++ })
	call := func(method, target, host, origin string, form url.Values) (int, string) {
		r := httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
		r.Host = host
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	const host = "127.0.0.1:5000"

	code, page := call("GET", "/?token=segredo", host, "", nil)
	if code != http.StatusOK || !strings.Contains(page, "loja") {
		t.Fatalf("GET %d %s", code, page)
	}
	base := regexp.MustCompile(`name="base" value="([0-9a-f]+)"`).FindStringSubmatch(page)[1]
	changed := strings.Replace(valid, "loja", "mercado", 1)
	form := func(content, token, version string) url.Values {
		return url.Values{"content": {content}, "token": {token}, "base": {version}}
	}
	for name, got := range map[string]int{
		"sem token":    first(call("GET", "/", host, "", nil)),
		"outro host":   first(call("GET", "/?token=segredo", "evil.example:5000", "", nil)),
		"outra origem": first(call("POST", "/", host, "http://evil.example", form(changed, "segredo", base))),
		"token errado": first(call("POST", "/", host, "", form(changed, "x", base))),
		"inválido":     first(call("POST", "/", host, "", form(`{"name":1}`, "segredo", base))),
		"base antiga":  first(call("POST", "/", host, "", form(changed, "segredo", "00"))),
	} {
		if got == http.StatusOK {
			t.Errorf("%s foi aceito", name)
		}
	}
	if data, _ := os.ReadFile(file); string(data) != valid || saved != 0 {
		t.Fatal("o arquivo mudou")
	}
	// O navegador manda CRLF; o arquivo guarda LF.
	if code, _ := call("POST", "/", host, "http://"+host, form(changed+"\r\n", "segredo", base)); code != http.StatusOK {
		t.Fatalf("POST %d", code)
	}
	if data, _ := os.ReadFile(file); string(data) != changed+"\n" || saved != 1 {
		t.Errorf("%q %d", data, saved)
	}
}

func first(code int, _ string) int { return code }
