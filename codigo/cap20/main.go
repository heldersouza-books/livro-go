package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

// Pedido é um item do repositório.
type Pedido struct {
	ID      int     `json:"id"`
	Cliente string  `json:"cliente"`
	Valor   float64 `json:"valor"`
	Status  string  `json:"status"`
}

// Repositorio embrulha *sql.DB.
type Repositorio struct {
	db *sql.DB
}

// NovoRepositorio cria um repositório.
func NovoRepositorio(db *sql.DB) *Repositorio {
	return &Repositorio{db: db}
}

// Criar insere o pedido e devolve o id.
func (r *Repositorio) Criar(p Pedido) (Pedido, error) {
	err := r.db.QueryRow(
		"INSERT INTO pedidos (cliente, valor,"+
			" status) VALUES ($1, $2, $3)"+
			" RETURNING id",
		p.Cliente, p.Valor, p.Status,
	).Scan(&p.ID)
	return p, err
}

// Buscar devolve o pedido com o id dado.
func (r *Repositorio) Buscar(id int) (Pedido, error) {
	var p Pedido
	err := r.db.QueryRow(
		"SELECT id, cliente, valor, status"+
			" FROM pedidos WHERE id = $1",
		id,
	).Scan(&p.ID, &p.Cliente, &p.Valor, &p.Status)
	return p, err
}

// Listar devolve os pedidos com paginação.
func (r *Repositorio) Listar(limit,
	offset int) ([]Pedido, error) {
	rows, err := r.db.Query(
		"SELECT id, cliente, valor, status"+
			" FROM pedidos ORDER BY id"+
			" LIMIT $1 OFFSET $2",
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pedidos []Pedido
	for rows.Next() {
		var p Pedido
		if err := rows.Scan(&p.ID, &p.Cliente,
			&p.Valor, &p.Status); err != nil {
			return nil, err
		}
		pedidos = append(pedidos, p)
	}
	return pedidos, rows.Err()
}

// Atualizar troca o pedido com o id dado.
func (r *Repositorio) Atualizar(id int,
	p Pedido) (Pedido, error) {
	res, err := r.db.Exec(
		"UPDATE pedidos SET cliente = $1,"+
			" valor = $2, status = $3 WHERE id = $4",
		p.Cliente, p.Valor, p.Status, id,
	)
	if err != nil {
		return Pedido{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Pedido{}, err
	}
	if n == 0 {
		return Pedido{}, sql.ErrNoRows
	}
	p.ID = id
	return p, nil
}

// Remover apaga o pedido com o id dado.
func (r *Repositorio) Remover(id int) error {
	_, err := r.db.Exec(
		"DELETE FROM pedidos WHERE id = $1", id)
	return err
}

// CriarComEstoque insere o pedido e baixa o
// estoque na mesma transação.
func (r *Repositorio) CriarComEstoque(p Pedido,
	produtoID int, qtd int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // nao falha se ja commitado

	err = tx.QueryRow(
		"INSERT INTO pedidos (cliente, valor,"+
			" status) VALUES ($1, $2, $3)"+
			" RETURNING id",
		p.Cliente, p.Valor, p.Status,
	).Scan(&p.ID)
	if err != nil {
		return err
	}

	res, err := tx.Exec(
		"UPDATE estoque SET quantidade ="+
			" quantidade - $1 WHERE produto_id = $2"+
			" AND quantidade >= $1",
		qtd, produtoID,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("estoque insuficiente")
	}

	return tx.Commit()
}

// criarTabelas cria pedidos e estoque.
func criarTabelas(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS pedidos (
			id SERIAL PRIMARY KEY,
			cliente TEXT NOT NULL,
			valor NUMERIC(10,2) NOT NULL,
			status TEXT NOT NULL
		)
	`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS estoque (
			produto_id INTEGER PRIMARY KEY,
			quantidade INTEGER NOT NULL
		)
	`)
	return err
}

func main() {
	dsn := os.Getenv("PEDIDOS_DSN")
	if dsn == "" {
		log.Fatal("defina a variavel PEDIDOS_DSN")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("abrir banco: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("conectar banco: %v", err)
	}

	if err := criarTabelas(db); err != nil {
		log.Fatalf("criar tabelas: %v", err)
	}

	repo := NovoRepositorio(db)

	p, err := repo.Criar(Pedido{Cliente: "Ana",
		Valor: 199.90, Status: "novo"})
	if err != nil {
		log.Fatalf("criar: %v", err)
	}
	fmt.Printf("criado: %+v\n", p)

	lista, err := repo.Listar(10, 0)
	if err != nil {
		log.Fatalf("listar: %v", err)
	}
	for _, ped := range lista {
		b, err := json.Marshal(ped)
		if err != nil {
			log.Fatalf("serializar: %v", err)
		}
		fmt.Println(string(b))
	}
}
