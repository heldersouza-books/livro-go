package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"

	"servico/pedidos/internal/pedidos"
)

func escreverJSON(w http.ResponseWriter, status int,
	v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// Erro de Encode ignorado: o cliente desconectou.
	json.NewEncoder(w).Encode(v)
}

func lerJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func idDoCaminho(caminho string) (int, bool) {
	parte := strings.TrimPrefix(caminho, "/pedidos/")
	id, err := strconv.Atoi(parte)
	return id, err == nil
}

type Servidor struct {
	repo pedidos.Repositorio
}

func (s *Servidor) listarPedidos(w http.ResponseWriter,
	r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 10
	}
	resultado := s.repo.Listar(limit, offset)
	escreverJSON(w, http.StatusOK, resultado)
}

func (s *Servidor) buscarPedido(w http.ResponseWriter,
	r *http.Request) {
	id, ok := idDoCaminho(r.URL.Path)
	if !ok {
		http.Error(w, "id invalido", http.StatusBadRequest)
		return
	}
	p, ok := s.repo.Buscar(id)
	if !ok {
		http.Error(w, "pedido nao encontrado",
			http.StatusNotFound)
		return
	}
	escreverJSON(w, http.StatusOK, p)
}

func (s *Servidor) criarPedido(w http.ResponseWriter,
	r *http.Request) {
	var p pedidos.Pedido
	if err := lerJSON(r, &p); err != nil {
		http.Error(w, "json invalido", http.StatusBadRequest)
		return
	}
	if p.Cliente == "" || p.Valor <= 0 {
		http.Error(w, "cliente e valor sao obrigatorios",
			http.StatusBadRequest)
		return
	}
	p.Status = "novo"
	criado, err := s.repo.Criar(p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	escreverJSON(w, http.StatusCreated, criado)
}

func (s *Servidor) atualizarPedido(w http.ResponseWriter,
	r *http.Request) {
	id, ok := idDoCaminho(r.URL.Path)
	if !ok {
		http.Error(w, "id invalido", http.StatusBadRequest)
		return
	}
	var p pedidos.Pedido
	if err := lerJSON(r, &p); err != nil {
		http.Error(w, "json invalido", http.StatusBadRequest)
		return
	}
	if p.Cliente == "" || p.Valor <= 0 {
		http.Error(w, "cliente e valor sao obrigatorios",
			http.StatusBadRequest)
		return
	}
	p.ID = id
	atualizado, ok := s.repo.Atualizar(p)
	if !ok {
		http.Error(w, "pedido nao encontrado",
			http.StatusNotFound)
		return
	}
	escreverJSON(w, http.StatusOK, atualizado)
}

func (s *Servidor) removerPedido(w http.ResponseWriter,
	r *http.Request) {
	id, ok := idDoCaminho(r.URL.Path)
	if !ok {
		http.Error(w, "id invalido", http.StatusBadRequest)
		return
	}
	if !s.repo.Remover(id) {
		http.Error(w, "pedido nao encontrado",
			http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter,
		r *http.Request) {
		s := slog.Default()
		s.Info("requisicao", "metodo", r.Method,
			"caminho", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func (s *Servidor) montarMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/pedidos", func(w http.ResponseWriter,
		r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.listarPedidos(w, r)
		case http.MethodPost:
			s.criarPedido(w, r)
		default:
			http.Error(w, "metodo nao permitido",
				http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/pedidos/", func(w http.ResponseWriter,
		r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.buscarPedido(w, r)
		case http.MethodPut:
			s.atualizarPedido(w, r)
		case http.MethodDelete:
			s.removerPedido(w, r)
		default:
			http.Error(w, "metodo nao permitido",
				http.StatusMethodNotAllowed)
		}
	})
	return logging(mux)
}

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	repo := pedidos.NovoRepositorioMemoria()
	repo.Criar(pedidos.Pedido{Cliente: "Ana",
		Valor: 199.90, Status: "novo"})
	repo.Criar(pedidos.Pedido{Cliente: "Bruno",
		Valor: 89.90, Status: "pago"})

	servidor := &Servidor{repo: repo}
	httpServer := &http.Server{
		Addr:    ":" + porta,
		Handler: servidor.montarMux(),
	}

	fmt.Printf("servico de pedidos escutando em :%s\n", porta)
	if err := httpServer.ListenAndServe(); err != nil {
		fmt.Printf("erro ao iniciar servidor: %v\n", err)
		os.Exit(1)
	}
}
