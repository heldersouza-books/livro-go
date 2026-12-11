package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// cacheFalso implementa Cache em memória.
// Com falhar=true, simula o Redis fora do
// ar: toda operação de cache falha.
type cacheFalso struct {
	dados  map[string][]byte
	falhar bool
}

func novoCacheFalso() *cacheFalso {
	return &cacheFalso{dados: make(map[string][]byte)}
}

func (c *cacheFalso) Obter(
	ctx context.Context, chave string,
) ([]byte, bool) {
	if c.falhar {
		return nil, false
	}
	dados, ok := c.dados[chave]
	return dados, ok
}

func (c *cacheFalso) Armazenar(
	ctx context.Context, chave string,
	valor []byte, ttl time.Duration,
) error {
	if c.falhar {
		return fmt.Errorf("redis indisponivel")
	}
	c.dados[chave] = valor
	return nil
}

func (c *cacheFalso) Invalidar(
	ctx context.Context, chave string,
) error {
	if c.falhar {
		return fmt.Errorf("redis indisponivel")
	}
	delete(c.dados, chave)
	return nil
}

func (c *cacheFalso) ChaveProduto(id int) string {
	return fmt.Sprintf("produto:%d", id)
}

func novoServicoTeste(falhar bool) (
	*ServicoProduto, *cacheFalso,
) {
	repo := NovoRepositorio()
	repo.Salvar(Produto{ID: 1, Nome: "Teclado"})
	repo.Salvar(Produto{ID: 2, Nome: "Mouse"})
	cache := novoCacheFalso()
	cache.falhar = falhar
	servico := NovoServicoProduto(repo, cache, time.Minute)
	return servico, cache
}

func TestBuscarProdutoMissDepoisHit(t *testing.T) {
	servico, _ := novoServicoTeste(false)

	p, ok := servico.BuscarProduto(1)
	if !ok || p.Nome != "Teclado" {
		t.Fatalf("1a busca: %v %v", p, ok)
	}
	p, ok = servico.BuscarProduto(1)
	if !ok || p.Nome != "Teclado" {
		t.Fatalf("2a busca: %v %v", p, ok)
	}
	hits, misses := servico.Estatisticas()
	if hits != 1 || misses != 1 {
		t.Fatalf("hits=%d misses=%d", hits, misses)
	}
}

func TestBuscarProdutoRedisFora(t *testing.T) {
	servico, _ := novoServicoTeste(true)

	p, ok := servico.BuscarProduto(2)
	if !ok || p.Nome != "Mouse" {
		t.Fatalf("com Redis fora: %v %v", p, ok)
	}
	_, misses := servico.Estatisticas()
	if misses != 1 {
		t.Fatalf("misses=%d, esperado 1", misses)
	}
}

func TestAtualizarProdutoInvalida(t *testing.T) {
	servico, cache := novoServicoTeste(false)

	if _, ok := servico.BuscarProduto(1); !ok {
		t.Fatal("busca inicial falhou")
	}
	if _, ok := cache.Obter(context.Background(),
		"produto:1"); !ok {
		t.Fatal("cache deveria ter o produto")
	}
	_, ok := servico.AtualizarProduto(1,
		"Teclado Pro", 299.90)
	if !ok {
		t.Fatal("atualizacao falhou")
	}
	if _, ok := cache.Obter(context.Background(),
		"produto:1"); ok {
		t.Fatal("cache deveria estar invalidado")
	}
	p, ok := servico.BuscarProduto(1)
	if !ok || p.Nome != "Teclado Pro" {
		t.Fatalf("apos invalidar: %v %v", p, ok)
	}
}

func TestHandlerProduto(t *testing.T) {
	servico, _ := novoServicoTeste(false)
	mux := novoMux(servico)

	buscar := func(caminho string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet,
			caminho, nil)
		mux.ServeHTTP(rec, req)
		return rec
	}

	rec := buscar("/produto/2")
	if rec.Code != http.StatusOK {
		t.Fatalf("/produto/2: status=%d", rec.Code)
	}
	var p Produto
	err := json.NewDecoder(rec.Body).Decode(&p)
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != 2 || p.Nome != "Mouse" {
		t.Fatalf("/produto/2: %v", p)
	}
	if rec := buscar("/produto/abc"); rec.Code != 400 {
		t.Errorf("/produto/abc: status=%d", rec.Code)
	}
	if rec := buscar("/produto/99"); rec.Code != 404 {
		t.Errorf("/produto/99: status=%d", rec.Code)
	}

	rec = buscar("/metricas")
	var m map[string]int64
	err = json.NewDecoder(rec.Body).Decode(&m)
	if err != nil {
		t.Fatal(err)
	}
	// /produto/2 (miss) e /produto/99 (miss,
	// produto inexistente) somam 2 misses.
	if m["misses"] != 2 || m["hits"] != 0 {
		t.Fatalf("/metricas: %v", m)
	}
}
