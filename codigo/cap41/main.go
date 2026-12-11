package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	repo         = &Repositorio{}
	idempotencia = NovoIdempotencia(5 * time.Minute)
	proximoID    = 1
	idMu         sync.Mutex
)

func idempotenciaMiddleware(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				next.ServeHTTP(w, r)
				return
			}
			chave := r.Header.Get("Idempotency-Key")
			if chave == "" {
				next.ServeHTTP(w, r)
				return
			}
			destravar := idempotencia.Travar(chave)
			defer destravar()
			if corpo, status, ok :=
				idempotencia.Obter(chave); ok {
				w.Header().Set(
					"Content-Type", "application/json")
				w.WriteHeader(status)
				fmt.Fprint(w, corpo)
				return
			}

			// capturar resposta
			gw := &responseWriter{
				ResponseWriter: w,
				status:         200,
				corpo:          &strings.Builder{},
			}
			next.ServeHTTP(gw, r)
			idempotencia.Armazenar(
				chave, gw.corpo.String(), gw.status)
		})
}

type responseWriter struct {
	http.ResponseWriter
	status int
	corpo  *strings.Builder
}

func (gw *responseWriter) WriteHeader(status int) {
	gw.status = status
	gw.ResponseWriter.WriteHeader(status)
}

func (gw *responseWriter) Write(b []byte) (int, error) {
	gw.corpo.Write(b)
	return gw.ResponseWriter.Write(b)
}

func criarPedidoHandler(
	w http.ResponseWriter, r *http.Request,
) {
	var p Pedido
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "json invalido", http.StatusBadRequest)
		return
	}
	idMu.Lock()
	p.ID = proximoID
	proximoID++
	idMu.Unlock()
	p.Status = "novo"
	p.Criado = time.Now()
	repo.Adicionar(p)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func listarPedidosHandler(
	w http.ResponseWriter, r *http.Request,
) {
	cursorStr := r.URL.Query().Get("cursor")
	limitStr := r.URL.Query().Get("limit")

	cursor := 0
	if cursorStr != "" {
		n, err := strconv.Atoi(cursorStr)
		if err != nil || n < 0 {
			http.Error(w, "cursor invalido",
				http.StatusBadRequest)
			return
		}
		cursor = n
	}
	limit := 10
	if limitStr != "" {
		n, err := strconv.Atoi(limitStr)
		if err != nil || n <= 0 {
			http.Error(w, "limit invalido",
				http.StatusBadRequest)
			return
		}
		limit = n
	}

	pagina, proximoCursor, temMais :=
		repo.BuscarPagina(cursor, limit)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pedidos":    pagina,
		"nextCursor": proximoCursor,
		"temMais":    temMais,
	})
}

func novoHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/pedidos",
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				criarPedidoHandler(w, r)
			} else {
				listarPedidosHandler(w, r)
			}
		})

	return idempotenciaMiddleware(mux)
}

func main() {
	// seed
	repo.Adicionar(Pedido{
		ID: 1, Cliente: "Ana", Valor: 199.90,
		Status: "novo", Criado: time.Now(),
	})
	repo.Adicionar(Pedido{
		ID: 2, Cliente: "Bruno", Valor: 89.90,
		Status: "pago", Criado: time.Now(),
	})
	repo.Adicionar(Pedido{
		ID: 3, Cliente: "Carla", Valor: 899.00,
		Status: "novo", Criado: time.Now(),
	})
	proximoID = 4

	handler := novoHandler()

	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	slog.Info("servidor iniciado", "porta", porta)
	err := http.ListenAndServe(":"+porta, handler)
	if err != nil {
		slog.Error("erro ao iniciar servidor", "erro", err)
		os.Exit(1)
	}
}
