package handler

import (
	_ "embed"
	"net/http"
)

//go:embed index.html
var indexHTML []byte

// RegisterWebRoutes registra a rota raiz para a página interativa de testes
func (h *TitleHandler) RegisterWebRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.serveWebUI)
	mux.HandleFunc("GET /test", h.serveWebUI)
}

func (h *TitleHandler) serveWebUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(indexHTML)
}
