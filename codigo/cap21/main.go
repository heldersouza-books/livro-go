package main

import (
	"context"
	"encoding/json"
	"expvar"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var requisicoesTotal = expvar.NewInt("requisicoes_total")

type Servidor struct {
	slog *slog.Logger
	mux  *http.ServeMux
}

func NovoServidor() *Servidor {
	nivel := slog.LevelInfo
	if os.Getenv("LOG_LEVEL") == "debug" {
		nivel = slog.LevelDebug
	}
	opts := &slog.HandlerOptions{Level: nivel}
	handler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(handler)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler(logger))
	mux.HandleFunc("/pedidos", pedidosHandler(logger))
	mux.Handle("/debug/vars", expvar.Handler())

	return &Servidor{slog: logger, mux: mux}
}

func (s *Servidor) handler() http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			requisicoesTotal.Add(1)
			s.slog.Info("requisicao",
				"metodo", r.Method,
				"caminho", r.URL.Path)
			s.mux.ServeHTTP(w, r)
		})
}

func healthHandler(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		resposta := map[string]string{"status": "ok"}
		err := json.NewEncoder(w).Encode(resposta)
		if err != nil {
			logger.Error("falha ao responder health",
				"erro", err)
		}
	}
}

func pedidosHandler(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Debug("processando pedidos",
			"total_requisicoes", requisicoesTotal.Value())
		w.Header().Set("Content-Type", "application/json")
		resposta := map[string]string{"pedidos": "exemplo"}
		err := json.NewEncoder(w).Encode(resposta)
		if err != nil {
			logger.Error("falha ao responder pedidos",
				"erro", err)
		}
	}
}

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	srv := NovoServidor()

	servidor := &http.Server{
		Addr:    ":" + porta,
		Handler: srv.handler(),
	}

	// Desligamento gracioso via sinal.
	idleConnsClosed := make(chan struct{})
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)
		<-sigint
		srv.slog.Info("desligando servidor")
		ctx, cancel := context.WithTimeout(
			context.Background(), 10*time.Second)
		defer cancel()
		if err := servidor.Shutdown(ctx); err != nil {
			srv.slog.Error("erro no desligamento",
				"erro", err)
		}
		close(idleConnsClosed)
	}()

	srv.slog.Info("servidor iniciado", "porta", porta)
	err := servidor.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		srv.slog.Error("servidor encerrou com erro",
			"erro", err)
	}
	<-idleConnsClosed
	srv.slog.Info("servidor parado")
}
