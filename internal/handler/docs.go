package handler

import (
	_ "embed"
	"net/http"
)

//go:embed docs.html
var docsHTML []byte

// RegisterDocsRoute publica a documentação sem exigir a API key.
func RegisterDocsRoute(mux *http.ServeMux) {
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(docsHTML)
	})
}
