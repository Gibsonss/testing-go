package server_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Gibsonss/testing-go/internal/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// find returns the first node (depth-first) matching pred.
func find(n *html.Node, pred func(*html.Node) bool) *html.Node {
	if pred(n) {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := find(c, pred); f != nil {
			return f
		}
	}
	return nil
}

func isElem(tag string) func(*html.Node) bool {
	return func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == tag }
}

func TestIndexPage(t *testing.T) {
	mux, err := server.NewServerMux()
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	res := w.Result()
	defer res.Body.Close()

	assert.Equal(t, http.StatusOK, res.StatusCode)
	doc, err := html.Parse(res.Body)
	require.NoError(t, err)
	form := find(doc, isElem("form"))
	require.NotNil(t, form)
	input := find(form, isElem("input"))
	require.NotNil(t, input)
	assert.Equal(t, attr(input, "name"), "mac")
}
