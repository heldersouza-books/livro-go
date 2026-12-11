package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	circuit := NovoCircuitBreaker(3, 10*time.Second)
	bulkhead := NovoBulkhead(5)
	cliente := NovoClienteResiliente(circuit, bulkhead)

	mux := http.NewServeMux()
	mux.HandleFunc("/chamar",
		func(w http.ResponseWriter,
			r *http.Request) {
			url := r.URL.Query().Get("url")
			if url == "" {
				url = "http://localhost:8080/saudavel"
			}
			dados, err := cliente.Get(url)
			if err != nil {
				http.Error(w, err.Error(),
					http.StatusBadGateway)
				return
			}
			w.Header().Set(
				"Content-Type", "application/json")
			// %q escapa as aspas e a quebra de
			// linha do corpo; sem ele, a
			// resposta seria um JSON inválido.
			fmt.Fprintf(w, `{"resultado":%q}`,
				strings.TrimSpace(string(dados)))
		})

	mux.HandleFunc("/saudavel",
		func(w http.ResponseWriter,
			r *http.Request) {
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, `{"status":"ok"}`)
		})

	mux.HandleFunc("/falha",
		func(w http.ResponseWriter,
			r *http.Request) {
			w.WriteHeader(
				http.StatusInternalServerError)
			fmt.Fprintln(w,
				`{"erro":"servidor com problema"}`)
		})

	slog.Info("servidor resiliente iniciado",
		"porta", porta)
	if err := http.ListenAndServe(":"+porta, mux); err != nil {
		log.Fatal("erro ao iniciar servidor", err)
	}
}
