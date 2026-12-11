package main

import "sync"

type RepositorioPedidos struct {
	mu      sync.Mutex
	pedidos map[int]Pedido
}

func NovoRepositorioPedidos() *RepositorioPedidos {
	return &RepositorioPedidos{pedidos: make(map[int]Pedido)}
}

func (r *RepositorioPedidos) Salvar(p Pedido) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pedidos[p.ID] = p
}

func (r *RepositorioPedidos) Buscar(id int) (Pedido, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.pedidos[id]
	return p, ok
}
