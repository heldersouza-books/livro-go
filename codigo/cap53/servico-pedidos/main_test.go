package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestManipuladorPedido(t *testing.T) {
	tp, err := initTracer("teste")
	if err != nil {
		t.Fatalf("initTracer: %v", err)
	}
	ctxFim, cancelar := context.WithTimeout(
		context.Background(), time.Second)
	defer cancelar()
	defer tp.Shutdown(ctxFim)

	body := strings.NewReader(
		`{"cliente":"Ana","valor":199.90}`)
	req := httptest.NewRequest(
		http.MethodPost, "/pedido", body)
	w := httptest.NewRecorder()
	manipuladorPedido(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obteve %d", w.Code)
	}
	esperado := `{"status":"processado",` +
		`"pedidoID":1,"cliente":"Ana"}`
	if strings.TrimSpace(w.Body.String()) != esperado {
		t.Fatalf("resposta inesperada: %s", w.Body.String())
	}
}

func TestManipuladorPedidoJSONInvalido(t *testing.T) {
	tp, err := initTracer("teste")
	if err != nil {
		t.Fatalf("initTracer: %v", err)
	}
	ctxFim, cancelar := context.WithTimeout(
		context.Background(), time.Second)
	defer cancelar()
	defer tp.Shutdown(ctxFim)

	req := httptest.NewRequest(http.MethodPost, "/pedido",
		strings.NewReader(`{invalido}`))
	w := httptest.NewRecorder()
	manipuladorPedido(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("esperado 400, obteve %d", w.Code)
	}
}
