package main

import (
	"database/sql"
	"encoding/json"
	"time"

	_ "github.com/lib/pq"
)

type Repositorio struct {
	db *sql.DB
}

func NovoRepositorio(db *sql.DB) *Repositorio {
	return &Repositorio{db: db}
}

// SalvarPedido grava o pedido e o evento na mesma
// transação. Recebe *Pedido para devolver o ID
// gerado pelo banco ao chamador; o payload do
// evento é o pedido já com o ID preenchido.
func (r *Repositorio) SalvarPedido(
	p *Pedido, eventoTipo string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = tx.QueryRow(
		"INSERT INTO pedidos "+
			"(cliente, valor, status) "+
			"VALUES ($1, $2, $3) RETURNING id",
		p.Cliente, p.Valor, p.Status,
	).Scan(&p.ID)
	if err != nil {
		return err
	}

	payloadBytes, err := json.Marshal(*p)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"INSERT INTO outbox (tipo, payload, "+
			"criado_em) VALUES ($1, $2, $3)",
		eventoTipo, payloadBytes, time.Now(),
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repositorio) ListarOutboxNaoPublicados(
	limite int) ([]EventoOutbox, error) {
	linhas, err := r.db.Query(
		"SELECT id, tipo, payload, "+
			"publicado_em, criado_em FROM outbox "+
			"WHERE publicado_em IS NULL "+
			"ORDER BY criado_em LIMIT $1",
		limite,
	)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()

	var eventos []EventoOutbox
	for linhas.Next() {
		var e EventoOutbox
		var publicadoEm *time.Time
		if err := linhas.Scan(&e.ID, &e.Tipo,
			&e.Payload, &publicadoEm,
			&e.CriadoEm); err != nil {
			return nil, err
		}
		e.PublicadoEm = publicadoEm
		eventos = append(eventos, e)
	}
	return eventos, linhas.Err()
}

func (r *Repositorio) MarcarPublicado(id int) error {
	res, err := r.db.Exec(
		"UPDATE outbox SET publicado_em = $1 "+
			"WHERE id = $2",
		time.Now(), id,
	)
	if err != nil {
		return err
	}
	afetadas, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if afetadas == 0 {
		return sql.ErrNoRows
	}
	return nil
}
