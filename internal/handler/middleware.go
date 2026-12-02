package handler

import (
	"net/http"
	"strings"
)

// APIKeyMiddleware valida a chave de API nas requisições e habilita CORS
func APIKeyMiddleware(expectedKey string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Headers CORS universais
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")

		// Preflight OPTIONS para navegadores
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Rotas públicas que não necessitam de chave interna:
		// - healthcheck (/health)
		// - interface web (/ e /test)
		// - emulação da API TMDb v3 (/3/...)
		if r.URL.Path == "/" || r.URL.Path == "/test" || r.URL.Path == "/docs" || r.URL.Path == "/health" || strings.HasPrefix(r.URL.Path, "/3/") {
			next.ServeHTTP(w, r)
			return
		}

		// Se nenhuma chave estiver configurada no servidor, permite acesso livre
		if expectedKey == "" {
			next.ServeHTTP(w, r)
			return
		}

		// Busca a chave no Header 'X-API-Key'
		providedKey := r.Header.Get("X-API-Key")

		// Ou no Header 'Authorization: Bearer <key>'
		if providedKey == "" {
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				providedKey = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}

		// Ou via query param '?api_key=<key>'
		if providedKey == "" {
			providedKey = r.URL.Query().Get("api_key")
		}

		if providedKey != expectedKey {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"unauthorized: api key invalida ou ausente. Forneca via header X-API-Key ou Authorization: Bearer <token>"}`))
			return
		}

		next.ServeHTTP(w, r)
	})
}
