package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	rl := novoRateLimiter()

	mux := http.NewServeMux()
	mux.HandleFunc("/processar", processarHandler)

	handler := rateLimitMiddleware(mux, rl)

	servidor := &http.Server{
		Addr:    ":" + porta,
		Handler: handler,
	}

	idleConnsClosed := make(chan struct{})
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)
		<-sigint
		slog.Info("desligando servidor")
		ctx, cancel := context.WithTimeout(
			context.Background(), 10*time.Second,
		)
		defer cancel()
		if err := servidor.Shutdown(ctx); err != nil {
			slog.Error("erro no desligamento", "erro", err)
		}
		close(idleConnsClosed)
	}()

	slog.Info("servidor iniciado", "porta", porta)
	err := servidor.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		slog.Error("servidor encerrou com erro", "erro", err)
		os.Exit(1)
	}
	<-idleConnsClosed
	slog.Info("servidor parado")
}
