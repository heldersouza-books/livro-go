package padroes

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthMiddleware(t *testing.T) {
	proximo := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	)
	handler := AuthMiddleware("secreto", proximo)

	casos := []struct {
		nome        string
		autorizacao string
		esperado    int
	}{
		{"sem token", "", 401},
		{"token errado", "Bearer errado", 401},
		{"token certo", "Bearer secreto", 200},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.autorizacao != "" {
				req.Header.Set("Authorization", tc.autorizacao)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.esperado {
				t.Errorf("codigo %d, esperado %d",
					rec.Code, tc.esperado)
			}
		})
	}
}

func TestLogMiddlewareRepassa(t *testing.T) {
	proximo := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTeapot)
		},
	)
	handler := LogMiddleware(proximo)
	req := httptest.NewRequest(http.MethodGet, "/dados/1", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTeapot {
		t.Errorf("codigo %d, esperado 418", rec.Code)
	}
}
