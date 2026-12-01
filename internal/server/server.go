package server

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"github.com/Gibsonss/testing-go/internal/datacollector"
)

//go:embed templates/*.html
var templatesFS embed.FS

//go:embed templates/static/*
var staticFiles embed.FS

var templates = template.Must(template.ParseFS(templatesFS, "templates/*.html"))

var macRegex = regexp.MustCompile("^[a-fA-F0-9]{12}$")

type Server struct {
	jsonurl string
}

func NewServerMux(jsonurl string) (*http.ServeMux, error) {
	sub, err := fs.Sub(staticFiles, "templates/static")
	if err != nil {
		return nil, err
	}

	server := Server{jsonurl}
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(sub)))

	mux.HandleFunc("GET /{$}", server.HandleIndex)

	mux.HandleFunc("GET /client/{mac}/{$}", server.HandleGetMacInfo)

	mux.HandleFunc("POST /{$}", server.HandleSubmit)

	return mux, nil
}

func (s *Server) HandleIndex(w http.ResponseWriter, r *http.Request) {
	if err := templates.ExecuteTemplate(w, "index.html", nil); err != nil {
		slog.Error("unable to render index.html", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) HandleSubmit(w http.ResponseWriter, r *http.Request) {

	macstring := r.FormValue("mac")
	listOper := []string{"+", "-", ":", " ", ";"}
	for _, o := range listOper {

		macstring = strings.ReplaceAll(macstring, o, "")

	}

	if !macRegex.MatchString(macstring) {

		http.Error(w, fmt.Sprintf("This, %s is not a valid mac address", macstring), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/client/%s", macstring), http.StatusMovedPermanently)
}

func (s *Server) HandleGetMacInfo(w http.ResponseWriter, r *http.Request) {
	mac := r.PathValue("mac")
	if !macRegex.MatchString(mac) {

		http.Error(w, fmt.Sprintf("This, %s is not a valid mac address", mac), http.StatusBadRequest)
		return
	}
	exampleData, err := datacollector.FetchData(r.Context(), s.jsonurl)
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
