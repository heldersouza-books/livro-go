package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
)

var (
	proximoID = 1
	idMu      sync.Mutex
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	// conectar NATS
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		slog.Error("erro ao conectar NATS", "erro", err)
		return
	}
	defer nc.Close()

	repo := NovoRepositorioPedidos()
	dedup := NovoRepositorioEventosProcessados(24 * time.Hour)

	publicador := NovoPublicador(nc)

	processador := Processador{
		repo:     repo,
		dedup:    dedup,
		publicar: nc.Publish,
	}

	// assinar tópico de pedidos criados
	_, err = nc.Subscribe("pedidos.criado", func(m *nats.Msg) {
		err := processador.ProcessarEvento(m.Data)
		if err != nil {
			slog.Error("erro ao processar evento",
				"erro", err)
		}
	})
	if err != nil {
		slog.Error("erro ao assinar tópico", "erro", err)
		return
	}

	// HTTP simples para disparar eventos (demonstração)
	mux := http.NewServeMux()
	mux.HandleFunc("/pedido",
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "método não permitido",
					http.StatusMethodNotAllowed)
				return
			}
			idMu.Lock()
			id := proximoID
			proximoID++
			idMu.Unlock()
			chave := r.URL.Query().Get("chave")
			if chave == "" {
				chave = "chave-padrao"
			}
			if err := publicador.PublicarPedidoCriado(
				id, "Cliente Demo", 99.90, chave); err != nil {
				http.Error(w, err.Error(),
					http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusAccepted)
			fmt.Fprintln(w, "evento publicado")
		})

	slog.Info("servidor iniciado", "porta", porta)
	servidor := &http.Server{
		Addr:    ":" + porta,
		Handler: mux,
	}
	go func() {
		err := servidor.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			slog.Error("erro no servidor HTTP", "erro", err)
		}
	}()

	// manter vivo até o sinal de parada
	ctx, parar := signal.NotifyContext(
		context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer parar()
	<-ctx.Done()
	slog.Info("encerrando servidor")
	if err := servidor.Shutdown(
		context.Background()); err != nil {
		slog.Error("erro ao encerrar servidor", "erro", err)
	}
}
