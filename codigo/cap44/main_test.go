package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"testing"

	_ "github.com/lib/pq"
)

// Teste só de compilação: garante que o pacote
// compila mesmo sem PostgreSQL em execução.
func TestCompilacao(t *testing.T) {
	_ = NovoRepositorio(nil)
	_ = NovoPublicadorOutbox(nil)
}

func abrirBancoTeste(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("PEDIDOS_DSN")
	if dsn == "" {
		t.Skip("sem PEDIDOS_DSN; " +
			"teste de integração ignorado")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		t.Skip("PostgreSQL indisponível: " + err.Error())
	}
	if err := criarTabelas(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		"DELETE FROM outbox"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		"DELETE FROM pedidos"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestSalvarPedidoGravaEventoAtomico(
	t *testing.T) {
	db := abrirBancoTeste(t)
	repo := NovoRepositorio(db)

	p := Pedido{Cliente: "Ana",
		Valor: 199.90, Status: "novo"}
	if err := repo.SalvarPedido(
		&p, "pedido.criado"); err != nil {
		t.Fatal(err)
	}
	if p.ID == 0 {
		t.Fatal("ID do pedido não preenchido")
	}

	eventos, err := repo.
		ListarOutboxNaoPublicados(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(eventos) != 1 {
		t.Fatalf("eventos = %d, esperado 1",
			len(eventos))
	}
	if eventos[0].Tipo != "pedido.criado" {
		t.Fatalf("tipo = %q, esperado "+
			"pedido.criado", eventos[0].Tipo)
	}
	var payload Pedido
	if err := json.Unmarshal(
		eventos[0].Payload, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.ID != p.ID {
		t.Fatalf("payload ID = %d, esperado %d",
			payload.ID, p.ID)
	}
}

func TestPublicarPendentesMarcaPublicado(
	t *testing.T) {
	db := abrirBancoTeste(t)
	repo := NovoRepositorio(db)
	pub := NovoPublicadorOutbox(repo)

	p := Pedido{Cliente: "Bruno",
		Valor: 50, Status: "novo"}
	if err := repo.SalvarPedido(
		&p, "pedido.criado"); err != nil {
		t.Fatal(err)
	}
	if err := pub.PublicarPendentes(10); err != nil {
		t.Fatal(err)
	}
	eventos, err := repo.
		ListarOutboxNaoPublicados(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(eventos) != 0 {
		t.Fatalf("pendentes = %d, esperado 0",
			len(eventos))
	}
}

func TestMarcarPublicadoInexistente(
	t *testing.T) {
	db := abrirBancoTeste(t)
	repo := NovoRepositorio(db)
	err := repo.MarcarPublicado(999999)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("err = %v, esperado "+
			"sql.ErrNoRows", err)
	}
}
