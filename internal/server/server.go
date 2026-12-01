package server

import (
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/Gibsonss/testing-go/internal/datacollector"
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

	mux.HandleFunc("GET /{$}", server.HandleIndex)

	return mux, nil
}

func (s *Server) HandleIndex(w http.ResponseWriter, r *http.Request) {
	exampleData, err := datacollector.FetchData(r.Context())
	if err != nil {
		slog.Error("unable to fetch data", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := templates.ExecuteTemplate(w, "exampledata.html", exampleData); err != nil {
		slog.Error("unable to render index.html", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
