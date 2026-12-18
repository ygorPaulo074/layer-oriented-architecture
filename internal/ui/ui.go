// Package ui é a página local de configuração. Só grava um blueprint.json que
// o schema aceita.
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

	"arch-lod/internal/schema"
)

var page = template.Must(template.New("ui").Parse(`<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8"><title>Configuração</title>
<style>body{font-family:system-ui,sans-serif;max-width:50rem;margin:2rem auto;padding:0 1rem}
textarea{width:100%;height:30rem;font-family:monospace}.erro{color:#a00;white-space:pre-wrap}</style></head><body>
<h1>blueprint.json</h1>
{{if .Error}}<p class="erro">{{.Error}}</p>{{end}}{{if .Saved}}<p>Salvo.</p>{{end}}
<form method="post" action="/">
<input type="hidden" name="token" value="{{.Token}}"><input type="hidden" name="base" value="{{.Base}}">
<textarea name="content" spellcheck="false">{{.Content}}</textarea>
<p><button>Validar e salvar</button></p></form></body></html>`))

type view struct {
	Token, Base, Content, Error string
	Saved                       bool
}

func hash(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func loopback(host string) bool {
	name, _, err := net.SplitHostPort(host)
	return err == nil && (name == "127.0.0.1" || name == "localhost")
}

// Handler serve a página. O token vem na URL impressa no terminal; o Host
// conferido impede que outro site alcance o servidor por nome de domínio.
func Handler(dir, token string, saved func(before, after []byte)) http.Handler {
	file := filepath.Join(dir, "blueprint.json")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		origin := r.Header.Get("Origin")
		given := r.FormValue("token")
		if !loopback(r.Host) || (origin != "" && origin != "http://"+r.Host) ||
			subtle.ConstantTimeCompare([]byte(given), []byte(token)) != 1 {
			http.Error(w, "acesso negado", http.StatusForbidden)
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
				status, v.Error = http.StatusConflict, "o arquivo mudou fora desta página; recarregue antes de salvar"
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
