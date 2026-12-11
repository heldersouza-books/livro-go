package main

import (
	"log/slog"
	"net/http"
	"os"

	adaptadorhttp "exemplo/hexagonal/adaptador/http"
	"exemplo/hexagonal/adaptador/repositorio"
	"exemplo/hexagonal/casouso"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	repo := repositorio.Novo()
	criarPedido := casouso.CriarPedido{Repo: repo}
	servidor := adaptadorhttp.Servidor{
		CriarPedido: criarPedido,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/pedidos", servidor.CriarPedidoHandler)

	slog.Info("servidor hexagonal iniciado", "porta", porta)
	if err := http.ListenAndServe(":"+porta, mux); err != nil {
		slog.Error("erro ao iniciar servidor", "erro", err)
		os.Exit(1)
	}
}
