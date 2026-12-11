package pedidos

import "sync"

type Pedido struct {
	ID      int     `json:"id"`
	Cliente string  `json:"cliente"`
	Valor   float64 `json:"valor"`
	Status  string  `json:"status"`
}

type Repositorio interface {
	Criar(Pedido) (Pedido, error)
	Buscar(int) (Pedido, bool)
	Listar(int, int) []Pedido
	Remover(int) bool
	Atualizar(Pedido) (Pedido, bool)
}

type RepositorioMemoria struct {
	mu      sync.RWMutex
	pedidos map[int]Pedido
	proximo int
}

func NovoRepositorioMemoria() *RepositorioMemoria {
	return &RepositorioMemoria{
		pedidos: make(map[int]Pedido),
		proximo: 1,
	}
}

func (r *RepositorioMemoria) Criar(p Pedido) (
	Pedido, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p.ID = r.proximo
	r.proximo++
	r.pedidos[p.ID] = p
	return p, nil
}

func (r *RepositorioMemoria) Buscar(id int) (Pedido, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.pedidos[id]
	return p, ok
}

func (r *RepositorioMemoria) Listar(limit,
	offset int) []Pedido {
	r.mu.RLock()
	defer r.mu.RUnlock()
	chaves := make([]int, 0, len(r.pedidos))
	for k := range r.pedidos {
		chaves = append(chaves, k)
	}
	for i := 0; i < len(chaves); i++ {
		for j := i + 1; j < len(chaves); j++ {
			if chaves[j] < chaves[i] {
				chaves[i], chaves[j] = chaves[j], chaves[i]
			}
		}
	}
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

func (r *RepositorioMemoria) Remover(id int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.pedidos[id]; !ok {
		return false
	}
	delete(r.pedidos, id)
	return true
}

func (r *RepositorioMemoria) Atualizar(p Pedido) (
	Pedido, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.pedidos[p.ID]; !ok {
		return Pedido{}, false
	}
	r.pedidos[p.ID] = p
	return p, true
}
