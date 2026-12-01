package server

import (
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed templates/static/*
var staticFiles embed.FS

var templates = template.Must(template.ParseFS(templatesFS, "templates/*.html"))

type Server struct{}

func NewServerMux() (*http.ServeMux, error) {
	sub, err := fs.Sub(staticFiles, "templates/static")
	if err != nil {
		return nil, err
	}

	server := Server{}
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(sub)))

	mux.HandleFunc("GET /name/{name}/{$}", server.HandleName)

	return mux, nil
}

func (s *Server) HandleName(w http.ResponseWriter, r *http.Request) {
	viewModel := IndexView{Name: r.PathValue("name")}

	if err := templates.ExecuteTemplate(w, "index.html", viewModel); err != nil {
		slog.Error("unable to render index.html", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
