package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// envOu devolve a variavel de ambiente ou o padrao.
func envOu(nome, padrao string) string {
	if valor := os.Getenv(nome); valor != "" {
		return valor
	}
	return padrao
}

func main() {
	porta := envOu("PORT", "8080")
	modo := envOu("MODO", "desenvolvimento")

	mux := http.NewServeMux()
	mux.HandleFunc("/",
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintln(w, `{"status":"ok"}`)
		})
	mux.HandleFunc("/health",
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w, `{"status":"healthy"}`)
		})

	servidor := &http.Server{
		Addr:    ":" + porta,
		Handler: mux,
	}

	// shutdown gracioso
	idleConnsClosed := make(chan struct{})
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)
		<-sigint
		slog.Info("desligando servidor")
		ctx, cancel := context.WithTimeout(
			context.Background(), 10*time.Second)
		defer cancel()
		if err := servidor.Shutdown(ctx); err != nil {
			slog.Error("erro no desligamento", "erro", err)
		}
		close(idleConnsClosed)
	}()

	slog.Info("servidor iniciado",
		"porta", porta,
		"modo", modo,
		"segredo_configurado", os.Getenv("SENHA") != "")
	if err := servidor.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		slog.Error("erro ao iniciar servidor", "erro", err)
		os.Exit(1)
	}
	<-idleConnsClosed
	slog.Info("servidor parado")
}
