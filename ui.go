package main

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed ui/*
var uiFiles embed.FS

// vibe-coded UI
func registerUIRoutes(mux *http.ServeMux) {
	uiRoot, err := fs.Sub(uiFiles, "ui")
	if err != nil {
		panic("failed to load embedded UI: " + err.Error())
	}

	mux.Handle("/ui/", http.StripPrefix("/ui/", http.FileServer(http.FS(uiRoot))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		http.ServeFileFS(w, r, uiRoot, "index.html")
	})
}
