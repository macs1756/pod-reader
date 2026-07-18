package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"

	"pods-reader/getPods"
)

//go:embed templates/* static/*
var content embed.FS

func main() {
	tmpl := template.Must(template.ParseFS(content, "templates/*.html"))

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServer(http.FS(content)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		pods, err := getPods.List(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if err := tmpl.ExecuteTemplate(w, "index.html", pods); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	addr := ":8080"
	log.Printf("Pods Reader: http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
