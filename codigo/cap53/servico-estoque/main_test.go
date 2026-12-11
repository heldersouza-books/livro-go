package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestManipuladorEstoque(t *testing.T) {
	tp, err := initTracer("teste")
	if err != nil {
		t.Fatalf("initTracer: %v", err)
	}
	ctxFim, cancelar := context.WithTimeout(
		context.Background(), time.Second)
	defer cancelar()
	defer tp.Shutdown(ctxFim)

	req := httptest.NewRequest(http.MethodPost,
		"/reservar-estoque", nil)
	w := httptest.NewRecorder()
	manipuladorEstoque(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obteve %d", w.Code)
	}
	esperado := `{"status":"estoque-reservado"}`
	if strings.TrimSpace(w.Body.String()) != esperado {
		t.Fatalf("resposta inesperada: %s", w.Body.String())
	}
}
