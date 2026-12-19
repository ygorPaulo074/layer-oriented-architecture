// Package ui is the local configuration page. It only writes a blueprint.json
// that the schema accepts.
package ui

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/ygorPaulo074/layer-oriented-architecture/internal/schema"
)

var page = template.Must(template.New("ui").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Configuration</title>
<style>body{font-family:system-ui,sans-serif;max-width:50rem;margin:2rem auto;padding:0 1rem}
textarea{width:100%;height:30rem;font-family:monospace}.error{color:#a00;white-space:pre-wrap}</style></head><body>
<h1>blueprint.json</h1>
{{if .Error}}<p class="error">{{.Error}}</p>{{end}}{{if .Saved}}<p>Saved.</p>{{end}}
<form method="post" action="/">
<input type="hidden" name="token" value="{{.Token}}"><input type="hidden" name="base" value="{{.Base}}">
<textarea name="content" spellcheck="false">{{.Content}}</textarea>
<p><button>Validate and save</button></p></form></body></html>`))

type view struct {
	Token, Base, Content, Error string
	Saved                       bool
}

func hash(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func loopback(host string) bool {
	name, _, err := net.SplitHostPort(host)
	return err == nil && (name == "127.0.0.1" || name == "localhost")
}

// Handler serves the page. The token comes in the URL printed on the terminal; the
// Host check prevents another site from reaching the server through a domain name.
func Handler(dir, token string, saved func(before, after []byte)) http.Handler {
	file := filepath.Join(dir, "blueprint.json")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		origin := r.Header.Get("Origin")
		given := r.FormValue("token")
		if !loopback(r.Host) || (origin != "" && origin != "http://"+r.Host) ||
			subtle.ConstantTimeCompare([]byte(given), []byte(token)) != 1 {
			http.Error(w, "access denied", http.StatusForbidden)
			return
		}
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		current, err := os.ReadFile(file)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		v := view{Token: token, Base: hash(current), Content: string(current)}
		status := http.StatusOK
		if r.Method == http.MethodPost {
			content := strings.ReplaceAll(r.PostFormValue("content"), "\r\n", "\n")
			v.Content = content
			value, err := schema.Parse([]byte(content))
			if err == nil {
				err = schema.Validate("blueprint", value)
			}
			switch {
			case r.PostFormValue("base") != v.Base:
				status, v.Error = http.StatusConflict, "the file changed outside this page; reload before saving"
			case err != nil:
				status, v.Error = http.StatusUnprocessableEntity, err.Error()
			default:
				if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
					status, v.Error = http.StatusInternalServerError, err.Error()
					break
				}
				v.Base, v.Saved = hash([]byte(content)), true
				saved(current, []byte(content))
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.WriteHeader(status)
		page.Execute(w, v)
	})
}
