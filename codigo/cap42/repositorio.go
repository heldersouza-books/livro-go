package main

import "sync"

type Repositorio struct {
	mu       sync.Mutex
	produtos map[int]Produto
}

func NovoRepositorio() *Repositorio {
	return &Repositorio{produtos: make(map[int]Produto)}
}

func (r *Repositorio) Buscar(id int) (Produto, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.produtos[id]
	return p, ok
}

func (r *Repositorio) Salvar(p Produto) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.produtos[p.ID] = p
}
