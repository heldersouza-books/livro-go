package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func reiniciarEstado(ttl time.Duration) {
	repo = &Repositorio{}
	proximoID = 1
	idempotencia = NovoIdempotencia(ttl)
}

func semear() {
	repo.Adicionar(Pedido{ID: 1, Cliente: "Ana"})
	repo.Adicionar(Pedido{ID: 2, Cliente: "Bruno"})
	repo.Adicionar(Pedido{ID: 3, Cliente: "Carla"})
	proximoID = 4
}

func TestBuscarPaginaLimites(t *testing.T) {
	reiniciarEstado(time.Minute)
	semear()

	pag, _, mais := repo.BuscarPagina(0, 0)
	if len(pag) != 3 || mais {
		t.Fatalf("limit=0: pag=%d mais=%v",
			len(pag), mais)
	}
	pag, _, _ = repo.BuscarPagina(0, -5)
	if len(pag) != 3 {
		t.Fatalf("limit=-5: pag=%d", len(pag))
	}
	pag, cur, mais := repo.BuscarPagina(0, 1)
	if len(pag) != 1 || cur != 1 || !mais {
		t.Fatalf("limit=1: pag=%d cur=%d mais=%v",
			len(pag), cur, mais)
	}
	pag, cur, mais = repo.BuscarPagina(2, 1)
	if len(pag) != 1 || pag[0].ID != 3 || mais {
		t.Fatalf("cursor=2: pag=%v mais=%v", pag, mais)
	}
	pag, _, mais = repo.BuscarPagina(99, 10)
	if len(pag) != 0 || mais {
		t.Fatalf("cursor=99: pag=%d mais=%v",
			len(pag), mais)
	}
}

func TestCriarPedidoIDNaoDuplicaSeed(t *testing.T) {
	reiniciarEstado(time.Minute)
	semear()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost,
		"/pedidos",
		strings.NewReader(`{"cliente":"Dan"}`))
	novoHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d", rec.Code)
	}
	var p Pedido
	err := json.NewDecoder(rec.Body).Decode(&p)
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != 4 {
		t.Fatalf("ID=%d, esperado 4", p.ID)
	}
}

func TestIdempotenciaNaoDuplica(t *testing.T) {
	reiniciarEstado(time.Minute)
	semear()
	h := novoHandler()

	fazer := func(corpo string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost,
			"/pedidos", strings.NewReader(corpo))
		req.Header.Set("Idempotency-Key", "k1")
		h.ServeHTTP(rec, req)
		return rec
	}
	r1 := fazer(`{"cliente":"Dan","valor":50}`)
	r2 := fazer(`{"cliente":"Eva","valor":999}`)
	if r1.Body.String() != r2.Body.String() {
		t.Fatalf("reenvio devolveu corpo diferente")
	}
	pag, _, _ := repo.BuscarPagina(0, 10)
	if len(pag) != 4 {
		t.Fatalf("pedidos=%d, esperado 4", len(pag))
	}
}

func TestIdempotenciaConcorrente(t *testing.T) {
	reiniciarEstado(time.Minute)
	semear()
	h := novoHandler()

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(
				http.MethodPost, "/pedidos",
				strings.NewReader(`{"cliente":"Dan"}`))
			req.Header.Set("Idempotency-Key", "k1")
			h.ServeHTTP(rec, req)
		}()
	}
	wg.Wait()
	pag, _, _ := repo.BuscarPagina(0, 10)
	if len(pag) != 4 {
		t.Fatalf("pedidos=%d, esperado 4", len(pag))
	}
}

func TestListarParametrosInvalidos(t *testing.T) {
	reiniciarEstado(time.Minute)
	semear()
	h := novoHandler()

	for _, q := range []string{
		"?cursor=abc",
		"?cursor=-1",
		"?limit=abc",
		"?limit=0",
		"?limit=-2",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet,
			"/pedidos"+q, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status=%d, esperado 400",
				q, rec.Code)
		}
	}
}
