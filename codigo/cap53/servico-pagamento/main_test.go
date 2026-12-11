package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestManipuladorPagamento(t *testing.T) {
	tp, err := initTracer("teste")
	if err != nil {
		t.Fatalf("initTracer: %v", err)
	}
	ctxFim, cancelar := context.WithTimeout(
		context.Background(), time.Second)
	defer cancelar()
	defer tp.Shutdown(ctxFim)

	req := httptest.NewRequest(http.MethodPost,
		"/processar-pagamento", nil)
	w := httptest.NewRecorder()
	manipuladorPagamento(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("esperado 200, obteve %d", w.Code)
	}
	esperado := `{"status":"pagamento-processado"}`
	if strings.TrimSpace(w.Body.String()) != esperado {
		t.Fatalf("resposta inesperada: %s", w.Body.String())
	}
}
