package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	srv := NovoServidor()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	srv.handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var corpo map[string]string
	err := json.NewDecoder(rec.Body).Decode(&corpo)
	if err != nil {
		t.Fatalf("decodificar corpo: %v", err)
	}
	if corpo["status"] != "ok" {
		t.Fatalf("status = %q", corpo["status"])
	}
}

func TestPedidosIncrementaContador(t *testing.T) {
	antes := requisicoesTotal.Value()
	srv := NovoServidor()
	req := httptest.NewRequest(http.MethodGet, "/pedidos", nil)
	rec := httptest.NewRecorder()
	srv.handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if requisicoesTotal.Value() != antes+1 {
		t.Fatalf("contador = %d", requisicoesTotal.Value())
	}
}

func TestDebugVarsExpoeContador(t *testing.T) {
	srv := NovoServidor()
	caminho := "/debug/vars"
	req := httptest.NewRequest(http.MethodGet, caminho, nil)
	rec := httptest.NewRecorder()
	srv.handler().ServeHTTP(rec, req)
	corpo, err := io.ReadAll(rec.Result().Body)
	if err != nil {
		t.Fatalf("ler corpo: %v", err)
	}
	if !strings.Contains(string(corpo), "requisicoes_total") {
		t.Fatal("vars sem requisicoes_total")
	}
}

func TestNovoServidorNivelDebug(t *testing.T) {
	t.Setenv("LOG_LEVEL", "debug")
	srv := NovoServidor()
	ctx := context.Background()
	if !srv.slog.Enabled(ctx, slog.LevelDebug) {
		t.Fatal("debug nao habilitado")
	}
}

func TestNovoServidorNivelPadrao(t *testing.T) {
	t.Setenv("LOG_LEVEL", "")
	srv := NovoServidor()
	ctx := context.Background()
	if srv.slog.Enabled(ctx, slog.LevelDebug) {
		t.Fatal("debug habilitado sem LOG_LEVEL")
	}
}
