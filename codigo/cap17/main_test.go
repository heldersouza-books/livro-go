package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// rodaVerificar executa verificar uma vez e
// devolve a única mensagem enviada.
func rodaVerificar(t *testing.T, ctx context.Context, url string) string {
	t.Helper()
	results := make(chan string, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go verificar(ctx, url, results, &wg)
	wg.Wait()
	close(results)
	return <-results
}

func TestVerificarOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	got := rodaVerificar(t, context.Background(), srv.URL)
	if !strings.Contains(got, "status 200") {
		t.Errorf("verificar = %q; quero status 200", got)
	}
}

func TestVerificarTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	got := rodaVerificar(t, ctx, srv.URL)
	if !strings.Contains(got, "cancelado") {
		t.Errorf("verificar = %q; quero 'cancelado'", got)
	}
}

func TestVerificarURLInvalida(t *testing.T) {
	got := rodaVerificar(t, context.Background(), "://invalida")
	if !strings.Contains(got, "erro ao criar requisicao") {
		t.Errorf("verificar = %q; quero erro de criação", got)
	}
}
