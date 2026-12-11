package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Pedido struct {
	ID      int     `json:"id"`
	Cliente string  `json:"cliente"`
	Valor   float64 `json:"valor"`
}

type Servidor struct {
	mu      sync.Mutex
	pedidos map[int]Pedido
	proximo int
}

func NovoServidor() *Servidor {
	return &Servidor{
		pedidos: make(map[int]Pedido),
		proximo: 1,
	}
}

func (s *Servidor) Criar(p Pedido) Pedido {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = s.proximo
	s.proximo++
	s.pedidos[p.ID] = p
	return p
}

func (s *Servidor) Buscar(id int) (Pedido, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pedidos[id]
	return p, ok
}

func ManipuladorCriar(s *Servidor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p Pedido
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, "json invalido", http.StatusBadRequest)
			return
		}
		criado := s.Criar(p)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(criado)
	}
}

func ManipuladorBuscar(s *Servidor) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(
			strings.TrimPrefix(r.URL.Path, "/pedido/"))
		if err != nil {
			http.Error(w, "id invalido", http.StatusBadRequest)
			return
		}
		p, ok := s.Buscar(id)
		if !ok {
			http.Error(w, "pedido nao encontrado",
				http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
	}
}

func main() {
	s := NovoServidor()
	http.HandleFunc("/pedido", ManipuladorCriar(s))
	http.HandleFunc("/pedido/", ManipuladorBuscar(s))
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("erro ao iniciar servidor", err)
	}
}
