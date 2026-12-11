package main

import (
	"encoding/json"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func novoProcessadorTeste(
	ttl time.Duration,
) (*Processador, *RepositorioPedidos, *atomic.Int64) {
	repo := NovoRepositorioPedidos()
	dedup := NovoRepositorioEventosProcessados(ttl)
	publicacoes := &atomic.Int64{}
	p := &Processador{
		repo:  repo,
		dedup: dedup,
		publicar: func(string, []byte) error {
			publicacoes.Add(1)
			return nil
		},
	}
	return p, repo, publicacoes
}

func TestProcessarEventoReenvio(t *testing.T) {
	p, repo, publicacoes := novoProcessadorTeste(time.Hour)

	evento := []byte(
		`{"id":1,"cliente":"Ana","valor":199.9,"chave":"e1"}`)
	if err := p.ProcessarEvento(evento); err != nil {
		t.Fatal(err)
	}
	if err := p.ProcessarEvento(evento); err != nil {
		t.Fatal(err)
	}
	if _, ok := repo.Buscar(1); !ok {
		t.Fatal("pedido nao foi salvo")
	}
	if n := publicacoes.Load(); n != 1 {
		t.Fatalf("publicacoes=%d, esperado 1", n)
	}
}

func TestProcessarEventoSemChave(t *testing.T) {
	p, repo, _ := novoProcessadorTeste(time.Hour)

	err := p.ProcessarEvento(
		[]byte(`{"id":1,"cliente":"Ana","valor":10}`))
	if err == nil {
		t.Fatal("evento sem chave deveria falhar")
	}
	if _, ok := repo.Buscar(1); ok {
		t.Fatal("evento sem chave nao devia salvar")
	}

	// outro evento sem chave também falha,
	// em vez de ser ignorado como duplicado
	err = p.ProcessarEvento(
		[]byte(`{"id":2,"cliente":"Bia","valor":20}`))
	if err == nil {
		t.Fatal("segundo evento sem chave deveria falhar")
	}
}

func TestProcessarEventoJSONInvalido(t *testing.T) {
	p, _, _ := novoProcessadorTeste(time.Hour)
	if err := p.ProcessarEvento(
		[]byte(`{invalido`)); err == nil {
		t.Fatal("JSON invalido deveria falhar")
	}
}

func TestProcessarEventoConcorrente(t *testing.T) {
	p, repo, publicacoes := novoProcessadorTeste(time.Hour)

	evento := []byte(
		`{"id":1,"cliente":"Ana","valor":199.9,"chave":"e1"}`)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = p.ProcessarEvento(evento)
		}()
	}
	wg.Wait()
	if _, ok := repo.Buscar(1); !ok {
		t.Fatal("pedido nao foi salvo")
	}
	if n := publicacoes.Load(); n != 1 {
		t.Fatalf("publicacoes=%d, esperado 1", n)
	}
}

func TestDedupExpira(t *testing.T) {
	dedup := NovoRepositorioEventosProcessados(
		50 * time.Millisecond)

	if !dedup.MarcarSeNovo("k") {
		t.Fatal("primeira marcacao deveria ser nova")
	}
	if dedup.MarcarSeNovo("k") {
		t.Fatal("segunda marcacao deveria ser duplicada")
	}
	if !dedup.JaProcessado("k") {
		t.Fatal("chave deveria estar processada")
	}
	time.Sleep(70 * time.Millisecond)
	if dedup.JaProcessado("k") {
		t.Fatal("chave deveria ter expirado")
	}
	if !dedup.MarcarSeNovo("k") {
		t.Fatal("apos expirar, deveria ser nova")
	}
}

func TestDedupConcorrente(t *testing.T) {
	dedup := NovoRepositorioEventosProcessados(time.Hour)

	var novos atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if dedup.MarcarSeNovo("k") {
				novos.Add(1)
			}
		}()
	}
	wg.Wait()
	if n := novos.Load(); n != 1 {
		t.Fatalf("novos=%d, esperado 1", n)
	}
}

func TestProcessadorPublicaConfirmacao(t *testing.T) {
	var confirmacao []byte
	p := &Processador{
		repo:  NovoRepositorioPedidos(),
		dedup: NovoRepositorioEventosProcessados(time.Hour),
		publicar: func(topico string, dados []byte) error {
			if topico != "pedidos.confirmado" {
				t.Errorf("topico=%s", topico)
			}
			confirmacao = dados
			return nil
		},
	}
	err := p.ProcessarEvento([]byte(
		`{"id":7,"cliente":"Ana","valor":10,"chave":"e7"}`))
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]interface{}
	if err := json.Unmarshal(confirmacao, &c); err != nil {
		t.Fatal(err)
	}
	if c["pedidoID"] != float64(7) {
		t.Fatalf("confirmacao=%v", c)
	}
}
