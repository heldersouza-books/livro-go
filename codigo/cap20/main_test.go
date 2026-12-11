package main

import (
	"database/sql"
	"os"
	"testing"
)

// TestCompilacao só verifica que o pacote compila.
func TestCompilacao(t *testing.T) {
	var repo *Repositorio = NovoRepositorio(nil)
	_ = repo
}

// bancoTeste abre o banco de PEDIDOS_DSN ou pula.
func bancoTeste(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("PEDIDOS_DSN")
	if dsn == "" {
		t.Skip("defina PEDIDOS_DSN para a integração")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	if err := criarTabelas(db); err != nil {
		t.Fatal(err)
	}
	db.Exec("DELETE FROM pedidos")
	db.Exec("DELETE FROM estoque")
	return db
}

func TestIntegracaoCRUD(t *testing.T) {
	db := bancoTeste(t)
	defer db.Close()
	repo := NovoRepositorio(db)
	criado, err := repo.Criar(Pedido{Cliente: "Ana",
		Valor: 199.90, Status: "novo"})
	if err != nil {
		t.Fatal(err)
	}
	if criado.ID == 0 {
		t.Errorf("Criar: ID = 0; quero > 0")
	}
	buscado, err := repo.Buscar(criado.ID)
	if err != nil {
		t.Fatal(err)
	}
	if buscado.Cliente != "Ana" {
		t.Errorf("Buscar: Cliente = %q; quero Ana",
			buscado.Cliente)
	}
	lista, err := repo.Listar(10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 1 {
		t.Fatalf("Listar: len = %d; quero 1", len(lista))
	}
	_, err = repo.Atualizar(criado.ID, Pedido{
		Cliente: "Ana", Valor: 150, Status: "pago"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = repo.Atualizar(99999, Pedido{
		Cliente: "X", Valor: 1, Status: "novo"})
	if err != sql.ErrNoRows {
		t.Errorf("Atualizar inexistente: err = %v; "+
			"quero sql.ErrNoRows", err)
	}
	if err := repo.Remover(criado.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Buscar(criado.ID); err == nil {
		t.Errorf("Buscar apos Remover: err = nil; " +
			"quero erro")
	}
}

func TestIntegracaoCriarComEstoque(t *testing.T) {
	db := bancoTeste(t)
	defer db.Close()
	repo := NovoRepositorio(db)
	_, err := db.Exec("INSERT INTO estoque" +
		" (produto_id, quantidade) VALUES (1, 5)")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CriarComEstoque(Pedido{
		Cliente: "Ana", Valor: 100, Status: "novo"},
		1, 2); err != nil {
		t.Fatalf("CriarComEstoque: err = %v; quero nil", err)
	}
	var q int
	db.QueryRow("SELECT quantidade FROM estoque" +
		" WHERE produto_id = 1").Scan(&q)
	if q != 3 {
		t.Errorf("estoque = %d; quero 3", q)
	}
	err = repo.CriarComEstoque(Pedido{
		Cliente: "Bruno", Valor: 50, Status: "novo"},
		1, 10)
	if err == nil {
		t.Fatalf("CriarComEstoque sem estoque:" +
			" err = nil; quero erro")
	}
	var n int
	db.QueryRow("SELECT COUNT(*) FROM pedidos" +
		" WHERE cliente = 'Bruno'").Scan(&n)
	if n != 0 {
		t.Errorf("pedidos de Bruno = %d; quero 0", n)
	}
	db.QueryRow("SELECT quantidade FROM estoque" +
		" WHERE produto_id = 1").Scan(&q)
	if q != 3 {
		t.Errorf("estoque = %d; quero 3", q)
	}
}
