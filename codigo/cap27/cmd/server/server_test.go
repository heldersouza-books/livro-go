package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"servico/pedidos/internal/pedidos"
)

func TestCriarEBuscarPedido(t *testing.T) {
	repo := pedidos.NovoRepositorioMemoria()
	s := &Servidor{repo: repo}

	body := strings.NewReader(
		`{"cliente":"Ana","valor":199.90}`)
	req := httptest.NewRequest(http.MethodPost,
		"/pedidos", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.criarPedido(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperado 201, obteve %d", w.Code)
	}
	var criado pedidos.Pedido
	if err := json.Unmarshal(w.Body.Bytes(),
		&criado); err != nil {
		t.Fatalf("json invalido: %v", err)
	}
	if criado.Cliente != "Ana" {
		t.Errorf("cliente esperado Ana, obteve %s",
			criado.Cliente)
	}
	if criado.ID != 1 {
		t.Errorf("id esperado 1, obteve %d", criado.ID)
	}

	req = httptest.NewRequest(http.MethodGet,
		"/pedidos/1", nil)
	w = httptest.NewRecorder()
	s.buscarPedido(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obteve %d", w.Code)
	}
	var encontrado pedidos.Pedido
	if err := json.Unmarshal(w.Body.Bytes(),
		&encontrado); err != nil {
		t.Fatalf("json invalido: %v", err)
	}
	if encontrado.ID != 1 {
		t.Errorf("id esperado 1, obteve %d", encontrado.ID)
	}

	req = httptest.NewRequest(http.MethodGet,
		"/pedidos?limit=1", nil)
	w = httptest.NewRecorder()
	s.listarPedidos(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obteve %d", w.Code)
	}
	var lista []pedidos.Pedido
	if err := json.Unmarshal(w.Body.Bytes(),
		&lista); err != nil {
		t.Fatalf("json invalido: %v", err)
	}
	if len(lista) != 1 {
		t.Errorf("esperado 1 item, obteve %d", len(lista))
	}

	req = httptest.NewRequest(http.MethodDelete,
		"/pedidos/1", nil)
	w = httptest.NewRecorder()
	s.removerPedido(w, req)
	if w.Code != http.StatusNoContent {
		t.Errorf("esperado 204, obteve %d", w.Code)
	}
	_, ok := repo.Buscar(1)
	if ok {
		t.Error("pedido deveria ter sido removido")
	}
}

func TestAtualizarPedido(t *testing.T) {
	repo := pedidos.NovoRepositorioMemoria()
	s := &Servidor{repo: repo}
	criado, err := repo.Criar(pedidos.Pedido{
		Cliente: "Ana", Valor: 199.90, Status: "novo"})
	if err != nil {
		t.Fatalf("criar: %v", err)
	}

	body := strings.NewReader(
		`{"cliente":"Ana","valor":250,"status":"pago"}`)
	req := httptest.NewRequest(http.MethodPut,
		"/pedidos/1", body)
	w := httptest.NewRecorder()
	s.atualizarPedido(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obteve %d", w.Code)
	}
	var atualizado pedidos.Pedido
	if err := json.Unmarshal(w.Body.Bytes(),
		&atualizado); err != nil {
		t.Fatalf("json invalido: %v", err)
	}
	if atualizado.Valor != 250 {
		t.Errorf("valor esperado 250, obteve %v",
			atualizado.Valor)
	}
	if atualizado.ID != criado.ID {
		t.Errorf("id esperado %d, obteve %d",
			criado.ID, atualizado.ID)
	}

	req = httptest.NewRequest(http.MethodPut,
		"/pedidos/99", strings.NewReader(
			`{"cliente":"X","valor":1}`))
	w = httptest.NewRecorder()
	s.atualizarPedido(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("esperado 404, obteve %d", w.Code)
	}
}

func BenchmarkCriarPedido(b *testing.B) {
	repo := pedidos.NovoRepositorioMemoria()
	s := &Servidor{repo: repo}
	for i := 0; i < b.N; i++ {
		body := strings.NewReader(
			`{"cliente":"Ana","valor":199.90}`)
		req := httptest.NewRequest(http.MethodPost,
			"/pedidos", body)
		w := httptest.NewRecorder()
		s.criarPedido(w, req)
		if w.Code != http.StatusCreated {
			b.Fatalf("esperado 201, obteve %d", w.Code)
		}
	}
}
