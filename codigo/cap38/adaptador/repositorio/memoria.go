package repositorio

import (
	"sync"

	"exemplo/hexagonal/dominio"
)

type RepositorioMemoria struct {
	mu      sync.Mutex
	pedidos map[int]dominio.Pedido
	proximo int
}

func Novo() *RepositorioMemoria {
	return &RepositorioMemoria{
		pedidos: make(map[int]dominio.Pedido),
		proximo: 1,
	}
}

func (r *RepositorioMemoria) Salvar(
	p dominio.Pedido,
) (dominio.Pedido, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p.ID = r.proximo
	r.proximo++
	r.pedidos[p.ID] = p
	return p, nil
}

func (r *RepositorioMemoria) Buscar(
	id int,
) (dominio.Pedido, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.pedidos[id]
	return p, ok
}
