package handler

import (
	"net/http"
	"strings"
)

// APIKeyMiddleware valida a chave de API nas requisições
func APIKeyMiddleware(expectedKey string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Rotas públicas que não necessitam de chave
		if r.URL.Path == "/health" || r.Method == http.MethodOptions {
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
