package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCriarPedido(t *testing.T) {
	s := NovoServidor()

	body := strings.NewReader(
		`{"cliente":"Ana","valor":199.90}`)
	req := httptest.NewRequest(
		http.MethodPost, "/pedido", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	ManipuladorCriar(s)(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperado 201, obteve %d", w.Code)
	}

	var p Pedido
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatalf("resposta invalida: %v", err)
	}
	if p.ID != 1 || p.Cliente != "Ana" {
		t.Fatalf("pedido inesperado: %+v", p)
	}
}

func TestCriarEBuscarPedido(t *testing.T) {
	s := NovoServidor()

	body := strings.NewReader(
		`{"cliente":"Ana","valor":199.90}`)
	req := httptest.NewRequest(
		http.MethodPost, "/pedido", body)
	w := httptest.NewRecorder()
	ManipuladorCriar(s)(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperado 201, obteve %d", w.Code)
	}

	req = httptest.NewRequest(
		http.MethodGet, "/pedido/1", nil)
	w = httptest.NewRecorder()
	ManipuladorBuscar(s)(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obteve %d", w.Code)
	}

	var p Pedido
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatalf("resposta invalida: %v", err)
	}
	if p.Cliente != "Ana" || p.Valor != 199.90 {
		t.Fatalf("pedido inesperado: %+v", p)
	}
}

func TestBuscarInexistente(t *testing.T) {
	s := NovoServidor()
	req := httptest.NewRequest(
		http.MethodGet, "/pedido/999", nil)
	w := httptest.NewRecorder()
	ManipuladorBuscar(s)(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("esperado 404, obteve %d", w.Code)
	}
}

func TestContratoRespostaPedido(t *testing.T) {
	s := NovoServidor()

	body := strings.NewReader(
		`{"cliente":"Ana","valor":199.90}`)
	req := httptest.NewRequest(
		http.MethodPost, "/pedido", body)
	w := httptest.NewRecorder()
	ManipuladorCriar(s)(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperado 201, obteve %d", w.Code)
	}

	var resposta map[string]any
	if err := json.Unmarshal(
		w.Body.Bytes(), &resposta,
	); err != nil {
		t.Fatalf("resposta invalida: %v", err)
	}
	for _, chave := range []string{"id", "cliente", "valor"} {
		if _, ok := resposta[chave]; !ok {
			t.Errorf("campo %q ausente no contrato", chave)
		}
	}
}

func BenchmarkCriarPedido(b *testing.B) {
	s := NovoServidor()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			s.Criar(Pedido{Cliente: "Ana", Valor: 1})
		}
	})
}
