package httpapi

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
	"net/http"
)

//go:embed ui/index.html ui/assets/app.css ui/assets/app.js
var workspaceFiles embed.FS

var workspaceTemplate = template.Must(template.ParseFS(workspaceFiles, "ui/index.html"))
var workspaceHTML = renderWorkspaceHTML()

var workspaceAssetFiles = func() fs.FS {
	assets, err := fs.Sub(workspaceFiles, "ui/assets")
	if err != nil {
		panic(err)
	}
	return assets
}()

const workspaceCSP = "default-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; connect-src 'self'; img-src 'self'; style-src 'self'; script-src 'self'; font-src 'self'; object-src 'none'"

func renderWorkspaceHTML() []byte {
	var body bytes.Buffer
	if err := workspaceTemplate.Execute(&body, nil); err != nil {
		panic(err)
	}
	return body.Bytes()
}

func setWorkspaceHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", workspaceCSP)
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

func (a *apiServer) workspace(w http.ResponseWriter, r *http.Request) {
	if r.Context().Err() != nil {
		return
	}
	setWorkspaceHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(workspaceHTML)
}

func (a *apiServer) workspaceAsset(w http.ResponseWriter, r *http.Request) {
	if r.Context().Err() != nil {
		return
	}
	setWorkspaceHeaders(w)
	handler := http.StripPrefix("/assets/", http.FileServer(http.FS(workspaceAssetFiles)))
	handler.ServeHTTP(w, r)
}
