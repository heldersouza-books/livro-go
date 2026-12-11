package padroes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func novoServidorTeste() *Servidor {
	cliente := NovoCliente("https://api.exemplo.com")
	return NovoServidor(
		cliente, &RepositorioMemoria{}, "secreto",
	)
}

func TestServidorComToken(t *testing.T) {
	s := novoServidorTeste()
	req := httptest.NewRequest(http.MethodGet, "/dados/1", nil)
	req.Header.Set("Authorization", "Bearer secreto")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("codigo %d, esperado 200", rec.Code)
	}
	esperado := "https://api.exemplo.com/api/dado-1" +
		" (timeout=5s, retry=0)\n"
	if rec.Body.String() != esperado {
		t.Fatalf("corpo %q, esperado %q",
			rec.Body.String(), esperado)
	}
}

func TestServidorSemToken(t *testing.T) {
	s := novoServidorTeste()
	req := httptest.NewRequest(http.MethodGet, "/dados/1", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("codigo %d, esperado 401", rec.Code)
	}
}

func TestServidorUsaIDDoCaminho(t *testing.T) {
	s := novoServidorTeste()
	req := httptest.NewRequest(
		http.MethodGet, "/dados/999", nil,
	)
	req.Header.Set("Authorization", "Bearer secreto")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("codigo %d, esperado 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "dado-999") {
		t.Fatalf("corpo %q sem dado-999", rec.Body.String())
	}
}

func TestServidorIDInvalido(t *testing.T) {
	s := novoServidorTeste()
	req := httptest.NewRequest(
		http.MethodGet, "/dados/abc", nil,
	)
	req.Header.Set("Authorization", "Bearer secreto")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("codigo %d, esperado 400", rec.Code)
	}
}
