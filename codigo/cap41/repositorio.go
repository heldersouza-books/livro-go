package main

import "sync"

type Repositorio struct {
	mu      sync.Mutex
	pedidos []Pedido
}

func (r *Repositorio) BuscarPagina(
	cursor, limit int,
) ([]Pedido, int, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	inicio := 0
	if cursor > 0 {
		encontrado := false
		for i, p := range r.pedidos {
			if p.ID == cursor {
				inicio = i + 1
				encontrado = true
				break
			}
		}
		if !encontrado {
			return nil, 0, false
		}
	}

	fim := inicio + limit
	if fim > len(r.pedidos) {
		fim = len(r.pedidos)
	}

	pagina := append([]Pedido(nil),
		r.pedidos[inicio:fim]...)
	proximoCursor := 0
	temMais := fim < len(r.pedidos)
	if temMais {
		proximoCursor = r.pedidos[fim-1].ID
	}

	return pagina, proximoCursor, temMais
}

func (r *Repositorio) Adicionar(p Pedido) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pedidos = append(r.pedidos, p)
}
