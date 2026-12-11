package repositorio

import (
	"sync"

	"exemplo/ddd/dominio"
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
	// Novo pedido (ID 0) ganha um ID; pedido existente
	// (ID != 0) e atualizado no lugar. Sem isso, salvar
	// um agregado ja persistido criaria uma copia nova
	// e o original nunca mudaria de status.
	if p.ID == 0 {
		p.ID = r.proximo
		r.proximo++
	}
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
