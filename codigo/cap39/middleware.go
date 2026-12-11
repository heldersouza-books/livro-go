package padroes

import (
	"log/slog"
	"net/http"
	"time"
)

func LogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			inicio := time.Now()
			next.ServeHTTP(w, r)
			slog.Info("requisicao", "caminho",
				r.URL.Path, "duracao",
				time.Since(inicio))
		},
	)
}

func AuthMiddleware(
	token string,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+token {
				http.Error(w, "nao autorizado",
					http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		},
	)
}
