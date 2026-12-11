package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"exemplo/hexagonal/adaptador/repositorio"
	"exemplo/hexagonal/casouso"
)

func novoServidorTeste() Servidor {
	repo := repositorio.Novo()
	return Servidor{
		CriarPedido: casouso.CriarPedido{Repo: repo},
	}
}

func TestCriarPedidoHandlerOK(t *testing.T) {
	s := novoServidorTeste()
	req := httptest.NewRequest(http.MethodPost, "/pedidos",
		strings.NewReader(`{"cliente":"Ana","valor":199.90}`))
	rec := httptest.NewRecorder()
	s.CriarPedidoHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("codigo %d, esperado 200", rec.Code)
	}
	esperado := `{"id":1,"cliente":"Ana","valor":199.9,` +
		`"status":"criado"}` + "\n"
	if rec.Body.String() != esperado {
		t.Fatalf("corpo %q, esperado %q",
			rec.Body.String(), esperado)
	}
}

func TestCriarPedidoHandlerMetodo(t *testing.T) {
	s := novoServidorTeste()
	req := httptest.NewRequest(http.MethodGet, "/pedidos", nil)
	rec := httptest.NewRecorder()
	s.CriarPedidoHandler(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("codigo %d, esperado 405", rec.Code)
	}
}

func TestCriarPedidoHandlerJSONInvalido(t *testing.T) {
	s := novoServidorTeste()
	req := httptest.NewRequest(http.MethodPost, "/pedidos",
		strings.NewReader(`{invalido`))
	rec := httptest.NewRecorder()
	s.CriarPedidoHandler(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("codigo %d, esperado 400", rec.Code)
	}
}
