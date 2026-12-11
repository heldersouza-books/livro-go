package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"exemplo/padroes"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	cliente := padroes.NovoCliente("https://api.exemplo.com",
		padroes.ComTimeout(10*time.Second),
		padroes.ComRetry(3),
	)

	token := os.Getenv("AUTH_TOKEN")
	if token == "" {
		token = "secreto"
	}

	repositorio := &padroes.RepositorioMemoria{}
	servidor := padroes.NovoServidor(
		cliente, repositorio, token,
	)

	mux := http.NewServeMux()
	mux.Handle("/", servidor.Handler())

	slog.Info("servidor iniciado", "porta", porta)
	if err := http.ListenAndServe(":"+porta, mux); err != nil {
		slog.Error("erro ao iniciar servidor", "erro", err)
		os.Exit(1)
	}
}
