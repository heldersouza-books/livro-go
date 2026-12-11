package dominio

import (
	"errors"
)

type Pedido struct {
	ID        int
	Cliente   string
	Itens     []ItemPedido
	Pagamento *Pagamento
	Status    string
}

type ItemPedido struct {
	Produto    string
	Quantidade int
	Preco      Valor
}

func (p *Pedido) Total() Valor {
	total := Valor(0)
	for _, item := range p.Itens {
		total = total.Adicionar(
			item.Preco.Multiplicar(item.Quantidade),
		)
	}
	return total
}

func (p *Pedido) PodePagar() bool {
	return p.Status == "novo" || p.Status == "pendente"
}

var (
	ErrPedidoJaPago        = errors.New("pedido ja pago")
	ErrPedidoNaoEncontrado = errors.New(
		"pedido nao encontrado",
	)
	ErrPedidoNaoPodeSerPago = errors.New(
		"pedido nao pode ser pago",
	)
)

type Repositorio interface {
	Salvar(p Pedido) (Pedido, error)
	Buscar(id int) (Pedido, bool)
}
