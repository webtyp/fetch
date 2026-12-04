//go:build !wasm

package fetch_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"webtyp.com/fetch"
	"webtyp.com/files"
)

func filesServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fonts/Roboto-Regular.ttf":
			_, _ = w.Write([]byte("ttf"))
		case "/broken":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestFiles_ReadsWhatTheSiteServes(t *testing.T) {
	srv := filesServer()
	defer srv.Close()
	data, err := fetch.Files{}.ReadFile(srv.URL + "/fonts/Roboto-Regular.ttf")
	if err != nil || string(data) != "ttf" {
		t.Fatalf("ReadFile = %q, %v; want \"ttf\", nil", data, err)
	}
}

func TestFiles_MissingIsErrNotExist(t *testing.T) {
	srv := filesServer()
	defer srv.Close()
	if _, err := (fetch.Files{}).ReadFile(srv.URL + "/fonts/none.ttf"); err != files.ErrNotExist {
		t.Fatalf("ReadFile of a 404 err = %v, want files.ErrNotExist", err)
	}
	if _, err := (fetch.Files{}).ReadFile(srv.URL + "/broken"); err == nil || err == files.ErrNotExist {
		t.Fatalf("ReadFile of a 500 err = %v, want a status error", err)
	}
}
