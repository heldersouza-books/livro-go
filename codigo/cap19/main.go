package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Pedido é um item da API de pedidos.
type Pedido struct {
	ID      int     `json:"id"`
	Cliente string  `json:"cliente"`
	Valor   float64 `json:"valor"`
	Status  string  `json:"status"`
}

// Repositorio guarda os pedidos em memória.
type Repositorio struct {
	mu      sync.RWMutex
	pedidos map[int]Pedido
	proximo int
}

// NovoRepositorio cria um repositório vazio.
func NovoRepositorio() *Repositorio {
	return &Repositorio{
		pedidos: make(map[int]Pedido),
		proximo: 1,
	}
}

// Criar atribui um id e guarda o pedido.
func (r *Repositorio) Criar(p Pedido) Pedido {
	r.mu.Lock()
	defer r.mu.Unlock()
	p.ID = r.proximo
	r.proximo++
	r.pedidos[p.ID] = p
	return p
}

// Buscar devolve o pedido e true, ou false.
func (r *Repositorio) Buscar(id int) (Pedido, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.pedidos[id]
	return p, ok
}

// Listar devolve os pedidos ordenados por id,
// com paginação por limit/offset.
func (r *Repositorio) Listar(limit, offset int) []Pedido {
	r.mu.RLock()
	defer r.mu.RUnlock()
	chaves := make([]int, 0, len(r.pedidos))
	for k := range r.pedidos {
		chaves = append(chaves, k)
	}
	sort.Ints(chaves)
	resultado := []Pedido{}
	for _, k := range chaves {
		if offset > 0 {
			offset--
			continue
		}
		if len(resultado) >= limit {
			break
		}
		resultado = append(resultado, r.pedidos[k])
	}
	return resultado
}

// Atualizar troca o pedido com o id dado.
func (r *Repositorio) Atualizar(id int,
	p Pedido) (Pedido, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.pedidos[id]; !ok {
		return Pedido{}, false
	}
	p.ID = id
	r.pedidos[id] = p
	return p, true
}

// Remover apaga o pedido com o id dado.
func (r *Repositorio) Remover(id int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.pedidos[id]; !ok {
		return false
	}
	delete(r.pedidos, id)
	return true
}

// Middleware de logging.
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			log.Printf("%s %s", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
		})
}

// Middleware de recovery: evita que um panic
// derrube o servidor.
func recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					http.Error(w,
						"erro interno do servidor",
						http.StatusInternalServerError)
					log.Printf("panic recuperado: %v", err)
				}
			}()
			next.ServeHTTP(w, r)
		})
}

// escreverJSON define content-type e codifica
// v como JSON no corpo da resposta.
func escreverJSON(w http.ResponseWriter,
	status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// lerJSON decodifica o corpo da requisicao para v.
func lerJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

// idDoCaminho extrai o id de /pedidos/1.
func idDoCaminho(caminho string) (int, bool) {
	parte := strings.TrimPrefix(caminho, "/pedidos/")
	id, err := strconv.Atoi(parte)
	return id, err == nil
}

// valido diz se o pedido tem cliente e valor.
func valido(p Pedido) bool {
	return p.Cliente != "" && p.Valor > 0
}

func listarPedidos(repo *Repositorio) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		if limit <= 0 {
			limit = 10
		}
		resultado := repo.Listar(limit, offset)
		escreverJSON(w, http.StatusOK, resultado)
	}
}

func buscarPedido(repo *Repositorio) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(r.URL.Path)
		if !ok {
			http.Error(w, "id invalido",
				http.StatusBadRequest)
			return
		}
		p, ok := repo.Buscar(id)
		if !ok {
			http.Error(w, "pedido nao encontrado",
				http.StatusNotFound)
			return
		}
		escreverJSON(w, http.StatusOK, p)
	}
}

func criarPedido(repo *Repositorio) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p Pedido
		if err := lerJSON(r, &p); err != nil {
			http.Error(w, "json invalido",
				http.StatusBadRequest)
			return
		}
		if !valido(p) {
			http.Error(w,
				"cliente e valor sao obrigatorios",
				http.StatusBadRequest)
			return
		}
		p.Status = "novo"
		criado := repo.Criar(p)
		escreverJSON(w, http.StatusCreated, criado)
	}
}

func atualizarPedido(repo *Repositorio) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(r.URL.Path)
		if !ok {
			http.Error(w, "id invalido",
				http.StatusBadRequest)
			return
		}
		var p Pedido
		if err := lerJSON(r, &p); err != nil {
			http.Error(w, "json invalido",
				http.StatusBadRequest)
			return
		}
		if !valido(p) {
			http.Error(w,
				"cliente e valor sao obrigatorios",
				http.StatusBadRequest)
			return
		}
		atualizado, ok := repo.Atualizar(id, p)
		if !ok {
			http.Error(w, "pedido nao encontrado",
				http.StatusNotFound)
			return
		}
		escreverJSON(w, http.StatusOK, atualizado)
	}
}

func removerPedido(repo *Repositorio) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(r.URL.Path)
		if !ok {
			http.Error(w, "id invalido",
				http.StatusBadRequest)
			return
		}
		if !repo.Remover(id) {
			http.Error(w, "pedido nao encontrado",
				http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// novoHandler monta o mux e aplica os
// middlewares (logging por fora, recovery
// por dentro).
func novoHandler(repo *Repositorio) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/pedidos",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				listarPedidos(repo)(w, r)
			case http.MethodPost:
				criarPedido(repo)(w, r)
			default:
				http.Error(w, "metodo nao permitido",
					http.StatusMethodNotAllowed)
			}
		})
	mux.HandleFunc("/pedidos/",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				buscarPedido(repo)(w, r)
			case http.MethodPut:
				atualizarPedido(repo)(w, r)
			case http.MethodDelete:
				removerPedido(repo)(w, r)
			default:
				http.Error(w, "metodo nao permitido",
					http.StatusMethodNotAllowed)
			}
		})
	return logging(recovery(mux))
}

func main() {
	repo := NovoRepositorio()
	// dados de exemplo
	repo.Criar(Pedido{Cliente: "Ana",
		Valor: 199.90, Status: "novo"})
	repo.Criar(Pedido{Cliente: "Bruno",
		Valor: 89.90, Status: "novo"})
	repo.Criar(Pedido{Cliente: "Carla",
		Valor: 899.00, Status: "pago"})

	fmt.Println("API escutando em :8080")
	err := http.ListenAndServe(":8080", novoHandler(repo))
	if err != nil {
		log.Fatalf("erro ao iniciar servidor: %v", err)
	}
}
