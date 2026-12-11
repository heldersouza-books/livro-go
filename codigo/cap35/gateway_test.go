package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRateLimitPorIP(t *testing.T) {
	proximo := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	)
	handler := rateLimitMiddleware(proximo, novoRateLimiter())

	pedido := func(ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(
			http.MethodGet, "/processar", nil,
		)
		req.RemoteAddr = ip
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// Mesmo IP, portas diferentes (uma por conexao, como
	// acontece com curl): compartilham o balde (burst 3).
	// A quarta requisicao rapida recebe 429.
	esperado := []int{200, 200, 200, 429}
	for i, codigo := range esperado {
		ip := fmt.Sprintf("203.0.113.7:%d", 50000+i)
		rec := pedido(ip)
		if rec.Code != codigo {
			t.Fatalf("requisicao %d (IP %s): codigo %d, esperado %d",
				i+1, ip, rec.Code, codigo)
		}
	}

	// Outro IP tem balde proprio e passa.
	if rec := pedido("198.51.100.9:50001"); rec.Code != 200 {
		t.Fatalf("outro IP: codigo %d, esperado 200", rec.Code)
	}
}
