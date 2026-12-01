package server_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Gibsonss/testing-go/internal/datacollector"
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
	//Setup
	mux, err := server.NewServerMux("")
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	//Act
	mux.ServeHTTP(w, req)
	res := w.Result()
	defer res.Body.Close()

	//Assert
	assert.Equal(t, http.StatusOK, res.StatusCode)
	doc, err := html.Parse(res.Body)
	require.NoError(t, err)
	form := find(doc, isElem("form"))
	require.NotNil(t, form)
	input := find(form, isElem("input"))
	require.NotNil(t, input)
	assert.Equal(t, attr(input, "name"), "mac")
}

func buildForm(t *testing.T, mac string) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	require.NoError(t, writer.WriteField("mac", mac))
	require.NoError(t, writer.Close())
	return body, writer.FormDataContentType()
}

func TestHandleSubmit(t *testing.T) {
	//Setup
	cases := []struct {
		name       string
		mac        string
		statusCode int
		location   string
	}{
		{"happyPath", "0123456789aB", http.StatusMovedPermanently, "/client/0123456789aB"},
		{"emptyMac", "", http.StatusBadRequest, ""},
		{"invalidMac", "1t1010101010", http.StatusBadRequest, ""},
		{"shortMac", "1010101010", http.StatusBadRequest, ""},
		{"longMac", "10101010101010", http.StatusBadRequest, ""},
		{"upperCHexMac", "10F010101010", http.StatusMovedPermanently, "/client/10F010101010"},
		{"lowerCHexMac", "10f010101010", http.StatusMovedPermanently, "/client/10f010101010"},
		{"badInput1", "10f0-1010-1010", http.StatusMovedPermanently, "/client/10f010101010"},
		{"badInput2", "10f0:1010:1010", http.StatusMovedPermanently, "/client/10f010101010"},
		{"badInput3", "10f0-1010:1010", http.StatusMovedPermanently, "/client/10f010101010"},
		{"badInput4", "10 f0 10 10 10 10", http.StatusMovedPermanently, "/client/10f010101010"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mux, err := server.NewServerMux("")
			require.NoError(t, err)
			form, contenttype := buildForm(t, c.mac)
			req := httptest.NewRequest(http.MethodPost, "/", form)
			req.Header.Set("Content-Type", contenttype)
			w := httptest.NewRecorder()

			//Act
			mux.ServeHTTP(w, req)
			res := w.Result()
			defer res.Body.Close()

			//Assert
			assert.Equal(t, c.statusCode, res.StatusCode)
			assert.Equal(t, c.location, res.Header.Get("Location"))
		})
	}

}

func TestHandleGetMacInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/json" {
			t.Errorf("unexprected call to path %s", r.URL.Path)
		}
		w.Header().Set("content-type", "application/json")
		data := datacollector.ExampleData{}
		json.NewEncoder(w).Encode(data)
	}))
	defer srv.Close()
	//Setup
	mux, err := server.NewServerMux(srv.URL + "/json")
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodGet, "/client/101010101010/", nil)
	w := httptest.NewRecorder()

	//Act
	mux.ServeHTTP(w, req)
	res := w.Result()
	defer res.Body.Close()

	//Assert
	assert.Equal(t, http.StatusOK, res.StatusCode)
	_, err = html.Parse(res.Body)
	require.NoError(t, err)

}
