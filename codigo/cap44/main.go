package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	dsn := os.Getenv("PEDIDOS_DSN")
	if dsn == "" {
		log.Fatal("defina a variavel PEDIDOS_DSN")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("erro ao abrir banco", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("erro ao conectar banco", err)
	}

	if err := criarTabelas(db); err != nil {
		log.Fatal("erro ao criar tabelas", err)
	}

	repo := NovoRepositorio(db)
	publicador := NovoPublicadorOutbox(repo)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go publicador.Loop(ctx, 2*time.Second)

	mux := http.NewServeMux()
	mux.HandleFunc("/pedido",
		func(w http.ResponseWriter,
			r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "metodo nao permitido",
					http.StatusMethodNotAllowed)
				return
			}
			var p Pedido
			if err := json.NewDecoder(r.Body).
				Decode(&p); err != nil {
				http.Error(w, "json invalido",
					http.StatusBadRequest)
				return
			}
			if err := repo.SalvarPedido(
				&p, "pedido.criado"); err != nil {
				http.Error(w, err.Error(),
					http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w,
				`{"id":%d,"status":"salvo"}`, p.ID)
		})

	slog.Info("servidor iniciado", "porta", porta)
	if err := http.ListenAndServe(":"+porta, mux); err != nil {
		log.Fatal("erro ao iniciar servidor", err)
	}
}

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
		CREATE TABLE IF NOT EXISTS outbox (
			id SERIAL PRIMARY KEY,
			tipo TEXT NOT NULL,
			payload BYTEA NOT NULL,
			publicado_em TIMESTAMP,
			criado_em TIMESTAMP NOT NULL DEFAULT NOW()
		)
	`)
	return err
}
