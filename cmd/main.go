package main

import (
	"net/http"

	"github.com/Gibsonss/testing-go/internal/server"
)

func main() {
	mux, err := server.NewServerMux()

	if err != nil {
		panic(err)
	}

	http.ListenAndServe(":8080", mux)
}
