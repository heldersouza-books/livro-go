package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"
)

func novoMux(servico *ServicoProduto) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/produto/{id}",
		func(w http.ResponseWriter, r *http.Request) {
			id, err := strconv.Atoi(r.PathValue("id"))
			if err != nil {
				http.Error(w, "id invalido",
					http.StatusBadRequest)
				return
			}
			p, encontrado := servico.BuscarProduto(id)
			if !encontrado {
				http.Error(w, "produto nao encontrado",
					http.StatusNotFound)
				return
			}
			w.Header().Set(
				"Content-Type", "application/json")
			err = json.NewEncoder(w).Encode(p)
			if err != nil {
				slog.Error("erro ao responder",
					"erro", err)
			}
		})
	mux.HandleFunc("/metricas",
		func(w http.ResponseWriter, r *http.Request) {
			hits, misses := servico.Estatisticas()
			w.Header().Set(
				"Content-Type", "application/json")
			err := json.NewEncoder(w).Encode(
				map[string]int64{
					"hits":   hits,
					"misses": misses,
				})
			if err != nil {
				slog.Error("erro ao responder",
					"erro", err)
			}
		})
	return mux
}

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	repo := NovoRepositorio()
	repo.Salvar(Produto{ID: 1, Nome: "Teclado", Preco: 199.90})
	repo.Salvar(Produto{ID: 2, Nome: "Mouse", Preco: 89.90})

	cache := NovoCacheRedis("localhost:6379")
	if !cache.Disponivel() {
		slog.Warn("Redis não disponível, " +
			"usando apenas banco de dados")
	}

	servico := NovoServicoProduto(repo, cache, 5*time.Minute)

	mux := novoMux(servico)

	slog.Info("servidor iniciado", "porta", porta)
	err := http.ListenAndServe(":"+porta, mux)
	if err != nil {
		slog.Error("erro ao iniciar servidor", "erro", err)
		os.Exit(1)
	}
}
