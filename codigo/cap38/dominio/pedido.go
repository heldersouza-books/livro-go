package dominio

type Pedido struct {
	ID      int     `json:"id"`
	Cliente string  `json:"cliente"`
	Valor   float64 `json:"valor"`
	Status  string  `json:"status"`
}

type Repositorio interface {
	Salvar(p Pedido) (Pedido, error)
	Buscar(id int) (Pedido, bool)
}
